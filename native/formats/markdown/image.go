package markdown

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"levnote.local/native/formats/raster"
)

// A9 foundation limits are independent of the parser/raster limits. Neither
// these scheduling models nor logical cancellation bound process RSS or kill IO.
const (
	ImagePolicyID          = "A9-S1-R1-P2"
	ImageMaxCompressed     = int64(16 << 20)
	ImageMaxDimension      = int64(4096)
	ImageMaxPixels         = int64(4_194_304)
	ImageMaxMetadata       = int64(64 << 10)
	ImageMaxRGBA           = int64(16 << 20)
	ImageMaxMIP            = int64(24 << 20)
	ImageMaxDecode         = int64(128 << 20)
	ImageMaxSource         = 16 << 20
	ImageMaxReferences     = 1024
	ImageMaxSyntax         = 16 << 10
	ImageMaxHref           = 4096
	ImageMaxPhysicalPath   = 4096
	ImageMaxNameCandidates = 8
)

// ImageError is format-layer data, without a dependency on UI or filesystem.
// Hosts map Code/Stage to the neutral resource diagnostic, preserving Cause.
type ImageError struct {
	Code, Stage, Unit string
	Range             SourceRange
	Observed, Limit   int64
	Cause             error
}

func (e *ImageError) Error() string { return "图像资源：" + e.Code + "（" + e.Stage + "）" }
func (e *ImageError) Unwrap() error { return e.Cause }

func imageFailure(code, stage string) *ImageError {
	return &ImageError{Code: code, Stage: stage}
}

func imageLimit(code, stage, unit string, observed, limit int64) *ImageError {
	return &ImageError{Code: code, Stage: stage, Unit: unit, Observed: observed, Limit: limit}
}

func imageAdd(a, b int64) (int64, bool) {
	if a < 0 || b < 0 || b > math.MaxInt64-a {
		return 0, false
	}
	return a + b, true
}

func imageMul(a, b int64) (int64, bool) {
	if a < 0 || b < 0 || a != 0 && b > math.MaxInt64/a {
		return 0, false
	}
	return a * b, true
}

// ImageCharge counts actual retained copies and modeled work separately from
// estimated (unbuilt) MIPs. Disk includes unresolved published assets. Every
// stage reserves before acquiring/copying/decoding; every holder releases only
// after real work stops. The ledger is UI-thread-owned, with no waiting queue.
type ImageCharge struct {
	Memory, Compressed, Disk, Staging, Records, RecordBytes, Decoders int64
}

func (c ImageCharge) values() [7]int64 {
	return [7]int64{c.Memory, c.Compressed, c.Disk, c.Staging, c.Records, c.RecordBytes, c.Decoders}
}

func imageChargeOf(v [7]int64) ImageCharge {
	return ImageCharge{v[0], v[1], v[2], v[3], v[4], v[5], v[6]}
}

func imageChargeAdd(a, b ImageCharge) (ImageCharge, bool) {
	x, y := a.values(), b.values()
	for i := range x {
		var ok bool
		x[i], ok = imageAdd(x[i], y[i])
		if !ok {
			return ImageCharge{}, false
		}
	}
	return imageChargeOf(x), true
}

func imageChargeSub(a, b ImageCharge) ImageCharge {
	x, y := a.values(), b.values()
	for i := range x {
		x[i] -= y[i]
	}
	return imageChargeOf(x)
}

func imageChargeFits(c, limit ImageCharge) bool {
	x, y := c.values(), limit.values()
	for i := range x {
		if x[i] < 0 || x[i] > y[i] {
			return false
		}
	}
	return true
}

type ImageLedger struct {
	limit     ImageCharge
	used      ImageCharge
	documents map[string]*ImageReservation
}

// NewImageLedger always installs production limits. Deterministic smaller
// ledgers in package tests cannot silently become a production default.
func NewImageLedger() *ImageLedger {
	return &ImageLedger{
		limit: ImageCharge{256 << 20, 32 << 20, 32 << 20, 2, 16, 64 << 10, 1},
		documents: make(map[string]*ImageReservation),
	}
}

func (l *ImageLedger) Used() ImageCharge { return l.used }

// Begin admits one request/document and two/session. The document key must be
// a stable host-owned identity, not a path that changes/reuses authorization.
func (l *ImageLedger) Begin(document string) (*ImageReservation, error) {
	if l == nil || document == "" || l.documents == nil {
		return nil, imageFailure("invalid-request", "reservation")
	}
	if l.documents[document] != nil || len(l.documents) >= 2 {
		return nil, imageFailure("busy", "reservation")
	}
	r := &ImageReservation{ledger: l, document: document, memoryLimit: l.limit.Memory}
	l.documents[document] = r
	return r, nil
}

// Reservations are noncopyable identities: a pointer owns exactly its own
// charges/children. Cancel revokes effects but never releases storage/work.
// ReleaseStopped is a caller assertion of actual stop, not a timeout handler.
type ImageReservation struct {
	ledger       *ImageLedger
	parent       *ImageReservation
	document     string
	own, used    ImageCharge
	memoryLimit  int64
	children     int
	canceled     bool
	released     bool
}

func (r *ImageReservation) Live() bool {
	if r == nil {
		return false
	}
	for p := r; p != nil; p = p.parent {
		if p.released || p.canceled || p.ledger == nil {
			return false
		}
	}
	return true
}

func (r *ImageReservation) Cancel() {
	if r != nil {
		r.canceled = true
	}
}

func (r *ImageReservation) Reserve(c ImageCharge) (*ImageReservation, error) {
	return r.ReserveChild(c, 0)
}

// ReserveChild can tighten the stage memory cap (HTML uses 128MiB). It never
// creates an independent pool: every descendant is charged to all ancestors.
func (r *ImageReservation) ReserveChild(c ImageCharge, memoryLimit int64) (*ImageReservation, error) {
	if !r.Live() || memoryLimit < 0 {
		return nil, imageFailure("invalid-request", "reservation")
	}
	if memoryLimit == 0 {
		memoryLimit = r.memoryLimit
	}
	if memoryLimit > r.memoryLimit || c.Memory > memoryLimit {
		return nil, imageFailure("aggregate-limit", "reservation")
	}
	child := &ImageReservation{ledger: r.ledger, parent: r, memoryLimit: memoryLimit}
	if err := child.Replace(c); err != nil {
		return nil, err
	}
	r.children++
	return child, nil
}

// Replace atomically transfers a stage's own charge, e.g. decoder model to
// retained RGBA. There is no uncharged release/reacquire gap. Child usage stays.
func (r *ImageReservation) Replace(c ImageCharge) error {
	if !r.Live() {
		return imageFailure("invalid-request", "reservation")
	}
	base := imageChargeSub(r.ledger.used, r.own)
	next, ok := imageChargeAdd(base, c)
	if !ok || !imageChargeFits(next, r.ledger.limit) {
		return imageFailure("aggregate-limit", "reservation")
	}
	for p := r; p != nil; p = p.parent {
		v, good := imageChargeAdd(imageChargeSub(p.used, r.own), c)
		if !good || v.Memory > p.memoryLimit {
			return imageFailure("aggregate-limit", "reservation")
		}
	}
	for p := r; p != nil; p = p.parent {
		p.used, _ = imageChargeAdd(imageChargeSub(p.used, r.own), c)
	}
	r.ledger.used, r.own = next, c
	return nil
}

func (r *ImageReservation) ReleaseStopped() error {
	if r == nil || r.released {
		return nil
	}
	if r.ledger == nil {
		return imageFailure("invalid-request", "release-holders")
	}
	if r.children != 0 {
		return imageFailure("busy", "release-holders")
	}
	r.ledger.used = imageChargeSub(r.ledger.used, r.own)
	for p := r.parent; p != nil; p = p.parent {
		p.used = imageChargeSub(p.used, r.own)
	}
	r.used, r.own, r.released = ImageCharge{}, ImageCharge{}, true
	if r.parent != nil {
		r.parent.children--
	} else {
		delete(r.ledger.documents, r.document)
	}
	return nil
}

// ImageAssetPath is a representation plan, never evidence that a directory,
// local path or no-replace publication is safe. IO authority is host/provider
// owned. All percent characters and Unicode normalization remain literal.
type ImageAssetPath struct {
	Directory, Filename, Href, Syntax, PhysicalDirectory, PhysicalPath string
}

func validImageStem(stem string) bool {
	if stem == "" || stem == "." || stem == ".." || strings.HasSuffix(stem, ".") || !utf8.ValidString(stem) {
		return false
	}
	for _, r := range stem {
		if unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(`/\()[]<>:"'?*`, r) {
			return false
		}
	}
	device := strings.ToUpper(strings.SplitN(stem, ".", 2)[0])
	if device == "CON" || device == "PRN" || device == "AUX" || device == "NUL" {
		return false
	}
	return !(len(device) == 4 && (strings.HasPrefix(device, "COM") || strings.HasPrefix(device, "LPT")) && device[3] >= '1' && device[3] <= '9')
}

func imageSyntax(href string) (string, error) {
	if len(href) == 0 || len(href) > ImageMaxHref || !utf8.ValidString(href) {
		return "", imageLimit("path-unrepresentable", "href", "bytes", int64(len(href)), ImageMaxHref)
	}
	// Do not invent a second Markdown grammar: independent preflight followed
	// by the existing scanner, with an exact whole-span comparison.
	for _, r := range href {
		if unicode.IsControl(r) || unicode.IsSpace(r) || strings.ContainsRune(`\()[]<>`, r) {
			return "", imageFailure("path-unrepresentable", "href")
		}
	}
	syntax := "![图片](" + href + ")"
	spans, warnings := parseInline(syntax, 0, &inlineLimit{})
	if len(syntax) > ImageMaxSyntax || len(spans) != 1 || len(warnings) != 1 ||
		spans[0] != (InlineSpan{Kind: InlineImage, Range: rangeAt(0, len(syntax)), Text: "图片", Href: href}) || warnings[0].Code != "image-reference" {
		return "", imageFailure("path-unrepresentable", "syntax")
	}
	return syntax, nil
}

// PlanImageAssetPath accepts local POSIX or drive-absolute paths independently
// of the executing OS. It refuses UNC/device/relative paths and lexical dot
// segments; the provider must still prove stable no-follow local authority.
func PlanImageAssetPath(document, mime string, utc time.Time, salt [16]byte) (ImageAssetPath, error) {
	if document == "" {
		return ImageAssetPath{}, imageFailure("unsaved-document", "path")
	}
	if !utf8.ValidString(document) || len(document) > ImageMaxPhysicalPath || strings.ContainsRune(document, 0) {
		return ImageAssetPath{}, imageFailure("path-unrepresentable", "path")
	}
	windows := len(document) >= 3 && ((document[0] >= 'A' && document[0] <= 'Z') || (document[0] >= 'a' && document[0] <= 'z')) && document[1] == ':' && (document[2] == '/' || document[2] == '\\')
	separator := "/"
	if windows && document[2] == '\\' {
		separator = "\\"
	}
	canonical := strings.ReplaceAll(document, "\\", "/")
	if !windows && strings.HasPrefix(document, "/") && strings.Contains(document, "\\") {
		return ImageAssetPath{}, imageFailure("path-unrepresentable", "stem")
	}
	if (!windows && !strings.HasPrefix(document, "/")) || strings.HasPrefix(canonical, "//") {
		return ImageAssetPath{}, imageFailure("path-unsafe", "path")
	}
	for _, component := range strings.Split(canonical, "/") {
		if component == "." || component == ".." {
			return ImageAssetPath{}, imageFailure("path-unsafe", "path")
		}
	}
	i := strings.LastIndex(canonical, "/")
	name := canonical[i+1:]
	stem := name
	if ext := strings.LastIndexByte(name, '.'); ext >= 0 {
		stem = name[:ext]
	}
	if !validImageStem(stem) {
		return ImageAssetPath{}, imageFailure("path-unrepresentable", "stem")
	}
	extension := ""
	switch mime {
	case "image/png":
		extension = ".png"
	case "image/jpeg":
		extension = ".jpg"
	default:
		return ImageAssetPath{}, imageFailure("unsupported-feature", "mime")
	}
	utc = utc.UTC()
	if utc.Year() < 0 || utc.Year() > 9999 {
		return ImageAssetPath{}, imageFailure("invalid-request", "clock")
	}
	directory := stem + ".assets"
	filename := "image-" + utc.UTC().Format("20060102T150405.000Z") + "-" + hex.EncodeToString(salt[:]) + extension
	// The timestamp has millisecond digits without a decimal point.
	filename = strings.Replace(filename, ".", "", 1)
	href := "./" + directory + "/" + filename
	syntax, err := imageSyntax(href)
	if err != nil {
		return ImageAssetPath{}, err
	}
	parent := strings.ReplaceAll(canonical[:i+1], "/", separator)
	physicalDirectory := parent + directory
	physicalPath := physicalDirectory + separator + filename
	if len(physicalDirectory) > ImageMaxPhysicalPath || len(physicalPath) > ImageMaxPhysicalPath {
		return ImageAssetPath{}, imageFailure("path-unrepresentable", "physical-path")
	}
	return ImageAssetPath{directory, filename, href, syntax, physicalDirectory, physicalPath}, nil
}

// ImageByteToUTF16 / ImageUTF16ToByte refuse mid-codepoint and mid-surrogate
// endpoints rather than clamping. Both are pure and leave the source untouched.
func ImageByteToUTF16(source string, offset int) (int, error) {
	if !utf8.ValidString(source) || offset < 0 || offset > len(source) || !inlineByteBoundary(source, offset) {
		return 0, imageFailure("invalid-request", "byte-range")
	}
	units := 0
	for _, r := range source[:offset] {
		units++
		if r > 0xffff {
			units++
		}
	}
	return units, nil
}

func ImageUTF16ToByte(source string, offset int) (int, error) {
	if offset < 0 || !utf8.ValidString(source) {
		return 0, imageFailure("invalid-request", "utf16-range")
	}
	units := 0
	for i, r := range source {
		if units == offset {
			return i, nil
		}
		units++
		if r > 0xffff {
			units++
		}
		if units > offset {
			return 0, imageFailure("invalid-request", "utf16-range")
		}
	}
	if units == offset {
		return len(source), nil
	}
	return 0, imageFailure("invalid-request", "utf16-range")
}

type ImageReference struct {
	ByteRange, UTF16Range SourceRange
	Alt, Href, Syntax    string
	SourceSHA256, SyntaxSHA256 [32]byte
}

func imageReferences(doc Document) ([]ImageReference, error) {
	if doc.Partial {
		return nil, imageFailure("source-limit", "partial-parse")
	}
	if len(doc.Warnings) >= warningLimit {
		return nil, imageFailure("warning-limit", "parse")
	}
	var result []ImageReference
	digest := sha256.Sum256([]byte(doc.source))
	collect := func(spans []InlineSpan) error {
		for _, span := range spans {
			if span.Kind != InlineImage {
				continue
			}
			if len(result) >= ImageMaxReferences {
				return imageFailure("source-limit", "image-count")
			}
			start, err := ImageByteToUTF16(doc.source, span.Range.Start)
			if err != nil {
				return err
			}
			end, err := ImageByteToUTF16(doc.source, span.Range.End)
			if err != nil {
				return err
			}
			syntax := doc.source[span.Range.Start:span.Range.End]
			result = append(result, ImageReference{span.Range, rangeAt(start, end), span.Text, span.Href, syntax, digest, sha256.Sum256([]byte(syntax))})
		}
		return nil
	}
	for _, block := range doc.Blocks {
		if err := collect(block.Inline); err != nil {
			return nil, err
		}
		for _, item := range block.Items {
			if err := collect(item.Inline); err != nil {
				return nil, err
			}
		}
	}
	return result, nil
}

// ImageReferenceSnapshot retains the parse model as well as source ownership
// until Release. At returns values, avoiding an uncharged mutable slice copy.
type ImageReferenceSnapshot struct {
	references []ImageReference
	holder *ImageReservation
	sourceHolder *ImageReservation
}

func (s *ImageReferenceSnapshot) Len() int { return len(s.references) }
func (s *ImageReferenceSnapshot) At(index int) ImageReference { return s.references[index] }
func (s *ImageReferenceSnapshot) Release() error {
	if s == nil {
		return nil
	}
	if err := s.holder.ReleaseStopped(); err != nil {
		return err
	}
	if s.sourceHolder != nil {
		if err := s.sourceHolder.ReleaseStopped(); err != nil {
			return err
		}
	}
	s.references = nil
	return nil
}

func imageParse(source string, request *ImageReservation) (*ImageReferenceSnapshot, error) {
	if len(source) > maxInputBytes || len(source) > ImageMaxSource {
		return nil, imageLimit("source-limit", "parse", "bytes", int64(len(source)), maxInputBytes)
	}
	if !utf8.ValidString(source) {
		return nil, imageFailure("invalid-input", "parse")
	}
	model, ok := imageMul(int64(len(source)), 8)
	if !ok {
		return nil, imageFailure("aggregate-limit", "parse-model")
	}
	model, ok = imageAdd(model, 1<<20)
	if !ok {
		return nil, imageFailure("aggregate-limit", "parse-model")
	}
	charge, err := request.Reserve(ImageCharge{Memory: model})
	if err != nil {
		return nil, err
	}
	references, err := imageReferences(Parse(source))
	if err != nil {
		charge.ReleaseStopped()
		return nil, err
	}
	return &ImageReferenceSnapshot{references: references, holder: charge}, nil
}

// ReadImageReferences parses a caller-owned immutable source. Returned strings
// refer to a charged, owned source clone. Source and parse model stay reserved
// until Release; borrowed At values must not outlive their snapshot.
func ReadImageReferences(source string, request *ImageReservation) (*ImageReferenceSnapshot, error) {
	if len(source) > maxInputBytes {
		return nil, imageFailure("source-limit", "parse")
	}
	if !utf8.ValidString(source) {
		return nil, imageFailure("invalid-input", "parse")
	}
	holder, err := request.Reserve(ImageCharge{Memory: int64(len(source))})
	if err != nil {
		return nil, err
	}
	snapshot, err := imageParse(strings.Clone(source), holder)
	if err != nil {
		holder.ReleaseStopped()
		return nil, err
	}
	// Retain the source parent alongside its parse child. Release retires the
	// parse child before the parent, with no uncharged lifetime gap.
	snapshot.sourceHolder = holder
	return snapshot, nil
}

// ImageReferencePlan owns exact before/after snapshots and reservations. It is
// not a Buffer patch, undo record, input license or IO/commit receipt.
type ImageReferencePlan struct {
	Before, After, OldText, Syntax string
	BeforeByteRange, BeforeUTF16Range, AfterByteRange, AfterUTF16Range SourceRange
	Reference ImageReference
	holders *ImageReservation
}

func (p *ImageReferencePlan) Release() error {
	if p == nil {
		return nil
	}
	if err := p.holders.ReleaseStopped(); err != nil {
		return err
	}
	p.Before, p.After, p.OldText, p.Syntax = "", "", "", ""
	p.Reference = ImageReference{}
	return nil
}

func PlanImageReference(source string, targetUTF16 SourceRange, href string, request *ImageReservation) (ImageReferencePlan, error) {
	if !request.Live() || targetUTF16.End < targetUTF16.Start {
		return ImageReferencePlan{}, imageFailure("invalid-request", "target")
	}
	if len(source) > maxInputBytes {
		return ImageReferencePlan{}, imageFailure("source-limit", "parse")
	}
	left, err := ImageUTF16ToByte(source, targetUTF16.Start)
	if err != nil {
		return ImageReferencePlan{}, err
	}
	right, err := ImageUTF16ToByte(source, targetUTF16.End)
	if err != nil {
		return ImageReferencePlan{}, err
	}
	if len(href) == 0 || len(href) > ImageMaxHref {
		return ImageReferencePlan{}, imageFailure("path-unrepresentable", "href")
	}
	// Admit the bounded syntax/scanner before constructing it; the same token
	// expands atomically to own the full candidate snapshots below.
	holders, err := request.Reserve(ImageCharge{Memory: int64(len(href) + 11 + 1024)})
	if err != nil {
		return ImageReferencePlan{}, err
	}
	keep := false
	defer func() {
		if !keep {
			holders.ReleaseStopped()
		}
	}()
	syntax, err := imageSyntax(href)
	if err != nil {
		return ImageReferencePlan{}, err
	}
	if source[left:right] == syntax {
		return ImageReferencePlan{}, imageFailure("invalid-request", "no-op-target")
	}
	afterBytes := len(source) - (right - left) + len(syntax)
	if afterBytes > maxInputBytes || afterBytes > ImageMaxSource {
		return ImageReferencePlan{}, imageFailure("source-limit", "after-source")
	}
	// Include both owned source strings and generated syntax; AST models are
	// admitted separately. Reserve before cloning or constructing candidates.
	if err := holders.Replace(ImageCharge{Memory: int64(len(source) + afterBytes + len(syntax) + 1024)}); err != nil {
		return ImageReferencePlan{}, err
	}
	before := strings.Clone(source)
	beforeSnapshot, err := imageParse(before, holders)
	if err != nil {
		return ImageReferencePlan{}, err
	}
	beforeSnapshot.Release()
	after := before[:left] + syntax + before[right:]
	snapshot, err := imageParse(after, holders)
	if err != nil {
		return ImageReferencePlan{}, err
	}
	defer snapshot.Release()
	units, _ := ImageByteToUTF16(syntax, len(syntax))
	endUTF16 := targetUTF16.Start + units
	wantByte, wantUTF16 := rangeAt(left, left+len(syntax)), rangeAt(targetUTF16.Start, endUTF16)
	found := 0
	var reference ImageReference
	for _, ref := range snapshot.references {
		if ref.ByteRange == wantByte && ref.UTF16Range == wantUTF16 && ref.Alt == "图片" && ref.Href == href && ref.Syntax == syntax {
			found++
			reference = ref
		}
	}
	if found != 1 {
		return ImageReferencePlan{}, imageFailure("invalid-request", "target-context")
	}
	keep = true
	return ImageReferencePlan{before, after, before[left:right], syntax, rangeAt(left, right), targetUTF16, wantByte, wantUTF16, reference, holders}, nil
}

// ImageGeometry is checked without allocating any pixel/MIP surface.
type ImageGeometry struct {
	Width, Height, Pixels, RGBABytes, MIPBytes int64
	MIPLevels int
}

type imageGeometryLimits struct {
	dimension, pixels, rgba, mip, decode int64
}

func AdmitImageGeometry(width, height, decodeBytes int64, orientation uint8) (ImageGeometry, error) {
	return admitImageGeometry(width, height, decodeBytes, orientation,
		imageGeometryLimits{ImageMaxDimension, ImageMaxPixels, ImageMaxRGBA, ImageMaxMIP, ImageMaxDecode})
}

// Only package tests use permissive/smaller limits to isolate coupled budget
// boundaries. Public admission always uses the fixed production policy above.
func admitImageGeometry(width, height, decodeBytes int64, orientation uint8, limits imageGeometryLimits) (ImageGeometry, error) {
	if width <= 0 || height <= 0 || width > limits.dimension || height > limits.dimension {
		return ImageGeometry{}, imageFailure("dimensions-limit", "geometry")
	}
	if orientation > 8 {
		return ImageGeometry{}, imageFailure("invalid-input", "orientation")
	}
	pixels, ok := imageMul(width, height)
	if !ok || pixels > limits.pixels {
		return ImageGeometry{}, imageFailure("pixel-limit", "geometry")
	}
	rgba, ok := imageMul(pixels, 4)
	if !ok || rgba > limits.rgba {
		return ImageGeometry{}, imageFailure("decode-limit", "rgba")
	}
	var mip int64
	levels := 0
	for w, h := width, height; ; w, h = (w+1)/2, (h+1)/2 {
		level, good := imageMul(w, h)
		if good {
			level, good = imageMul(level, 4)
		}
		if good {
			mip, good = imageAdd(mip, level)
		}
		if !good || mip > limits.mip {
			return ImageGeometry{}, imageFailure("decode-limit", "mip-estimate")
		}
		levels++
		if w == 1 && h == 1 {
			break
		}
	}
	if decodeBytes < 0 || decodeBytes > limits.decode {
		return ImageGeometry{}, imageFailure("decode-limit", "decode-model")
	}
	if orientation >= 5 {
		width, height = height, width
	}
	// Explicit post-orientation admission, even though these limits are symmetric.
	if width > limits.dimension || height > limits.dimension {
		return ImageGeometry{}, imageFailure("dimensions-limit", "oriented-geometry")
	}
	return ImageGeometry{width, height, pixels, rgba, mip, levels}, nil
}

// Scan all PNG ancillary / JPEG APP+COM payloads, including JPEG segments
// following entropy-coded data. The scanner retains no payload copies. Raster
// admission and the full codec remain independent mandatory validation stages.
func imageMetadata(payload, mime string) (int64, error) {
	var total int64
	add := func(n int64) error {
		var ok bool
		total, ok = imageAdd(total, n)
		if !ok || total > ImageMaxMetadata {
			return imageLimit("metadata-limit", "container", "bytes", total, ImageMaxMetadata)
		}
		return nil
	}
	if mime == "image/png" {
		if len(payload) < 8 || payload[:8] != "\x89PNG\r\n\x1a\n" {
			return 0, imageFailure("invalid-input", "mime-magic")
		}
		for offset, count := 8, 0; offset < len(payload); count++ {
			if count >= 4096 || len(payload)-offset < 12 {
				return 0, imageFailure("invalid-input", "png-container")
			}
			n := int64(binary.BigEndian.Uint32([]byte(payload[offset : offset+4])))
			if n > int64(len(payload)-offset-12) {
				return 0, imageFailure("invalid-input", "png-container")
			}
			kind := payload[offset+4 : offset+8]
			if kind[0]&0x20 != 0 {
				if err := add(n); err != nil {
					return 0, err
				}
			}
			offset += int(n) + 12
			if kind == "IEND" {
				if n != 0 || offset != len(payload) {
					return 0, imageFailure("invalid-input", "png-trailer")
				}
				return total, nil
			}
		}
		return 0, imageFailure("invalid-input", "png-container")
	}
	if mime != "image/jpeg" || len(payload) < 4 || payload[:2] != "\xff\xd8" {
		return 0, imageFailure("invalid-input", "mime-magic")
	}
	entropy := false
	for offset, count := 2, 0; offset < len(payload); {
		if entropy {
			for offset < len(payload) && payload[offset] != 0xff {
				offset++
			}
		}
		if offset >= len(payload) || payload[offset] != 0xff {
			return 0, imageFailure("invalid-input", "jpeg-container")
		}
		for offset < len(payload) && payload[offset] == 0xff {
			offset++
		}
		if offset >= len(payload) {
			return 0, imageFailure("invalid-input", "jpeg-container")
		}
		marker := payload[offset]
		offset++
		if entropy && (marker == 0 || marker >= 0xd0 && marker <= 0xd7) {
			continue
		}
		count++
		if count > 4096 {
			return 0, imageFailure("invalid-input", "jpeg-container")
		}
		if marker == 0xd9 {
			if offset != len(payload) {
				return 0, imageFailure("invalid-input", "jpeg-trailer")
			}
			return total, nil
		}
		if marker == 0 || marker == 0xd8 || marker == 1 || marker >= 0xd0 && marker <= 0xd7 || len(payload)-offset < 2 {
			return 0, imageFailure("invalid-input", "jpeg-container")
		}
		n := int(binary.BigEndian.Uint16([]byte(payload[offset : offset+2])))
		if n < 2 || n > len(payload)-offset {
			return 0, imageFailure("invalid-input", "jpeg-container")
		}
		if marker >= 0xe0 && marker <= 0xef || marker == 0xfe {
			if err := add(int64(n - 2)); err != nil {
				return 0, err
			}
		}
		entropy = marker == 0xda
		offset += n
	}
	return 0, imageFailure("invalid-input", "jpeg-container")
}

type ImageAsset struct {
	payload, mime string
	admission raster.Admission
	geometry ImageGeometry
	metadata int64
	holder *ImageReservation
	validated bool
}

func (a *ImageAsset) Payload() string { return a.payload }
func (a *ImageAsset) MIME() string { return a.mime }
func (a *ImageAsset) Admission() raster.Admission { return a.admission }
func (a *ImageAsset) Geometry() ImageGeometry { return a.geometry }
func (a *ImageAsset) MetadataBytes() int64 { return a.metadata }
func (a *ImageAsset) Validated() bool { return a != nil && a.validated && a.holder.Live() }

func (a *ImageAsset) Release() error {
	if a == nil {
		return nil
	}
	if err := a.holder.ReleaseStopped(); err != nil {
		return err
	}
	a.payload, a.validated = "", false
	return nil
}

// AdmitImage clones original compressed bytes only after admission of their
// actual memory/compressed charge. It never calls a codec or IO provider. A
// caller-provided payload acquisition/copy must already have its own charge.
func AdmitImage(mime, payload string, request *ImageReservation) (*ImageAsset, error) {
	if !request.Live() {
		return nil, imageFailure("invalid-request", "admission")
	}
	if mime != "image/png" && mime != "image/jpeg" {
		return nil, imageFailure("unsupported-feature", "mime")
	}
	if len(payload) == 0 || int64(len(payload)) > ImageMaxCompressed {
		return nil, imageLimit("compressed-limit", "payload", "bytes", int64(len(payload)), ImageMaxCompressed)
	}
	metadata, err := imageMetadata(payload, mime)
	if err != nil {
		return nil, err
	}
	// Header parsing can copy bounded EXIF data; reserve its parse workspace
	// before raster.Admit, independently of the original compressed payload.
	workspace, err := request.Reserve(ImageCharge{Memory: 1 << 20})
	if err != nil {
		return nil, err
	}
	defer workspace.ReleaseStopped()
	admission, err := raster.Admit(strings.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, imageRasterError(err, "header")
	}
	if mime == "image/png" && admission.Kind != raster.KindPNG || mime == "image/jpeg" && admission.Kind != raster.KindJPEG {
		return nil, imageFailure("invalid-input", "mime-header")
	}
	geometry, err := AdmitImageGeometry(int64(admission.Width), int64(admission.Height), admission.DecodePayloadBytes, admission.Orientation)
	if err != nil {
		return nil, err
	}
	holder, err := request.Reserve(ImageCharge{Memory: int64(len(payload)), Compressed: int64(len(payload))})
	if err != nil {
		return nil, err
	}
	return &ImageAsset{payload: strings.Clone(payload), mime: mime, admission: admission, geometry: geometry, metadata: metadata, holder: holder}, nil
}

type ImageDecoded struct {
	Pixels *image.RGBA
	holder *ImageReservation
}

func (d *ImageDecoded) Release() error {
	if d == nil {
		return nil
	}
	if err := d.holder.ReleaseStopped(); err != nil {
		return err
	}
	d.Pixels = nil
	return nil
}

// DecodeImage fully validates the same immutable compressed bytes. Decoder
// admission uses only the model's extra bytes (the original is already charged)
// and a session-wide single decoder slot. Successful retained pixels receive an
// atomic charge transfer; cancel/error releases only after Decode really returns.
func DecodeImage(ctx context.Context, asset *ImageAsset) (*ImageDecoded, error) {
	if ctx == nil || asset == nil || !asset.holder.Live() {
		return nil, imageFailure("invalid-request", "decode")
	}
	if err := ctx.Err(); err != nil {
		return nil, &ImageError{Code: "canceled", Stage: "decode", Cause: err}
	}
	extra := asset.admission.DecodePayloadBytes - asset.admission.CompressedBytes
	if extra < 0 {
		extra = 0
	}
	charge, err := asset.holder.Reserve(ImageCharge{Memory: extra, Decoders: 1})
	if err != nil {
		return nil, err
	}
	result, err := raster.Decode(ctx, strings.NewReader(asset.payload), int64(len(asset.payload)))
	if err != nil {
		charge.ReleaseStopped()
		return nil, imageRasterError(err, "decode")
	}
	if int64(result.Width) != asset.geometry.Width || int64(result.Height) != asset.geometry.Height || result.Pixels == nil || int64(len(result.Pixels.Pix)) != asset.geometry.RGBABytes {
		charge.ReleaseStopped()
		return nil, imageFailure("invalid-input", "decoded-geometry")
	}
	if err := charge.Replace(ImageCharge{Memory: asset.geometry.RGBABytes}); err != nil {
		charge.ReleaseStopped()
		return nil, err
	}
	asset.validated = true
	return &ImageDecoded{Pixels: result.Pixels, holder: charge}, nil
}

// ValidateImage is the publication/export preflight: full decode is mandatory,
// but callers needing only exact compressed bytes do not retain the RGBA.
func ValidateImage(ctx context.Context, mime, payload string, request *ImageReservation) (*ImageAsset, error) {
	asset, err := AdmitImage(mime, payload, request)
	if err != nil {
		return nil, err
	}
	decoded, err := DecodeImage(ctx, asset)
	if err != nil {
		asset.Release()
		return nil, err
	}
	decoded.Release()
	return asset, nil
}

func imageRasterError(err error, stage string) error {
	code := "invalid-input"
	var rejection *raster.RejectionError
	if errors.As(err, &rejection) {
		switch rejection.Reason {
		case raster.RejectionUnsupported:
			code = "unsupported-feature"
		case raster.RejectionMetadata:
			code = "invalid-input"
		case raster.RejectionDimensions:
			code = "dimensions-limit"
		case raster.RejectionCompressed:
			code = "compressed-limit"
		case raster.RejectionMipBudget, raster.RejectionDecodeBudget:
			code = "decode-limit"
		}
	} else {
		code = "decode-failed"
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		code = "canceled"
	}
	return &ImageError{Code: code, Stage: stage, Cause: err}
}
