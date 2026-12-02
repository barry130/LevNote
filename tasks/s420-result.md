# S420 · A15 Tab Freeze-04 执行结果

**结果：阶段 1 遇到真实 FAIL，按冻结计划停止；阶段 2、3 均未启动。** 本代没有重跑测试，也没有并入 Freeze-03 的成绩。

目标 goals 任务目录只读；本报告按回退要求保存于项目 `tasks/s420-result.md`。

## 冻结绑定与执行结论

- Freeze-04：清单 SHA-256 `33b1e7574d2c687cbdf44a80cc29bb2839d4277578ee8a93a9ef91c1005c3f29`；机器计划 SHA-256 `d243e46c3af7f1b6a526d3e489ff9a56e09d6207bbce2002dd8df0aa4ee7534b`。
- X134：`PREFLIGHT_PASS`；结论 SHA-256 `ec395694d06e94dad90bb2abf41b3eca3e878cf3afbfeba2f4c35f92310c518f`。S420 任命材料 SHA-256 `7cda34ed5f4e845cca9f83d34491086b81d374a90733640be304500f6160e6f1`。
- supervisor 可见 PID 4659，本命名空间 PID 2，starttime `164427`；pid/mnt/user namespace 见 `supervisor-launch.json`。
- app 全包 `DEFERRED`；Freeze-03 成绩导入 0；旧代结果导入 0。

| 阶段 | 根 / 全深度身份数 | PASS | FAIL | SKIP | NOT_RUN | 实际状态 |
|---|---:|---:|---:|---:|---:|---|
| 01-full-twenty-two | 22 / 22 | 17 | 1 | 0 | 4 | STOP：真实 FAIL |
| 02-app-related-t02-color | 55 / 168 | 0 | 0 | 0 | 168 | NOT_RUN（前阶段 FAIL） |
| 03-editor-existing | 166 / 525 | 0 | 0 | 0 | 525 | NOT_RUN（前阶段 FAIL） |

## 阶段 1 原始 JSONL 逐项收据

唯一测试命令由 `bash .localtools/native-go.sh` 启动。父进程退出码 1、未超时、descendant wait 完整。JSONL 共 373 行；逐项状态由原始 JSONL 的 `run` 与终态事件重新核对，并与监督器收据一致。无无效 JSON、无意外身份。

失败身份：`levnote.local/native/app::TestA15TabfixForeignInputsBlockTraversal`。原始测试错误为：`source_language_rename_tab_a15_test.go:315: foreign input changed or original error not visible`。按 fail-fast，后续 4 个身份没有 run/terminal 事件。

| 身份 | 结果 | run | terminal |
|---|---|---:|---:|
| `levnote.local/native/ui/editor::TestA15TabfixIdleForwardAndBackward` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixSelectionDoesNotIndent` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixDefaultEditorStillIndents` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixModifiedTabDoesNotNavigate` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixMarkedInputRetainsOwner` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixMarklessRefusalRetainsOwner` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixForeignGroupRetainsOwner` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixPendingMultiRetainsOwner` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixNativeClientReplacementRejectsOldTab` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixNavigationGuardRejectsWithoutReplay` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixReadOnlyAndNoSuccessor` | PASS | 1 | 1 |
| `levnote.local/native/ui/editor::TestA15TabfixRepeatAndKeyUpDoNotEdit` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixPaletteToGenerateAndBack` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixReadyButtonsAndListSequence` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixKeyboardConfirmExactlyOnce` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixKeyboardCancelWithoutSourceEdits` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixEscapeOwnershipUnchanged` | PASS | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixForeignInputsBlockTraversal` | FAIL | 1 | 1 |
| `levnote.local/native/app::TestA15TabfixStalePresentationCannotNavigate` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestA15TabfixPendingPreviewAndDisabledStops` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestA15TabfixFocusVisibilityLightDark760` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestA15TabfixNameBudgetAndPreviewSealUnchanged` | NOT_RUN | 0 | 0 |

## 阶段 2：02-app-related-t02-color（NOT_RUN）

冻结计划包含 55 个根、168 个全深度身份。因阶段 1 的真实 FAIL，本阶段命令未启动；以下身份全部 run=0、terminal=0。

| 身份 | 结果 | run | terminal |
|---|---|---:|---:|
| `levnote.local/native/app::TestCommandPaletteArrowPointerAndLiveAvailability` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteFilterSelectionAndReset` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteKeyboardFilterExecuteAndEscape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteLayoutAndCapture` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteLayoutAndCapture/dark=false-width=1180` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteLayoutAndCapture/dark=false-width=760` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteLayoutAndCapture/dark=true-width=1180` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteLayoutAndCapture/dark=true-width=760` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteQueryAndSourceComposition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteRichDraftGrowthAndReentrantOpening` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteRichDraftGrowthAndReentrantOpening/growth` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteRichDraftGrowthAndReentrantOpening/reentry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteStaleActionAndModalLifecycle` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestCommandPaletteWelcomeAndDocumentNavigation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/bytes-busy-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/bytes-busy-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/invalid-byte-budget-busy-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/invalid-byte-budget-busy-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/new-name-busy-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/new-name-busy-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/prefix-busy-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostAdmissionBudgetRefusalsRetainFullState/prefix-busy-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/ambiguous` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/canceled` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/host-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/invalid-go` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/invalid-json` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/invalid-limits` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/limit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/malformed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/panic` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/service-canceled` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/unsupported` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostCancellationAndFailureShape/unsupported-json-operation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostNativeInputAndForeignGroupsRemainOwned` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostNativeInputAndForeignGroupsRemainOwned/foreign-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostNativeInputAndForeignGroupsRemainOwned/foreign-group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostNativeInputAndForeignGroupsRemainOwned/markless-pending` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostNativeInputAndForeignGroupsRemainOwned/native-compose` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOldPublicationCannotOverwriteLatest` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/activation-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/close-reopen` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/document` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/editor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/journal-over-64` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/mode-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/profile-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/recover-draft` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/reload` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/reopen-encoding` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/restore` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/selection-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostOwnerABAMatrix/text-undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostPendingCapturesDispatcherAndRetiresStaleIntent` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostPendingCapturesDispatcherAndRetiresStaleIntent/changed-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostPendingCapturesDispatcherAndRetiresStaleIntent/changed-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostPendingChangedTargetIsExplicitStale` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostRefusedCloseAndPersistenceStayRefused` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostShutdownUsesEngineCleanupBeforeLanguageJoin` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostSingleSlotCoalescesLatestIntent` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestLanguageHostUiOwnershipAndNoInlineFallback` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRename1024FullPreviewAnd256SelectionsVersus1025AtomicLimit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRename1024FullPreviewAnd256SelectionsVersus1025AtomicLimit/A` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRename1024FullPreviewAnd256SelectionsVersus1025AtomicLimit/B` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRename1024VirtualRowsDoNotNavigateSourceOrLoseListHandle` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameActualServiceGoBindingWorkBudgetRetainsNoPrefix` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameActualServiceTextBudgetRetainsNoPrefix` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameBusyLatestOnlyOneAnalyzerAndAdmittedDispatcher` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameBusySourceSelectionABARefusesOpenAndPendingDoesNotLaunch` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameCancelButtonsAndSavedActionsCannotConsumeReplacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameHostFailuresKeepNoUsablePrefix` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameInputErrorCannotPreserveNameTargetABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameInputErrorCannotPreserveSourceSelectionGenerationABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameLaterExplicitSaveBOMUTF16LEGBKAndUnrepresentableFailure` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameLocalBindingPreservesShadowCommentStringAndSelector` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameName512BytesAcceptedByBufferThenRejectedAt128UTF16Units` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameName513BytePasteIsAtomicAndRetainsSamePreview` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameCallbacksRetireOnlyPreviewAndSavedActionBeforeFrame` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/attachment-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/buffer-pointer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/caret-only` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/commit-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/empty-preedit-end` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/field-replacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/mark-cancel` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/markless-refusal-cancel` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNamePasteDeleteUndoRedoAreRealGesturesAndNotABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/field-foreign-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/field-foreign-group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/marked-name` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/markless-name` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/source-foreign-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner/source-foreign-group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePaletteNativeNameAndAccessibleControls760KeyboardPointer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePendingNameNativeInputKeepsFieldAndOwnEscape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewDoubleClickNeverConfirmsAndExplicitActionsApplyOnce` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewDoubleClickNeverConfirmsAndExplicitActionsApplyOnce/button` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewDoubleClickNeverConfirmsAndExplicitActionsApplyOnce/enter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner/foreign-composition-double` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner/foreign-group-double` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner/markless-double-escape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner/pending-click-escape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner/pending-double-final` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameReadonlyAndOtherNativeFieldsGateEvenNoOp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSameNameNoOpPreservesRedoAndNoApplyAction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSavedConfirmAfterRealSaveAsNeverApplies` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/capture` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/captures-use` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/conflict` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/empty` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/import` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/keyword` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/newline` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/package` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/selector` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/space` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/syntax` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes/underscore` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceActualNativeMarklessMultiRefusesWithoutLosingEscape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceCoordinateSealAcrossPieceChunksAndUnicode` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/activation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/bom` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/direction-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/document-readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/editor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/encoding` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/mode-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/name` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/new-tab` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/path` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/primary-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/route` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/secondary-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/session` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal/text-undo-journal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameStandaloneHistoryAndGrowthRefusalsAreAtomic` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameTerminalOnChangeReplacementStateSurvives` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestRenameUnicodeExactNameLimitNoTrimAndSourceBudget` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestSyntaxPalettesMeetContrastAndFollowTheme` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeReadableColors` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeReadableColors/dark` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeReadableColors/light` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/empty_theme` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/new_config` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/no_preferences` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/no_theme` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/saved_dark` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/saved_light` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/system_default` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeRestoreAndPersist/unknown_theme` | NOT_RUN | 0 | 0 |
| `levnote.local/native/app::TestWorkbenchThemeSelectionPersists` | NOT_RUN | 0 | 0 |

## 阶段 3：03-editor-existing（NOT_RUN）

冻结计划包含 166 个根、525 个全深度身份。因阶段 1 的真实 FAIL，本阶段命令未启动；以下身份全部 run=0、terminal=0。

| 身份 | 结果 | run | terminal |
|---|---|---:|---:|
| `levnote.local/native/ui/editor::TestCaretPointerIMEAgreeAcrossWrapLinesResizeAndFonts` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestClipboardFailureDoesNotCut` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingEditorExplicitRangeFallbackAndFinalCommit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingEditorStaleTokenEscapeDoesNotCancelReplacementGroup` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingEditorStaleTokenEscapeDoesNotCancelReplacementGroup/reset-ordinary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingEditorStaleTokenEscapeDoesNotCancelReplacementGroup/restore-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingEditorStaleTokenEscapeDoesNotCancelReplacementGroup/restore-ordinary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingFirstRefusalDoesNotAdoptLaterForeignGroup` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingTesterSameTextAndNetZeroPreserveRedo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingTesterUpdatesPreserveCallbacksRevisionAndUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingTesterUpdatesPreserveCallbacksRevisionAndUndo/cancel` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCoalescingTesterUpdatesPreserveCallbacksRevisionAndUndo/commit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestCompositionAndReadOnly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputAcceptedSitesPureGettersAndB3NoOp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputActualTesterSegmentsNotifyAfterWholeView` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputActualTesterSegmentsNotifyAfterWholeView/上一段` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputActualTesterSegmentsNotifyAfterWholeView/下一段` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputClipboardInlineLaterDuplicateAndObserverReplacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/copy` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/cut` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/delete` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/enter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/indent` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/left` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/line-identical` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/moveLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/moveLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/outdent` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/position` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCompleteCombinedPublicActions/undo-zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCopyOnlyInlineDuplicateKeepsSettlement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCopyOnlyInlineDuplicateKeepsSettlement/error-duplicate` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputCopyOnlyInlineDuplicateKeepsSettlement/nil-duplicate` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputDelayedCutErrorUsesRequestAuthority` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputDelayedCutErrorUsesRequestAuthority/bound-aba` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputDelayedCutErrorUsesRequestAuthority/current` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputDelayedCutErrorUsesRequestAuthority/legacy-aba` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputDelayedCutErrorUsesRequestAuthority/observer-replaced` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/b3-noop` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/benign` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/benign-warning` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/empty` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/equal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/nil-on-change` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputHighlightPublishedSuccessorStopsSettledNavigation/warning-before-empty` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInlineCutErrorCompletesOnceWithSuccessor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/flush/changed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/flush/irregular-zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/flush/same` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/flush/suffix-zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/unmark/changed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/unmark/irregular-zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/unmark/same` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputInstalledClientUnmarkAndDirectFlushImmediate/unmark/suffix-zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputLargeNavigationHasNoLanguageSnapshotBudget` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputMarklessOwnEscapeAndMultiCompatibility` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputNestedB3AndTerminalCallbacksPreserveExit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputNestedB3AndTerminalCallbacksPreserveExit/b3` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputNestedB3AndTerminalCallbacksPreserveExit/ordinary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputNestedB3AndTerminalCallbacksPreserveExit/terminal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputObserverCallbackSequenceStopsOnSuccessor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputObserverRebindKeepsPasteAndCapturedChange` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/bound-buffer-aba-replacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/bound-buffer-aba-valid-value` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/bound-current-captured-handler` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/bound-readonly-aba-captured-handler` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/bound-readonly-aba-replacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/legacy-buffer-aba-stale-target` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/legacy-readonly-aba-captured-handler` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputPasteErrorOriginBeforeFirstReport/legacy-registration-revoked` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputSettlementErrorAndSuccessorClipboardExit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation/buffer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation/observer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation/preedit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestConfirmedInputTerminalReentryAndBaselineInvalidation/release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickDelimiterAndWordEdgeRetainSelection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickDelimiterAndWordEdgeRetainSelection/between-spaces` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickDelimiterAndWordEdgeRetainSelection/word-edge` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordKeepsCRLFBoundaries` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordKeepsEmojiAndCombiningGraphemes` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordKeepsLFBoundaries` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordKeepsPunctuation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordKeepsSpaces` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestDoubleClickWordReplacementUndoRedoKeepsCRLF` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceChangedTypeNotifiesOnce` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceEmptyTypeNotifiesWithoutMutation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceForeignCompositionDoesNotNotify` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceInvalidUTF8DoesNotNotify` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceLostCompositionDoesNotNotify` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceReadOnlyDoesNotNotify` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceSameLiteralTypeNotifiesWithoutMutation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputAcceptanceSizeFailureDoesNotNotify` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionAcceptedSingleAndEmptyPreedit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionAcceptedSingleAndEmptyPreedit/empty` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionAcceptedSingleAndEmptyPreedit/nonempty` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionFirstRefusedMultiNoMark` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionForeignGroupsDoNotStealFocus` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionForeignGroupsDoNotStealFocus/composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionForeignGroupsDoNotStealFocus/ordinary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionInstalledClientFirstRefusalNoFrame` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionNilIdleReadonlyAndLarge` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionNilIdleReadonlyAndLarge/readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionNilIdleReadonlyAndLarge/readonly-large-source` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionNilIdleReadonlyAndLarge/writable` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionRetainsOwnedErrorsAcrossAttachmentChanges` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionRetainsOwnedErrorsAcrossAttachmentChanges/buffer-setter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionRetainsOwnedErrorsAcrossAttachmentChanges/first-refusal-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorInputActionAdmissionRetainsOwnedErrorsAcrossAttachmentChanges/readonly-setter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutElementCallbackExitState` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutElementCallbackExitState/OnError` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutElementCallbackExitState/host` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutExactModifiersAndReservedF12` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutFocusNegativesAndUnboundProjectField` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutInstalledClientReadonlyAndLargeSource` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutKeyOnlyTesterBothRoutes` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutKeyOnlyTesterBothRoutes/first-unclaimed-native-client` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutKeyOnlyTesterBothRoutes/registered-element` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseIgnoresTextSelectionTerminalAndNormalFrames` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/direct-buffer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/direct-readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/replace-handler` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutLeaseLifecyclePureAndCallbackFree/revoke` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRawCallbackExitState` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRawCallbackExitState/OnError` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRawCallbackExitState/host` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects/accepted-single` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects/first-refused-single` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects/foreign-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects/foreign-group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRefusesRetainedInputWithoutEffects/pending-multi` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRegisteredElementBeatsWindowAndKeepsAllKeys` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRoutedKeyKeepsItsRegistration` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRoutedKeyKeepsItsRegistration/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRoutedKeyKeepsItsRegistration/no-previous-registration` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutRoutedKeyKeepsItsRegistration/same-handler-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEditorSourceShortcutTesterRefusalRepeatAndFutureTextIME` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEnterPreservesLastLineCRLFAndOnlyPrecedingIndent` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestEnterUsesCRLFAndCurrentIndentation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFocusAndCaretAreIdleWithoutInput` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldCopyPreservesHiddenBytesAndDelayedCutRejectsNewProvider` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldDiagnosticsKeepAnalysisSourceAndFullVisibility` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldIsViewOnlyNestedStateAndStaleTargets` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldLineCommandRevealsAffectedHiddenLineBeforeMove` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldLineCopyBudgetRefusalAndFreshCut` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldNavigationAfterResizeAndFontChange` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldPointerAndKeyboardRejectSameTextUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldProjectionMatchesBruteForceWithCachedWrapRows` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldProviderBudgetFailureAndDefaultOff` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldProviderRejectsWholeInvalidResultAndDoesNotAnalyzeInFrames` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRealGutterClickProjectionHitBoundsAndTabAction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRefusesCaretSelectionMarkedAndInvalidProvider` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRefusesCaretSelectionMarkedAndInvalidProvider/caret` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRefusesCaretSelectionMarkedAndInvalidProvider/marked` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRefusesCaretSelectionMarkedAndInvalidProvider/reversed-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRefusesCaretSelectionMarkedAndInvalidProvider/selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldRevealBeforeReplaceAndReadonlyOrBudgetRejection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldStaleTargetAfterBufferReplacement` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestFoldTenThousandHiddenLinesDoNotShapeAndRowCountsAreNotCapped` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthIndentPreflightDirectionCRLFAndComposition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourceCompositionRefusalOwnership` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourcePasteRefusalAndRetry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourceRefusalDoesNotFollowReplacedBuffer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourceRefusalGuardsIncidentalNavigation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourceRefusalGuardsIncidentalNavigation/first` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestGrowthSourceRefusalGuardsIncidentalNavigation/ongoing` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestHighlightHookUsesSpansWithoutPluginDependency` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestHostFindFocusGuardDraftSentinelNeutral` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestIMEThroughNativeTransportDoesNotDoubleInsert` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestIndentMappingDirectionEndpointAndGroupOwnership` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsDeferredRevealOnActualTesterFrame` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsForeignGroupsAndPurePlanRefusals` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/adjacent-boundary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/collapse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/collision-primary-caret` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/eof` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/insertion-right-affinity` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/interior` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/reverse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsMapsCompleteSelectionsOnce/single-policy` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsNoOpPreservesCompleteStateAndFocus` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsOnChangeAttachmentReplacementPreservesExit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/composition-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/direct-buffer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/direct-readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/direct-view` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/direction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/foreign-issuer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/multi-marked` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/multi-markless` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/primary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/readonly-live` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/restore` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/secondary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/single-marked` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/single-markless` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/undo-journal-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageApplyEditsRevalidatesFullSelectionAndComposition/zero` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetPrefixWrapAndFolds` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetPrefixWrapAndFolds/compatible/cold` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetPrefixWrapAndFolds/compatible/warm` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetPrefixWrapAndFolds/shrink/cold` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetPrefixWrapAndFolds/shrink/warm` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/compatible/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/compatible/warm` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/shrink/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/shrink/long-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/swap/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetRetainedRows/swap/long-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase/compatible/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase/shrink/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase/shrink/long-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase/swap/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageBudgetStaleRetainedBase/swap/long-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardCurrentAndLegacy` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardCurrentAndLegacy/checked` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardCurrentAndLegacy/legacy` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardPreservesNestedReveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardRejectsAtEntry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardRejectsInvalidationDuringPreparation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardRejectsInvalidationDuringPreparation/highlight` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardRejectsInvalidationDuringPreparation/long-error` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageHostGuardWarmCache` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryLongWindowAndRichMetrics` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryLongWindowAndRichMetrics/horizontal/plain` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryLongWindowAndRichMetrics/horizontal/rich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryLongWindowAndRichMetrics/wrap/plain` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryLongWindowAndRichMetrics/wrap/rich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryNoOpNestedNavigationAndEmptyRich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryNoOpNestedNavigationAndEmptyRich/empty-rich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryNoOpNestedNavigationAndEmptyRich/nested-no-op` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryReadOnlyObserversSeeEntryAndCommitPreparedGeometry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryReadOnlyObserversSeeEntryAndCommitPreparedGeometry/long/plain-fallback` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryReadOnlyObserversSeeEntryAndCommitPreparedGeometry/long/rich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryReadOnlyObserversSeeEntryAndCommitPreparedGeometry/short/plain-fallback` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryReadOnlyObserversSeeEntryAndCommitPreparedGeometry/short/rich` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/buffer-primed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/direction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/edit-undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/error-change` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/focus-request` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/fold-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/geometry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/highlight-change` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/nested-reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/primary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/provider` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/row-count-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/row-tree-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/scroll` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/secondary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/style` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/style-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/highlight/wrap-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/buffer-primed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/direction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/edit-undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/error-change` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/focus-request` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/fold-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/geometry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/highlight-change` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/nested-reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/primary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/provider` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/readonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/row-count-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/row-tree-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/scroll` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/secondary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/style` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/style-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageReentryRejectsCallbackChangesBeforeDraw/long-error/wrap-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageRevealDoesNotSettleForeignInput` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageRevealRejectsInvalidUTF16BeforeAnyNavigation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageRevealUsesUtf16AndFoldGeometry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotBoundedAndReadonly` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRawUTF8AndHardCap` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsActiveNativeComposition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsActiveNativeComposition/multi` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsActiveNativeComposition/single` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsForeignBufferGroup` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsForeignBufferGroup/composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsForeignBufferGroup/ordinary` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsNativeAndMarklessPending` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageSnapshotRejectsSingleCompositionErrorAndCompositionABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/buffer-setter-ABA/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/buffer-setter-ABA/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/buffer-setter-ABA/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-buffer/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-buffer/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-buffer/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-readonly/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-readonly/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-readonly/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-view/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-view/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/direct-view/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/foreign-editor/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/foreign-editor/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/foreign-editor/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/readonly-setter-ABA/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/readonly-setter-ABA/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/readonly-setter-ABA/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/view-release/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/view-release/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/view-release/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/zero-target/check-read` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/zero-target/check-selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRefusalDoesNotObserveInputOwner/zero-target/reveal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/foreign-editor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/restore-same-bytes` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/version-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetRejectsAttachmentAndVersionABA/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionABAAndCrossBufferNeverUsesEqualText` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionModes` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionModes/direction` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionModes/primary-index` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionModes/secondary-only` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLanguageTargetSelectionModes/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLayoutIsBoundedAndIdleFramesDoNotReshape` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLongLineTailAndSegmentBoundaryEditDeleteUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestLongLineWarnsOnceAndStaysEditable` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionContentRefusalAllowsOriginalPrimaryFinal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionContentRefusalAllowsOriginalPrimaryFinal/size/explicit-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionContentRefusalAllowsOriginalPrimaryFinal/size/explicit-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionContentRefusalAllowsOriginalPrimaryFinal/utf8/explicit-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionContentRefusalAllowsOriginalPrimaryFinal/utf8/explicit-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/buffer-ABA-observed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/buffer-ABA-setter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/buffer-swap` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/revision-moved` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/token-replaced` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionDrawSuppressesStaleMarkWithoutSettling/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionEmptyPreeditAndUnmarkRemainPending` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionHistoryRefusalKeepsTargetAndLiveSpan` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionHistoryRefusalKeepsTargetAndLiveSpan/false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionHistoryRefusalKeepsTargetAndLiveSpan/true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionRejectsUnanchoredFinal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionRejectsUnanchoredFinal/false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiAdmissionRejectsUnanchoredFinal/true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardDeferredWriteDoesNotStartWhilePending` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/new-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/read-only-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/same-bytes-undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/secondary-only` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/cut/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/new-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/read-only-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/same-bytes-undo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/secondary-only` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiClipboardRevalidatesFullOwner/paste/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/buffer-ABA-flush` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/buffer-ABA-observed` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/buffer-ABA-setter` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/buffer-swap` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/foreign-editor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/same-bytes-restore` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeAttachmentEpochs/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionExactMarkedRange` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionHistoryRefusalAndRetry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionHistoryRefusalAndRetry/tiny` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionHistoryRefusalAndRetry/zero-byte` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionHistoryRefusalAndRetry/zero-entry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionRequiresFinal` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionRequiresFinal/forward` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionRequiresFinal/reverse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionSameTextPreservesRedo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionSizeRefusalAndShortRetry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionSizeRefusalAndShortRetry/false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeCompositionSizeRefusalAndShortRetry/true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiNativeInputEventFallback` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingBlocksEditorActionsAndEscRestoresSet` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/disable` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/enable` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/fold-position` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/refresh` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/toggle-line` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/toggle-target` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/unfold-all` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestMultiPendingRejectsFoldOperationsAndKeepsFocus/unfold-position` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/buffer` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/change-successor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/first-refusal-error-is-last` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/local-after-is-captured-before-final-callback` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-false/empty-false/end-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-false/empty-false/end-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-false/empty-true/end-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-false/empty-true/end-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-true/empty-false/end-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-true/empty-false/end-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-true/empty-true/end-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/normal/multi-true/empty-true/end-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/observer-successor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelCallbackSuccessorSurvives/terminal-successor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/history-live-mark` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/history-no-mark` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/short-retry-without-cancel` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/size` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-native-direct-result` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-native-end-late-final` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-native-preedit-final` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-native-rejects-programmatic` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-native-rejects-selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/tokenless-single-refusal-keeps-ordinary-retry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelFirstRefusalOwnsExactTokenNoFrame/wrong-range` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/buffer-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/editor-select-all-refreshes-owned-receipt/end-late-result` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/editor-select-all-refreshes-owned-receipt/preedit-result` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/editor-select-all-refreshes-owned-receipt/result` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/foreign-composition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/generation-exhaustion-retires-before-reuse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/native-successor` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/ordinary-group` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/programmatic-preedit` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/raw-selection-cannot-borrow-select-all-refresh/raw-selection-ABA-then-select-all` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/raw-selection-cannot-borrow-select-all-refresh/raw-selection-then-select-all` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/readonly-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/replacement-client` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/replacement-token` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/selection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/selection-ABA` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRejectsStaleReceipt/view-release` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRollbackThenTextNoFrame` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRollbackThenTextNoFrame/equal-preedit-restores-directed-set-and-real-redo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRollbackThenTextNoFrame/multi-false` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeCancelRollbackThenTextNoFrame/multi-true` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeClipboardChecksSettledSameStateComposition` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeClipboardFailureAndDelayedCutNeverLoseText` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeInputUndoAndSurrogateBoundaries` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsBlockEndpointAndLogicalWrapping` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCapacityAndRefusedCompositionAreAtomic` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCapacityAndRefusedCompositionAreAtomic/copyLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCapacityAndRefusedCompositionAreAtomic/copyLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCapacityPreservesRedo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCompositionHasSeparateUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCompositionHasSeparateUndo/copyLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCompositionHasSeparateUndo/copyLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCompositionHasSeparateUndo/moveLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsCompositionHasSeparateUndo/moveLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsExactModifiersAndReadonlyKeyboard` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsKeyboardSelectionUndoRedo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsKeyboardSelectionUndoRedo/copy-down` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsKeyboardSelectionUndoRedo/copy-up` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsKeyboardSelectionUndoRedo/move-down` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsKeyboardSelectionUndoRedo/move-up` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsNoOpKeepsHistoryAndMarkedInput` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsReadonlyAndForeignGroup` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsReadonlyAndForeignGroup/copyLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsReadonlyAndForeignGroup/copyLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsReadonlyAndForeignGroup/moveLinesDown` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsReadonlyAndForeignGroup/moveLinesUp` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeLineCommandsRepeatedCopyAndEmptyEOF` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestNativeSingleProgramGroupAndRefusalRetry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestOnChangeKeepsDirtySnapshot` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestPasteFailureIsReported` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestReadOnlyClipboardAndEditing` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestReleaseCompositionAndStyleDoNotLoseHistoryOrStealFocus` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestReleaseViewRetainsUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestRenderAcceptance` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestRowIndexAndCaretRemainCoherentAfterPrefixEditUndo` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSegmentControlsSurrogateBoundaryAndWrappedNavigation` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSelectionUndoAndIndentCommands` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSmallFieldShapeLimitInvalidatesWithoutLosingFocusOrTail` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSoftWrapRowsAndIMEGeometry` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSourceLongUnicodeResourceProbe` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSourceLongUnicodeResourceProbe/width265-wrapfalse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSourceLongUnicodeResourceProbe/width265-wraptrue` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSourceLongUnicodeResourceProbe/width800-wrapfalse` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestSourceLongUnicodeResourceProbe/width800-wraptrue` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestThirdClickRetainsExistingWordSelection` | NOT_RUN | 0 | 0 |
| `levnote.local/native/ui/editor::TestWrapHomeEndAndVerticalPreserveVisualColumn` | NOT_RUN | 0 | 0 |

## S374 禁跑身份核对

冻结计划列出的 9 个身份全部没有出现在原始 JSONL 的 `run` 或 `pass/fail/skip` 终态事件中；本代 S374 run=0、terminal=0。

| 禁跑身份 | run | terminal |
|---|---:|---:|
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | 0 |
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | 0 |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | 0 |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | 0 |

阶段 3 允许的既有 `TestRenderAcceptance` SKIP 只是政策；本代阶段 3 未运行，因此没有任何实际 SKIP。

## 锁、守卫与 /proc 记录

- 锁路径 `/tmp/levnote-native-go.slot.lock`；supervisor 自身 fd 取得 `LOCK_EX|LOCK_NB` 并持续持有至最终守卫与封存。启动和封存记录的设备/inode 均为 `88/507`；封存时 fd 与路径一致。`/proc/locks` PID 匹配禁用。
- 独立同命名空间子进程试抢 45/45 次均打开同 inode、完整 wait，返回 EAGAIN/EWOULDBLOCK；没有一次取得锁。试抢收据完整保存在 `lock-probes.jsonl`。
- 全量守卫 44 轮：startup 1、阶段前 1、阶段后 1、post-monitor-join final 1、continuous 40。每轮均完整核验 1,541 文件、137 目录成员集合、79 消费文件、3 消费目录、35 封存材料；所有轮次完整且零漂移、零错误。
- 全量守卫实际启动间隔 0.356166s – 2.749914s；单轮耗时 0.355955s – 2.749706s；前轮完成至下轮启动空档 0.000162s – 0.028953s。均为实测值。阶段前/后与最终守卫均在同一持锁 supervisor 内完成。
- `/proc` 基线可见条目 11，其中 9 条有不可读字段；最终可见条目 14，其中 12 条有不可读字段。完整监视共 148 轮；所有轮次均无可见外部相关 Go/wrapper/compiler/test 进程。250ms 仅作目标：147 个可计算间隔中 1 个达到、146 个超出；实测启动间隔范围 0.004287s – 0.368038s。/proc 是部分可见的辅助记录，不据此声称全系统不存在 Go 进程。
- 监视线程 join 完整；post-monitor-join 最终守卫通过。任何阶段后没有继续启动下一阶段。

## 原始输出与 SHA-256 pin

以下清单由 `evidence-seal.json` 封存，逐项重读验证 bytes、SHA-256、inode、mode、mtime_ns、ctime_ns 均匹配。阶段 1 的原始 JSONL 与 stdout raw 字节相同；stderr 为空。

| 文件（相对 run-01） | 字节 | SHA-256 |
|---|---:|---|
| `01-01-full-twenty-two.command.json` | 2191 | `b95e7ec4b10e058c4f4f1b86ac032897d20cec01e04d0fb204d9ce8a83e853c7` |
| `01-01-full-twenty-two.descendant-waits.json` | 123 | `a01ec30b7f07ef8f05808cdc3d3f860faf8c8c5a12cab3cbbdc44c122a7cb455` |
| `01-01-full-twenty-two.jsonl` | 200469 | `b440e467c463ee09c75aa95844581fd24ed8046574131470c0c53ea498519e39` |
| `01-01-full-twenty-two.launch.json` | 1286 | `c551d1e7a30e6aeb46b5790e6727aa2cf9bd93810963fa6ca0ac6b7c7b77b158` |
| `01-01-full-twenty-two.receipt.json` | 6372 | `542567beb917e550324b9807bd66d9ea4a2af0f52e538163c51eb2f81f32b12b` |
| `01-01-full-twenty-two.stderr.raw` | 0 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `01-01-full-twenty-two.stdout.raw` | 200469 | `b440e467c463ee09c75aa95844581fd24ed8046574131470c0c53ea498519e39` |
| `execution-result.json` | 12798 | `b18196acdd83330f69abdaece237cdcecc249ee68c03e970ea1cfa1d90884d57` |
| `final-full-guard.json` | 4116 | `3eec867a006c33e7f1b6144d60237350230cc82d3a3ce7a8fef239153d645a6c` |
| `input-monitor.jsonl` | 136558 | `fbebd65742d7380a8e2149f66ae5c2e59a413b75eabf373a064b5de3456a8aa8` |
| `lock-acquired.json` | 426 | `9237bb6ec898e33b6de656dea4327856f6123a6e5a849e70bc098001cae19164` |
| `lock-probes.jsonl` | 21828 | `dab3ba8ad033bceed00a579d96ef5dc60e170fb4ffe3462ad3837e19d49d4481` |
| `monitor-waits.json` | 248 | `69fe5be806198fd28fcc07c04afcf3edc02ee2149bde36030828c17d101b35dd` |
| `proc-baseline.json` | 149120 | `9e4e8340fd91ce863402a636c4550a422d43056a4d70ac08be733b72a898c0dc` |
| `proc-final.json` | 155410 | `05daf90b4864cf858354d16f99ab7e122e2aa695a0f072f1e2cd517e464741c3` |
| `proc-monitor.jsonl` | 1125758 | `00e4f9988c4cb06aa8b0ef2378246dce17b95092fb6c601691b4167d1d45557d` |
| `s420-supervisor.py` | 21988 | `5022ca8ea828878e09e5ad512af4569d288125d0418b570a08fc8466579eca61` |
| `supervisor-error.json` | 1023 | `49f02f12fecf6a5a020b88752085facb5ddc68e86ed4fdcd169713e94a5b11dc` |
| `supervisor-launch.json` | 1147 | `71e7cefbaf3f43fd4ef065338ed518c9a86284819389aa730890487fe63ad3a0` |

- 封存索引自身 SHA-256：`57a40d819359517f7d3cd7b1835adc864ae0056521e977559ac2d4d1a9ecac1b`。
- 阶段 1 原始文件：`tasks/s419-evidence/run-01/01-01-full-twenty-two.jsonl`、`.stdout.raw`、`.stderr.raw`、`.receipt.json`；锁 / 守卫 / `/proc` 原始记录均在同一 run-01 目录。

## 执行边界记录

首次启动监督器时，在获取锁之前因其把命名空间 PID 用作 `/proc/<pid>` 路径而退出；当时未执行 Go 命令、未启动测试、未取得锁。随后只修正 run-01 的 supervisor，使它从 `/proc/self/stat` 取当前 `/proc` 可见 PID，并同时记录 namespace PID。修正后的监督器通过锁、试抢、绑定和完整守卫；阶段 1 仅实际启动一次。未修改源码、测试或冻结材料。最终封存的 supervisor pin 在上表中。

报告生成后未继续任何测试；`tasks/s420-result.md` 位于冻结输入清单之外。
