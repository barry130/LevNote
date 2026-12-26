package markdownview

import "github.com/egoist/mygo/ui"

// FollowReadingSource moves only the virtual reading list. It uses the
// already-parsed source rows and never changes the document or its selection.
func (v *View) FollowReadingSource(offset int, followCaret bool) {
	if v == nil || v.host.Buffer == nil || v.draft != nil || v.cellEdit != nil {
		return
	}
	v.refresh()
	buffer := v.host.Buffer
	if v.docBuffer != buffer || v.version != buffer.Version() || len(v.rows) == 0 || v.list == nil {
		return
	}
	row := v.caretRow(offset)
	if followCaret {
		v.list.ScrollIntoView(row)
		return
	}
	v.list.ScrollTo(row, ui.Start)
}
