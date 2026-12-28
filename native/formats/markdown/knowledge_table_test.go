package markdown

import (
	"strings"
	"testing"
)

func TestTableNumericReferencesStayLiteral(t *testing.T) {
	const source = "前文 #001\r\n\r\n" +
		"| 计划 #01 | #行程/2026 |\r\n| --- | --- |\r\n" +
		"| #001/#002：双人座 | #003：靠窗 |\r\n" +
		"| **#006：靠过道** | #００７ #2026Q1 #座位003 |\r\n" +
		"| #2026/三月 | [[路线\\|车次]] #预订/完成 |\r\n\r\n末尾 #123"
	var refs []string
	WalkNoteReferences(Parse(source), func(ref NoteReference) bool {
		refs = append(refs, source[ref.Range.Start:ref.Range.End])
		return true
	})
	const want = "#001 #行程/2026 #2026Q1 #座位003 #2026/三月 [[路线\\|车次]] #预订/完成 #123"
	if got := strings.Join(refs, " "); got != want {
		t.Fatalf("scanned table references %q, want %q", got, want)
	}
}
