package drawio

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

const unpackModel = `<mxGraphModel custom='001.00'><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
	`<mxCell id="a" vendor="&amp;" value='图形 + 50%' vertex="1" parent="1"><mxGeometry x='001.00' y="3" width='150' height='48' as='geometry'/><future K="A"/></mxCell>` +
	`<metadata><![CDATA[<keep/>]]></metadata></root></mxGraphModel>`

func TestUnpackCopyPreservesMixedPagesAndEditableOffsets(t *testing.T) {
	payload := compressRawDeflate(unpackModel)
	other := `<!--before--><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/></root></mxGraphModel><?after keep?>`
	header := `<?xml version="1.0"?>` + "\r\n" + `<mxfile host='local' xmlns:v="urn:vendor" v:compressed='true' compressed = 'true' pages="4">` + "\r\n" +
		`<v:meta value="001.00"/><!--wrapper--><diagram id='p1' name="甲 &amp; 乙" compressed="1" v:extra='keep'>` + "\r\n  "
	between := `<!--keep the split--><?page info?><v:unknown data="x"/>`
	middle := "  \r\n" + `</diagram><diagram name="原始页" id='p2'>` + unpackModel + `</diagram>` + "\r\n" +
		`<diagram name="空白" id='p3'/><diagram id='p4' compressed='false'>`
	end := `</diagram></mxfile>` + "\r\n"
	input := header + payload[:33] + between + `<![CDATA[` + payload[33:] + `]]>` + middle +
		strings.TrimRight(compressRawDeflate(other), "=") + end
	want := strings.Replace(header, `compressed = 'true'`, `compressed = 'false'`, 1)
	want = strings.Replace(want, `compressed="1"`, `compressed="false"`, 1) + unpackModel + between + middle + other + end
	data := []byte(input)
	got, err := UnpackCopy(data, ParseOptions{})
	if err != nil || got.Converted != 2 || got.ReadOnly != 1 || string(got.XML) != want {
		t.Fatalf("converted=%d readOnly=%d err=%v\ngot %s\nwant %s", got.Converted, got.ReadOnly, err, got.XML, want)
	}
	if string(data) != input {
		t.Fatal("source bytes mutated")
	}
	copyDoc, issues, err := Parse(got.XML, ParseOptions{})
	if err != nil || issueCodes(issues)[IssueCompressedReadOnly] || len(copyDoc.Pages) != 4 ||
		copyDoc.Pages[0].Model.Nodes[0].Text != "图形 + 50%" || !copyDoc.Pages[2].ReadOnly {
		t.Fatalf("reopen failed: %v, issues=%v", err, issues)
	}
	if err := copyDoc.UpdateText(0, "a", "编辑 & 验证"); err != nil {
		t.Fatal(err)
	}
	edited, err := copyDoc.Serialize()
	if err != nil || string(edited) != strings.Replace(want, "图形 + 50%", "编辑 &amp; 验证", 1) {
		t.Fatalf("edit touched unrelated XML: %v %s", err, edited)
	}
	if svg, _, err := copyDoc.ExportSVG(0, SVGOptions{}); err != nil || !bytes.Contains(svg, []byte("编辑 &amp; 验证")) {
		t.Fatalf("SVG: %v %s", err, svg)
	}
	if _, err := UnpackCopy(edited, ParseOptions{}); !errors.Is(err, ErrNoCompressedPages) {
		t.Fatalf("second unpack = %v", err)
	}
	got.XML[0] = '!'
	if string(data) != input {
		t.Fatal("source aliases copy")
	}
}

func TestUnpackCopyRejectsAmbiguousOrInvalidPagesAtomically(t *testing.T) {
	good := compressRawDeflate(unpackModel)
	compressed, err := base64.StdEncoding.DecodeString(good)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, payload string
		want          error
	}{
		{"base64", "not base64!", ErrInvalidXML},
		{"deflate", "aGVsbG8=", ErrInvalidXML},
		{"trailing-data", base64.StdEncoding.EncodeToString(append(compressed, 1)), ErrUnsupported},
		{"mixed", unpackModel + good, ErrUnsupported},
		{"wrong-model", compressRawDeflate(`<other/>`), ErrUnsupported},
		{"no-root", compressRawDeflate(`<mxGraphModel/>`), ErrReadOnly},
		{"two-roots", compressRawDeflate(`<mxGraphModel><root/><root></root></mxGraphModel>`), ErrUnsupported},
		{"model-namespace", compressRawDeflate(`<mxGraphModel xmlns="urn:other"><root></root></mxGraphModel>`), ErrUnsupported},
		{"root-namespace", compressRawDeflate(`<mxGraphModel><root xmlns="urn:other"></root></mxGraphModel>`), ErrUnsupported},
		{"duplicate-id", compressRawDeflate(`<mxGraphModel><root><mxCell id='x'/><mxCell id='x'/></root></mxGraphModel>`), ErrDuplicateID},
		{"declaration", compressRawDeflate(`<?xml version="1.0"?>` + unpackModel), ErrUnsupported},
		{"trailing-declaration", compressRawDeflate(unpackModel + `<?xml version="1.0"?>`), ErrUnsupported},
		{"doctype", compressRawDeflate(`<!DOCTYPE mxGraphModel>` + unpackModel), ErrInvalidXML},
	} {
		t.Run(tc.name, func(t *testing.T) {
			xml := `<mxfile><diagram>` + good + `</diagram><diagram>` + tc.payload + `</diagram></mxfile>`
			data := []byte(xml)
			got, err := UnpackCopy(data, ParseOptions{})
			if !errors.Is(err, tc.want) || !strings.Contains(err.Error(), "第 2 页") ||
				got.XML != nil || got.Converted != 0 || string(data) != xml {
				t.Fatalf("result=%+v err=%v, want %v", got, err, tc.want)
			}
		})
	}
}

func TestUnpackCopyBudgetsAndWrapperSafety(t *testing.T) {
	model := strings.Replace(unpackModel, "图形 + 50%", strings.Repeat("x", 2000), 1)
	page := `<diagram>` + compressRawDeflate(model) + `</diagram>`
	input := `<mxfile>` + page + page + `</mxfile>`
	output := `<mxfile><diagram>` + model + `</diagram><diagram>` + model + `</diagram></mxfile>`
	for name, options := range map[string]ParseOptions{
		"input":        {MaxBytes: len(input) - 1},
		"models":       {MaxBytes: len(model)*2 - 1},
		"draft":        {MaxBytes: len(output) - 1},
		"deflate":      {MaxDecompressedBytes: len(percentEncode(model)) - 1},
		"all-models":   {MaxDecompressedBytes: len(model)*2 - 1},
		"merged-depth": {MaxXMLDepth: 4},
		"all-elements": {MaxElements: 10},
		"attributes":   {MaxAttributes: 3},
		"text":         {MaxTextBytes: 10},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := UnpackCopy([]byte(input), options)
			if !errors.Is(err, ErrLimitExceeded) || got.XML != nil {
				t.Fatalf("err=%v bytes=%d", err, len(got.XML))
			}
		})
	}
	got, err := UnpackCopy([]byte(input), ParseOptions{MaxBytes: len(output), MaxDecompressedBytes: len(model) * 2})
	if err != nil || string(got.XML) != output {
		t.Fatalf("exact limits: %v, bytes=%d", err, len(got.XML))
	}
	for _, wrapper := range []string{`<mxfile compressed="maybe">`, `<mxfile xmlns="urn:other">`} {
		if _, err := UnpackCopy([]byte(wrapper+page+`</mxfile>`), ParseOptions{}); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("wrapper %s, err=%v", wrapper, err)
		}
	}
}
