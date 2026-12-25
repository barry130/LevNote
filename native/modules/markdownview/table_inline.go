package markdownview

import (
	"github.com/egoist/mygo/ui"
	"levnote.local/native/formats/markdown"
)

func (v *View) tableCellText(c *ui.Context, value string, ok bool) ui.Element {
	if !ok || value == "" {
		return ui.Text(c, tableVisibleCell(value, ok))
	}
	inline := markdown.TableCellInline(value)
	if len(inline) == 0 {
		return ui.Text(c, value)
	}
	return ui.RichText(c, spans(value, 0, inline, c.Theme(), v.monoFont())...)
}
