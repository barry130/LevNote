批次①三件源码已实施并停写，实际后像为 `native/ui/editor/contract.go` **13,981 B / SHA-256 `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914`**，create-only 的 `native/formats/markdown/image.go` **31,129 B / `92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd`**，`native/formats/markdown/image_test.go` **34,735 B / `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83`**。实现中性资源合同、唯一 SourceMutationError、图像引用/路径/精确范围/完整候选解析、PNG/JPEG 准入与解码前检及父子预约算术，并追加 O01–O04 源码；相对 S381 无成员、顺序、路径、身份数量或政策口径偏离。仍缺批次②③④、指定独立复审者 **X141（星驰）** 的批进度核查及最终片级复审、实际后像冻结/正式身份登记和 `test → review → vet → review → build` 分阶段验证；本轮没有运行 Go，没有测试 PASS 声明，没有片级接受。

# S397 · A9 基础片批次①交接

执行者：星驰，S397。日期：2026-11-29。实施根：`/home/hatch/workspace/projects/LevNote`。本次产品写域严格为下表三件，另新增本报告；未进入批次②。

## 授权与复审登记

- 开工消费本次 Bodhi 简报和 R35 的 `A11-S1 → A9 → A10-S1` 硬顺序。A11-S1 的 test X136 / vet X138 / build X139 均 PASS，是本简报给定的前序闭合依据；S397 未重跑、未替这些记录签署。
- 已读 S381 的 batches/shared-host/execution-and-review/inputs 材料、R35 A9 段、S328 的 IMPLEMENTATION-PLAN、SHARED-HOST-HANDOFF 与 INPUTS-AND-DOMAINS 中 `a9_source_scope`，以及其指定 A9 P2 policy/oracle/supplement。旧准备文件的 HOLD/未授权状态保留原文，本轮实施权限来自此次明确派工。
- **X141（星驰）由控制方 Bodhi 在本简报中预先任命**，覆盖各批进度核查和最终片级复审。S397 仅如实登记任命，未执行或自称完成 X141 的独立复审，没有独审结论。
- S397 接收 **A9-SHARED-HOST 单一写入者**职责：`contract.go` 与后续批③的 `reference.go` 仅由本写者修改。本轮没有修改 `reference.go`，没有转交或释放该单写职责；当前仅在批①停点停写，后续写入仍待下一次派工。
- 本轮没有正式运行 freeze、没有另建或启动验证运行根，没有占用 Go 执行槽；不把当前开发后像称作已冻结/获审的验证副本。

## 前像与实际后像

开工前批①成员逐件核对为 **3 件，顺序与 S381 完全相同**，两份既存内容 pin 和一份缺席均匹配，随后按 contract → image → image_test 逐文件读取、修改/新建、回读。后续修正亦逐文件进行，没有脚本批量修改工程源码。

| 文件 | 操作 | 核对通过的前像 bytes / SHA-256 | 实际后像 bytes / SHA-256 |
|---|---|---|---|
| `native/ui/editor/contract.go` | modify | 5,877 / `643fe9e379a99cc1e064acee1f6e7e7101d5f1bfed8d033270c30b803e1d0da6` | 13,981 / `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | create-only | absent | 31,129 / `92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd` |
| `native/formats/markdown/image_test.go` | modify | 11,686 / `ce11258b0a1e71bb2b7ea15ebdea26d298558ed63a9ff43bd492578e8b6a90f5` | 34,735 / `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |

三件末次回读均为 UTF-8、无 BOM、LF（CRLF 数 0）、普通非符号链接文件、mode 0644、nlink=1。既存两件沿用原编码/EOL/mode。`image.go` 原缺席，本次首次创建，未覆盖已有实现。

## 实现内容与后续消费入口

**contract.go**：唯一 `Host.SourceMutationError func(owner View) error`，明确 UI 线程纯观察、当前 mount/owner/attachment/binding/lease 检查、保留原 `InputActionError`、nil seam 拒绝新写、clean idle readonly 与写方只读拒绝分开。没有别名或第二 guard，没有共享 CommitReceipt。新增可选 `BeginResource`、ResourceIdentity/Lease/Request/Result/Error 及稳定错误码；请求拥有字符串和完整定向 SelectionSet，身份包含真实 Buffer 指针/完整 ChangeStamp/版本/选择代次/范围/摘要；结果转移所有权并以一次性屏障释放，外部释放回调在 claim 后调用，避免重入重复释放。新 provider 在生产保持 nil，既有 BeginImage/Changed 合同不改。

**image.go**：格式层只依赖标准库和既有 `formats/raster`，不访问文件系统或 UI。

- `PlanImageAssetPath`：固定 UTC 毫秒及 128-bit 盐表示、PNG/JPEG 实际 MIME 扩展名、`./<stem>.assets/...`、百分号原样、独立 Windows/POSIX 路径风格、保留设备名/歧义 stem 拒绝、href/物理路径预算。该返回值只证明可表示性，**不证明路径可信、目录归属、no-follow、no-replace 或清理安全**，这些属于后续受控 provider。
- `ImageByteToUTF16` / `ImageUTF16ToByte`：精确边界转换，拒绝 UTF-8 字符中间和 UTF-16 surrogate 中间端点，不夹取。
- `ReadImageReferences` 返回有保留 charge 的 `ImageReferenceSnapshot`（Len/At/Release）；`PlanImageReference` 返回精确 before/after、被替换原文、两种坐标范围及源/语法摘要，保留相应 snapshot charge。before/after 均复用既有完整 parser；after 必须恰在目标处形成一条完全相等的 InlineImage；代码、转义、其它非可证上下文与 no-op 在 IO 前拒绝。
- 保留 parser **8 MiB** 的较低 guard；Partial 拒绝，告警数 **>=256** 保守拒绝，不把 16 MiB 的 A9 源预算误作 parser 扩容。AST 采用 P2 的 `8*sourceBytes+1MiB` 调度模型，源/候选实际持有另外记账；不声称模型是 RSS 上界。
- `AdmitImage` / `DecodeImage` / `ValidateImage`：MIME/魔数/容器一致，PNG ancillary 与 JPEG APP/COM **累计** 64 KiB，复用 raster.Admit 和完整 raster.Decode，原压缩字节不重编码；限制维度/像素/RGBA/估计 MIP/decode，EXIF 前后尺寸检查；只有完整解码成功才设置 Validated。MIP 不构建；没有 PNG/PDF/打印后端或 Mermaid 成功路线。
- `NewImageLedger` 固定 session 父 256 MiB、压缩和磁盘各 32 MiB、单文档 1/session 2/decoder 1、无等待队列；stage/HTML 子预约同时计父账。`Reserve`/`ReserveChild`/`Replace`/`ReleaseStopped` 使用独立 token、checked 算术和原子 charge 转移；Cancel 只撤销授权，不释放实际工作或遗留磁盘占用。父节点有活子节点时不能释放。该账本为单线程所有，不能由未来 provider 未经调度从并发 worker 随意写入。

资源快照、计划、ImageAsset 与 ImageDecoded 均须按 API 所述生命周期释放；`ReleaseStopped` 由调用方证明实际工作/持有者已停止，不可由 timeout 直接冒充。逻辑 deadline、异步生命周期、真实 IO 事务和 UI 报告链仍由后续批次接续，不是本批已启用的功能。

## 身份与静态核对

| oracle | 顶层身份 | 当前口径 |
|---|---|---|
| O01 | `formats/markdown::TestA9ImageReferenceRoundTripExactBytesAndRanges` | REFRESHED_RESERVED；源码已写；未注册；NOT_RUN |
| O02 | `formats/markdown::TestA9ImageReferencePathRepresentationRefusesAmbiguity` | REFRESHED_RESERVED；源码已写；未注册；NOT_RUN |
| O03 | `formats/markdown::TestA9ImageAdmissionFormatAndBudgetBoundaries` | REFRESHED_RESERVED；源码已写；未注册；NOT_RUN |
| O04 | `formats/markdown::TestA9ImageAdmissionAggregateReservations` | REFRESHED_RESERVED；源码已写；未注册；NOT_RUN |

新增恰为上述四个顶层声明，无新增 t.Run/子例；整片仍为 S381 的 **33 个预留身份**，未修改正式登记、原 oracle 或 S381 历史状态文件。其余 29 项本轮未实施。

静态核对实际做了：

- 对三件计算真实 bytes/SHA-256、检查 UTF-8/BOM/EOL/mode/nlink；用只读文本检查成员和声明顺序。
- 将既存 image_test.go 从首个 helper 起的全部旧 helper/测试正文与 HEAD 原件比对，确认逐字节相同；仅扩展 imports 并在末尾追加新源码。
- 核对固定 PNG **70 B / `c678d78510d9b438584f4cb6463e34f97b675f688cdd02b6d7f7624a0e9268b7`**，JPEG **632 B / `6d758a62b2d658827deedd7281f35abcc7743fbbdfcea1c4d6c7226a4526398e`**，均与 oracle 一致。另写独立固定 1×2/EXIF6 输入及字面像素预期。
- 新测试源码包含字面 30/20 总长度、[7,25)/[3,17) 范围、89-byte 插入、完整 after、设备/歧义路径/4096 边界、8 MiB lower guard、partial/告警完整性、PNG/JPEG 完整解码与原字节、损坏流、格式白名单、64 KiB 元数据、独立预算边界、六步预约账、父子/单 decoder/重复释放/遗留磁盘判据。**这些是已写断言，不是已执行成绩。**
- `git diff --check` 未发现既存两件 diff 的空白错误；三件做了忽略字符串/注释后的词法括号配对。此检查不是 Go parser、编译或测试。
- 末次逐件核对批②③④的 **7 个目标**，其内容/缺席仍与 S381 完全相同；其中 `reference.go` 仍为 **11,307 B / `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5`**。

没有运行 Go、gofmt、test、vet 或 build；没有编译结论，没有真实二进制粘贴、原生内嵌显示、真实 Mermaid/worker/平台 IO 安全或 Windows 验收结论。所有运行项为 NOT_RUN。

## 停点、偏差与欠项

产品成员/路径/顺序/四个身份与 S381/S328 一致；没有扩大三件写域，没有实施批②，没有改正式登记。静态编写过程中修正过 JPEG 常量抄写和字节边界预期，最终常量已按上述原 oracle pin 回读；未改 oracle 或以生产函数反算 want。未发现需要变更已登记设计的偏差。

本批只是源码中间检查点，不单独接受 A9。交控制方/X141 核查三件实际后像后，后续仍为：批② Markdown View 生命周期两件 → 批③ App 资产事务三件（含同一写者的 reference.go）→ 批④ HTML 导出两件，累计十件/33 身份后全片停写，由 X141 作独立片级复审。再另派实际后像冻结、足额旧/新身份与 A8 事前禁运行集核对、身份登记及唯一 Go 槽，严格 `test → review → vet → review → build`。

A9 片级复审、分阶段验证、Root 后像接受和 A9-SHARED-HOST 租约释放均未完成；A10 不得凭本批新增字段开始消费。A7/A17/L5、Git 资格与推送、发行和 Windows 最终接受仍另账。本轮没有提交或推送。
