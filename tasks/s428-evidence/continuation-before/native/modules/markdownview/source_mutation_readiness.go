package markdownview

import "levnote.local/native/ui/editor"

// SourceMutationReadinessError is a UI-thread-only, repeatable observation.
// An open independent editor is a draft even when clean or outside a table.
// A nil answer says only that no independent draft is open; it grants no write.
func (v *View) SourceMutationReadinessError() error {
	if v != nil && v.draft != nil {
		return &editor.ResourceError{
			Schema: editor.ResourceDiagnosticSchema,
			Code: editor.ResourceDraftNotReady,
			Stage: "source-mutation-readiness",
			Policy: editor.ResourcePolicyID,
		}
	}
	return nil
}
