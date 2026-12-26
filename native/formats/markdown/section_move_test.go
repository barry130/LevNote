package markdown

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestSectionMoveKeepsSectionBytesAndLineEndings(t *testing.T) {
	source := "# 根\r\n\r\n## A\r\nA 正文\r\n\r\n### 子A\r\n子内容\r\n\r\n## B\r\nB 正文\r\n\r\n## C\r\n无末尾换行"
	plan, err := PlanSectionMove(source, 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Edits) != 2 || plan.TargetStart <= plan.Edits[0].Start {
		t.Fatalf("move plan = %+v", plan)
	}
	var moved strings.Builder
	cursor := 0
	for _, edit := range plan.Edits {
		moved.WriteString(source[cursor:edit.Start])
		moved.WriteString(edit.NewText)
		cursor = edit.End
	}
	moved.WriteString(source[cursor:])
	want := "# 根\r\n\r\n## B\r\nB 正文\r\n\r\n## A\r\nA 正文\r\n\r\n### 子A\r\n子内容\r\n\r\n## C\r\n无末尾换行"
	if got := moved.String(); got != want {
		t.Fatalf("moved source = %q, want %q", got, want)
	}
	if !strings.Contains(moved.String(), "\r\n") || strings.Contains(moved.String(), "\n\n") && !strings.Contains(moved.String(), "\r\n\r\n") {
		t.Fatalf("line ending changed during move: %q", moved.String())
	}
}

func TestSectionMoveKeepsFenceAndDuplicateSectionsDistinct(t *testing.T) {
	fence := strings.Repeat(string(rune(96)), 3)
	source := "# 根\n\n## 重复\n第一节\n\n" + fence + "md\n## 代码不是章节\n代码正文\n" + fence + "\n\n## 重复\n第二节\n\n## 尾节\n"
	plan, err := PlanSectionMove(source, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	var moved strings.Builder
	cursor := 0
	for _, edit := range plan.Edits {
		moved.WriteString(source[cursor:edit.Start])
		moved.WriteString(edit.NewText)
		cursor = edit.End
	}
	moved.WriteString(source[cursor:])
	want := "# 根\n\n## 重复\n第二节\n## 重复\n第一节\n\n" + fence + "md\n## 代码不是章节\n代码正文\n" + fence + "\n\n\n## 尾节\n"
	if moved.String() != want {
		t.Fatalf("duplicate/fenced sections = %q, want %q", moved.String(), want)
	}
}

func TestSectionMoveRotatesDistantSiblingSubtreesWithoutTouchingOuterText(t *testing.T) {
	source := "front matter\n\n# 根\n\n## A\nA 正文\n\n### A 子节\n子内容\n\n## B\nB 正文\n\n## C\nC 正文\n\n### C 子节\nC 子内容\n\n## D\nD 正文"
	plan, err := PlanSectionMove(source, 1, 6)
	if err != nil {
		t.Fatal(err)
	}
	var moved strings.Builder
	cursor := 0
	for _, edit := range plan.Edits {
		moved.WriteString(source[cursor:edit.Start])
		moved.WriteString(edit.NewText)
		cursor = edit.End
	}
	moved.WriteString(source[cursor:])
	want := "front matter\n\n# 根\n\n## B\nB 正文\n\n## C\nC 正文\n\n### C 子节\nC 子内容\n\n## D\nD 正文\n\n## A\nA 正文\n\n### A 子节\n子内容"
	if moved.String() != want {
		t.Fatalf("distant sibling rotation = %q, want %q", moved.String(), want)
	}
	if !strings.HasPrefix(moved.String(), "front matter\n\n# 根\n") || strings.HasSuffix(moved.String(), "\n") {
		t.Fatalf("outer text or final newline changed: %q", moved.String())
	}
}

func TestSectionMoveRejectsUnclosedFenceThatWouldHideAnotherHeading(t *testing.T) {
	source := "# 根\n\n## 常规章节\n普通正文\n\n## 未闭合围栏\n```md\n围栏中正文\n"
	if _, err := PlanSectionMove(source, 2, 1); err == nil {
		t.Fatal("moving the unclosed fence ahead of a sibling hid that sibling heading")
	}
}

func TestSectionMoveFindsSiblingsBelowSkippedHeadingLevels(t *testing.T) {
	source := "# 根\n\n## 父节\n\n#### A\nA 正文\n\n###### A 子节\nA 子内容\n\n#### B\nB 正文\n\n#### C\nC 正文\n\n###### C 子节\nC 子内容\n\n## 另一父节\n"
	plan, err := PlanSectionMove(source, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	output, ok := applySectionMoveEdits(source, plan.Edits)
	if !ok {
		t.Fatal("planner returned invalid byte spans")
	}
	want := "# 根\n\n## 父节\n\n#### B\nB 正文\n\n#### C\nC 正文\n\n###### C 子节\nC 子内容\n\n#### A\nA 正文\n\n###### A 子节\nA 子内容\n\n## 另一父节\n"
	if output != want {
		t.Fatalf("skipped-level sibling move = %q, want %q", output, want)
	}
}

func TestSectionMoveRejectsNonSiblingAndIncompleteInputs(t *testing.T) {
	source := "# 根\n## A\n### A child\n#### Deep child\n### A sibling\n## B\n"
	for _, pair := range [][2]int{{0, 0}, {1, 2}, {2, 3}, {2, 5}, {-1, 1}, {1, 9}} {
		if _, err := PlanSectionMove(source, pair[0], pair[1]); err == nil {
			t.Fatalf("accepted invalid section move %v", pair)
		}
	}
	separateParents := "# 第一章\n## A\n# 第二章\n## B\n"
	if _, err := PlanSectionMove(separateParents, 1, 3); !errors.Is(err, ErrSectionMoveSibling) {
		t.Fatalf("same-level headings with different parents = %v", err)
	}
	if _, err := PlanSectionMove(strings.Repeat("x", MaxParseBytes+1)+"\n# 标题\n", 0, 1); !errors.Is(err, ErrSectionMoveIncomplete) {
		t.Fatalf("oversized partial document = %v", err)
	}
}

func TestSectionMoveMovesManySiblingBlocksWithForwardCursor(t *testing.T) {
	var source strings.Builder
	for i := 0; i < 1024; i++ {
		fmt.Fprintf(&source, "## 章节 %04d\n正文 %04d\n\n", i, i)
	}
	value := source.String()
	plan, err := PlanSectionMove(value, 0, 1023)
	if err != nil {
		t.Fatal(err)
	}
	output, ok := applySectionMoveEdits(value, plan.Edits)
	if !ok {
		t.Fatal("forward-cursor plan did not produce valid edits")
	}
	if !strings.HasPrefix(output, "## 章节 0001\n正文 0001\n") ||
		!strings.HasSuffix(output, "## 章节 0000\n正文 0000\n\n") {
		t.Fatalf("many-sibling move produced the wrong order: %q", output[:min(len(output), 120)])
	}
	doc := Parse(output)
	headings, truncated := Headings(doc, maxSectionMoveHeadings)
	lastText := ""
	if len(headings) > 0 {
		lastText = headings[len(headings)-1].Text
	}
	if doc.Partial || truncated || len(headings) != 1024 || headings[1023].Text != "章节 0000" {
		t.Fatalf("many-sibling output reparsed incorrectly: partial=%v truncated=%v headings=%d last=%q", doc.Partial, truncated, len(headings), lastText)
	}
}
