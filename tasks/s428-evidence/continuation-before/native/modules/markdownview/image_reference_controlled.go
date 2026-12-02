package markdownview

import "levnote.local/native/ui/editor"

// BeginImageReferenceResource exposes only the existing read gate. The caller
// still owns write authorization, cancellation after delivery and every result.
func (v *View) BeginImageReferenceResource(request editor.ResourceRequest, present func(*editor.ResourceResult), disclose func(error)) (func(), error) {
	return v.beginImageReferenceResource(request, present, disclose)
}
