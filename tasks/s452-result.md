# S452 · Freeze-05 test 阶段结果

**PRELAUNCH_REPORT_BINDING_STOP：test 未启动。** 执行者：星驰 / S452。冻结代：`S445-A9-Base-Freeze-05`。结果独立复审者预先具名 **X148，续审 X148p（PENDING）**。本报告不是测试通过、产品验收或后续阶段放行。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 的 `ST_RDONLY=true`、`W_OK=false`，且在允许写域外；故报告保存为项目 `tasks/s452-result.md`。

## 开工守卫与授权来源

已按用户本轮明确指派，仅准备 test 阶段；controller 记为 Bodhi，executor 记为星驰 / S452。具名授权回执来源为本轮用户指令及同文 `s452-brief.txt`，另存 SHA 钉存。用户声明的并行会话仅只读/账本，不写产品树、不占 Go 槽；本执行者未修改产品树。因入口拒绝，产品阶段没有开工时点，不宣称实际阶段已持锁运行。

全量回读 UTC：2026-11-30T12:24:15.350096+00:00 至 12:24:34.908357+00:00。八字段（bytes/SHA-256/device/inode/mode/nlink/mtime_ns/ctime_ns）全部匹配。

| Pin 集 | 检查 | 匹配 | 不符 |
|---|---:|---:|---:|
| frozen-inputs | 17291 | 17291 | 0 |
| preparation-inputs | 47 | 47 | 0 |
| consumed-inputs | 23 | 23 | 0 |
| contract-pins | 39 | 39 | 0 |
| artifact-manifest | 47 | 47 | 0 |
| delivery-pins | 48 | 48 | 0 |
| external-tools | 3 | 3 | 0 |
| finalization-record | 41 | 41 | 0 |
| 合计 | 17,539 | 17,539 | 0 |

持续守卫输入 17,291 件 / 368,064,824 B；1,838 份目录记录及路径成员集完全相同。另以原 revision-01 `verify()` 重新核验 17,291 项输入与 34 份原始证据，全部匹配；S437 原件的 pin/平台身份检查通过。冻结 launcher、计划、审计器、守卫均未修改。

`flock /tmp/levnote-native-go.slot.lock` 排他非阻塞获取成功，路径与 fd device/inode 相同（88 / 1843）；同一锁持有时原 S437 `/proc` 扫描 Go 相关进程 0、扫描失败 0，观察完释放。未以此替代实际阶段持锁。详见 `tasks/s452-evidence/slot-observation.json`、`process-preflight.json`、`full-pin-summary.json`、`revision-01-full-input-guard.json`。

## 启动拒绝与原件

`tasks/x148o-result.md` 与 goals 的 X148o 原文逐字一致。按任务要求将它逐字复制到证据域 `preflight/x148o-result.md`，没有增写复审编号或代号；`preflight/report-pins.json` 钉存原文 bytes/SHA 及本代 manifest/plan/delivery。另写 `preflight/s452-test-authorization.json` 并以独立 SHA 传入冻结 launcher。

实际只调用一次冻结 `s445-launch-test.py`，退出码 **1**。它完成报告回执 SHA/字段、报告路径/bytes/SHA 检查后，在 **第 56 行**抛出：

```text
ValueError: report must explicitly approve this generation
```

归档原文包含 `PREFLIGHT_PASS`，但正文不包含精确字面量 `X148o`、`S445-A9-Base-Freeze-05`，不满足第 55 行内容门。其路径中出现 `x148o` 不等于正文包含大小写敏感的 `X148o`。manifest/plan/delivery 的回执内容核对及具名授权检查在此门之后，因此**具名授权回执已准备且已钉存，但入口未到达该检查，不能声称通过授权门**。

`runs/` 和计划绑定的 `runs/test-s445-01` 均未创建；S437 main 未进入；Go 调用 0。未重试、未换目录、未改报告或冻结控制、未跳过入口；vet/build 全部 NOT_RUN。已请求 X148 对缺失绑定字段提供正式补充确认，不能由执行者代写审核结论。

| 原件 | 用途 |
|---|---|
| `tasks/s452-evidence/launcher-invocation.json` | 实际完整 argv、cwd 与缺失字段观察 |
| `tasks/s452-evidence/launcher.stderr.raw` | 原始完整 traceback，512 B |
| `tasks/s452-evidence/launcher.stdout.raw` | 原始 stdout，0 B |
| `tasks/s452-evidence/launcher-wait.json` | exit=1、运行路径未创建及 stdout/stderr pins |
| `tasks/s452-evidence/review-report-content-gate.json` | 项目/goals 原件 pin、逐字相等、三项字面量结果 |
| `tasks/s452-evidence/launch-binding.json` | 报告归档、SHA 回执与具名授权 pins |

本次为入口证据绑定失败，**不是 Go 测试失败**，没有测试失败原始 JSONL 可列。

## 逐包结果

计数只按原始 JSONL 终态；当前实际 JSONL 流数为 0，pass/fail/skip 均为 0。未运行不计作失败或跳过；launcher 退出码 1 不计作一条测试失败。冻结命令的全部 argv 保留在原计划，未另行生成或改变筛选。

| 命令 | 包（省略 levnote.local/native/） | 预期顶层 | 预期子例 | PASS | FAIL | SKIP | exit | 状态 |
|---|---|---:|---:|---:|---:|---:|---|---|
| test-01 | app | 718 | 932 | 0 | 0 | 0 | — | NOT_RUN |
| test-02 | cmd/levnote | 0 | 0 | 0 | 0 | 0 | — | NOT_RUN |
| test-03 | cmd/levnote-drawio-svg | 11 | 8 | 0 | 0 | 0 | — | NOT_RUN |
| test-04 | cmd/levnote-markdown-export | 7 | 5 | 0 | 0 | 0 | — | NOT_RUN |
| test-05 | cmd/levnote-mindmap-preview | 14 | 38 | 0 | 0 | 0 | — | NOT_RUN |
| test-06 | cmd/levnote-mindmap-svg | 9 | 0 | 0 | 0 | 0 | — | NOT_RUN |
| test-07 | core/document | 75 | 47 | 0 | 0 | 0 | — | NOT_RUN |
| test-08 | core/enginecatalog | 2 | 0 | 0 | 0 | 0 | — | NOT_RUN |
| test-09 | core/engineipc | 17 | 86 | 0 | 0 | 0 | — | NOT_RUN |
| test-10 | core/engineruntime | 0 | 0 | 0 | 0 | 0 | — | NOT_RUN |
| test-11 | core/enginescene | 12 | 85 | 0 | 0 | 0 | — | NOT_RUN |
| test-12 | core/i18n | 12 | 73 | 0 | 0 | 0 | — | NOT_RUN |
| test-13 | core/plugins | 47 | 107 | 0 | 0 | 0 | — | NOT_RUN |
| test-14 | core/search | 25 | 14 | 0 | 0 | 0 | — | NOT_RUN |
| test-15 | core/session | 38 | 46 | 0 | 0 | 0 | — | NOT_RUN |
| test-16 | core/text | 96 | 241 | 0 | 0 | 0 | — | NOT_RUN |
| test-17 | formats/code | 46 | 148 | 0 | 0 | 0 | — | NOT_RUN |
| test-18 | formats/drawio | 67 | 152 | 0 | 0 | 0 | — | NOT_RUN |
| test-19 | formats/markdown | 97 | 237 | 0 | 0 | 0 | — | NOT_RUN |
| test-20 | formats/mindmap | 45 | 14 | 0 | 0 | 0 | — | NOT_RUN |
| test-21 | formats/raster | 24 | 71 | 0 | 0 | 0 | — | NOT_RUN |
| test-22 | formats/sourceoutline | 9 | 6 | 0 | 0 | 0 | — | NOT_RUN |
| test-23 | modules | 8 | 4 | 0 | 0 | 0 | — | NOT_RUN |
| test-24 | modules/graphview | 206 | 386 | 0 | 0 | 0 | — | NOT_RUN |
| test-25 | modules/imageview | 18 | 6 | 0 | 0 | 0 | — | NOT_RUN |
| test-26 | modules/markdownview | 212 | 468 | 0 | 0 | 0 | — | NOT_RUN |
| test-27 | modules/sourceview | 6 | 8 | 0 | 0 | 0 | — | NOT_RUN |
| test-28 | ui/editor | 178 | 359 | 0 | 0 | 0 | — | NOT_RUN |
| 总计 | 28 包 | 1,999 | 3,541 | 0 | 0 | 0 | — | 28 NOT_RUN |

## A9 33 身份逐名终态

表内包名使用 `app` / `formats/markdown` / `modules/markdownview` 简写，完整键见 `tasks/s452-evidence/a9-status.json`。没有注册或终态事件。

| 包 | 顶层身份 | run | pass | fail | skip | 终态 / 状态 |
|---|---|---:|---:|---:|---:|---|
| app | `TestA9AssetCallbackReentryCannotWriteSuccessor` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetCanceledRunningWorkRetainsReservation` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetCleanupFailureRecordsActualOrphan` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetNotificationAndCompletionAreExactlyOnce` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetRetiredReportCannotReachSuccessor` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetStageShortWriteCloseAndVerificationFailures` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetTransactionCommitsOneUndoableReference` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| app | `TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportResourceOutputAndWarningBudgetBoundaries` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportStrictRefusesResourceAndMermaidFailures` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ExportTwoPassUsesOneImmutableSnapshot` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ImageAdmissionAggregateReservations` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ImageAdmissionFormatAndBudgetBoundaries` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ImageReferencePathRepresentationRefusesAmbiguity` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9ImageReferenceRoundTripExactBytesAndRanges` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| formats/markdown | `TestA9MermaidContractCancellationRejectsLateArtifact` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceCancellationDoesNotCancelSuccessor` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceCompletionRetirementAndDuplicateDelivery` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceReadSuccessIsNotDocumentEdit` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |
| modules/markdownview | `TestA9ResourceRequestRequiresCurrentMountedOwner` | 0 | 0 | 0 | 0 | 无 / NOT_REGISTERED · NOT_RUN |

## revision-01 审计与 A8 九行

已调用原 revision-01 加固审计器，对真实执行映射 `{}` 进行离线审计；未生成模拟测试事件。审计器 SHA-256 `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4`；exit=1，`FAIL_OR_INCOMPLETE`，`stream_set_complete=false`，机械错误 5,602 条。分解：1 条命令流集合不全 + 5,540 条身份 run/终态缺失 + 28 条包终态缺失 + 33 条 A9 必须 PASS 缺失。它们均由未启动引起，不是 5,602 个测试失败。

下表零事件仅是空执行集的观察，**九行均不构成完整流上的零事件证明**。审计器正确地没有输出任何 `ZERO_EVENTS`。

| 包 | A8 身份 | events | run | terminal | 完整流 | 审计结果 |
|---|---|---:|---:|---:|---|---|
| app | `TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| app | `TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| app | `TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusReadyLoadedLabel` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| modules/graphview | `TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |

原件：`tasks/s452-evidence/auditor-invocation.json`、`auditor.stdout.raw`、`auditor.stderr.raw`、`auditor-wait.json`，以及 `audit-not-run/mechanical-check.json`、`a9-33-check.jsonl`、`a8-nine-check.jsonl`、`full-depth-ledger.jsonl`。审计器历史 pending 字符串不替代本阶段 X148p 的具名复审。

## 执行集差异清单

预期 5,540 身份，实际出现 0；缺失 **5,540**、多余 **0**、豁免 **0**。每个完整身份逐名列于 `tasks/s452-evidence/missing-identities.jsonl` 及 `execution-set-differences.json`；每行原因均为 `LAUNCHER_REPORT_BINDING_REJECTED_BEFORE_GO`，不是一份空差异清单。全部状态都是 NOT_RUN，不存在已执行 PASS。

下一步需 controller/X148 正式解决报告与冻结入口之间的绑定不满足问题；当前授权覆盖 test，不能用修改冻结入口、执行者增写复审原文或绕门方式继续。是否重新绑定及再次启动应由该问题的正式处置决定，本执行者未重试。
