package markdown

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestFootnoteRoundTripAndExport(t *testing.T) {
	for _, eol := range []string{"\r\n", "\n", "\r"} {
		source := strings.Join([]string{
			"# 还款说明🙂",
			"本期入账[^利息][^tax_2]。`[^代码]`",
			"- [ ] 复核金额[^利息]",
			"> 凭证[^tax_2]",
			"[^tax_2]: 数值 < 5 & **含税**",
			"[^利息]: 按日计提 `fee_rate`",
			"",
			"```text",
			"[^利息]: 代码中的同名内容",
			"```",
		}, eol)
		doc := Parse(source)
		if doc.Raw() != source || doc.Partial || len(doc.Warnings) != 0 {
			t.Fatalf("unexpected footnote diagnostics: %+v", doc.Warnings)
		}
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || len(warnings) != 0 || strings.Count(markup, "<sup>") != 4 ||
			!strings.Contains(markup, "<code>[^代码]</code>") || !strings.Contains(markup, "数值 &lt; 5 &amp; <strong>含税</strong>") ||
			!strings.Contains(markup, "按日计提 <code>fee_rate</code>") || !strings.Contains(markup, "[^利息]: 代码中的同名内容") {
			t.Fatalf("footnote HTML %v %v: %s", err, warnings, markup)
		}
		for i, name := range []string{"利息", "tax_2"} {
			marker := "[^" + name + "]"
			ref := "fn:" + strconv.Itoa(strings.Index(source, marker))
			def := "fn:" + strconv.Itoa(strings.Index(source, marker+":"))
			number := "[" + strconv.Itoa(i+1) + "]"
			if strings.Count(markup, `id="`+ref+`"`) != 1 || strings.Count(markup, `id="`+def+`"`) != 1 ||
				strings.Count(markup, `href="#`+def+`">`+number+"</a>") != 2 || strings.Count(markup, `href="#`+ref+`"`) != 1 {
				t.Fatalf("expected unique IDs, repeated links and a return to first citation: %s", markup)
			}
		}
		data, warnings, err := ExportHTMLBytes(doc, len(markup))
		if err != nil || len(warnings) > 0 || string(data) != markup {
			t.Fatal("byte export diverged", err, warnings)
		}
		if partial, _, err := ExportHTMLBytes(doc, len(markup)-1); !errors.Is(err, ErrOutputLimit) || partial != nil {
			t.Fatal("footnote output bypassed byte limit", err)
		}
	}
}

func TestFootnoteAmbiguityRemainsLiteral(t *testing.T) {
	for _, source := range []string{
		"没有定义[^a]", "[^a]: 没有引用", "余额[^a]\n\n[^a]:   ",
		"利息[^a]\n\n[^a]: 按日\n[^a]: 按月", "[^a]\n\n```\n[^a]: 代码\n```",
		"[^x y]\n\n[^x y]: 含空格", "[^a](x)\n\n[^a]: 不是普通链接",
		"[^" + strings.Repeat("a", 129) + "]",
	} {
		doc := Parse(source)
		markup, warnings, err := ExportHTMLChecked(doc)
		if err != nil || doc.Raw() != source || !warningCodePresent(warnings, "footnote") || strings.Contains(markup, "#fn:") ||
			strings.Count(markup, "[^") != strings.Count(source, "[^") {
			t.Fatalf("ambiguous source %q: %v %v %s", source, err, warnings, markup)
		}
	}
}

func TestFootnoteDoesNotConsumeOtherWarnings(t *testing.T) {
	source := strings.Repeat("费用[^a]", 320) + "\n\n[^a]: 最小分币\n\n$\\missing{x}$"
	doc := Parse(source)
	if len(doc.Warnings) != 1 || doc.Warnings[0].Code != "unsupported-math" || doc.Partial {
		t.Fatalf("valid notes obscured a real warning: %d warnings, partial %v", len(doc.Warnings), doc.Partial)
	}
}
