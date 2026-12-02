# S427 · A9 基础片批次③ F3 先核验停报

日期：2026-11-30（UTC）。修复写线：星驰，续 S421/S421b/S426；A9-SHARED-HOST 单写者席位。预先具名复审者仍为 **X141**。

**结论：STOP_SCOPE_BLOCKED（F3 / R51 Q2），不是修复完成。** 开工三文件精确匹配 S421b 后像，批次①②五件保护后像全部匹配，Q1 create-only 路径不存在。先核验 F3 后，在任何工程源码修改前确认：当前写域不能从 App 调用批次②真实 View 资源入口，不能形成或验证受控 provider → View operation → App 资产事务的联合生命周期链。因此依用户指令和 R51 Q2 先停报。未先写 bridge，未把 F3 搭载进 readiness 文件，未先完成局部修复。

## 1. 消费依据与范围

已先通读 R51 全文，再通读 X141d 全文及第 5 节七项清单：

| 材料 | bytes | SHA-256 |
|---|---:|---|
| `.localtools/bodhi-continuation/a7-candidate/root-ruling-r51-20261130.md` | 5,228 | `95402cd9faaa60856110b60852b01b1227a1058b7b21ebd0ccc39527f4e89c35` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x141d-result.md` | 14,560 | `77d600787ef71a1d0b1a6ab8ce4e1384d719ffc94c5cb9ae4906caa629394e2f` |

同时读取 `HANDOFF.md`、根/原生协作约束、S421/S426 报告及 `tasks/s381-a9-refresh-20261129/shared-host.md`，只消费其与本次最新明确派工相容的约束，不恢复历史开发任务或身份登记。

本次工程写域仅原三文件及唯一新增文件：

- `native/app/assets.go`
- `native/app/reference.go`
- `native/app/markdown_image_reference_app_test.go`
- `native/modules/markdownview/source_mutation_readiness.go`（create-only，仅 Q1 的一个 readiness 方法）

R51 Q2 原文：“若已准写域不能形成或验证该链，**先停报，不先写 bridge**。”Q1 新增文件只获准回答 `v.draft != nil`，不具备承载 F3 跨包入口或生命周期控制的权限。Q3 清单没有因此缩减；本报告逐项保留未完成状态。

## 2. F3 的真实调用链与断点

以下均为对当前精确后像的静态源码核验，不是 Go 执行结果。

### 2.1 批次②确有真实资源门，但仅包内可调用

`native/modules/markdownview/image_reference.go:156–195` 定义未导出的 `(*View).beginImageReferenceResource(request, present, disclose)`。它在 161–165 行拒绝缺失 provider 或无真实 View/Buffer/完整选择授权的请求；在 170–177 行创建真实 `markdownResourceOperation` 并调用 `v.host.BeginResource(v, request, op.deliver)`；在 189–195 行保存真实 provider cancel handle、检查当前性并返回 `op.retire`。

同文件 71–74、92–149 行分别实现 `current`、`deliver`、`retire`：交付失权/重复/迟到结果时 Release；退休先锁定本操作状态再调用本操作 cancel；成功结果经 `present` 转移所有权。要证明批次③与批次②的组合，必须实际经过这些方法，不能在 App 复制一个看似相同的状态机。

本次对 `native/modules/markdownview` 全部 Go 源码检索 `beginImageReferenceResource`：除该方法定义外，调用点全部在 `image_reference_test.go`；无非测试调用点、无既有导出转发入口。对真实 `*View` 已有导出方法的检查也没有发现资源启动方法。

### 2.2 已有受控 provider 的可达范围

`native/modules/markdownview/image_reference_test.go` 为 `package markdownview`：

| 调用点/符号 | 当前真实行为 | App 侧不能直接复用的原因 |
|---|---|---|
| 433–448：`a9ControlledResourceProvider` | 持有 mounted View、issued lease 集合、target/mount/input lease、charge 与 cancel hook。 | 未导出且位于另一个包的 `_test.go`，不属于 App 可导入的普通包 API。 |
| 459–477：`newA9ResourceFixture` | 真实 `Adapter().Create`，474 行向私有 `fixture.view.host.BeginResource` 注入 provider，并 refresh。 | fixture 与 `View.host` 均不可从 App 直接访问；不是 App 的真实挂载事务。 |
| 518–563：`signs` / `issuedAndCurrent` / `begin` | 由 provider 签发并核对真实 lease，预约并返回撤销本 run 的 handle。 | App 现有事务既不接收该 request/run，也不调用此 begin。 |
| 566–581：`deliver` / `logicalTimeout` | provider 核验并退休本 Operation，交付真实回调或 timeout 错误。 | 这些回调未连入 `assetCoordinator.insertReference`。 |
| 611–618：`a9ResourceResult` | 把 run 的 charge 释放绑定到实际 `ResourceResult.Release`。 | App 原事务没有持有这件 result 或相同预约。 |
| 621–630：`(*a9ResourceFixture).begin`，尤其 626 行 | 直接进入真实 `view.beginImageReferenceResource`。 | 该关键跨包入口不可从 `package app` 调用。 |

批次② 836–934 行源码已有取消后继续计费、逻辑 timeout、迟到结果释放以及后继隔离的独立断言。本轮没有运行它们，也没有把这些独立断言冒充 App 联合路径证据。

### 2.3 App 现有入口为什么不够

| 当前位置 | 可定位事实 | 缺失的联合语义 |
|---|---|---|
| `native/app/reference.go:179–265`：`editorHostForMount` | 返回真实挂载 Host/attach，保留 `SourceMutationError` 和原 `Changed` 链；Host 字面量未安装 `BeginResource`。 | 当前生产 provider 仍为 nil，不能为补测试而接入生产，也不能让“再造一个 Host 值”改变已经复制进真实 View 的私有 host。 |
| `native/modules/markdownview/view.go:19,102–112`：`View.host` / `Adapter` | host 为私有字段，Create 以值接收 Host 并构造真实 View。 | App 不能在已有真实 View 上任意设置 provider；在创建前受控注入 Host 也不能使未导出启动方法变成跨包可调用。 |
| `native/app/assets.go:588–659`：`assetTarget` / `current` | 捕获 App/Tab/Buffer/binding/选择和标量状态；调用原 SourceMutationError。 | 没有批次② request 的 operation/target/input/mount lease，也没有 provider policy 退休/coverage 通道；标量回返不能证明旧权限永久退休。 |
| `assets.go:667–764`：`insertReference` | 同步接收 `target, payload []byte, mime string`，直接预约、plan、publish、Patch、Changed。 | 无真实 `ResourceRequest`/`ResourceResult` 的交付边界、取消 handle 或 deadline 参数，不能证明 provider 迟到结果到达 App 时不发布/Patch。 |
| `assets.go:315–320,686–689,717–720` | decode、preflight、commit 各建 `markdown.NewImageLedger()`；decode 使用 `context.Background()`。 | 未形成同父阶段预约；取消/截止未进入真实 decode/工作链。 |
| `assets.go:78–87,110–148` | `assetLease` 自有 canceled/stopped/deadline 与释放模型。 | 与批次② provider/run/result 不是同一操作和同一释放屏障。 |
| `native/app/markdown_image_reference_app_test.go:874–928`（O22/O23） | 独立建 `ResourceResult` 再 Release；直接赋 `first.deadline`、`first.stopped=true` 后调 `releaseStopped`。 | 正是不能用来代证真实事务 completion/cancel/timeout/最后结果屏障的内部模型。 |

两条当前链实际分离：

```text
批次②包内测试：fixture.begin
  → 真实 View.beginImageReferenceResource
  → host.BeginResource / controlled provider.begin
  → run.deliver 或 logicalTimeout
  → markdownResourceOperation.deliver / present / ResourceResult.Release

批次③ App 测试：a9AssetAppFixture / a9AssetTargetFor
  → assetCoordinator.insertReference(target, []byte, mime)
  → 自有 assetLease + 三个独立 format ledger
  → publishReserved → ApplyPatchUTF16 → 原 host.Changed
```

二者之间目前没有经过批次②真实 View gate 的调用边。`editor.NewResourceRequest`、`editor.NewResourceLease`、`editor.NewResourceResult` 都是数据/结果构造器，不是可替代该 gate 的真实授权；`contract.go:123–128,206–230,260–294` 也明确 possession 不等于许可、cancel 不等于工作停止、每件转移结果必须 Release。

## 3. 停报后供另裁的最小能力点、文件与影响

**不可绕过的最小能力点：** `package markdownview` 必须有一个可供 App 受控测试调用、实际进入 `(*View).beginImageReferenceResource` 的合法跨包入口。目前四文件写域内没有获准承载该能力的文件：三个在 `package app`，第四文件只准 Q1 readiness 方法。

最小候选扩域仅供 Bodhi/Root 另裁，**未写入、未视为已批准或已闭合方案**：

| 候选文件/符号 | 申请目的 | 边界与影响 |
|---|---|---|
| 另增 create-only `native/modules/markdownview/image_reference_controlled.go`；候选导出符号 `(*View).BeginImageReferenceResource`，仅转发现有私有 `beginImageReferenceResource` 的 request/present/disclose 和 cancel/error。 | 让 App 测试实际调用同一 View gate，而非复制其模型。 | 是 R51 尚未批准的 bridge，必须单独裁定；本轮绝不创建。此候选可避免改动已有五件保护后像，但会扩大 Markdown View 的导出能力与工程文件范围，需 X141 独立审查。不得自行安装生产 BeginResource、发 lease 或承担 readiness 以外的权限。 |
| 原域 `native/app/reference.go` 的 `editorHostForMount`，以及 `native/app/markdown_image_reference_app_test.go` 的真实挂载 fixture | 若另裁允许，限定受控 provider 在真实 Adapter.Create 之前注入真实 Host，且仍经现有挂载 owner/attach/binding 链核验；把真实结果回调接入同一资产操作。 | 不新增 Host 字段，不改原 Changed 链。不得以更换 Adapter 指针、手工置位 lease 或另造非挂载 Host 代证；具体最小接缝仍须在新授权下形成并由 X141 核验，当前没有实现或声称充分。 |
| 原域 `native/app/assets.go` 的 `assetCoordinator.insertReference` / `assetTarget` / `assetLease` | 将真实 request/result、provider 退休、取消/截止、同父预约、工作停止和最后结果释放屏障纳入同一事务。 | 这部分本来就在原写域，但不能单独修成“联合链已形成”。只能在跨包可达性另裁后继续，不要求为此修改批次①格式层或 Host 契约。 |

现有受控 provider fixture 本身是包内测试材料，不能把它直接 import 到 App。若后续裁定要求逐字复用其具体类型/函数，而不允许 App 侧在实际 View gate 上注入受控 provider，则还需单独裁定测试支撑的可复用边界；不能隐含授权修改 `image_reference_test.go` 或把 `_test.go` 带入生产包。本报告不把一条导出转发方法本身等同于联合生命周期已经证明。

若选择直接修改现有 `image_reference.go` 导出入口，会改变已通过后像 `9f44f916…`，因此不是本次可执行方案；不得暗改该文件。新增 bridge 候选也不能占用已经批准的 `source_mutation_readiness.go`。

**对保护后像的实际影响：无。** 批次①②五件及原三件均保持原字节；readiness 路径仍不存在。

## 4. 拟补断言（均未加入、未登记、未运行）

只拟在既有 O11–O26 归属内补普通循环/断言，不新增顶层测试身份，不以 wrapper 替代真实 View：

1. **O18：真实联合授权。** 在 App 真实挂载、真实 Markdown View gate 和受控 provider 上，让 operation/target/input/mount/policy 各轴独立退休，含标量 ABA 和 lifecycle coverage 缺席。检查已退休原操作不能发布/Patch；首拒 IO 为零；主 Buffer/完整选择/历史/dirty、后继 Message/Issues、provider charge 均按独立期望核对。
2. **O22/O23：真实取消、截止与释放屏障。** 请求经实际 gate 开始，挂起真实受控工作；调用实际返回的 cancel 或接入事务的 deadline。退休后交付实际 owned result，断言不 publish/Patch/Changed；工作仍运行或最后结果未释放时预约仍计费、竞争请求被拒；工作真正停止且最后持有结果释放后才退还预约。重复 cancel/completion/progress/Release 不重复终态、不退后继 B 的预约。不得赋 stopped/deadline 字段冒充链路。
3. **O12/O14/O19/O24：阶段事实和磁盘。** 发布前/后分别退休或失败，覆盖目的 lstat→link、读回后同字节替换、目录替换、专属清理失败、发布回执 unknown、目录 sync 已在发布后失败。检查实际对象、完整路径、磁盘 charge、主次因、publication/verification/durability/cleanup 及归属收据；已成功 Patch 不因 Changed 回调退休改记未提交。
4. **F3 预算边界。** 恢复图片载荷 16 MiB 合同，不以 64 KiB 诊断预算限制图片。decode/preflight/commit/持有结果使用同一父账本的阶段子预约；在 decode/plan/pub/final release 各阶段观测实际计费，取消只退休许可，不能提前归还仍运行工作和仍持有结果的预约。与既有格式层的 `ImageReservation.ReserveChild/Cancel/ReleaseStopped` 合同一致。
5. **O17 / Q1。** 真实 View idle 正例及 clean/dirty 单元格、普通块、fenced 草稿反例；保持原输入错误对象，验证原身份/输入→草稿→只读/未保存的错误优先级。回调中新开草稿须阻止下一受保护效果；首拒与发布后拒绝分账，保持源/选择/历史/dirty/草稿/焦点，不误发 Changed。
6. **O15/O21/O26 其余缺项。** 补允许裁剪旧历史时披露、真实独立 500ms/900ms 调度及重入顺序；O26 改为 `var retained *editor.ResourceError` 再 `errors.As(diagnostic, &retained)`，覆盖旧 Tab 仍打开且后继已激活，直接核对实际 `Issues` 中完整路径、摘要、原长度/截断标记，并保持后继 Message。

O11/O13/O16/O20/O25 已通过静态断言须逐字保留。本轮整个测试文件未改，因而这些断言也未改；不把 X141 的静态 PASS 升格为运行 PASS。

## 5. X141 第 5 节逐项修复对照

| 清单 | 本轮结果 | 明确保留的未完成项 |
|---|---|---|
| 1 / F1 | **未实施；F3 先核验后停报** | 读回后文件/目录身份、发布前授权、各 seam 后复核、稳定归属专属清理、真实发布回执仍待修复。 |
| 2 / F2 / R51 Q1 | **扩域已获准但本轮未实施** | 新文件保持缺席；未更换 CaptureSessionDraft/A8 检查；任意 draft 拒绝、纯查询、错误优先级、重入后重验和 O17 缺项均待实现。 |
| 3 / F3 / R51 Q2 | **STOP_SCOPE_BLOCKED；联合链未形成/未验证** | 具体断点见第 2 节；最小能力点及未实施候选见第 3 节；16 MiB、同父子预约、真实取消/截止/退休/最后结果屏障均未闭合。 |
| 4 / F4 | **未实施** | 碰撞 staging 预约、终路径预约/stat 失败伴随清理失败、admission 预约、真实遗留路径、磁盘 charge 和实际记录字节对账仍待修复。 |
| 5 / F5 | **未实施** | 所有失败出口的 publication/verification/durability/cleanup、主次因、收据归属、格式错误原样映射和 publication=unknown 均待修复。 |
| 6 / F6 | **未实施** | 原操作 session 权限、旧 Tab 尚开但后继活动时 Message 隔离、真正进入 Issues 的完整路径/摘要/截断元数据仍待修复。 |
| 7 / 测试像 | **未实施** | O12 发布后 sync 错误预期、O26 errors.As 目标类型仍是已知缺陷；O14/O15/O17/O18/O19/O21/O22/O23/O24/O26 缺项未补；O11/O13/O16/O20/O25 原断言逐字保留。 |

## 6. 四文件前后像与五件保护后像

原三件在开工核验及停报交付复核时均为普通文件、非符号链接、nlink=1。新增路径开工及停报均不存在，未以空文件代替缺席；“—”表示不存在的文件无 bytes/SHA-256，不是 0-byte 文件的散列。

| 文件 | 开工 bytes | 开工 SHA-256 | 停报 bytes | 停报 SHA-256 |
|---|---:|---|---:|---|
| `native/app/assets.go` | 37,684 | `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` | 37,684 | `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` |
| `native/app/reference.go` | 11,656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | 11,656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/app/markdown_image_reference_app_test.go` | 58,599 | `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` | 58,599 | `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` |
| `native/modules/markdownview/source_mutation_readiness.go` | —（ABSENT） | — | —（ABSENT） | — |

批次①②五件在开工和停报复核均精确匹配，均为普通独立文件、非符号链接、nlink=1：

| 保护文件 | bytes（前后相同） | SHA-256（前后相同） |
|---|---:|---|
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31,147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | 6,112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | 42,132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |

## 7. 完整差异、身份与未运行声明

**相对本轮开工 S421b 三文件及新增路径的完整工程源码 diff 为空：0 个源码文件改动、0 行插入、0 行删除；新增路径仍 ABSENT。** 五件保护源码同样无差异。以开工与停报的精确 bytes/SHA-256 相等证明；没有调用 Git，也没有把相对 HEAD 的既有他轮差异算成本轮，更没有回滚任何旧修改。

本轮唯一写入为本报告 `tasks/s427-result.md`。goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 可读，但不在本会话允许写入根内；按用户 fallback 保存至项目 tasks，没有尝试越权写入、修改权限或冒称已归档 goals。报告全文即本轮文档增量；没有另写 bridge、脚本、源码、测试或身份登记。

静态只读复核 `tasks/s381-a9-refresh-20261129/batches.json`：原文件 71,006 bytes，SHA-256 `ff4f0bde85a03dc9fa6a3011d2bdc47e7a3c49dc71528e72c55836b210ccf711`；顶层 `registered=false`、`go_executed=false`，O11–O26 各条 `registered=false`、`actual_terminal=NOT_RUN`。这份历史准备材料未被更新，源码声明不等于身份已登记。

**未运行声明：没有启动 Go、gofmt、test、vet、build 或 worker；没有执行产品测试、没有注册身份、没有占 Go 槽。O11–O26 全部保持 NOT_REGISTERED / NOT_RUN。没有 Git 操作、生产 BeginResource 接入、批次④、A10、包构建、提交/推送或片级接受。** 本轮静态定位、散列及材料读取不算运行验证；批次③保持原 FAIL，复审者仍为 X141。本次止于 R51 Q2 要求的具体停报，后续能力扩域须由 Bodhi/Root 另裁。
