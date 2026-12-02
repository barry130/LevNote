# S426 · A9 基础片批次③停报与最小扩域方案

日期：2026-11-29。执行线：星驰，续 S421/S421b，A9-SHARED-HOST 单写者席位。复审者仍为预先具名的 **X141**。

**结论：STOP_SCOPE_BLOCKED。三文件开工基线全部匹配；在任何源码修改前确认 F2 所需的纯 draft readiness 能力无法由原三文件提供，依本次明确指令停报。未完成修复，不申请复审通过，不开批次④。**

## 1. 已读复审与停止依据

已通读 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x141d-result.md` 全文：14,560 bytes，SHA-256 `77d600787ef71a1d0b1a6ab8ce4e1384d719ffc94c5cb9ae4906caa629394e2f`。消费其“范围与基线 PASS、实现与测试像 FAIL”结论，以及第 5 节最小修复清单；没有把静态复审结论冒充运行终态。

本次用户的停止条件为：“若某项能力无法在三文件写域内完成，停报并呈最小扩域方案，不得自行扩域、不得改他线文件。”触发项为 **F2**。

同时读取根 `HANDOFF.md`、原生协作约束相关部分、S421b 完整结果与 S381 `shared-host.md`。S381 规定唯一 Host 检查字段仍为 `SourceMutationError`，不得借 A8 Find guard 授写，不能另造 Host 检查字段。以下扩域方案是待 Bodhi/Root 决定的提案，未实施。

## 2. F2 的可定位证据

| 位置 | 现场事实 | 对三文件修复的影响 |
|---|---|---|
| `native/modules/markdownview/view.go:18–44`，尤其第 29 行 | 独立编辑器保存于未导出的 `View.draft`；`cellEdit`、`fencedDraft` 同样为私有状态。 | `app` 包不能直接检查实际 draft 存在性，也不能在 `app` 包为另一个包的 `View` 定义方法。 |
| `native/modules/markdownview/draft_recovery.go:18–26` | `CaptureSessionDraft` 在 `draft == nil` **或** `cellEdit == nil` 时返回 `present=false`。 | 没有单元格编辑上下文的块草稿不能由该恢复 API 识别。 |
| 同文件第 46–48 行 | 内容等于 `editBase` 时返回 `present=false`。 | clean 单元格草稿与无草稿不能由该结果区分。 |
| `native/modules/markdownview/view.go:278–283` | `CompositionActive` 仅返回当前 draft 的 marked/composing 状态。 | 非 IME 的独立草稿仍可能返回 false。 |
| `native/modules/markdownview/draft.go:21–33` | `pendingDraft` 本身未导出，且 clean 草稿返回 false。 | 既不能跨包调用，其语义也不是所需“任意独立草稿均拒绝”。 |
| `native/modules/markdownview/view.go:245–275` | `Warnings` 调用 `refresh()`；普通 clean 草稿也不必产生 warning。 | 既非纯 readiness，也不能按文案推断可靠准入。 |
| `native/app/assets.go:605–629` 及 `assetTarget.current()` | 当前依赖恢复 API，并尝试 A8 Find guard；readonly/未保存检查早于 draft。 | 正是 F2 指出的缺陷；交换 if 顺序不能补足缺失能力。 |
| Markdown View 的全部非测试导出方法声明静态检索 | 导出方法为 Release、Warnings、CompositionActive、Export、Draw、NavigateOutlineItem、CurrentOutlineItem、Flush、RecoverDraft、DiscardDraft、CaptureSessionDraft；没有纯 draft 存在性检查方法。 | 无可在原三文件内直接消费的真实能力。不得用 Flush/Unmark/恢复/丢弃或 UI/反射探查替代。 |

在 App 内新增一个尚无人实现的接口并将缺失能力一律拒绝，只能使真实 Markdown idle 成功路径也拒绝，无法满足 O15/O16/O20/O25 等真实 Adapter 正向语义；用测试 wrapper 冒充真实 View 支持同样不能闭合。因此没有采取这种表面修复。

## 3. 最小扩域提案（未写入）

**只申请在原三文件之外新增一个 create-only 工程文件：**

`native/modules/markdownview/source_mutation_readiness.go`

当前该路径缺席。本次不请求修改 `contract.go`、`view.go`、`draft.go`、`draft_recovery.go` 或批次②的 `image_reference.go` / `image_reference_test.go`。

建议能力形状为 `func (v *View) SourceMutationReadinessError() error`，由 Markdown View 包内部直接判定真实 `v.draft != nil`，存在任何独立草稿即返回结构化 `ResourceDraftNotReady`；clean/dirty、单元格/普通块/fenced block 都不因内容相等而放行。该方法只读，不调用 refresh、CaptureSessionDraft、Flush、Unmark、Report、恢复/丢弃、焦点或调度函数，也不读复制草稿内容。不承担当期 Host 授权；缺失该可选能力时 App 侧拒绝新写。

App 在原 `assets.go` 内用局部可选接口消费该方法；现有 `Host.SourceMutationError` 继续仅承担挂载、owner、附件、输入等原合同核验，保留当前成功返回 nil 和真实输入错误原对象。原操作有效且输入准入满足后，draft readiness 先于 readonly/未保存检查；在重新准入和每个可重入 seam 后重复核验。不得增加第二 Host guard，不借用 A8 guard，不改原 mounted Changed 链。

原允许的 `markdown_image_reference_app_test.go` 继续承载反例，至少在 O17 内覆盖：无草稿成功、clean/dirty 单元格草稿、clean/dirty 块及 fenced 草稿、草稿与 readonly/未保存组合的错误优先级、草稿打开后回调重入导致提交拒绝；并比较真实 Buffer/selection/history/dirty、草稿内容与焦点、IO 次数及通知副作用。O11/O13/O16/O20/O25 已通过的原断言逐字保留。**以上均为拟补断言，本次没有加入或执行。**

此单文件申请只解决已证实的 F2 可见性阻断。F3 与批次② provider 的真实联合生命周期仍须在获准后的实现前继续核验：现有 `beginImageReferenceResource` 为包内方法，不能把复制一份 App 模型或手工置位 lease 当作已完成联接。本轮没有据此擅自追加导出 bridge、生命周期 API、额外文件或修改已通过后像，也不承诺仅加 readiness 即可关闭 F3。若后续证实另需扩域，应另列最小方案再报。

## 4. 三文件开工与停报后像

以下每件在开工核验及停报取证时均为普通文件、非符号链接、nlink=1；SHA-256 与指定 S421b 后像精确相同。没有生成新的修复后像。

| 文件 | 开工 bytes | 开工 SHA-256 | 停报 bytes | 停报 SHA-256 |
|---|---:|---|---:|---|
| `native/app/assets.go` | 37,684 | `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` | 37,684 | `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` |
| `native/app/reference.go` | 11,656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | 11,656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/app/markdown_image_reference_app_test.go` | 58,599 | `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` | 58,599 | `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` |

批次①②五个保护后像已重算匹配：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31,147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | 6,112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | 42,132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |

## 5. 逐项修复对照（如实列未实施）

| 清单条目 | 本轮状态／改动位置 | 断言状态 |
|---|---|---|
| 1 / F1：读后文件及目录身份、各 seam 授权、稳定归属删除与发布回执 | 未实施；停报前没有改 assets.go。 | 未新增；X141 指出的读回替换和 lstat→link 缺口仍在。 |
| 2 / F2：全部独立草稿纯 readiness、错误优先级 | **触发扩域停报**；证据与最小新增文件见第 2、3 节。 | O17 缺项仍在；提案未计作已加入断言。 |
| 3 / F3：16 MiB、同父阶段预约、实际取消/截止、联合 provider 生命周期 | 未实施；不得把内部 lease 模型当联合生命周期。 | O18/O22/O23 缺项仍在。 |
| 4 / F4：全部计费分支、真实孤儿路径与 retainedBytes | 未实施。 | O14 及相关分支缺项仍在。 |
| 5 / F5：失败收据完整事实、主次因、归属、格式错误映射、publication unknown | 未实施。 | O12/O14/O19/O24 的相关事实断言未补。 |
| 6 / F6：原 session 披露、后继 Message 隔离、完整路径与摘要/截断元数据 | 未实施。 | O26 旧 Tab 仍打开场景与真实 Issues 断言未补。 |
| 7：O12/O26 确定错误、各计划缺项、F1–F6 反例 | 未实施；O12 第 414 行错误预期及 O26 第 1029 行值类型 `retained` 保持现状，未称已修复。 | O14/O15/O17/O18/O19/O21/O22/O23/O24/O26 缺项均未补；O11/O13/O16/O20/O25 原断言原样保留。 |

## 6. 本轮完整源码 diff 与交付边界

**相对本轮开工 S421b 三文件的完整源码 diff 为空：0 个源码文件变更，0 行插入，0 行删除。** 三件精确前后像见第 4 节。没有把工作树相对 HEAD 的既有 S421/S421b 或其它写线差异归入本轮；没有通过回滚清空既有工作。

本轮唯一写入为本报告 `tasks/s426-result.md`。goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 不在本会话允许写入根内；遵照用户 fallback 保存于项目 tasks。没有尝试越权写 goals，没有冒称已写入 goals；可由有权限的控制方按实际报告后像归档。

**未运行声明：没有启动 Go、gofmt、test、vet、build、worker；没有运行产品测试；没有注册任何身份或写身份登记；O11–O26 全部保持 NOT_REGISTERED / NOT_RUN。没有 Git 修改、提交、推送、生产 provider 接入或包构建。** 静态取证、散列与源码阅读不作为运行验证。停报后等待 Bodhi/Root 对最小扩域方案决定，复审者仍为 X141。
