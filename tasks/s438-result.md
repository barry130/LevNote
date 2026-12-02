# S438 · A9 基础片 test 阶段重跑结果

**结论：** 在 `test-01` 真实失败后按停跑规则结束。本次只启动 28 条冻结 test 命令中的第 1 条；其 JSONL 显示 `native/app` 的编译失败，尚无任何 Go `Test` 身份运行。`test-02` 至 `test-28` 均 `NOT_RUN`。修订审计器退出 1，执行集不完整；A9 未通过，A8 九名没有完整流零事件证明。没有重试、没有改源码、没有运行 vet/build。

报告保存在项目 `tasks/`，供预先具名的 X148（续审 X148h）独立复核；goals 任务目录不可写。此文记录执行结果，不替代 X148h 复审。

## 开工守卫与执行来源

- 独立开工回读时间：`2026-11-30T08:34:14.749998Z`。冻结交付、revision-01 合同及 S437 交付 pins 共 **201 项**逐件核对匹配；冻结输入清单 SHA-256 `ba5855502209c0131de0e91b85dd1e46a1bab044889395ddf1c818117a9b3edf`，声明 17,105 文件。
- 冻结输入在锁内启动前完整校验通过：**17,105 文件、1,838 目录、267,809,094 B，34 件原证据，errors=0**。test-01 前后及最终全量守卫均 `match=true`；末次同为 17,105 文件／1,838 目录、零差异。
- S437 守卫源码 pin 匹配：48,265 B，SHA-256 `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`。S433 冻结及 S434 revision-01 计划／审计器 pins 均匹配；X148d 冻结预检 `PREFLIGHT_PASS`，X148g 重跑复审 `PASS`。
- `/proc` 可读命名空间的开工扫描无可见 Go 进程、无扫描错误；unique slot `/tmp/levnote-native-go.slot.lock` 由运行器以非阻塞独占 flock 取得，独立同设备／inode 竞争者得到 `EAGAIN`（errno 11）。slot 持有至最终守卫、原始输出 fsync 与封存；释放后竞争者成功复取。可见执行命名空间内未发现其他 Go 执行线；输入前后守卫未见冻结源漂移。
- 测试前一次手工锁自检把竞争者断言方向写反（要求竞争者在锁被持有时取得锁），因此该预检立即失败并在运行器启动前退出；没有创建运行目录或启动 Go。纠正断言后，空槽复取与持锁竞争拒绝均通过；随后 S437 自身也留下相同 inode 的 `EAGAIN` 证明。
- 运行器：S437 源码，经唯一入口执行冻结计划的 `bash .localtools/native-go.sh test ...`；全程仅 test 阶段。新目录 `runs/test-s437-01/`，创建 `2026-11-30T08:36:23.039375+00:00`；旧 `runs/test-01/` 未续用。28 条顺序从 `test-01` 开始，`-json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -shuffle=off`，无 `-failfast`。完整唯一 argv 与逐包选择式保存在每包 `commands/<id>/command.json`。
- 运行器收据的遗留字段仍写 `run_id=S435b`、旧 reviewer 标签；实际执行目录为 `test-s437-01`，本次执行席位为 S438，放行依据为 X148g。未修改运行器或其原始收据。审阅时请将该兼容元数据与本报告及实际路径一并核对。

## 逐包结果（28 条冻结命令）

| 命令 | 包 | 执行状态 | 包级 JSONL 终态 | Test 身份 run/pass/fail/skip | 说明 |
|---|---|---|---|---:|---|
| test-01 | `app` | **FAIL**, exit=1 | start=1, fail=1 | 0/0/0/0 | 依赖 `formats/markdown` 编译失败；测试主体未启动 |
| test-02 | `cmd/levnote` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-03 | `cmd/levnote-drawio-svg` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-04 | `cmd/levnote-markdown-export` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-05 | `cmd/levnote-mindmap-preview` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-06 | `cmd/levnote-mindmap-svg` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-07 | `core/document` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-08 | `core/enginecatalog` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-09 | `core/engineipc` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-10 | `core/engineruntime` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-11 | `core/enginescene` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-12 | `core/i18n` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-13 | `core/plugins` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-14 | `core/search` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-15 | `core/session` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-16 | `core/text` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-17 | `formats/code` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-18 | `formats/drawio` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-19 | `formats/markdown` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-20 | `formats/mindmap` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-21 | `formats/raster` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-22 | `formats/sourceoutline` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-23 | `modules` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-24 | `modules/graphview` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-25 | `modules/imageview` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-26 | `modules/markdownview` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-27 | `modules/sourceview` | **NOT_RUN** | — | — | 按真实失败停跑 |
| test-28 | `ui/editor` | **NOT_RUN** | — | — | 按真实失败停跑 |

按 JSONL 逐事件计数：共 **11 行**，11/11 行可解析；Action 计数 `{"build-fail": 1, "build-output": 7, "fail": 1, "output": 1, "start": 1}`。`Test` 字段的 run/pass/fail/skip 总数为 **0/0/0/0**。`Package` 字段包级 start/pass/fail/skip 为 **1/0/1/0**；依赖编译事件另有 `build-fail=1`。这区分了一个包级失败与零个测试身份终态，没有把命令退出码当作测试数。

## 首个失败与执行集差异

test-01 的 Go JSONL 在测试包启动前报告 `levnote.local/native/formats/markdown` 编译失败：

- `formats/markdown/export.go:782:67: cannot use min(int64(HTMLMaxMemory), request.memoryLimit) (value of type int) as int64 value in argument to request.ReserveChild`
- `formats/markdown/export.go:782:71: cannot use int64(HTMLMaxMemory) (constant 134217728 of type int64) as int value in argument to min`
- `formats/markdown/export.go:782:93: cannot use request.memoryLimit (variable of type int64) as int value in argument to min`
- `formats/markdown/export.go:1147:67: cannot use min(int64(HTMLMaxMemory), request.memoryLimit) (value of type int) as int64 value in argument to request.ReserveChild`
- `formats/markdown/export.go:1147:71: cannot use int64(HTMLMaxMemory) (constant 134217728 of type int64) as int value in argument to min`
- `formats/markdown/export.go:1147:93: cannot use request.memoryLimit (variable of type int64) as int value in argument to min`

随后 app 包有一个 `start` 与一个包级 `fail` 终态，`FailedBuild=levnote.local/native/formats/markdown`；无 `Test` 字段事件。命令 wait 完成、exit=1、未超时、进程组已清空，stderr 为空。启动前后冻结输入均匹配。

- 命令执行集：计划 28，观察到 1，额外 0；缺少 `27` 个命令流。缺失命令 ID 为 `test-02` 至 `test-28`，其包名及 `NOT_RUN` 状态已在上表逐项列出。机械审计 `stream_set_complete=false`，状态 `FAIL_OR_INCOMPLETE`，共 5,626 个错误：5,540 个身份终态缺失、33 个 A9 PASS 缺失、28 个包终态不匹配、8 个 build 事件格式／生命周期错误及 1 个命令流集合差异。
- 全深度身份集：预期 **1,999 顶层 + 3,541 子身份 = 5,540**。审计账本逐名列出 5,540 行；实测身份事件 0，**缺失 5,540、额外 0**。所有逐名缺失 key、`expected=true` 与空 actions / 空 references 在 [`audit/full-depth-ledger.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/full-depth-ledger.jsonl)（5,540 行，SHA-256 `5aed94deace82f2990dca8d46b3ebacf7a90392b0fa0c3d11fcb9f47b6414a82`）；执行集不完整，不能把它们解释为通过。

审计器同时对唯一实际流中的 Go `build-output` / `build-fail` 事件报告格式／包生命周期错误（7 个 build-output、1 个 build-fail）；原行完整保留在 `commands/test-01/stdout.raw`。这些错误不改变实际包级失败和缺少测试身份事件的事实。

## A9：33 个必需身份逐名结果

每项按原始 JSONL 中同名 `Test` 的 run 与 terminal 事件计数。本次全部为 **0/0/0/0**；审计状态 `FAIL_OR_MISSING` 表示没有观察到身份事件，不代表该测试断言运行后失败。

| A9 顶层身份 | 包 | run/pass/fail/skip | 审计结果 |
|---|---|---:|---|
| `TestA9AssetCallbackReentryCannotWriteSuccessor` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetCanceledRunningWorkRetainsReservation` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetCleanupFailureRecordsActualOrphan` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetNotificationAndCompletionAreExactlyOnce` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetRetiredReportCannotReachSuccessor` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetStageShortWriteCloseAndVerificationFailures` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetTransactionCommitsOneUndoableReference` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | `app` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportResourceOutputAndWarningBudgetBoundaries` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportStrictRefusesResourceAndMermaidFailures` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ExportTwoPassUsesOneImmutableSnapshot` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ImageAdmissionAggregateReservations` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ImageAdmissionFormatAndBudgetBoundaries` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ImageReferencePathRepresentationRefusesAmbiguity` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ImageReferenceRoundTripExactBytesAndRanges` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9MermaidContractCancellationRejectsLateArtifact` | `formats/markdown` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceCancellationDoesNotCancelSuccessor` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceCompletionRetirementAndDuplicateDelivery` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceFailureDisclosurePreservesSourceAndHistory` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceReadSuccessIsNotDocumentEdit` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceRequestRejectsBufferStampAndSelectionABA` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |
| `TestA9ResourceRequestRequiresCurrentMountedOwner` | `modules/markdownview` | 0/0/0/0 | `FAIL_OR_MISSING` |

审计文件 [`audit/a9-33-check.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/a9-33-check.jsonl) 含 33 行；33 项全部 `FAIL_OR_MISSING`。A9 的 PASS/无 SKIP 条件未满足。

## A8：九名禁运行身份逐行审计

| 禁止身份 | 观测 events/run/terminal | 完整流 | 行结果 |
|---|---:|---:|---|
| `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |
| `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail` | 0/0/0 | `false` | `FAIL_OR_INCOMPLETE` |

[`audit/a8-nine-check.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/a8-nine-check.jsonl) 恰有 9 行。九名在现有流中均未观察到事件，但由于 27 个包流缺失，九行全部是 `FAIL_OR_INCOMPLETE`，**没有任何 `ZERO_EVENTS` 完整流证明**。

## 失败原件索引

| 原件 | 内容 | bytes / SHA-256 |
|---|---|---|
| [`commands/test-01/stdout.raw`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/stdout.raw) | 唯一启动命令的原始 JSONL stdout | 2038 / `0f7f360147f87aff9fd4811bbfabb5d4a80ad8d12bd0c11d89482a3e5c483802` |
| [`commands/test-01/test.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/test.jsonl) | stdout 的审计副本；逐字节相同 | 2038 / `0f7f360147f87aff9fd4811bbfabb5d4a80ad8d12bd0c11d89482a3e5c483802` |
| [`commands/test-01/stderr.raw`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/stderr.raw) | 原始 stderr（空流） | 0 / `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| [`commands/test-01/command.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/command.json) | 冻结命令、完整 regex 白名单与 argv | 102830 / `20c64a55fc54deb08f8e474f364b61f97e554da6468d66a7d031d79a736384e1` |
| [`commands/test-01/command-result.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/command-result.json) | 命令状态、exit/wait、流 hash 与守卫结果 | 2423 / `a61496e7181dd4808141600380385067dd9c00ebea857d49cdea85beef9b0789` |
| [`commands/test-01/wait.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/wait.json) | 真实 wait、超时与进程组清理证明 | 785 / `6440077fe0d7f3803951f2aba51b94e2752eb64f32d26b83705fba36124f828e` |
| [`commands/test-01/exit.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/commands/test-01/exit.json) | 原始命令退出收据 | 90 / `e019926bdcc2371d9166f74a2c43f4716e6c3ec9c8a0577e4509f88563c1925c` |
| [`audit/mechanical-check.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/mechanical-check.json) | revision-01 机械审计结果及差异 | 1119600 / `e6d0d60638ea9138c4c5aa9aa345d2baf36c4c822ffefb4213eff9f106b44fb4` |
| [`audit/a9-33-check.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/a9-33-check.jsonl) | A9 33 行审计 | 6319 / `4d0e00cb4c5f8a20e512f6862816f921943677d34aeb75e130f165fd973daf61` |
| [`audit/a8-nine-check.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/a8-nine-check.jsonl) | A8 九行审计 | 1922 / `8a141d3344705747a2c8d630762ec9e998fd91662ad1cefbb664874484c65611` |
| [`audit/full-depth-ledger.jsonl`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/audit/full-depth-ledger.jsonl) | 5,540 个身份逐名账本 | 855583 / `5aed94deace82f2990dca8d46b3ebacf7a90392b0fa0c3d11fcb9f47b6414a82` |
| [`run-final.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/run-final.json) | S437 阶段最终状态 | 2844 / `8e564f27e4d65cf00cb2e77fcbd472f8b0a2d614a7438a2ccf8ec44ed9689f68` |
| [`command-status.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/command-status.json) | 28 条命令状态 | 3888 / `6c993e1c3f00dee7e9946cba71e95a7cc71a1ca3814cd506d024298eea61c73c` |
| [`artifact-manifest.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/artifact-manifest.json) | 运行目录封存清单 | 18350 / `9a9e69d7ba3627746fac540f84207dba78d5306599ecd78d4492efe4587ab75c` |
| [`artifact-manifest-final.json`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/artifact-manifest-final.json) | 释放 slot 后的最终清单与收据 pin | 1143 / `0aaa2a8d0fb877a407a11082489772726e99f3d22b80a51439969b8d7a2b0bf7` |

原始 stdout 共 2038 B，SHA-256 `0f7f360147f87aff9fd4811bbfabb5d4a80ad8d12bd0c11d89482a3e5c483802`；`test.jsonl` 同为 2038 B 且 SHA 相同。stderr 为 0 B，SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。审计器自身 stdout：[`auditor.stdout.raw`](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01/auditor.stdout.raw) `79` B，报告 `FAIL_OR_INCOMPLETE`, 5,626 errors；auditor wait exit=1。

封存摘要：`artifact-manifest.json` 42 件、无 pin 错误，SHA-256 `9a9e69d7ba3627746fac540f84207dba78d5306599ecd78d4492efe4587ab75c`；释放后收据清单 `artifact-manifest-final.json` SHA-256 `0aaa2a8d0fb877a407a11082489772726e99f3d22b80a51439969b8d7a2b0bf7`。lock-release receipt 确认 `lock_released=true`、释放后独立竞争者成功；末次 `/proc` 为 0 个 Go 相关进程、0 个扫描错误。

**阶段边界：test 以真实失败结束。vet 与 build 均保持 `NOT_RUN`，不得从本结果推定其状态或产品接受。本次未修改源码；`native/formats/markdown/export.go` 在 S433 初始 Git 状态中已标记为修改文件，且本次冻结前后守卫确认其冻结内容和元数据未变。**
