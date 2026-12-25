package markdown

import (
	"fmt"
	"strings"
	"testing"
)

func TestTechnicalReportPunctuationAndRanges(t *testing.T) {
	var source strings.Builder
	for index := 1; index <= 40; index++ {
		fmt.Fprintf(&source, "[%d] klnb_fee_config / main_acct / 业务_代码 / A__B，取 List<T> 或 arr[0]，2 * 3 * 4，$10 至 $20。\r\n\r\n", index)
	}
	source.WriteString("**字段** _名称_ 及 `some_table`，~~过期~~、***重点***，task: foo:。")
	doc := Parse(source.String())
	if len(doc.Warnings) > 0 || doc.Partial || len(doc.Blocks) != 41 || doc.Raw() != source.String() {
		t.Fatalf("unexpected technical report parse: %d blocks, warnings %v", len(doc.Blocks), doc.Warnings)
	}
	for _, block := range doc.Blocks[:40] {
		if len(block.Inline) != 0 {
			t.Fatalf("identifier became markup: %+v", block.Inline)
		}
	}
	marks := doc.Blocks[40].Inline
	want := []string{"**字段**", "_名称_", "`some_table`", "~~过期~~", "***重点***"}
	if len(marks) != len(want) {
		t.Fatalf("unexpected marked text: %+v", marks)
	}
	for index, mark := range marks {
		if doc.Raw()[mark.Range.Start:mark.Range.End] != want[index] {
			t.Fatalf("wrong byte range for %+v", mark)
		}
	}
}

func TestTechnicalReportTableInlineExport(t *testing.T) {
	const source = "| 函数 | 说明 |\r\n| --- | --- |\r\n" +
		"| `fee_calc` | **输入**<br>List<T><BR />~~过期~~<br/>实际 _金额_ |\r\n" +
		"| `a\\|b` | `x<br>y` 和 a\\|b、<br onclick=x>、[文档](test.md) |\r\n"
	doc := Parse(source)
	if doc.Partial || len(doc.Warnings) > 0 || doc.Raw() != source || len(doc.Blocks) != 1 {
		t.Fatalf("table parsing changed source: %+v", doc.Warnings)
	}
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("export: %v %v", err, warnings)
	}
	for _, expected := range []string{
		"<td><code>fee_calc</code></td>",
		"<td><strong>输入</strong><br>List&lt;T&gt;<br><del>过期</del><br>实际 <em>金额</em></td>",
		"<td><code>a|b</code></td>",
		"<td><code>x&lt;br&gt;y</code> 和 a|b、&lt;br onclick=x&gt;、[文档](test.md)</td>",
	} {
		if !strings.Contains(markup, expected) {
			t.Fatalf("missing %q in %s", expected, markup)
		}
	}
	data, warnings, err := ExportHTMLBytes(doc, len(markup))
	if err != nil || string(data) != markup || len(warnings) != 0 {
		t.Fatalf("worker export diverged: %v %v %s", err, warnings, data)
	}
}

func TestTechnicalReportLeadingUnderscoreBeforeEmphasis(t *testing.T) {
	for _, source := range []string{"_private_field 取 _余额_", "__internal_key 取 __余额__"} {
		doc := Parse(source)
		if doc.Partial || len(doc.Warnings) > 0 || len(doc.Blocks) != 1 || len(doc.Blocks[0].Inline) != 1 {
			t.Fatalf("unexpected preview for %q: %+v", source, doc)
		}
		span := doc.Blocks[0].Inline[0]
		if span.Text != "余额" || span.Range.Start != strings.LastIndex(source, " ")+1 || span.Range.End != len(source) {
			t.Fatalf("identifier became part of emphasis: %+v", span)
		}
	}
}

func TestTechnicalReportGenuineSyntaxWarnings(t *testing.T) {
	source := "编号 [1]，$\\unknown{x}$、[^1]、[链接][ref]、[未完成](target。"
	doc := Parse(source)
	for _, code := range []string{"unsupported-math", "footnote", "unsupported-reference-link", "unmatched-link-url"} {
		if !warningCodePresent(doc.Warnings, code) {
			t.Fatalf("missing %q in %+v", code, doc.Warnings)
		}
	}
	if len(doc.Warnings) != 4 || doc.Raw() != source {
		t.Fatalf("wrong warning count or source: %+v", doc.Warnings)
	}
}

func TestTechnicalReportCodeWithinEmphasis(t *testing.T) {
	const source = "**调用 `fee_calc`**，~~旧的 `a*b`~~，***参数 `List<T>`***，_转义 `a\\|b`_ 。\n\n" +
		"| 标记 | 示例 |\n| --- | --- |\n| **`a\\|b`<br>字段** | **`<br>` [说明](test.md)** |\n"
	doc := Parse(source)
	markup, warnings, err := ExportHTMLChecked(doc)
	if err != nil || len(warnings) > 0 || doc.Raw() != source {
		t.Fatalf("export changed source or produced warnings: %v %v", err, warnings)
	}
	for _, fragment := range []string{
		"<strong>调用 <code>fee_calc</code></strong>", "<del>旧的 <code>a*b</code></del>",
		"<strong><em>参数 <code>List&lt;T&gt;</code></em></strong>", "<em>转义 <code>a\\|b</code></em>",
		"<td><strong><code>a|b</code><br>字段</strong></td>",
		"<td><strong><code>&lt;br&gt;</code> [说明](test.md)</strong></td>",
	} {
		if !strings.Contains(markup, fragment) {
			t.Fatalf("missing %q in %s", fragment, markup)
		}
	}
}
