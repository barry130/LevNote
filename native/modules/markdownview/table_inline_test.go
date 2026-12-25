package markdownview

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func TestReportTableNestedCodeSpans(t *testing.T) {
	const source = "**调用 `fee_calc`<br>参数** 和 ~~`a\\|b`~~"
	parts := spans(source, 0, markdown.TableCellInline(source), &ui.Theme{}, "Consolas")
	want := []string{"调用 ", "fee_calc", "\n", "参数", " 和 ", "a|b"}
	if len(parts) != len(want) {
		t.Fatalf("unexpected spans: %+v", parts)
	}
	for index, part := range parts {
		if part.Text != want[index] || (part.Weight == 700) != (index < 4) ||
			(part.Font == "Consolas") != (index == 1 || index == 5) || part.Strikethrough != (index == 5) {
			t.Errorf("wrong style or content at %d: %+v", index, part)
		}
	}
}
