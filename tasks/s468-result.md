# S468 · A10-S1 源码先行结果（R61-Q1）

执行者：S468（本地源码工作区）。范围依据 `.localtools/bodhi-continuation/a10a11-firstbatch-20261128/IMPLEMENTATION-PLAN.md` 的 FB02 和 `tasks/s446-a10-refresh-20261130/live-pins.json`。本次仅源码实现及静态自查；52 项身份没有登记，也没有运行。

## 当前前像及与历史基线对照

八个目标在编辑前逐项读取了字节数、SHA-256、类型、mode、device/inode/nlink。三件修改目标的当前前像与 S446 live pin、S328 FB02 pin 均逐字节一致；五件 create-only 目标均不存在，与 S446/S328 缺席状态一致。

| 文件 | 操作 | 当前前像 bytes / SHA-256 | S446 对照 | S328 对照 |
|---|---|---|---|---|
| `native/formats/mindmap/tags.go` | modify | 3162 / `8ed2ede7409e094fab45c70bd445dd6348eb118167689cd5a4338e6e6c554939` | MATCH | MATCH |
| `native/modules/graphview/tags.go` | modify | 14397 / `1fa2987bd57574f3d54d4af90d7fc53f7883fdc08b94dde6384014b0f316c372` | MATCH | MATCH |
| `native/modules/graphview/tags_ui.go` | modify | 7728 / `5f0737ebeb076729738dd5c24064e46fdb789b850ac1614b8830403626ead771` | MATCH | MATCH |
| `native/formats/mindmap/tags_reorder_test.go` | create-only | ABSENT | MATCH_ABSENT | ABSENT |
| `native/modules/graphview/tags_reorder_test.go` | create-only | ABSENT | MATCH_ABSENT | ABSENT |
| `native/modules/graphview/tags_reorder_ui_test.go` | create-only | ABSENT | MATCH_ABSENT | ABSENT |
| `native/app/mindmap_tags_reorder_test.go` | create-only | ABSENT | MATCH_ABSENT | ABSENT |
| `native/cmd/levnote-mindmap-preview/tags_reorder_test.go` | create-only | ABSENT | MATCH_ABSENT | ABSENT |

S446 并非全部只读依赖的最新基线。S328 原始 `contract.go` / `reference.go` pin 分别为 5,877 B / `643fe9e379a99cc1e064acee1f6e7e7101d5f1bfed8d033270c30b803e1d0da6`、11,307 B / `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5`。S455 Freeze-06 和 S460 Freeze-07 都记录其当前后像分别为 13,981 B / `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914`、11,656 B / `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519`；S446 也记录这两个后像，现场只读回读相同。它们是 FB02 外的只读依赖，本次没有写入。

S455 与 S460 报告中的其它已接受更新（S455 的 assets / markdown image 输入，S460 的 markdown image app test / open_documents）均不属于这八个 A10 目标。对本八目标，S446、S328 的差异数为零；本轮没有用过期 S328 pins 覆盖 S446 的当前清单，也没有发现计划外文件已存在。

## 硬链接核查

编辑前检查三个现存目标：均为普通文件，`nlink=1`，故与冻结证据树、`.localtools` 副本及其它路径不存在同 inode 硬链接；不需要替换普通副本。五个新目标当时缺席，之后各自 create-only 新建。新文件落地后也核对为普通文件且 `nlink=1`。冻结树没有被这次写入污染。

## 实现与静态 diff 摘要

| 文件 | 后像 bytes / SHA-256 | diff 摘要 |
|---|---|---|
| `native/formats/mindmap/tags.go` | 4946 / `7bb081dea4043b209605d60d2592ba49a82ee71d3416cccbb9ba4de5baa4ccac` | 新增 `Document.MoveTag`：零基最终 ordinal、先校验、稳定移动整个 Tag、深复制 Raw/Style/Extra、canonical 内容等价时 no-op；沿用 validate/rollback。 |
| `native/modules/graphview/tags.go` | 25429 / `8f56af705be5d0b4be2fbca37e8ef706e6091810445dd7fdb6a7139c9d920ff6` | 捕获 Buffer/ChangeStamp/SelectionSet/Generation/release owner；实现独立 Move 路径，要求 `SourceMutationError` seam，拒绝只读/IME/输入错误/草稿/外部 group，预算及重解析后用单次 `ApplyPatchUTF16`，真改退休字段搜索 token，并在 Changed 前写回告知。 |
| `native/modules/graphview/tags_ui.go` | 8432 / `24328d7ee17dbaf08dee42b2203f73c0078758b9a620ff3e9be770da55e8cc73` | 每行增加可访问名称“上移第N个标签 / 下移第N个标签”，边界禁用、键盘 repeat 与指针延续保护；保留旧移除路由，加入重序列化提示。 |
| `native/formats/mindmap/tags_reorder_test.go` | 4758 / `195375366bec74e28295cd1b1073717fdf2190428fafdef445c5a613fa53d80e` | 新增 P01–P03 格式、无操作/深拥有、元数据词法、回滚及不继承 UI 限制的断言。 |
| `native/modules/graphview/tags_reorder_test.go` | 6988 / `4b8d4ef34902de6f05c13a46a258d89667703deb3ea37a5133c9d573ef51cf0e` | 新增 P04–P07 Patch/历史/选区、准入拒绝、owner 重入、搜索 token 和 native/SVG 顺序断言。 |
| `native/modules/graphview/tags_reorder_ui_test.go` | 4801 / `8a9c7b8a3d5fea335c95eb3f210d734a8f3b30a6b415116a6fe2d77e3e1e3637` | 新增 P08–P10 控件边界、键盘/指针、防取消/视口变化、IME 拒绝与窄窗明示覆盖。 |
| `native/app/mindmap_tags_reorder_test.go` | 4887 / `aaddbe418b4ba35e29d062b52e99f0d7423722ec2b183469cfbee2a17251cb30` | 新增 P11–P12 真实 Adapter 保存重开、模式往返、BOM/CRLF 原样保存、只读场景和迟到 owner 覆盖。 |
| `native/cmd/levnote-mindmap-preview/tags_reorder_test.go` | 2657 / `6844e7fbef19a9fae52b88589a051491c52d3a2a3f998f7c9d67bd12faa061bd` | 新增 P13 实际 `previewScene` producer 的标签顺序、ID、折叠边界、未知 metadata 和截断判据覆盖。 |

## 52 身份状态

下面逐名列出 S328 `RESERVED-IDENTITIES.json` 中 A10-S1 的 13 个顶层及 39 个子例。全部继续为 **NOT_REGISTERED / NOT_RUN**；未改正式身份注册表，没有运行任何测试体。

- `TestA10TagReorderReadonlySceneAndLateOwner` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderReadonlySceneAndLateOwner/ModeSwitchRetiresControl` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderReadonlySceneAndLateOwner/ReadonlySceneNoMutation` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderReadonlySceneAndLateOwner/TabReleaseLateOwner` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRealAdapterSaveReopenAndModes` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRealAdapterSaveReopenAndModes/EditedSaveReopenHistory` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRealAdapterSaveReopenAndModes/SourceSplitPreviewRoundTrip` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRealAdapterSaveReopenAndModes/UntouchedBOMCRLFExact` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSceneProducerLabelOrderAndWarnings` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSceneProducerLabelOrderAndWarnings/CollapsedAndMetadataBoundary` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSceneProducerLabelOrderAndWarnings/ProducerOrderAndIDs` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSceneProducerLabelOrderAndWarnings/TruncationAndLiteralEllipsis` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNoopPresenceAndOwnership` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNoopPresenceAndOwnership/AbsentEmptySingleton` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNoopPresenceAndOwnership/DeepOwnership` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNoopPresenceAndOwnership/NoopExactState` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderStableMoveAndMetadata` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderStableMoveAndMetadata/MixedTagIdentity` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderStableMoveAndMetadata/StableFinalIndex` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderStableMoveAndMetadata/UnknownMetadataLexemes` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderValidationRollbackAndLimits` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderValidationRollbackAndLimits/FormatNotUIBudget` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderValidationRollbackAndLimits/NodeAndOrdinalAdmission` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderValidationRollbackAndLimits/ValidationRollback` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderCancelScrollCompositionAndRetry` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderCancelScrollCompositionAndRetry/CancelOutsideScrollZoom` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderCancelScrollCompositionAndRetry/CollapseOwnerTransition` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderCancelScrollCompositionAndRetry/CompositionRefusalExplicitRetry` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderGestureIdentityAndReentrantCommit` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderGestureIdentityAndReentrantCommit/BufferStampSelectionABA` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderGestureIdentityAndReentrantCommit/NodePanelReleaseEpoch` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderGestureIdentityAndReentrantCommit/ReentrantCommittedReceipt` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNarrowControlsAndDisclosure` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNarrowControlsAndDisclosure/DarkNarrowReachability` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNarrowControlsAndDisclosure/LightNarrowReachability` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderNarrowControlsAndDisclosure/ReadableDisclosureOwnership` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPatchHistoryAndDirectedSelectionSet` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPatchHistoryAndDirectedSelectionSet/ClampAndNormalize` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPatchHistoryAndDirectedSelectionSet/DirectedPrimaryMultiRange` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPatchHistoryAndDirectedSelectionSet/UndoRedoBudgetAdmission` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPointerKeyboardAndBoundary` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPointerKeyboardAndBoundary/HeldRepeatDoubleClick` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPointerKeyboardAndBoundary/KeyboardExplicitActivation` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderPointerKeyboardAndBoundary/PointerOrdinalAndBoundary` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRefusalsPreserveAuthorityAndDrafts` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRefusalsPreserveAuthorityAndDrafts/BudgetsAndParse` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRefusalsPreserveAuthorityAndDrafts/LocalRetainedAndForeignGroup` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderRefusalsPreserveAuthorityAndDrafts/ReadonlyAndLocalInput` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSearchTokenAndBoundedPresentation` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSearchTokenAndBoundedPresentation/ChangedTokenRetired` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSearchTokenAndBoundedPresentation/NativeSVGOrderAndWarning` — NOT_REGISTERED / NOT_RUN
- `TestA10TagReorderSearchTokenAndBoundedPresentation/NoopTokenPreserved` — NOT_REGISTERED / NOT_RUN

## 计划外缺口与验证边界

未发现必须扩展八文件写域的实现缺口；当前 A9 只读 seam 已提供 `SourceMutationError`，Patch API 已提供完整选择集事务，因此没有改 `native/ui/editor/contract.go` 或 `native/app/reference.go`。具名独立复审者 X153 属另一会话，本会话未进行自审替代或冒称其已审。静态检查仅包括人工源码/契约对照、身份名单核对、文件 pin 核对、尾随空白扫描及 `git diff --check`。遵照 R61-Q1，**未运行 RED/GREEN/vet/build、未运行任何 Go 命令，也未搭载别片运行**。因此以上测试文件仍未验证其可编译或通过；52 身份状态保持 NOT_REGISTERED / NOT_RUN，产品实现不宣称已验收。
