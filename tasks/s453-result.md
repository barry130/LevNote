# S453 · Freeze-05 test 阶段结果

执行者：星驰 / S453，续 S452。冻结代：`S445-A9-Base-Freeze-05`。独立复审者：**X148 / X148q，PENDING**。

**阶段结果：`AUDIT_FAILED`；冻结 launcher exit=1。** test-01 exited 1。本报告为执行和机械审计结果，不构成独立复审、产品验收或 vet/build 放行。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 实测 `ST_RDONLY=true`、`W_OK=false`，且在允许写域外；故报告保存于项目 `tasks/s453-result.md`。

## 归档组装与补充 pin 出入

已先通读 `tasks/x148p-result.md` 全文及 X148p §3 指令；补充按交付文本原字节使用。原归档报告和旧 report-pins 以改名方式保留，分别为 `preflight/x148o-original-report.md`、`preflight/report-pins.s452-original.json`；项目和 goals 的原报告未改动。冻结入口要求的 `preflight/x148o-result.md` 现为组合归档，`preflight/report-pins.json` 已绑定组合件。

| 对象 | bytes | SHA-256 |
|---|---:|---|
| 原报告 | 3075 | `2de64454be0fd2d08ee485d1bc45d6303f924a17fd7e704ab90620e5d1011e3b` |
| 补充原文 | 1909 | `9fcdba3e07c5d24e2ce98ba409779a3f58d6a8a9455ff6745a68fa205e54fb77` |
| 组合归档 | 5047 | `79ca8c5b9e0dc81ca1fbed2830e97219cfeca3456c6f6590db71adc9af4640a7` |
| 旧绑定原件 | 636 | `19476e173968439a12771db65c284f70cb3cd8d94698a0bfe6836ef8589a902a` |
| 更新后绑定 | 1872 | `8061d52c420697271899af83c5e1e9e3166e71f57c0f05cb8355022b40a99233` |

组合顺序为原报告 3,075 B + LF + 字面分隔行 `----- X148o ORIGINAL REPORT / X148p SUPPLEMENT BOUNDARY -----` + LF + 补充全文。原报告没有末尾 LF，因此两侧换行均属于额外边界（共 63 B），未改动原报告。已自验原报告前缀逐字节相等、补充与交付原件逐字节相等，组合件同时含 `X148o`、`PREFLIGHT_PASS`、`S445-A9-Base-Freeze-05`；交付时再次回读通过。

**单列 pin 出入，待 X148q 裁定：** X148p 报告声称补充独立 pin 为 **4,245 B / `c0c7867ac240c6c7e8afe370b7f4bc4740a949d4a6c3b8a9fe10b0cf44fcbd5a`**；实际交付文本为 **1,909 B / `9fcdba3e07c5d24e2ce98ba409779a3f58d6a8a9455ff6745a68fa205e54fb77`**。本执行按用户明确授权采用实测交付值，未为凑 pin 更改正文，未自行裁定报告声称 pin 的来源。

组装与逐项回读证据：[archive-assembly.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/archive-assembly.json)、[archive-before.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/archive-before.json)、[launch-binding.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/launch-binding.json)。

## 开工守卫与执行边界

授权来源为本轮用户指令及 goals `s453-brief.txt`，延续 S452 brief 中其他会话只读/账本、不写产品树、不占 Go 槽的声明。开工时本执行者无产品写线，仅执行 test；controller Bodhi，executor 星驰 / S453，结果复审 X148 / X148q。无源码、测试源码或冻结 launcher/审计器/守卫改动；预检归档绑定更新是本轮明确授权的唯一旧路径更新。

全量回读：2026-11-30T12:44:13.483823+00:00 至 2026-11-30T12:44:33.922916+00:00。八字段 bytes/SHA-256/device/inode/mode/nlink/mtime_ns/ctime_ns 全对。

| Pin 集 | 检查 | 通过 | 不符 |
|---|---:|---:|---:|
| frozen-inputs | 17291 | 17291 | 0 |
| preparation-inputs | 47 | 47 | 0 |
| consumed-inputs | 23 | 23 | 0 |
| contract-pins | 39 | 39 | 0 |
| artifact-manifest | 47 | 47 | 0 |
| delivery-pins | 48 | 48 | 0 |
| external-tools | 3 | 3 | 0 |
| finalization-record | 41 | 41 | 0 |

合计 **17539 次比对，0 不符**；17,291 件冻结输入、1,838 份目录记录及路径成员集相同；原 revision-01 verify() 的冻结输入及 34 份原始证据也匹配。开工观察取得 `flock /tmp/levnote-native-go.slot.lock`，fd/path 身份一致，/proc 扫描其他 Go 进程 0、失败 0；观察后释放。正式 S437 独立重取排他锁并取得争用拒绝证明，持锁覆盖执行、最终守卫、清理、原始输出封存；最后释放记录见 [slot-release-receipt.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/slot-release-receipt.json)。

冻结 launcher 仅调用一次；全新 `runs/test-s445-01` 从 test-01 启动，逐包按原计划顺序。命令唯一入口 `bash .localtools/native-go.sh test`，全部保留 `-json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -shuffle=off`，无 `-failfast`。已启动命令 argv 与冻结计划逐字核对；未运行 Go list 或独立枚举命令。遇真实失败按原停跑规则在当前包退出后停止，无同代重试、无跳序、无源码修正，**vet/build 均 NOT_RUN**。

S437 原件中的 S435b/S433/X148d/X148e 等标签保留为历史兼容元数据；实际本次执行身份、代号、复审及授权由 S445 launcher、S453 独立绑定回执和本报告给出，没有改写冻结控制原文。

## 逐包结果与 JSONL 终态计数

| 命令 | 包（省略 levnote.local/native/） | 预期顶层 | 预期子例 | PASS | FAIL | SKIP | exit | 状态 |
|---|---|---:|---:|---:|---:|---:|---|---|
| test-01 | app | 718 | 932 | 513 | 3 | 14 | 1 | FAIL |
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

| JSONL Test 终态范围 | PASS | FAIL | SKIP | 合计 |
|---|---:|---:|---:|---:|
| 顶层 | 249 | 3 | 14 | 266 |
| 子例（全部层级） | 264 | 0 | 0 | 264 |
| 合计 | 513 | 3 | 14 | 530 |

以上按每个真实 JSONL `Test` 终态事件逐项计数；包级终态单列在 [terminal-counts.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/terminal-counts.json)，不计入测试数。未启动命令不冒充 SKIP；命令退出码、launcher exit、审计错误数均不充当测试 FAIL 数。

已启动但未取得 Test 终态（不计作额外 FAIL）：`levnote.local/native/app::TestA9AssetRetiredReportCannotReachSuccessor`。其完整动作及原流行号另列于 execution-set-differences.json 的 started_without_terminal。

## A9 33 个顶层身份逐名终态

| 身份（完整 package::Test） | run | PASS | FAIL | SKIP | 原审计结论 |
|---|---:|---:|---:|---:|---|
| `levnote.local/native/app::TestA9AssetCallbackReentryCannotWriteSuccessor` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCanceledRunningWorkRetainsReservation` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCleanupFailureRecordsActualOrphan` | 1 | 0 | 1 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetNotificationAndCompletionAreExactlyOnce` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetRetiredReportCannotReachSuccessor` | 1 | 0 | 0 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetStageShortWriteCloseAndVerificationFailures` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | 1 | 0 | 1 | 0 | FAIL_OR_MISSING |
| `levnote.local/native/app::TestA9AssetTransactionCommitsOneUndoableReference` | 1 | 1 | 0 | 0 | MATCH |
| `levnote.local/native/app::TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | 1 | 1 | 0 | 0 | MATCH |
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

原审计引用精确到 command_id/JSONL 行号：[a9-33-check.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/audit/a9-33-check.jsonl)。缺失项没有终态，不冒充 FAIL 或 SKIP。

## A8 九行审计

| 身份 | 观察到事件数 | run | terminal | stream_set_complete | 原审计结论 |
|---|---:|---:|---:|---|---|
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0 | 0 | 0 | false | FAIL_OR_INCOMPLETE |

A8 只有完整执行流及其他全部检查成功后才可声明 ZERO_EVENTS；当前严格采用 revision-01 原始结论。观察到零事件与完整流零事件证明分开表述。原件：[a8-nine-check.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/audit/a8-nine-check.jsonl)。

## 执行集差异与机械审计

revision-01 原审计器 exit=1；status=`FAIL_OR_INCOMPLETE`，stream_set_complete=false。预期 1,999 顶层 + 3,541 子例 = **5,540 身份**；实际观察 **531**；缺失 **5009**，多余 **0**，冻结来源 skip 豁免缺失 10，未豁免缺失 4999。缺失命令流：test-02, test-03, test-04, test-05, test-06, test-07, test-08, test-09, test-10, test-11, test-12, test-13, test-14, test-15, test-16, test-17, test-18, test-19, test-20, test-21, test-22, test-23, test-24, test-25, test-26, test-27, test-28。

缺失、多余逐名完整清单（不省略）：[execution-set-differences.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/execution-set-differences.json)；逐名动作/引用账本：[full-depth-ledger.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/audit/full-depth-ledger.jsonl)；原审计全部错误：[mechanical-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/audit/mechanical-check.json)。另由本交付器直接重读全部实际 JSONL，逐身份 action 计数与原审计账本完全相同。机械审计错误种类分布：`{"command-stream-set-mismatch": 1, "run-terminal-cardinality": 5000, "test-failure": 3, "package-terminal-mismatch": 28, "A9-required-PASS-missing": 20}`。

## 真实失败原件索引

- `levnote.local/native/app::TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable`，原始终态位于 `commands/test-01/test.jsonl` 第 200 行。
  原始错误：`app_test.go:1385: export did not reach runner`。

- `levnote.local/native/app::TestA9AssetCleanupFailureRecordsActualOrphan`，原始终态位于 `commands/test-01/test.jsonl` 第 2165 行。
  原始错误：`markdown_image_reference_app_test.go:877: orphan diagnostic lost its full path or bounded cause identity: {Schema:1 Code:verification-failed Stage:postpublish Policy:A9-S1-R1-P2 Operation: Path:/home/hatch/workspace/projects/LevNote/.localtools/linux-cache/tmp/TestA9AssetCleanupFailureRecordsActualOrphan182885758/001/字%20.assets/image-20261126T000000000Z-0f101112131415161718191a1b1c1d1e.png BlockID: PageScope: ByteRange:{Start:0 End:0} UTF16Range:{Start:0 End:0} Observed:0 Limit:0 Unit: Publication:published Verification:failed Durability:unconfirmed Cleanup:retained Notification: TextCommitted:false Detail:published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification cause published verification ca`。

- `levnote.local/native/app::TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft`，原始终态位于 `commands/test-01/test.jsonl` 第 2178 行。
  原始错误：`markdown_image_reference_app_test.go:1228: same-View draft+readonly+unsaved priority changed: 资源处理失败：input-not-ready（admission）：资源处理失败 资源处理失败：input-not-ready（admission）：资源处理失败`。

包级超时原文：`panic: test timed out after 5m0s`，test-01 原始 JSONL 第 2213 行；该包级输出不折算成一条 Test FAIL。

每个失败命令的 command/invocation、原始 stdout/stderr、JSONL、wait/exit、command-result 的 bytes/SHA 及失败终态行号均列于 [failure-original-index.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/failure-original-index.json)。原始流未改写；`stdout.raw` 与 `test.jsonl` 由 S437 原件硬链接（或保真复制），保留原件。

最终输入守卫 match=true；已启动子进程已 wait、清理及锁释放详见 [cleanup.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/cleanup.json)、[slot-release-receipt.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/slot-release-receipt.json)；交付回读见 [delivery-readback.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/delivery-readback.json)。**保持 test 失败/不完整状态，X148q 独立复审 PENDING；vet/build 未运行且不放行。**
