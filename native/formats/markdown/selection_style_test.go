package markdown

import (
	"strings"
	"testing"
)

func TestSelectionFormatAcrossLinesAndBlocks(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, selected, suffix, formatted string
		protected                                 bool
	}{
		{"partial", "前文", "甲🙂\r\n\r\n乙", "收尾", "**甲🙂**\r\n\r\n**乙**", false},
		{"spacing", "", "甲  \n  乙\r\n \r\n  丙\t", "", "**甲**  \n  **乙**\r\n \r\n  **丙**\t", false},
		{"heading", "", "# 标题  \n\n正文\n\n第二节\n-----\n\n结束", "", "# **标题**  \n\n**正文**\n\n**第二节**\n-----\n\n**结束**", false},
		{"quote", "", "> [!TIP] 重点\n> 正文\n> > 第二层\n\n最后", "", "> [!TIP] **重点**\n> **正文**\n> > **第二层**\n\n**最后**", false},
		{"tasks", "", "- [x] 计划\n  - [ ] 子项\n- 整理\n\n1. 开始\n2. 结束", "", "- [x] **计划**\n  - [ ] **子项**\n- **整理**\n\n1. **开始**\n2. **结束**", false},
		{"fences", "", "标题\n\n~~~js\ntext\n~~~\n\n说明", "", "**标题**\n\n~~~js\ntext\n~~~\n\n**说明**", true},
		{"inline", "", "前文 [入口](file.md) 后文\n\n首段 [[双链]] 尾段", "", "**前文** [入口](file.md) **后文**\n\n**首段** [[双链]] **尾段**", true},
		{"tables", "", "上文\n\n| 项 | 数 |\n|---|---|\n| 甲 | 1 |\n\n下文", "", "**上文**\n\n| 项 | 数 |\n|---|---|\n| 甲 | 1 |\n\n**下文**", true},
		{"cr", "", "说明\r\r结果", "", "**说明**\r\r**结果**", false},
		{"end-before-next", "文档\n\n", "第一行\n第二行\n", "第三行", "**第一行**\n**第二行**\n", false},
		{"reference", "", "一 [原地址][入口] 二\n\n三\n\n[入口]: ./readme.md", "", "**一** [原地址][入口] **二**\n\n**三**\n\n[入口]: ./readme.md", true},
		{"nested-tags", "", "开头 *#重要 [[说明]]* 末尾\n\n这段 #标记 完成", "", "**开头** *#重要 [[说明]]* **末尾**\n\n**这段** #标记 **完成**", true},
		{"indent-code", "", "第一行\n\n    echo hello\n\n最后", "", "**第一行**\n\n    echo hello\n\n**最后**", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := tc.prefix + tc.selected + tc.suffix
			sel := rangeAt(len(tc.prefix), len(tc.prefix+tc.selected))
			plan, err := PlanSelectionStyle(source, sel, InlineBold)
			if err != nil {
				t.Fatal(err)
			}
			got := source[:plan.Range.Start] + plan.Text + source[plan.Range.End:]
			if got != tc.prefix+tc.formatted+tc.suffix || (plan.Notice != "") != tc.protected {
				t.Fatalf("got %q, notice %q", got, plan.Notice)
			}
			undo, err := PlanSelectionStyle(got, plan.Selection, InlineBold)
			if err != nil {
				t.Fatal(err)
			}
			if restored := got[:undo.Range.Start] + undo.Text + got[undo.Range.End:]; restored != source || undo.Selection != sel {
				t.Fatalf("toggle %q selection %v, wanted %q %v", restored, undo.Selection, source, sel)
			}
		})
	}
}

func TestSelectionFormatMixedAndPartialSpans(t *testing.T) {
	for _, tc := range []struct {
		kind        InlineKind
		open, close string
	}{
		{InlineBold, "**", "**"}, {InlineItalic, "*", "*"}, {InlineUnderline, "<u>", "</u>"}, {InlineStrike, "~~", "~~"}, {InlineMark, "==", "=="},
	} {
		marked := tc.open + "第一段" + tc.close
		source := marked + "\n\n第二段"
		plan, err := PlanSelectionStyle(source, rangeAt(0, len(source)), tc.kind)
		if err != nil {
			t.Fatalf("%s: %v", tc.kind, err)
		}
		got := source[:plan.Range.Start] + plan.Text + source[plan.Range.End:]
		if got != marked+"\n\n"+tc.open+"第二段"+tc.close {
			t.Fatalf("%s inverted mixed selection %q", tc.kind, got)
		}
	}
}

func TestSelectionFormatRefusesUnsafeRanges(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		start, end   int
		kind         InlineKind
	}{
		{"link-fragment", "[abc](url)\n\ntail", 2, 16, InlineBold},
		{"partial-mark", "**abc**\n\ntail", 3, 13, InlineBold},
		{"mid-crlf", "a\r\nb", 2, 4, InlineBold},
		{"code", "one\ntwo", 0, 7, InlineCode},
		{"surrogate", "🙂\n文", 2, 8, InlineBold},
		{"no-prose", "~~~\nx\ny\n~~~", 0, 11, InlineBold},
		{"too-many", strings.Repeat("a\n", 1025), 0, 2050, InlineBold},
		{"budget", strings.Repeat("a", 1<<16) + "\nx", 0, (1 << 16) + 2, InlineBold},
		{"partial-line-growth", strings.Repeat("a", 1<<16) + "\nx", (1 << 16) - 1, (1 << 16) + 2, InlineBold},
		{"too-many-tags", "一\n二\n\n" + strings.Repeat("#a ", maxInlineSpans+1), 0, len("一\n二"), InlineBold},
		{"marker-collision", "*a\n\nb", 1, 5, InlineBold},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.end > len(tc.source) {
				t.Fatal("bad fixture")
			}
			if _, err := PlanSelectionStyle(tc.source, rangeAt(tc.start, tc.end), tc.kind); err == nil {
				t.Fatal("unsafe selection accepted")
			}
		})
	}
}
