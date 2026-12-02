# S461 · A9 基础片 Freeze-07 test 执行报告

执行者：星驰 / S461。冻结代：S460-A9-Base-Freeze-07。预检：X148v PREFLIGHT_PASS。结果复审者：**X148 / X148w（待复审）**。

**阶段判定：不通过**。此为执行机械判定，未替代 X148w 复审；vet/build 未启动。

goals 任务目录 ST_RDONLY=True、W_OK=False，且不在本会话可写根；按任务回退写至 `tasks/s461-result.md`。

## 归档与授权

- 从 goals 原件读取并与 Bodhi 副本逐字节核对，归档为 [.localtools/bodhi-continuation/a9-smallchain-20261130-07/preflight/x148v-result.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/preflight/x148v-result.md)。
- 报告 pin：**3,948 bytes / SHA-256 `baed3b398a3a380e0d7b1e5ce2392455461bd118e67fa4a5c005f93514838e10`**；X148v、PREFLIGHT_PASS、S460-A9-Base-Freeze-07 三字面串齐备。
- 归档凭据 SHA-256 `144be5933f4108bb0064f9f0c4a60e4b25b69e2c458727ba8507413c571feedb`；具名授权凭据 SHA-256 `db65dee6f9862c941747de9fcada35e43d4494e2b57a813ce4b5e5017b20b1fc`。
- 授权绑定本代 manifest、plan、delivery pins、准确 `runs/test-s460-01`，执行者星驰/S461，结果复审 X148/X148w；详见 [.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/authorization.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/authorization.json)。

## 启动前后守卫与运行纪律

- 启动前全量 pin：17,836 项，match=True；冻结输入守卫 match=True，17,414 文件、1,838 目录。监督器工具/平台/身份 pin 通过；Go 槽位非阻塞探测空闲，无外部 Go 进程。
- 结束后全量 pin：17,836 项，match=True；冻结输入守卫 match=True，差异 0 项。
- 只调用本代原启动器；S437 派生监督器与冻结 argv 未改。计划将完整 app 仅列为 test-28；本次停于 test-06，app 实际启动次数 **0**。未重试、未改源码。运行目录 [.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01)。
- 监督器阶段状态 `AUDIT_FAILED`，说明 `test-06 exited 1`。launcher 退出码仅作进程证据，不作测试计数。
- 槽位释放：监督器 lock_released=True，独立 contender={'acquired': True, 'device': 88, 'inode': 1816, 'exit_code': 0}；S461 再探测 acquired=True、no_go_process=True、process_guard_ok=True，探测锁已释放。

## (a) 严格审计账

原 revision-01 审计状态：`FAIL_OR_INCOMPLETE`；stream_set_complete=False；原错误 5384 条。严格原件未覆盖。
JSONL 测试事件合计：RUN 214 / PASS 213 / FAIL 1 / SKIP 0。统计含顶层及全部深度子例，不含包终态。
严格账：[.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/strict-terminal-ledger.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/strict-terminal-ledger.json)；原审计：[.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01/audit/mechanical-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01/audit/mechanical-check.json)。

| 命令 | 包 | JSONL 包终态 | PASS | FAIL | SKIP | wait退出码（非计数） |
|---|---|---|---:|---:|---:|---|
| test-01 | levnote.local/native/cmd/levnote | SKIP | 0 | 0 | 0 | 0 |
| test-02 | levnote.local/native/cmd/levnote-drawio-svg | PASS | 19 | 0 | 0 | 0 |
| test-03 | levnote.local/native/cmd/levnote-markdown-export | PASS | 12 | 0 | 0 | 0 |
| test-04 | levnote.local/native/cmd/levnote-mindmap-preview | PASS | 52 | 0 | 0 | 0 |
| test-05 | levnote.local/native/cmd/levnote-mindmap-svg | PASS | 9 | 0 | 0 | 0 |
| test-06 | levnote.local/native/core/document | FAIL | 121 | 1 | 0 | 1 |
| test-07 | levnote.local/native/core/enginecatalog | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-08 | levnote.local/native/core/engineipc | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-09 | levnote.local/native/core/engineruntime | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-10 | levnote.local/native/core/enginescene | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-11 | levnote.local/native/core/i18n | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-12 | levnote.local/native/core/plugins | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-13 | levnote.local/native/core/search | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-14 | levnote.local/native/core/session | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-15 | levnote.local/native/core/text | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-16 | levnote.local/native/formats/code | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-17 | levnote.local/native/formats/drawio | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-18 | levnote.local/native/formats/markdown | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-19 | levnote.local/native/formats/mindmap | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-20 | levnote.local/native/formats/raster | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-21 | levnote.local/native/formats/sourceoutline | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-22 | levnote.local/native/modules | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-23 | levnote.local/native/modules/graphview | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-24 | levnote.local/native/modules/imageview | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-25 | levnote.local/native/modules/markdownview | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-26 | levnote.local/native/modules/sourceview | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-27 | levnote.local/native/ui/editor | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |
| test-28 | levnote.local/native/app | NOT_RUN/NO_TERMINAL | 0 | 0 | 0 | NOT_RUN |

### A9 33 身份

| 身份 | RUN | PASS | FAIL | SKIP | 核对 |
|---|---:|---:|---:|---:|---|
| `levnote.local/native/app::TestA9AssetCallbackReentryCannotWriteSuccessor` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetCanceledRunningWorkRetainsReservation` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetCleanupFailureRecordsActualOrphan` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetNotificationAndCompletionAreExactlyOnce` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetRetiredReportCannotReachSuccessor` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetStageShortWriteCloseAndVerificationFailures` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetTransactionCommitsOneUndoableReference` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOutputAndWarningBudgetBoundaries` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportStrictRefusesResourceAndMermaidFailures` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ExportTwoPassUsesOneImmutableSnapshot` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionAggregateReservations` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionFormatAndBudgetBoundaries` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageReferencePathRepresentationRefusesAmbiguity` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9ImageReferenceRoundTripExactBytesAndRanges` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/formats/markdown::TestA9MermaidContractCancellationRejectsLateArtifact` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceCancellationDoesNotCancelSuccessor` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceCompletionRetirementAndDuplicateDelivery` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceReadSuccessIsNotDocumentEdit` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRequiresCurrentMountedOwner` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |

### Q2 四身份

| 身份 | RUN | PASS | FAIL | SKIP | 核对 |
|---|---:|---:|---:|---:|---|
| `levnote.local/native/app::TestOpenDocumentsAdmissionAndReentrantIdentity` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestOpenDocumentsAdmissionAndReentrantIdentity/same/fail` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestOpenDocumentsRealMarkdownDraftBarriersAndFocus` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestOpenDocumentsRealMarkdownDraftBarriersAndFocus/failed-same` | 0 | 0 | 0 | 0 | FAIL_OR_MISSING |

### A8 九身份严格行状态

| 身份 | events | run | terminal | strict stream_set_complete | 原始 check |
|---|---:|---:|---:|---|---|
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | 0 | 0 | False | FAIL_OR_INCOMPLETE |

严格审计器将任何真实 FAIL 纳入完整性门；上表保留其原始状态。本次停跑后流不完整，A8 九行均不可宣称 ZERO_EVENTS。限定判定器的独立结论列在限定账。

### 执行集差集

预排期望 5540 身份；实际观察 214；缺失 5326（原合同豁免 0），未解释缺失 5326；额外 0、重复 RUN 0、重复终态 0、未终结 0。
逐项差集与豁免依据：[.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/execution-set-difference.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/execution-set-difference.json)。

### 原严格错误

错误类型计数：`{"command-stream-set-mismatch": 1, "run-terminal-cardinality": 5326, "test-failure": 1, "package-terminal-mismatch": 23, "A9-required-PASS-missing": 33}`。全量逐条错误保存在原 mechanical-check.json，未把停跑造成的缺失身份当成已执行失败。

真实失败：`levnote.local/native/core/document::TestDocumentSaveAsDirectorySyncErrorKeepsPublishedBytesAndRetry`。

```text
=== RUN   TestDocumentSaveAsDirectorySyncErrorKeepsPublishedBytesAndRetry
    fingerprint_directory_sync_public_linux_test.go:18: directory-read refusal requires the actual non-root process
--- FAIL: TestDocumentSaveAsDirectorySyncErrorKeepsPublishedBytesAndRetry (0.00s)
```

第 6 条命令真实失败后按纪律停止，后续 22 条均 NOT_RUN，包含第 28 条完整 app。该失败不属于 R53 允许限定解释的 app 五项；不改变 UID、参数或源码，不重试。

## (b) R53 限定判定账

本代钉存限定判定器 verdict：`STOP`；reason：`ValueError('not all 28 commands executed')`。
原限定账：[.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01-r53-limited/limited-result.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01-r53-limited/limited-result.json)；逐条关闭核对：[r53-clause-ledger-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/r53-clause-ledger-02.json)。第二版只澄清实际已执行六条的守卫/清理通过，不改变钉存判定器 STOP 或全阶段不通过的结论；首版账与首版报告保留。

| R53 关闭判据 | 满足 | 证据 |
|---|---|---|
| 28 条完整 JSONL、完整 app 第28条最后仅一次 | 否 | strict-terminal-ledger.json commands; command-streams.json |
| A9 33/33 各一次 RUN、一次 PASS | 否 | strict-terminal-ledger.json a9; audit/a9-33-check.jsonl |
| Q2 四身份各一次 RUN、一次 PASS | 否 | strict-terminal-ledger.json q2 |
| 其余27包退出0且包终态符合合同 | 否 | commands/test-01..test-27/wait.json and JSONL package terminal |
| 5540全深度身份、原SKIP/豁免合同、无未解释差集/重复/未终结 | 否 | execution-set-difference.json; unchanged revision-01 audit; pinned limited judge |
| A8九身份及后代完整流无事件（严格行状态原样保留） | 否 | audit/a8-nine-check.jsonl; pinned limited-result.json a8_zero_events |
| app全过，或非空FAIL全部同身份同现象且包失败仅由其解释 | 否 | pinned limited-result.json matched_failures; app JSONL; strict errors |
| 已启动六条的原始输出、守卫、进程等待/清理、槽位释放完整 | 是 | delivery-verification.json：134 项 seal pins 匹配、20 份输入守卫通过、六条自然等待、进程清理与槽位释放通过；28 条全阶段完整性另行不满足 |

### app 未启动

未满足判据或判定器停止原因：ValueError('not all 28 commands executed')

三段复审齐备后，Root 方可关闭 **A9 基础片分段验证**。五项即使在新代单次通过，也只记该次 PASS，不自动销 A17 债；销账须另有根因处置和回归证据。本限定口径不延伸至 A17 最终集成、Windows 或发行验收。

## 阶段边界与交付

**vet/build 未动**：未调用 vet、build、额外 Go 测试、单独 go version/list、打包或发行操作；本代 stage-status.json 仍为冻结时 NOT_RUN 记录，实际 test 结果只追加在运行域。产品源码、测试、冻结计划、监督器、严格审计器和限定判定器均保持原 pin。

等待 **X148 / X148w** 复审本次 test 双账；下一阶段未授权、未启动。

交付核验：[delivery-verification.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/delivery-verification.json)。报告措辞核对前的原件保留于 `s461-control/s461-result-initial.md`；`delivery-manifest.json` 是该首版封存记录，最终报告与补充账由 `delivery-manifest-02.json` 钉存。
