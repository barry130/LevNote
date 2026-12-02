package i18n

// Fresh private slices avoid mutable process-wide catalog or locale state.
func resourceSchema() []schemaEntry {
	return []schemaEntry{
		{SourceOperationDiagnostics, nil},
		{SourceOperationSymbols, nil},
		{SourceOperationDefinition, nil},
		{SourceOperationReferences, nil},
		{SourceOperationInfo, nil},
		{SourceOperationCompletion, nil},
		{SourceOperationRename, nil},
		{SourceCompletionTitle, nil},
		{SourceCompletionScope, nil},
		{SourceCompletionEmpty, nil},
		{SourceCompletionShown, []paramSpec{{"shown", intKind}, {"total", intKind}}},
		{SourceCompletionConfirm, nil},
		{SourceCompletionCancel, nil},
		{SourceCompletionRowLabel, []paramSpec{{"label", textKind}}},
	}
}

func resourcesZhCN() []resourceEntry {
	return []resourceEntry{
		{SourceOperationDiagnostics, "分析"},
		{SourceOperationSymbols, "符号"},
		{SourceOperationDefinition, "定义"},
		{SourceOperationReferences, "引用"},
		{SourceOperationInfo, "信息"},
		{SourceOperationCompletion, "源码补全"},
		{SourceOperationRename, "本文件符号重命名"},
		{SourceCompletionTitle, "源码补全候选"},
		{SourceCompletionScope, "仅提供 Go 关键字 / 本文件词，或 JSON 原始键；不做类型检查"},
		{SourceCompletionEmpty, "当前请求没有可用的本文件词汇候选"},
		{SourceCompletionShown, "显示前 {shown} / {total} 个候选"},
		{SourceCompletionConfirm, "确认补全"},
		{SourceCompletionCancel, "取消补全"},
		{SourceCompletionRowLabel, "补全候选：{label}"},
	}
}
