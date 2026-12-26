package markdownview

import (
	"errors"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestFormulaPreviewToggleCopyAndEdit(t *testing.T) {
	body := "\\frac{a+b}{c} + \\sqrt{x^2}\r\n"
	raw := "```math\r\n" + body + "```\r\n"
	buffer := text.New(raw)
	version, history := buffer.Version(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 680, 520)
	if !tester.HasText("数学公式") || tester.HasText(body) || len(v.doc.Warnings) != 0 {
		t.Fatal("default formula missing or source leaked", tester.Texts(), v.doc.Warnings)
	}
	for _, action := range []string{"复制代码", "查看公式源码", "复制代码", "查看公式"} {
		tester.Advance(time.Second)
		if err := tester.Click(action); err != nil {
			t.Fatal(err)
		}
		if action == "复制代码" && tester.Clipboard() != body {
			t.Fatalf("copy changed formula body: %q", tester.Clipboard())
		}
		if action == "查看公式源码" && (!tester.HasText(body) || !tester.HasText("查看公式")) {
			t.Fatal("source view did not open", tester.Texts())
		}
		if action == "查看公式" && (!tester.HasText("数学公式") || tester.HasText(body)) {
			t.Fatal("formula view did not return", tester.Texts())
		}
		if buffer.String() != raw || buffer.Version() != version || buffer.History() != history || v.draft != nil {
			t.Fatal("preview action modified source or started a draft")
		}
	}
	tester.Advance(time.Second)
	beginDraft(t, v, tester, "数学公式")
	if v.draft.Buffer.String() != body || v.fencedDraft == nil {
		t.Fatalf("formula draft lost source: %q", v.draft.Buffer.String())
	}
}

func TestFormulaPreviewReadOnlyClipboardFailureAndUnsupported(t *testing.T) {
	body := "\\frac{1}{2}\r\n"
	buffer := text.New("```math\r\n" + body + "```\r\n")
	version, history := buffer.Version(), buffer.History()
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 540, 420)
	if tester.HasText("快速插入") {
		t.Fatal("read-only preview exposed insertion")
	}
	for range 2 {
		if err := tester.Click("数学公式"); err != nil {
			t.Fatal(err)
		}
	}
	tester.Advance(time.Second)
	tester.SetClipboard("old")
	tester.FailClipboard(errors.New("busy"))
	if err := tester.Click("复制代码"); err != nil {
		t.Fatal(err)
	}
	if tester.Clipboard() != "old" || !tester.HasText(codeCopyFailed) {
		t.Fatal("clipboard failure not reported")
	}
	tester.FailClipboard(nil)
	tester.Advance(time.Second)
	if err := tester.Click("复制代码"); err != nil || tester.Clipboard() != body {
		t.Fatal("retry failed", err, tester.Clipboard())
	}
	if buffer.String() != "```math\r\n"+body+"```\r\n" || buffer.Version() != version || buffer.History() != history || v.draft != nil {
		t.Fatal("readonly preview changed source")
	}
	for _, tc := range []struct{ source, body string }{
		{"```math\n\\frac{1}{2\n```\n", "\\frac{1}{2\n"},
		{"```math\n\\frac{1}{2}\n", "\\frac{1}{2}\n"},
		{"$$\\unknown{值}$$\r\n", "\\unknown{值}"},
		{"$$\r\nx^2\r\n", "x^2\r\n"},
		{"$$" + strings.Repeat("x", 4097) + "$$", strings.Repeat("x", 4097)},
	} {
		bad := Adapter().Create(editor.Host{Buffer: text.New(tc.source), ReadOnly: true}).(*View)
		t.Cleanup(bad.Release)
		badTester := ui.NewTester(bad.Draw, 540, 420)
		if badTester.HasText("查看公式源码") || !badTester.HasText("此公式无法预览，源码已保留") ||
			!badTester.HasText(tc.body) || len(bad.doc.Warnings) != 1 {
			t.Fatalf("fallback lost warning or source: %v %v", badTester.Texts(), bad.doc.Warnings)
		}
		if err := badTester.Click("复制代码"); err != nil || badTester.Clipboard() != tc.body {
			t.Fatal("fallback copy failed", err)
		}
	}
	const goBody = "func main() {}\n"
	ordinary := Adapter().Create(editor.Host{Buffer: text.New("```go\n" + goBody + "```\n"), ReadOnly: true}).(*View)
	t.Cleanup(ordinary.Release)
	goTester := ui.NewTester(ordinary.Draw, 540, 420)
	if goTester.HasText("查看公式源码") || goTester.HasText("无法预览") || len(ordinary.doc.Warnings) != 0 {
		t.Fatalf("ordinary code incorrectly treated as math: %v", goTester.Texts())
	}
	if err := goTester.Click("复制代码"); err != nil || goTester.Clipboard() != goBody {
		t.Fatal("ordinary code copy failed", err)
	}
}

func TestFormulaPreviewDoubleLineBoundaryAndUndo(t *testing.T) {
	for _, tc := range []struct {
		name, source, field, want string
	}{
		{"single", "$$x^2$$", "x^2", "$$y$$"},
		{"latex", "\\[x^2\\]", "x^2", "\\[\\frac{x}{y}\\]"},
		{"latex-multi", "\\[\r\nx^2\r\n\\]\r\n", "x^2\r\n", "\\[\r\n\\frac{x}{y}\r\n\\]\r\n"},
		{"multiline", "$$\n\\frac{a}{b}\n$$\n", "\\frac{a}{b}\n", "$$\n\\frac{x}{y}\n$$\n"},
		{"fence", "```math\n\\frac{a}{b}\n```\n\n后文\n", "\\frac{a}{b}\n", "```math\n\\frac{x}{y}\n```\n\n后文\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buffer := text.New(tc.source)
			doc := markdown.Parse(tc.source)
			if len(doc.Blocks) == 0 || !doc.Blocks[0].HasFormula() || doc.Blocks[0].Text != tc.field {
				t.Fatalf("parser not ready: %+v", doc.Blocks)
			}
			v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
			t.Cleanup(v.Release)
			tester := ui.NewTester(v.Draw, 620, 440)
			beginDraft(t, v, tester, "数学公式")
			if v.draft.Buffer.String() != tc.field {
				t.Fatalf("wrong field: %q", v.draft.Buffer.String())
			}
			tester.Command("selectAll")
			tester.Type("\\frac{x}{y}")
			if tc.name == "single" {
				tester.Command("selectAll")
				tester.Type("y")
			}
			if buffer.String() != tc.want || strings.Contains(buffer.String(), "$$\n\n") {
				t.Fatalf("edit changed boundaries: %q want %q", buffer.String(), tc.want)
			}
			if tc.name == "single" && v.fencedDraft != nil {
				t.Fatal("single-line $$ adopted fenced newline behavior")
			}
			tester.Key(ui.Cmd, ui.KeyZ)
			if tc.name == "single" {
				if buffer.String() != "$$\\frac{x}{y}$$" {
					t.Fatalf("undo second edit: %q", buffer.String())
				}
				tester.Key(ui.Cmd, ui.KeyZ)
			}
			if buffer.String() != tc.source {
				t.Fatalf("undo: %q", buffer.String())
			}
		})
	}
}

func TestFormulaPreviewPainterThemeResizeAndReadableScroll(t *testing.T) {
	body := "\\text{贷款余额} = \\frac{\\text{收入} + \\sqrt{a^2+b^2}}{\\text{成本} + \\sum_{i=1}^{n} x_i}\r\n"
	v := Adapter().Create(editor.Host{Buffer: text.New("```math\n" + body + "```\n"), ReadOnly: true}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 760, 520)
	for _, tc := range []struct {
		name  string
		width int
		dark  bool
	}{
		{"light", 760, false}, {"dark", 760, true}, {"narrow", 245, false}, {"wide", 1500, false},
	} {
		tester.SetDark(tc.dark)
		tester.SetSize(tc.width, 520)
		tester.Frame()
		r, ok := tester.Find("数学公式")
		if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > float32(tc.width)+1 {
			t.Fatalf("%s invalid canvas: %+v", tc.name, r)
		}
		img := tester.Image()
		bg := img.RGBAAt(int(r.X+1), int(r.Y+1))
		painted := 0
		left, right := img.Bounds().Max.X, 0
		for y := int(r.Y) + 2; y < int(r.Y+r.H)-2 && y < img.Bounds().Max.Y; y++ {
			for x := int(r.X) + 2; x < int(r.X+r.W)-2 && x < img.Bounds().Max.X; x++ {
				if img.RGBAAt(x, y) != bg {
					painted++
					left, right = min(left, x), max(right, x)
				}
			}
		}
		if painted < 300 {
			t.Fatalf("%s formula painted %d pixels", tc.name, painted)
		}
		if tc.name != "narrow" {
			delta := float32(left+right)/2 - (r.X + r.W/2)
			if delta < -6 || delta > 6 || tester.HasText("横向滚动") {
				t.Fatalf("%s ink bounds [%d, %d] not centered in %+v", tc.name, left, right, r)
			}
		}
		captureFormulaPreview(t, tester, tc.name)
	}
	tester.SetSize(245, 520)
	tester.Frame()
	if !tester.HasText("横向滚动") {
		t.Fatal("wide formula lacks readable scroll guidance")
	}
	r, _ := tester.Find("数学公式")
	before := tester.Image()
	tester.Scroll(r.X+r.W/2, r.Y+r.H/2, 180, 0)
	tester.Frame()
	after := tester.Image()
	changed := false
	for y := int(r.Y) + 2; y < int(r.Y+r.H)-2 && y < before.Bounds().Max.Y; y++ {
		for x := int(r.X) + 2; x < int(r.X+r.W)-2 && x < before.Bounds().Max.X; x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				changed = true
				break
			}
		}
		if changed {
			break
		}
	}
	if !changed {
		t.Fatal("horizontal scroll did not reveal another part of wide formula")
	}
}

func TestFormulaPreviewRadicalDiagonal(t *testing.T) {
	v := Adapter().Create(editor.Host{Buffer: text.New("$$\\sqrt{x}$$")}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 640, 400)
	r, ok := tester.Find("数学公式")
	layout, err := markdown.LayoutFormula("\\sqrt{x}")
	if !ok || err != nil || len(layout.Rules) != 4 {
		t.Fatalf("missing radical: %+v %v", r, err)
	}
	img := tester.Image()
	bg := img.RGBAAt(int(r.X+2), int(r.Y+2))
	// Sample the rising stroke away from either endpoint. Axis-aligned
	// substitutes can pass a total-ink test while drawing a broken radical.
	stroke := layout.Rules[2]
	for _, fraction := range []float32{.25, .5, .75} {
		x := int(r.X + (r.W-layout.Width)/2 + stroke.X1 + fraction*(stroke.X2-stroke.X1))
		y := int(r.Y + (r.H-layout.Height)/2 + stroke.Y1 + fraction*(stroke.Y2-stroke.Y1))
		if img.RGBAAt(x-1, y) == bg && img.RGBAAt(x, y) == bg && img.RGBAAt(x+1, y) == bg {
			t.Fatalf("missing radical stroke near (%d, %d)", x, y)
		}
	}
}

func TestFormulaPreviewInlineMathPaths(t *testing.T) {
	source := "行内 $x^2 + \\frac{a}{b}$ 与 [链接](https://example.invalid) 和 **粗体 $y_1$**\n\n| 公式 | 说明 |\n| --- | --- |\n| $x^2$ | **$a_i$** |\n"
	doc := markdown.Parse(source)
	if len(doc.Blocks) < 2 || len(doc.Blocks[0].Inline) == 0 {
		t.Fatalf("inline parser not ready: %+v", doc.Blocks)
	}
	found := false
	for _, span := range doc.Blocks[0].Inline {
		if span.Kind == markdown.InlineMath {
			found = true
			if span.Text == "" || span.Text == source[span.Range.Start:span.Range.End] || !strings.Contains(span.Text, "x²") {
				t.Fatalf("inline math lost plain form: %+v", span)
			}
		}
	}
	if !found {
		t.Fatal("missing InlineMath span")
	}
	parts := spans(doc.Blocks[0].Text, doc.Blocks[0].TextRange.Start, doc.Blocks[0].Inline, ui.LightTheme(), "Consolas")
	var rebuilt strings.Builder
	for _, part := range parts {
		rebuilt.WriteString(part.Text)
	}
	if text := rebuilt.String(); text != "行内 x² + (a)/(b) 与 链接 和 粗体 y₁" || strings.Contains(text, "\\frac") {
		t.Fatalf("mixed inline path: %q", text)
	}
	const cell = "$x^2$ 与 **$a_i$**，$\\frac{1}{y^2}$"
	got := spans(cell, 0, markdown.TableCellInline(cell), ui.DarkTheme(), "Consolas")
	if len(got) != 5 || got[0].Text != "x²" || got[1].Text != " 与 " || got[2].Text != "aᵢ" ||
		got[2].Weight != 700 || got[3].Text != "，" || got[4].Text != "(1)/(y²)" {
		t.Fatalf("table inline math: %+v", got)
	}
}

func TestFormulaPreviewRenderedProseTableAndFailure(t *testing.T) {
	const raw = "# 本息试算\r\n\r\n单价 $12.50，利率 $r^2$，比例 $\\frac{本金}{期数}$。\r\n\r\n" +
		"| 指标 | 计算方式 |\r\n| --- | --- |\r\n| **平方** | $x^2$ |\r\n" +
		"| 分数 | **$\\frac{a_i}{b^2}$** |\r\n| 其他 | $\\unknown{值}$ |\r\n\r\n" +
		"$$M = \\frac{P \\cdot r (1+r)^n}{(1+r)^n - 1}$$\r\n\r\n$$\\unknown{公式}$$\r\n"
	b := text.New(raw)
	version, history := b.Version(), b.History()
	v := Adapter().Create(editor.Host{Buffer: b}).(*View)
	t.Cleanup(v.Release)
	tester := ui.NewTester(v.Draw, 720, 700)
	for _, scene := range []struct {
		name  string
		width int
		dark  bool
	}{{"mixed", 720, false}, {"mixed-dark", 720, true}, {"mixed-narrow", 265, false}} {
		tester.SetDark(scene.dark)
		tester.SetSize(scene.width, 900)
		tester.Frame()
		captureFormulaPreview(t, tester, scene.name)
		for _, want := range []string{"$12.50", "r²", "(本金)/(期数)", "x²", "(aᵢ)/(b²)", "$\\unknown{值}$", "数学公式", "此公式无法预览，源码已保留", "\\unknown{公式}"} {
			if !tester.HasText(want) {
				t.Fatalf("%s missing %q: %v", scene.name, want, tester.Texts())
			}
		}
		warnings := v.Warnings()
		if len(warnings) != 1 || !strings.Contains(warnings[0], "公式预览") || !strings.Contains(warnings[0], "2 项") ||
			!strings.Contains(warnings[0], "第 9 行") || !strings.Contains(warnings[0], "第 13 行") {
			t.Fatalf("%s bad formula locations: %v", scene.name, warnings)
		}
		if b.String() != raw || b.Version() != version || b.History() != history || v.draft != nil {
			t.Fatal("rendering changed the source or history")
		}
	}
}

func captureFormulaPreview(t *testing.T, tester *ui.Tester, name string) {
	t.Helper()
	prefix := os.Getenv("LEVNOTE_R3_FORMULA_CAPTURE")
	if prefix == "" {
		return
	}
	file, err := os.OpenFile(filepath.Join(prefix, "formula-"+name+".png"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(file, tester.Image())
	if closeErr := file.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
}
