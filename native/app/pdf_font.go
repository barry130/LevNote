package app

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"
)

const pdfMaxFontBytes = 32 << 20
const pdfMaxFontsBytes = 96 << 20

const (
	pdfRegular = iota
	pdfBold
	pdfMono
	pdfSegoe
	pdfSong
	pdfSymbols
	pdfExtB
	pdfArial
)

// Only the first face of these fixed system files can be embedded. The same
// face index is passed to FontSub for a collection. Load fallbacks lazily.
var pdfSystemFonts = [...]struct{ file, postscript string }{
	pdfRegular: {"msyh.ttc", "MicrosoftYaHei"},
	pdfBold:    {"msyhbd.ttc", "MicrosoftYaHei-Bold"},
	pdfMono:    {"consola.ttf", "Consolas"},
	pdfSegoe:   {"segoeui.ttf", "SegoeUI"},
	pdfSong:    {"simsun.ttc", "SimSun"},
	pdfSymbols: {"seguisym.ttf", "SegoeUISymbol"},
	pdfExtB:    {"simsunb.ttf", "SimSun-ExtB"},
	pdfArial:   {"arial.ttf", "ArialMT"},
}

type pdfTypeface struct {
	data, cmap4, cmap12, hmtx, loca            []byte
	units, metrics, glyphs, locaSize, glyfSize int
	box                                        [4]int
	ascent, descent                            int
}

func pdfU16(p []byte) int { return int(binary.BigEndian.Uint16(p)) }
func pdfU32(p []byte) int { return int(binary.BigEndian.Uint32(p)) }

// TTC offsets, including the offsets in each face's table directory, are
// absolute. Inspect both the original and the standalone subset before use.
func pdfReadFace(data []byte) (*pdfTypeface, error) {
	invalid := errors.New("无效的静态 TrueType 字体")
	if len(data) < 12 || len(data) > pdfMaxFontBytes {
		return nil, invalid
	}
	start := 0
	if string(data[:4]) == "ttcf" {
		if len(data) < 16 || pdfU32(data[8:]) < 1 {
			return nil, invalid
		}
		start = pdfU32(data[12:])
	}
	if start < 0 || start > len(data)-12 || pdfU32(data[start:]) != 0x10000 {
		return nil, invalid
	}
	count := pdfU16(data[start+4:])
	if count < 1 || count > 256 || start+12+16*count > len(data) {
		return nil, invalid
	}
	tables := make(map[string][]byte, count)
	for i := range count {
		record := data[start+12+16*i:]
		offset, n := pdfU32(record[8:]), pdfU32(record[12:])
		tag := string(record[:4])
		if offset < 0 || n < 0 || offset > len(data)-n || tables[tag] != nil {
			return nil, invalid
		}
		tables[tag] = data[offset : offset+n]
	}
	head, hhea, maxp, os2 := tables["head"], tables["hhea"], tables["maxp"], tables["OS/2"]
	if len(head) < 54 || len(hhea) < 36 || len(maxp) < 6 || len(os2) < 10 || tables["fvar"] != nil || tables["COLR"] != nil {
		return nil, invalid
	}
	// The exported PDF does not enforce read-only access. Require installable
	// or editable embedding and reject bitmap-only or no-subsetting flags.
	switch pdfU16(os2[8:]) {
	case 0, 8:
	default:
		return nil, errors.New("字体许可不允许以子集嵌入 PDF")
	}
	face := &pdfTypeface{data: data, hmtx: tables["hmtx"], loca: tables["loca"], glyfSize: len(tables["glyf"]),
		units: pdfU16(head[18:]), metrics: pdfU16(hhea[34:]), glyphs: pdfU16(maxp[4:]), locaSize: 2 + 2*pdfU16(head[50:])}
	if face.units < 16 || face.units > 16384 || face.metrics < 1 || face.metrics > face.glyphs ||
		len(face.hmtx) < 4*face.metrics || face.glyfSize == 0 || face.locaSize > 4 || len(face.loca) < face.locaSize*(face.glyphs+1) {
		return nil, invalid
	}
	for i := range face.box {
		face.box[i] = int(int16(pdfU16(head[36+2*i:]))) * 1000 / face.units
	}
	face.ascent = int(int16(pdfU16(hhea[4:]))) * 1000 / face.units
	face.descent = int(int16(pdfU16(hhea[6:]))) * 1000 / face.units
	face.readCMaps(tables["cmap"])
	if face.cmap4 == nil && face.cmap12 == nil {
		return nil, invalid
	}
	return face, nil
}

func (f *pdfTypeface) readCMaps(table []byte) {
	if len(table) < 4 || 4+8*pdfU16(table[2:]) > len(table) {
		return
	}
	for i := range pdfU16(table[2:]) {
		record := table[4+8*i:]
		platform, encoding, offset := pdfU16(record), pdfU16(record[2:]), pdfU32(record[4:])
		if platform != 0 && !(platform == 3 && (encoding == 1 || encoding == 10)) || offset < 0 || offset > len(table)-16 {
			continue
		}
		cmap := table[offset:]
		switch pdfU16(cmap) {
		case 4:
			length, segments := pdfU16(cmap[2:]), pdfU16(cmap[6:])/2
			if segments > 0 && length >= 16+8*segments && length <= len(cmap) {
				f.cmap4 = cmap[:length]
			}
		case 12:
			length, groups := pdfU32(cmap[4:]), pdfU32(cmap[12:])
			if length >= 16 && length <= len(cmap) && groups > 0 && groups <= (length-16)/12 {
				f.cmap12 = cmap[:length]
			}
		}
	}
}

func (f *pdfTypeface) glyph(r rune) int {
	code := int(r)
	if c := f.cmap12; c != nil {
		groups := pdfU32(c[12:])
		i := sort.Search(groups, func(i int) bool { return pdfU32(c[20+12*i:]) >= code })
		if i < groups {
			group := c[16+12*i:]
			if start := pdfU32(group); code >= start {
				return pdfU32(group[8:]) + code - start
			}
		}
	}
	c := f.cmap4
	if c == nil || code > 0xffff {
		return 0
	}
	n := pdfU16(c[6:]) / 2
	i := sort.Search(n, func(i int) bool { return pdfU16(c[14+2*i:]) >= code })
	if i == n {
		return 0
	}
	pos := 16 + 2*n + 2*i
	start := pdfU16(c[pos:])
	if code < start {
		return 0
	}
	delta := pdfU16(c[pos+2*n:])
	pos += 4 * n
	if offset := pdfU16(c[pos:]); offset != 0 {
		pos += offset + 2*(code-start)
		if pos > len(c)-2 {
			return 0
		}
		code = pdfU16(c[pos:])
		if code == 0 {
			return 0
		}
	}
	return (code + delta) & 0xffff
}

func (f *pdfTypeface) outlineOffset(index int) int {
	if f.locaSize == 2 {
		return pdfU16(f.loca[2*index:]) * 2
	}
	return pdfU32(f.loca[4*index:])
}

func (f *pdfTypeface) width(gid int, r rune) int {
	if gid <= 0 || gid >= f.glyphs {
		return 0
	}
	start, end := f.outlineOffset(gid), f.outlineOffset(gid+1)
	if start < 0 || end < start || end > f.glyfSize || start == end && !unicode.IsSpace(r) {
		return 0
	}
	return (pdfU16(f.hmtx[4*min(gid, f.metrics-1):])*1000 + f.units/2) / f.units
}

type pdfCode struct {
	char, selector rune
}

type pdfCharacter struct {
	pdfCode
	gid   uint16
	width int
}

type pdfFont struct {
	face  *pdfTypeface
	index int
	cids  map[pdfCode]uint16
	chars []pdfCharacter
}

type pdfFonts struct {
	root      *os.Root
	tried     [len(pdfSystemFonts)]bool
	loaded    [len(pdfSystemFonts)]*pdfFont
	total     int
	lastError error
}

func (s *pdfFonts) open(index int) (*pdfFont, error) {
	file, err := s.root.Open(pdfSystemFonts[index].file)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !stat.Mode().IsRegular() || stat.Size() < 12 || stat.Size() > pdfMaxFontBytes || s.total+int(stat.Size()) > pdfMaxFontsBytes {
		return nil, errors.New("PDF 系统字体大小超出限制")
	}
	data := make([]byte, int(stat.Size()))
	if _, err := io.ReadFull(file, data); err != nil {
		return nil, err
	}
	face, err := pdfReadFace(data)
	if err != nil {
		return nil, err
	}
	s.total += len(data)
	return &pdfFont{face: face, index: index, cids: make(map[pdfCode]uint16), chars: []pdfCharacter{{}}}, nil
}

func (s *pdfFonts) lookup(ctx context.Context, key pdfCode, bold, code bool) (*pdfFont, uint16, error) {
	r := key.char
	order := []int{pdfRegular, pdfSegoe, pdfSong, pdfSymbols, pdfExtB, pdfArial}
	if code && r < 128 {
		order = []int{pdfMono, pdfRegular, pdfSegoe, pdfArial}
	} else if key.selector != 0 || r > 0xffff && !unicode.Is(unicode.Han, r) {
		order = []int{pdfSymbols, pdfRegular, pdfSegoe, pdfSong, pdfExtB, pdfArial}
	} else if r > 0xffff {
		order = []int{pdfExtB, pdfRegular, pdfSong}
	} else if bold {
		order = []int{pdfBold, pdfRegular, pdfSegoe, pdfSong, pdfSymbols, pdfExtB, pdfArial}
	}
	for _, i := range order {
		if !s.tried[i] {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
			s.tried[i] = true
			font, err := s.open(i)
			if err != nil {
				s.lastError = err
			}
			s.loaded[i] = font
		}
		font := s.loaded[i]
		if font == nil {
			continue
		}
		if cid := font.cids[key]; cid != 0 {
			return font, cid, nil
		}
		gid := font.face.glyph(r)
		width := font.face.width(gid, r)
		if width == 0 {
			continue
		}
		if len(font.chars) >= 65535 {
			return nil, 0, errors.New("PDF 单个字体的字符数超过 65534")
		}
		cid := uint16(len(font.chars))
		font.cids[key] = cid
		font.chars = append(font.chars, pdfCharacter{key, uint16(gid), width})
		return font, cid, nil
	}
	if s.total == 0 && s.lastError != nil {
		return nil, 0, fmt.Errorf("找不到可嵌入 PDF 的系统字体：%w", s.lastError)
	}
	return nil, 0, fmt.Errorf("可嵌入的系统字体缺少字符 U+%04X，请替换该字符后重新导出 PDF", r)
}

// CIDs address Unicode characters, independently of GIDs. Multiple characters
// can share an outline while retaining distinct search/copy representations.
func (f *pdfFont) embed(file *pdfFile) (int, error) {
	keep := make([]uint16, len(f.chars))
	for i, ch := range f.chars {
		keep[i] = ch.gid
	}
	subset, err := pdfFontSubset(f.face.data, keep)
	if err != nil {
		return 0, err
	}
	face, err := pdfReadFace(subset)
	if err != nil {
		return 0, fmt.Errorf("无法验证 PDF 字体子集：%w", err)
	}
	var cmap, widths strings.Builder
	cmap.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /LevNote-UCS def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	mapping := make([]byte, 2*len(f.chars))
	for i := 1; i < len(f.chars); i++ {
		if i%1024 == 1 && !file.check() {
			return 0, file.err
		}
		ch := f.chars[i]
		gid := face.glyph(ch.char)
		if gid != int(ch.gid) || face.width(gid, ch.char) != ch.width {
			return 0, fmt.Errorf("PDF 字体子集中字符 U+%04X 的字形或宽度无效", ch.char)
		}
		binary.BigEndian.PutUint16(mapping[2*i:], uint16(gid))
		fmt.Fprintf(&widths, "%d ", ch.width)
		if (i-1)%100 == 0 {
			fmt.Fprintf(&cmap, "%d beginbfchar\n", min(100, len(f.chars)-i))
		}
		text := string(ch.char)
		if ch.selector != 0 {
			text += string(ch.selector)
		}
		fmt.Fprintf(&cmap, "<%04X> <%s>\n", i, pdfUTF16(text))
		if i%100 == 0 || i == len(f.chars)-1 {
			cmap.WriteString("endbfchar\n")
		}
	}
	cmap.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	program := file.stream(fmt.Sprintf("/Length1 %d", len(subset)), subset)
	gidMap := file.stream("", mapping)
	toUnicode := file.stream("", []byte(cmap.String()))
	name := fmt.Sprintf("LEVNT%c+%s", 'A'+f.index, pdfSystemFonts[f.index].postscript)
	descriptor := file.add("/Type /FontDescriptor /FontName /%s /Flags 4 /FontBBox [%d %d %d %d] /ItalicAngle 0 /Ascent %d /Descent %d /CapHeight %d /StemV 90 /FontFile2 %d 0 R", name, face.box[0], face.box[1], face.box[2], face.box[3], face.ascent, face.descent, face.ascent, program)
	cidFont := file.add("/Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /W [1 [%s]] /CIDToGIDMap %d 0 R", name, descriptor, widths.String(), gidMap)
	return file.add("/Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R", name, cidFont, toUnicode), file.err
}
