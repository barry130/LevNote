**X148（星驰）整片独立静态复审结论：FAIL。当前不具备进入冻结及分段验证的条件。** 确认一项阻断：批次③存在 **33 个计划外具名子测试**。计划中的 33 个顶层身份本身均完整、唯一，没有额外顶层测试。

当前权限将 **goals 与项目 tasks 均设为只读**，无法落盘 `x148-result.md`。以下为完整可归档报告。本次未修改文件，未运行 Go、gofmt、test、vet、build、产品或 worker。

**1. 当前后像与审阅范围：PASS。**

已核对 S381、R35/R51/R52、逐批失败与闭合报告，并直接检查当前十二件工程文件。独立重算的 bytes/SHA-256 **12/12 匹配闭合后像**：

| 批次 | 文件数 | 当前采用的闭合后像 |
|---|---:|---|
| ① 合同与纯函数 | 3 | X141，含 S408 修复 |
| ② View 生命周期 | 2 | S418 / X141c |
| ③ App 资产事务及获准扩域 | 5 | S429 / X141f |
| ④ opt-in HTML 导出 | 2 | S431 / X141h |

十二件均为普通文件、非符号链接、nlink=1。完整后像指纹与现有 [S431 十二件清单](/home/hatch/workspace/projects/LevNote/tasks/s431-evidence/after-manifest.json) 一致；该清单本次独立计算的 SHA-256 为：

`ec09b975fd4cdbd3235fdf219e5af10f6b0f6730881b9322fe783afbdf2bcecf`

四件测试文件的既有测试及 helper 函数文本，与匹配 S381 前像指纹的保存副本逐字相同。`reference.go` 移除本片新增的 `SourceMutationError` 初始化区块后，也能逐字还原前像，原挂载 `Changed` 链保持。

**2. 跨批合同与关键语义：PASS（静态）。**

未发现阻断性的跨批合同漂移：

- **中性合同一致。** `ResourceRequest/Result/Error` 留在 editor 合同层，不依赖 Markdown AST 或引用语法。格式层 `ImageError` 映射到中性错误时保留 code、stage、预算字段及 cause；HTML 类型是纯格式层模型，没有替代 Host 合同或取得 App 写权限。定位：[中性资源合同](/home/hatch/workspace/projects/LevNote/native/ui/editor/contract.go:203)、[格式错误映射](/home/hatch/workspace/projects/LevNote/native/app/assets.go:359)、[HTML API 边界](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:555)。
- **Policy 一致。** editor 的 `ResourcePolicyID` 与格式层的 `ImagePolicyID` 均为 `A9-S1-R1-P2`；View、App 和 HTML 身份核验均消费这一固定值。定位：[contract.go:163](/home/hatch/workspace/projects/LevNote/native/ui/editor/contract.go:163)、[image.go:21](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image.go:21)。
- **预算口径一致。** 图片压缩载荷上限为 **16 MiB**；App 的 **64 KiB** 用于诊断记录预算，按保留记录的实际 JSON 长度计账，没有再次充当载荷上限。HTML 警告 JSON 的 64 KiB、图片元数据的 64 KiB 是各自独立维度。定位：[载荷常量](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image.go:23)、[App 诊断预算](/home/hatch/workspace/projects/LevNote/native/app/assets.go:69)、[实际记录计账](/home/hatch/workspace/projects/LevNote/native/app/assets.go:231)、[联合入口载荷检查](/home/hatch/workspace/projects/LevNote/native/app/assets.go:1022)。
- **预约沿同一父链。** App 外层保留操作、磁盘及诊断账；实际结果 holder、decode、preflight、commit 可追到同一 `ImageReservation` 父对象，没有为三个阶段另开独立格式池。HTML 捕获也使用传入父预约的子预约。定位：[App 父预约](/home/hatch/workspace/projects/LevNote/native/app/assets.go:123)、[事务阶段](/home/hatch/workspace/projects/LevNote/native/app/assets.go:794)、[HTML 子预约](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:752)。
- **取消不释放存活费用。** `ImageReservation.Cancel` 只撤销授权；App 必须同时等到实际 worker 停止和最后 holder 释放；HTML work 同样分开 stop 与结果释放。定位：[基础账本](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image.go:149)、[App 释放屏障](/home/hatch/workspace/projects/LevNote/native/app/assets.go:167)、[HTML 释放屏障](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:1168)。
- **迟到、重复结果只释放自身。** `ResourceResult.Release` 在外部回调前完成一次性 claim；View 在外部释放或展示前锁定终态；App 以原操作对象判断活动项，旧 A 不删除 B 的活动项。定位：[结果释放](/home/hatch/workspace/projects/LevNote/native/ui/editor/contract.go:282)、[View 终态](/home/hatch/workspace/projects/LevNote/native/modules/markdownview/image_reference.go:76)、[App 终态](/home/hatch/workspace/projects/LevNote/native/app/assets.go:995)。

读完成没有被当成写许可：真实 View gate 转交结果后，App 仍通过原操作权限、输入 readiness 和生命周期检查进入资产事务；成功 Patch 的提交事实在 `Changed` 前固定。定位：[结果进入真实事务](/home/hatch/workspace/projects/LevNote/native/app/assets.go:1083)、[Patch 与提交事实](/home/hatch/workspace/projects/LevNote/native/app/assets.go:883)。

**3. 两个新增 markdownview 文件与生产边界：PASS。**

[R51 readiness 实现](/home/hatch/workspace/projects/LevNote/native/modules/markdownview/source_mutation_readiness.go:5)仅观察 `v.draft != nil`，返回 `ResourceDraftNotReady`；没有捕获草稿、刷新、Flush、Unmark、Report、焦点或调度操作。`nil` 只表示没有独立草稿，App 继续负责授权、只读及未保存判断。

[R52 bridge](/home/hatch/workspace/projects/LevNote/native/modules/markdownview/image_reference_controlled.go:5)的方法体只有既有入口转发，没有包装回调、错误或取消句柄，没有新增状态、lease 或计费。

生产 `BeginResource` 仍无安装点；App 联合测试在真实 `Adapter.Create` **之前**注入已有字段。没有因这两个文件新增 Host 字段或全局开关，也没有借用 A8 Find guard 授写。定位：[生产 Host 初始化](/home/hatch/workspace/projects/LevNote/native/app/reference.go:203)、[受控注入](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:611)。

**4. 身份总账：FAIL；顶层对应、未注册／未运行及 A8 隔离分别通过。**

逐名比较计划与当前源码，33 个顶层的名称、包、源文件及顺序均一致，每个定义恰一次。当前定位如下：

| 测试文件 | Oracle → 当前行号 |
|---|---|
| [formats/markdown/image_test.go](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image_test.go:379) | O01→379；O02→469；O03→549；O04→727 |
| [markdownview/image_reference_test.go](/home/hatch/workspace/projects/LevNote/native/modules/markdownview/image_reference_test.go:633) | O05→633；O06→692；O07→742；O08→836；O09→937；O10→1025 |
| [app/markdown_image_reference_app_test.go](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:717) | O11→717；O12→788；O13→806；O14→861；O15→983；O16→1082；O17→1104；O18→1289；O19→1478；O20→1555；O21→1578；O22→1608；O23→1685；O24→1775；O25→1817；O26→1861 |
| [formats/markdown/export_bytes_test.go](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:246) | O27→246；O28→272；O29→318；O30→383；O31→479；O32→531；O33→675 |

**阻断 X148-F1：批次③新增 `t.Run` 违反零子身份合同。**

S381 明确规定 `total_identities=33 / top_level=33 / nested=0`，每个身份的 `nested` 都为空；执行工作单还明确要求“33 顶层均 0 t.Run”，以及严格预期“无子例／额外名”。定位：[计划总账](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/batches.json:1374)、[零子例要求](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/execution-and-review.md:8)、[批次③严格预期](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/execution-and-review.md:31)。

当前 App 测试的 A9 新增区却有 **11 处 `t.Run`，可展开 33 个具名子例**：

| 所属身份 | `t.Run` 当前行号 | 静态展开数量 |
|---|---|---:|
| O14 | 886、932 | 3 个故障场景＋5 个发布回执／清理组合＝**8** |
| O18 | 1336、1379、1408、1434、1458 | 正例1＋ABA轴5＋缺席项11＋载荷边界3＋读后撤权1＝**21** |
| O22 | 1621、1640 | **2** |
| O23 | 1686、1732 | **2** |
| 合计 | **11 处** | **33** |

直接证据：[O14 新增子例](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:885)、[O18 新增子例](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1336)、[O22 新增子例](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1621)、[O23 新增子例](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1685)。

保存的 S421b、S429 前像中，A9 区均无 `t.Run`；当前这些调用来自 S429 修复增量。原文件既有区域另有一处历史 `t.Run`，不计入本项。

因此，当前完整遍历会形成 **33 个顶层＋33 个新增子测试名**，无法满足原 33／0 身份闭合集。**这不是已执行成绩**，而是源码可直接确定的身份集合不符。X141f 的 `topLevelIdentities` 检查正确证明了顶层恢复为16个，但没有覆盖这一子身份缺口。

另外两项结论如下：

- **NOT_REGISTERED / NOT_RUN：PASS。** 计划字段、最新交付报告及可见执行记录一致，未发现 A9 实际 run 事件或正式登记变更。历史 S408 单包 build 不等于运行这些测试。本次静态 FAIL 不改变其未运行状态。
- **A8 九身份隔离：PASS。** 四件 A9 测试文件没有引用或调用这九个测试名；承载 A8 九身份的四件文件与实施前保存副本逐字节一致。本审未执行任何测试。后续运行白名单仍留待冻结审查。

**5. 已知 watch 项与证据范围：PASS，仍须保留限定。**

| 项目 | 本次确认的证据范围 |
|---|---|
| `linkReleased` 回绕 | 仍有同一 View 经历 \(2^{64}\) 次递增后的理论界限；不能据此豁免 provider 的不可复用 lease 退休要求。 |
| O24 crash-window | 明确是函数级 failpoint、保存失败及新 App 重开模型，不证明进程退出、OS crash、掉电或真实 fsync 故障。定位：[O24](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1775)。 |
| O30 资源字节边界 | 资源累计字节用受控小界限验证同一算术守卫，不是生产32 MiB真实图片组合实测；源码／AST／输出费用也只是模型。定位：[O30](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:439)。 |
| O33 生命周期 | 仅覆盖受控 work／fake artifact 的取消、截止、退休及释放，不证明真实 Mermaid 语法、布局、renderer、worker、PNG 或 Windows。定位：[O33](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:675)。 |
| 文件系统能力 | 测试 provider 明示串行受控临时命名空间，不能升格为 Windows／外部进程竞态保证或生产 IO 实现。定位：[受控 IO 限定](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:323)。 |

未发现上述限定被当前代码或闭合报告升格为生产能力、真实二进制粘贴、真实 Mermaid、Windows 或 Root 接受。

**6. 放行判断与最小修复清单。**

**FAIL，暂不进入冻结或 `test → review → vet → review → build`。唯一确认的阻断为 X148-F1。**

最小修复属于**批次③**，工程修改只需落在：

`native/app/markdown_image_reference_app_test.go`

1. 将 A9 区上述11处 `t.Run` 改为既有身份内的普通循环或非测试 helper，恢复 **33顶层／0新增子身份**。
2. 保留全部故障、ABA、缺席、载荷、取消、截止及后继隔离场景与独立断言，并维持逐场景资源清理时序。
3. 新修复代同时核对顶层与子身份，更新后像、diff 和静态证据，保持所有身份 **NOT_REGISTERED / NOT_RUN**，再交独立续审。历史报告原件保留。

其余十一件当前后像未发现需要随本项修改的理由。修复续审通过后，才具备重新判断冻结条件的基础；本件不签 Go 运行令或 Root 片级接受。