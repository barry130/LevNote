package markdown

import "testing"

func TestParagraphJoinBoundariesAndFormats(t *testing.T) {
	for _, tc := range []struct {
		first, gap, second string
		allowed            bool
	}{
		{"今天🙂", "\r\n \t\r\n", "有雨", true},
		{"两行\n正文", "\n\n\n", "  结果", true},
		{"[地址](note.md) ", "\r\r", "**重要**", true},
		{"链接 [说明][文档]", "\r\n\n", "下一段", true},
		{"看 *重点", "\n\n", "结尾*。", false},
		{"[入口]", "\n\n", "(a.md)", false},
		{"说明", "\n\n", "#进度", false},
		{"#进度", "\n\n", "新增文字", false},
		{"见 [[文", "\n\n", "件]]", false},
		{"见 ", "\n\n", "#计划 [[来源]]", true},
		{"第一段", "\n\n", "# 标题", false},
		{"- 第一项", "\n\n", "正文", false},
		{"第一段", "\n\n", "> 提醒", false},
		{"编号", "\n\n", "| 列一 | 列二 |\n|---|---|\n| A | B |", false},
	} {
		t.Run(tc.first+tc.second, func(t *testing.T) {
			const before = "# 大纲\n\n"
			const after = "\n\n[文档]: note.md\n\n其他\n"
			raw := before + tc.first + tc.gap + tc.second + after
			doc := Parse(raw)
			got, err := PlanParagraphJoin(doc, 1)
			if (err == nil) != tc.allowed || tc.allowed && got != rangeAt(len(before+tc.first), len(before+tc.first+tc.gap)) {
				t.Fatalf("gap=%v error=%v, allow=%t", got, err, tc.allowed)
			}
			if doc.Raw() != raw {
				t.Fatal("join mutated input")
			}
		})
	}
}

func TestParagraphJoinInvalidPosition(t *testing.T) {
	doc := Parse("甲\n\n乙")
	for _, index := range []int{-1, 1, 2} {
		if _, err := PlanParagraphJoin(doc, index); err == nil {
			t.Fatalf("accepted %d", index)
		}
	}
	doc.Partial = true
	if _, err := PlanParagraphJoin(doc, 0); err == nil {
		t.Fatal("partial parse accepted")
	}
	doc.Partial = false
	doc.Blocks[1].Range.Start = -1
	if _, err := PlanParagraphJoin(doc, 0); err == nil {
		t.Fatal("invalid source accepted")
	}
}
