# S421 · A9 基础片批次③续接结果

日期：2026-11-29。写域仅限 S381 批次③三文件；复审者仍为 X141。R50 Q3 已读。续接前的三个工作文件均为普通文件、nlink=1；无扩域、无生产 provider 接入。

## 前像与现像

以下“前像”是 S381 批次③要求的前像；括号内另记录本次续接启动时 Bodhi 已核实的中断后像。

| 文件 | 操作 | S381 前像 | 续接启动时 | 本段完成后 |
|---|---|---|---|---|
| `native/app/assets.go` | create-only | absent | 36,214 B · `6ab45b30685fcbb3e5a97423583038eb88b8555ac1eb0df8ac66118f8d44b2c5` | 37,684 B · `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` |
| `native/app/reference.go` | modify | 11,307 B · `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5` | 11,656 B · `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | 11,656 B · `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/app/markdown_image_reference_app_test.go` | modify/append | 7,929 B · `a5cba2e870aebbdfd3cd4f9f0c41e1d60962278bcc542de8c6973c944abbb0ac` | 47,319 B · `0d294a20adaffd608056e45747401e52b7345f5bef017c07aa508a1a01783fa` | 58,599 B · `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` |

三个文件均已逐文件回读；现像仍为普通独立文件，nlink=1。`git diff --check` 返回 0。

## 续接盘点与补完

重启时 assets.go、reference.go 和测试文件已经有实现主体，但不能据此视为完成：O11–O26 已有测试名和大部分路径，发布器/挂载接缝/边界断言仍处于中断后的写入状态。本段保留已有实现，按固定期望补齐缺口：

- `assets.go`：保留注入式 `assetIO`，补齐资产台账 lease 的取消/退休/停止/保留磁盘计费、路径候选、暂存写入、同步、身份与字节读回、精确清理、孤儿诊断、提交收据；补上已有目标为目录时的碰撞重试、父目录替换后的身份拒绝，以及发布后可清理失败的预约释放。没有连接生产 provider。
- `reference.go`：在既有 `editorHostForMount` 中挂接唯一 `SourceMutationError` 纯检查，复用当前 `binding`、mount/owner/attachment/lease 和真实 `InputActionError`；原 `Changed` 链保留。
- `markdown_image_reference_app_test.go`：保留真实 App/Adapter/Buffer/临时文件主体，补充目录碰撞、无操作和完整撤销容量拒绝、source/split/未保存/多选拒绝、后继标签重入、父目录身份 ABA、挂载退休、重复完成释放等断言；共 16 个 O11–O26 顶层测试声明。

## O11–O26 对照

所有身份仍为 **NOT_REGISTERED / NOT_RUN**。下表的“续接前 → 本段补完”描述源码状态，不是运行成绩。

| Oracle | 身份 | 续接前 → 本段补完 |
|---|---|---|
| O11 | `TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | 已有文件碰撞/8 候选主体 → 补同名目录碰撞与只重试 `exists` 语义 |
| O12 | `TestA9AssetStageShortWriteCloseAndVerificationFailures` | 已有故障矩阵 → 补发布后可清理失败的 lease 释放与发布状态保持 |
| O13 | `TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | 已有同字节替换保护 → 补父目录替换身份保护 |
| O14 | `TestA9AssetCleanupFailureRecordsActualOrphan` | 已有 16/64 KiB 台账与完整路径诊断 → 保留并回读确认容量拒绝边界 |
| O15 | `TestA9AssetTransactionCommitsOneUndoableReference` | 已有真实 Patch/Undo/Redo 收据 → 补 no-op 与历史不足的纯拒绝、无文本通知 |
| O16 | `TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | 已有保存失败与资产保留 → 补成功保存独立性断言 |
| O17 | `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | 已有输入/IME/草稿/只读主体 → 补 source、split、未保存、多选拒绝 |
| O18 | `TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | 已有 owner/Buffer/mount/路径/模式/策略 ABA → 补快照、Message/Issues 与 IO 零穿透断言 |
| O19 | `TestA9AssetCallbackReentryCannotWriteSuccessor` | 已有关闭/换 Buffer/同字节替换 → 补打开后继标签且不改后继状态 |
| O20 | `TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | 已有 Changed 重入提交收据 → 补后继完整 Snapshot 保持断言 |
| O21 | `TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | 已有 mounted Changed/consumeSourceChange 链 → 补退休 binding 后无备用 observer 路由 |
| O22 | `TestA9AssetNotificationAndCompletionAreExactlyOnce` | 已有重复 Patch/Changed/Result release → 补取消后重复完成只释放自有 reservation |
| O23 | `TestA9AssetCanceledRunningWorkRetainsReservation` | 已有 deadline/取消/停止/转移账 → 保留并回读 A/B reservation 隔离 |
| O24 | `TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | 已有 pre-Patch/post-save failpoint → 保留 primary/asset/reopen 事实边界 |
| O25 | `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | 已有 PNG/JPEG 临时文件往返 → 保留 BOM、CRLF、字面 `%20`、原字节与 clean reopen |
| O26 | `TestA9AssetRetiredReportCannotReachSuccessor` | 已有原会话 Issues/关停边界 → 保留一次性 retire、路径/原因摘要及 successor Message 隔离 |

## 与批次①②合同衔接

批次①②五个后像未改，当前仍为：

| 文件 | SHA-256 |
|---|---|
| `native/ui/editor/contract.go` | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |

`reference.go` 只消费批次①的 `Host.SourceMutationError`，批次②的 View 生命周期仍通过既有 `BeginResource`/身份 lease 合同消费；资产协调器不注册生产 provider，也没有改动 `contract.go`、格式层或 View 层。

## 未运行与交付边界

本段没有运行 Go、gofmt、test、vet、build 或 worker，没有注册 O11–O26 身份，也没有提交或推送。未宣称编译、测试、Windows、真实二进制粘贴或生产 provider 验收通过。三文件完成后已停写，交 X141 独立复审。

用户指定的 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 经检查为只读；本报告因此保存于项目目录 [`tasks/s421-result.md`](tasks/s421-result.md)。
