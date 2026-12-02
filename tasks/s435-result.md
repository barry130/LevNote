# S435b A9 基础片 test 阶段执行报告

**结论：test 阶段 STOPPED；不接受本片。** 冻结输入及 revision-01 计划/审计器 pin 均匹配，唯一 Go 槽已取得并完成独立竞争者证明。`test-01` 启动后，进程守卫把执行器启动的 Go 子进程误判为外部 Go 进程，向该命令组发 SIGTERM；命令以 `-15` 结束，没有产生 JSONL 事件。按冻结计划立即停止，`test-02` 至 `test-28` 均未运行。本代不重试。复审者为 X148（续审 X148e）；尚未复审或接受。

报告保存在项目 `tasks/s435-result.md`：goals 任务目录位于当前工作区可写根以外，故按任务要求使用项目 `tasks/` 回退路径。

## 开工守卫与执行概况

S435 未执行任何 test 命令，未留下运行目录或 JSONL 成绩。本代 S435b 使用全新运行目录：`.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/`。

- 34 件原证据及 17,105 项冻结输入、1,838 个目录、267,809,094 字节均通过阶段前和结束时的完整回读；初始、`test-01` 前后及结束守卫全部 `match=true`，差异为空。
- 原冻结输入、delivery pins、revision-01 合同 pin、外部工具 pin 共 20 项均匹配。修订计划 SHA-256 为 `8bea3bcfa95ddf6c96ee3cca72408ba9d8317e8ead9e6aa8a282d486423a1530`；revision-01 审计器 SHA-256 为 `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4`。
- `/tmp/levnote-native-go.slot.lock` 非阻塞排他 flock 成功。独立竞争者在同一 device/inode（88/430）得到 EAGAIN（errno 11）；最终释放后独立竞争者成功取得该锁。执行开始扫描未见相关 Go 进程；扫描记录的 9 个 `/proc/*/exe` 权限错误均未识别为 Go 进程，原始记录保留，未作全系统无进程主张。
- 仅尝试冻结计划的 `test-01`，入口为 `bash .localtools/native-go.sh test`，参数来自冻结计划；捕获到的 `/proc` 可见 Go 进程为执行器子进程：PID 3885、PPID 3845、PGRP 3885、exe `.localtools/go1.27.3/bin/go`。执行器记录的 Popen PID/PGRP 是 7，守卫只允许 PGID 7，因而把这个自身子进程判成外部进程并发 SIGTERM。该 PID/PGRP 表示不一致触发监督器故障；不能将其解释为产品测试断言失败，也不能据空流推断测试主体是否已开始。
- `test-01` 实际返回码 `-15`，耗时 12.285 秒，`timed_out=false`；stdout、stderr 与 `test.jsonl` 均为 0 字节。该命令被运行记录标为 `FAIL`（非零退出），本报告将其分类为**守卫终止/执行器故障**，不计作测试断言 FAIL。
- test-02 至 test-28：`NOT_RUN`。vet、build：`NOT_RUN`。未改产品源码、测试、冻结输入或旧证据。

## 逐包执行结果

| 命令 | 包 | 结果 |
|---|---|---|
| test-01 | `native/app` | 启动后被进程守卫终止；exit -15；无 JSONL 事件 |
| test-02 | `native/cmd/levnote` | NOT_RUN |
| test-03 | `native/cmd/levnote-drawio-svg` | NOT_RUN |
| test-04 | `native/cmd/levnote-markdown-export` | NOT_RUN |
| test-05 | `native/cmd/levnote-mindmap-preview` | NOT_RUN |
| test-06 | `native/cmd/levnote-mindmap-svg` | NOT_RUN |
| test-07 | `native/core/document` | NOT_RUN |
| test-08 | `native/core/enginecatalog` | NOT_RUN |
| test-09 | `native/core/engineipc` | NOT_RUN |
| test-10 | `native/core/engineruntime` | NOT_RUN |
| test-11 | `native/core/enginescene` | NOT_RUN |
| test-12 | `native/core/i18n` | NOT_RUN |
| test-13 | `native/core/plugins` | NOT_RUN |
| test-14 | `native/core/search` | NOT_RUN |
| test-15 | `native/core/session` | NOT_RUN |
| test-16 | `native/core/text` | NOT_RUN |
| test-17 | `native/formats/code` | NOT_RUN |
| test-18 | `native/formats/drawio` | NOT_RUN |
| test-19 | `native/formats/markdown` | NOT_RUN |
| test-20 | `native/formats/mindmap` | NOT_RUN |
| test-21 | `native/formats/raster` | NOT_RUN |
| test-22 | `native/formats/sourceoutline` | NOT_RUN |
| test-23 | `native/modules` | NOT_RUN |
| test-24 | `native/modules/graphview` | NOT_RUN |
| test-25 | `native/modules/imageview` | NOT_RUN |
| test-26 | `native/modules/markdownview` | NOT_RUN |
| test-27 | `native/modules/sourceview` | NOT_RUN |
| test-28 | `native/ui/editor` | NOT_RUN |

## JSONL 身份计数与目录差异

revision-01 审计器结果为 `FAIL_OR_INCOMPLETE`，`stream_set_complete=false`。预期集合是 1,999 个顶层身份 + 3,541 个子身份，共 5,540；实际观测身份数为 0，未观察到额外身份。JSONL 终态计数为 PASS 0、FAIL 0、SKIP 0；5,540 个预期身份均没有可审计的 run/终态事件，按身份结果记为 NOT_RUN。命令级的 `test-01` exit -15 单独保留，不替代 JSONL 终态计数。

差异和审计错误逐项保存在 `audit/mechanical-check.json`、`audit/full-depth-ledger.jsonl` 与 `identity-results.json`。机械审计共 5,603 项：命令流集合差异 1（缺 `test-02` 至 `test-28`）、空/截断流 1（`test-01` 的 0 字节流）、预期身份 run/终态缺失 5,540、包起止/终态不匹配 28、A9 PASS 缺失 33。A8 九行因流不完整均标 `FAIL_OR_INCOMPLETE`，不能记作 `ZERO_EVENTS`。

### A9：33 个必需顶层身份

以下均无 JSONL 事件，`run=0 / pass=0 / fail=0 / skip=0`；机械检查为 `FAIL_OR_MISSING`，实际执行状态是 NOT_RUN，而非产品断言 FAIL。

| 身份 | 结果 |
|---|---|
| `levnote.local/native/app::TestA9AssetCallbackReentryCannotWriteSuccessor` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetCanceledRunningWorkRetainsReservation` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetCleanupFailureRecordsActualOrphan` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetNotificationAndCompletionAreExactlyOnce` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetRetiredReportCannotReachSuccessor` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetStageShortWriteCloseAndVerificationFailures` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetTransactionCommitsOneUndoableReference` | NOT_RUN |
| `levnote.local/native/app::TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportResourceOutputAndWarningBudgetBoundaries` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportStrictRefusesResourceAndMermaidFailures` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ExportTwoPassUsesOneImmutableSnapshot` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionAggregateReservations` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ImageAdmissionFormatAndBudgetBoundaries` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ImageReferencePathRepresentationRefusesAmbiguity` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9ImageReferenceRoundTripExactBytesAndRanges` | NOT_RUN |
| `levnote.local/native/formats/markdown::TestA9MermaidContractCancellationRejectsLateArtifact` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceCancellationDoesNotCancelSuccessor` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceCompletionRetirementAndDuplicateDelivery` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceReadSuccessIsNotDocumentEdit` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | NOT_RUN |
| `levnote.local/native/modules/markdownview::TestA9ResourceRequestRequiresCurrentMountedOwner` | NOT_RUN |

### A8：九个禁运行身份

每行均为观测事件数 0，但 `stream_set_complete=false`，所以只能报告 `FAIL_OR_INCOMPLETE`，不能声称完整流证明了零事件。

| 身份 | 事件 | 审计结果 |
|---|---:|---|
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | FAIL_OR_INCOMPLETE |

## 失败原件与主要证据

- `commands/test-01/command.json`、`invocation.json`、`wait.json`、`exit.json`、`command-result.json`：冻结命令、实际启动、wait 与 exit -15。
- `commands/test-01/stdout.raw`、`stderr.raw`、`test.jsonl`：原始输出；各 0 字节。
- `process-scans.jsonl`：第 53 次扫描记录了误判的 Go 子进程及其 PPID/PGRP；`commands/test-01/process-start.json` 保存当时的命令组视图。
- `audit/mechanical-check.json`、`audit/a9-33-check.jsonl`、`audit/a8-nine-check.jsonl`、`audit/full-depth-ledger.jsonl`：revision-01 对不完整执行集的原始核验结果。
- `input-before.json`、`input-after.json`、`commands/test-01/input-before.json`、`commands/test-01/input-after.json`：冻结输入守卫；全匹配。
- `lock-proof.json`、`slot-release-receipt.json`、`cleanup.json`、`process-final.json`：唯一槽取得/释放、进程清理与最终扫描收据。
- `artifact-manifest.json`：锁仍持有时对运行产物的封存清单；42 个清单条目复核无摘要或长度差异。`artifact-manifest-final.json` 附加锁释放证明。

阶段身份登记仅限本次 test 执行；冻结状态中的 A9 `NOT_REGISTERED / NOT_RUN` 原件未更改。需要新一代运行前，先由独立复审审查这次监督器 PID/PGRP 映射问题，并按控制流程另行授权新的运行代；本报告不授权重跑，也不进入 vet/build。
