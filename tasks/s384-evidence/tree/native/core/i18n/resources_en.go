package i18n

// English is a resource set; its presence does not imply an English UI.
func resourcesEn() []resourceEntry {
	return []resourceEntry{
		{SourceOperationDiagnostics, "Analysis"},
		{SourceOperationSymbols, "Symbols"},
		{SourceOperationDefinition, "Definition"},
		{SourceOperationReferences, "References"},
		{SourceOperationInfo, "Information"},
		{SourceOperationCompletion, "Source completion"},
		{SourceOperationRename, "Rename symbol in this file"},
		{SourceCompletionTitle, "Source completion candidates"},
		{SourceCompletionScope, "Go keywords and words in this file, or literal JSON keys; no type checking"},
		{SourceCompletionEmpty, "No vocabulary candidates are available in this file for this request"},
		{SourceCompletionShown, "Showing {shown} of {total} candidates"},
		{SourceCompletionConfirm, "Confirm completion"},
		{SourceCompletionCancel, "Cancel completion"},
		{SourceCompletionRowLabel, "Completion candidate: {label}"},
	}
}
