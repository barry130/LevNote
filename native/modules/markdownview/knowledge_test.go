package markdownview

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/core/text"
	"levnote.local/native/formats/markdown"
	"levnote.local/native/ui/editor"
)

func TestKnowledgeReaderLinksTableAndHTML(t *testing.T) {
	source := "# 行程\r\n\r\n🌷 **看 [[路线/西湖#公交|乘车]]** $x^2$ #出行/杭州\r\n\r\n" +
		"| 当天 | 计算 |\r\n| --- | --- |\r\n| [[清单\\|行李]] #打包 | $x^2$ `[[代码]]` |\r\n\r\n" +
		"[普通](local.md) [外部](javascript:blocked) \\[[转义]] \\#禁用 `#代码` $x+[[隐藏]]$\r\n\r\n" +
		"~~~md\r\n[[代码块]] #禁止\r\n~~~\r\n\r\n- [ ] [[复核]]"
	for _, width := range []int{410, 820} {
		buffer := text.New(source)
		history, selection := buffer.History(), buffer.Selection()
		var got, tag string
		var reported error
		v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true,
			OpenNote: func(owner editor.View, r text.Range, value string) error {
				var err error
				got, err = buffer.SliceUTF16(r.Start(), r.End())
				tag = value
				return err
			},
			OpenReference: func(s string) { t.Fatalf("note reached ordinary link channel: %q", s) },
			Report:        func(err error) { reported = err },
		}).(*View)
		tester := ui.NewTester(v.Draw, width, 840)
		tester.Frame()
		for _, test := range []struct{ name, literal, tag string }{
			{"打开笔记：乘车", "[[路线/西湖#公交|乘车]]", ""},
			{"搜索标签：#出行/杭州", "#出行/杭州", "#出行/杭州"},
			{"打开笔记：行李", `[[清单\|行李]]`, ""},
			{"搜索标签：#打包", "#打包", "#打包"},
			{"打开笔记：复核", "[[复核]]", ""},
		} {
			tester.Advance(time.Second)
			if err := tester.Click(test.name); err != nil || got != test.literal || tag != test.tag || reported != nil {
				t.Fatalf("%d: %s clicked %q/%q, errors=%v, %v; %q", width, test.name, got, tag, err, reported, tester.Texts())
			}
		}
		for _, hidden := range []string{"打开笔记：代码", "打开笔记：代码块", "打开笔记：转义", "打开笔记：隐藏", "搜索标签：#禁用", "搜索标签：#禁止", "搜索标签：#代码"} {
			if _, ok := tester.Find(hidden); ok {
				t.Fatalf("unsafe reference %q made interactive", hidden)
			}
		}
		html, _, err := markdown.ExportHTMLChecked(v.doc)
		if err != nil || strings.Count(html, "<a href=") != 1 || strings.Contains(html, `href="javascript:`) || !strings.Contains(html, "[[路线/西湖#公交|乘车]]") {
			t.Fatalf("reader leaked into HTML: %v %s", err, html)
		}
		if buffer.String() != source || buffer.History() != history || buffer.Selection() != selection || v.draft != nil {
			t.Fatal("read-only click changed source, draft or selection")
		}
	}
}

func TestKnowledgeReaderTagContrast(t *testing.T) {
	channel := func(value uint8) float64 {
		x := float64(value) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	luminance := func(c ui.Color) float64 {
		return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
	}
	for _, theme := range []*ui.Theme{ui.LightTheme(), ui.DarkTheme()} {
		fg, bg := tagForeground(theme), tagBackground(theme)
		x, y := luminance(fg), luminance(bg)
		ratio := (max(x, y) + 0.05) / (min(x, y) + 0.05)
		t.Logf("dark=%v tag contrast=%.2f:1", theme.Dark, ratio)
		if ratio < 4.5 || fg == linkForeground(theme) {
			t.Fatalf("unreadable or indistinguishable tag: fg=%+v bg=%+v", fg, bg)
		}
	}
}

func TestKnowledgeReaderNestedTasks(t *testing.T) {
	const first = "🚲 [[西湖|骑行]] #出行/早晨"
	const second = "🚌 **[[西湖#乘车|公交]] #出行/晚上**"
	source := "# 计划🌱\r\n\r\n- 路线\r\n    - [ ] " + first + "\r\n\t1. [x] " + second + "\r\n" +
		"\t\t- `[[代码]] #隐藏`\r\n\t\t  续行 [[续行]] #隐藏\r\n\r\n" +
		"    - [[代码]] #隐藏\r\n\r\n~~~md\r\n- 例子\r\n\t- [[围栏]] #隐藏\r\n~~~"
	buffer := text.New(source)
	var selected text.Range
	var tag string
	v := Adapter().Create(editor.Host{Buffer: buffer,
		OpenNote: func(_ editor.View, r text.Range, value string) error {
			selected, tag = r, value
			return nil
		},
	}).(*View)
	tester := ui.NewTester(v.Draw, 620, 760)
	tester.Frame()
	for _, test := range []struct{ name, literal, tag string }{
		{"打开笔记：骑行", "[[西湖|骑行]]", ""},
		{"搜索标签：#出行/早晨", "#出行/早晨", "#出行/早晨"},
		{"打开笔记：公交", "[[西湖#乘车|公交]]", ""},
		{"搜索标签：#出行/晚上", "#出行/晚上", "#出行/晚上"},
	} {
		info, ok := tester.AccessByRole(ui.RoleLink, test.name)
		if !ok || !info.Focusable || info.Disabled || !strings.Contains(info.Description, "Tab 后 Enter") {
			t.Fatalf("missing accessible action %s: %+v %q", test.name, info, tester.Texts())
		}
		tester.Advance(time.Second)
		start := text.UTF16Len(source[:strings.Index(source, test.literal)])
		if err := tester.Click(test.name); err != nil || selected.Start() != start || selected.End() != start+text.UTF16Len(test.literal) || tag != test.tag {
			t.Fatalf("%s selected %+v, tag=%q err=%v", test.name, selected, tag, err)
		}
	}
	for _, name := range []string{"打开笔记：代码", "打开笔记：续行", "打开笔记：围栏", "搜索标签：#隐藏"} {
		if _, ok := tester.Find(name); ok {
			t.Fatalf("unexpected action %s", name)
		}
	}
	tag = ""
	tester.Key(0, ui.KeyEnter)
	if tag != "#出行/晚上" || buffer.String() != source || buffer.History().UndoDepth != 0 || v.draft != nil {
		t.Fatalf("keyboard navigation changed the task: %q %q", tag, buffer.String())
	}
	if !taskAccess(t, tester, "已完成任务："+second).Checked {
		t.Fatal("ordered nested task lost its checkmark")
	}
	box := taskAccess(t, tester, "未完成任务："+first).Bounds
	tester.Advance(time.Second)
	tester.ClickAt(box.X+box.W/2, box.Y+box.H/2)
	if buffer.String() != strings.Replace(source, "[ ]", "[x]", 1) || !buffer.Undo() || buffer.String() != source {
		t.Fatal("nested checkbox did not preserve source")
	}
}

func TestKnowledgeReaderQuoteSourceAndEditing(t *testing.T) {
	const quote = "> 🌱 **早晨** 先看 [[西湖|路线]]\r\n> 下午 `x > y` [车票](票.md) #出行/杭州\r\n>\r\n>尾声 > 原文\r\n"
	const source = "# 前言🙂\r\n\r\n" + quote + "\r\n后记"
	const visible = "🌱 早晨 先看 路线\n下午 x > y 车票 #出行/杭州\n\n尾声 > 原文"
	buffer := text.New(source)
	var literal, tag, href string
	v := Adapter().Create(editor.Host{Buffer: buffer,
		OpenNote: func(_ editor.View, r text.Range, value string) error {
			var err error
			literal, err = buffer.SliceUTF16(r.Start(), r.End())
			tag = value
			return err
		},
		OpenReference: func(value string) { href = value },
	}).(*View)
	tester := ui.NewTester(v.Draw, 720, 640)
	if _, ok := tester.Find(visible); !ok {
		t.Fatalf("quote text not clean: %q", tester.Texts())
	}
	if err := tester.Click("打开笔记：路线"); err != nil || literal != "[[西湖|路线]]" || tag != "" {
		t.Fatalf("wrong note %q/%q: %v", literal, tag, err)
	}
	tester.Advance(time.Second)
	clickLink(t, tester, "车票")
	tester.Advance(time.Second)
	if err := tester.Click("搜索标签：#出行/杭州"); err != nil || literal != "#出行/杭州" || tag != literal || href != "票.md" {
		t.Fatalf("wrong quote target %q/%q, href=%q: %v", literal, tag, href, err)
	}
	tester.Advance(time.Second)
	beginDraft(t, v, tester, visible)
	if v.draft.Buffer.String() != quote || v.editBase != quote || buffer.String() != source {
		t.Fatalf("draft lost original markers or line endings: %q", v.editBase)
	}
	start := text.UTF16Len(quote[:strings.Index(quote, "尾声")])
	if err := v.draft.Buffer.SetSelection(start, start+2); err != nil {
		t.Fatal(err)
	}
	tester.Type("返程🚌")
	if err := tester.Click("完成编辑"); err != nil || buffer.String() != strings.Replace(source, "尾声", "返程🚌", 1) {
		t.Fatalf("quote edit changed an unrelated byte: %q %v", buffer.String(), err)
	}
	if !buffer.Undo() || buffer.String() != source {
		t.Fatal("quote undo did not restore original source")
	}
}

func TestKnowledgeReaderQuoteLiteralAndFallback(t *testing.T) {
	dense := strings.Repeat("[[原文]] ", maxInlineLinkControls+1)
	for _, test := range []struct{ raw, visible string }{
		{"> 一行\n", "一行"},
		{"> `>代码` **>粗体**\r\n> `` > 带空格 ``\r\n", ">代码 >粗体\n> 带空格"},
		{">  保留缩进\r>> 双层\r>\t末尾  \r", " 保留缩进\n> 双层\n\t末尾  "},
		{"> **粗体**<br>> 字面\r\n> 跨行\r\n> > 代码", "粗体\n> 字面\n跨行\n> 代码"},
		{"> 原样\r\n> " + dense + "\r\n", "原样\n" + dense + "\n" + denseLinkGuidance},
	} {
		buffer := text.New(test.raw)
		v := Adapter().Create(editor.Host{Buffer: buffer}).(*View)
		tester := ui.NewTester(v.Draw, 420, 640)
		if !tester.HasText(test.visible) || buffer.String() != test.raw || v.doc.Blocks[0].Text != test.raw {
			t.Fatalf("quote %q: %q", test.raw, tester.Texts())
		}
	}
}

func TestKnowledgeReaderQuoteMultilineCodeAndLinkProjection(t *testing.T) {
	const source = "> `>代码第一行\r\n> > 第二行`\r\n> [>标题\r\n> > 链接第二行](票.md)\r\n> [[西湖|>路线]]\r\n"
	const code = ">代码第一行\n> 第二行"
	const label = ">标题\n> 链接第二行"
	buffer := text.New(source)
	var href string
	v := Adapter().Create(editor.Host{Buffer: buffer, OpenReference: func(value string) { href = value },
		OpenNote: func(_ editor.View, r text.Range, _ string) error {
			literal, err := buffer.SliceUTF16(r.Start(), r.End())
			if err != nil || literal != "[[西湖|>路线]]" {
				t.Fatalf("wrong note range: %q %v", literal, err)
			}
			return nil
		},
	}).(*View)
	tester := ui.NewTester(v.Draw, 720, 420)
	if !tester.HasText(code) || !tester.HasText(label) {
		t.Fatalf("multiline quote projection: %q", tester.Texts())
	}
	info, ok := tester.AccessByRole(ui.RoleLink, linkName(label))
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("multiline link is not accessible: %+v %q", info, tester.Texts())
	}
	tester.ClickAtWith(ui.Cmd, info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if href != "票.md" || buffer.String() != source || v.draft != nil {
		t.Fatalf("multiline quote link changed source: href=%q source=%q", href, buffer.String())
	}
	tester.Advance(time.Second)
	if err := tester.Click("打开笔记：>路线"); err != nil {
		t.Fatal(err)
	}
}

func TestKnowledgeReaderEmphasisAndGestureBoundaries(t *testing.T) {
	source := "**[[路线#公交|出发站]]** __#旅行__ _#杭州_ **`[[代码]]` $x+[[公式]]$**\r\n\r\n" +
		`\[[路径|#转义]] ![#图片 [[隐藏]]](有 空格.png) [#链接 [[内层]]](local.md)`
	buffer := text.New(source)
	var opened []string
	v := Adapter().Create(editor.Host{Buffer: buffer, ReadOnly: true,
		OpenNote: func(_ editor.View, r text.Range, _ string) error {
			literal, err := buffer.SliceUTF16(r.Start(), r.End())
			opened = append(opened, literal)
			return err
		},
	}).(*View)
	tester := ui.NewTester(v.Draw, 620, 380)
	tester.Frame()
	count := 0
	for _, notes := range v.notes.rows {
		count += len(notes)
	}
	if count != 3 {
		t.Fatalf("unexpected actions: %+v", v.notes.rows)
	}
	r, ok := tester.Find("搜索标签：#旅行")
	if !ok {
		t.Fatal(tester.Texts())
	}
	y := r.Y + r.H/2
	tester.Press(r.X+2, y)
	tester.Move(r.X+r.W-2, y)
	tester.Release(r.X+r.W-2, y)
	if len(opened) != 0 {
		t.Fatalf("drag followed tag: %q", opened)
	}
	for _, label := range []string{"搜索标签：#旅行", "搜索标签：#杭州", "打开笔记：出发站"} {
		tester.Advance(time.Second)
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tester.Key(0, ui.KeyEnter)
	if got := strings.Join(opened, " "); got != "#旅行 #杭州 [[路线#公交|出发站]] [[路线#公交|出发站]]" {
		t.Fatal(got)
	}
}

func TestKnowledgeReaderGestureMapsAndRejectsStale(t *testing.T) {
	for _, test := range []string{"prefix", "fence", "replace", "restore", "released", "draft", "conflict"} {
		t.Run(test, func(t *testing.T) {
			const source = "# 标题\r\n\r\n🌱 [[西湖|路线]] #杭州"
			buffer := text.New(source)
			var got string
			var reported error
			v := Adapter().Create(editor.Host{Buffer: buffer, Report: func(err error) { reported = err },
				OpenNote: func(_ editor.View, r text.Range, _ string) error {
					var err error
					got, err = buffer.SliceUTF16(r.Start(), r.End())
					return err
				},
			}).(*View)
			tester := ui.NewTester(v.Draw, 620, 580)
			if test == "draft" || test == "conflict" {
				beginDraft(t, v, tester, "标题")
				tester.Command("selectAll")
				tester.Compose("中文🙂", 3)
			}
			tester.Advance(time.Second)
			r, ok := tester.Find("打开笔记：路线")
			if !ok {
				t.Fatal(tester.Texts())
			}
			x, y := r.X+3, r.Y+r.H/2
			tester.Press(x, y)
			target := v.linkActivation
			if target.buffer == nil {
				t.Fatal("no reader gesture")
			}
			switch test {
			case "prefix":
				_ = buffer.ReplaceUTF16(0, 0, "[[其他|路线]]\n\n")
			case "fence":
				_ = buffer.ReplaceUTF16(0, 0, "```\n")
			case "replace":
				_ = buffer.ReplaceUTF16(target.syntax.Start(), target.syntax.End(), "[[新目标|路线]]")
			case "restore":
				buffer.Restore(buffer.Snapshot())
			case "released":
				v.Release()
				if !errors.Is(v.activateLink(target), errLinkStale) || got != "" {
					t.Fatal("retired gesture ran")
				}
				return
			case "conflict":
				_ = buffer.ReplaceUTF16(2, 4, "外部")
			}
			tester.Release(x, y)
			switch test {
			case "draft", "prefix":
				if got != "[[西湖|路线]]" || reported != nil || buffer.History().UndoDepth != 1 || !buffer.Undo() || buffer.String() != source {
					t.Fatalf("wrong mapped target or undo: %q %v %q", got, reported, buffer.String())
				}
			case "conflict":
				if got != "" || !errors.Is(reported, errDraftConflict) || v.draft == nil || v.draft.Buffer.String() != "中文🙂" {
					t.Fatalf("lost draft or followed conflict: %q %v", got, reported)
				}
			default:
				if got != "" || !errors.Is(reported, errLinkStale) {
					t.Fatalf("stale link ran: %q %v", got, reported)
				}
			}
		})
	}
}
