**S457 定位完成：五项失败共享同一个可静态确定的挂载阻断机制。** 大纲工厂复用了会激活格式 Host 的构造函数，在 `tab.View == nil` 时提前设置 `formatHostActive=true`；标准挂载随后要求该值为 false，于是在 `Adapter.Create` 之前返回。

**报告未落盘。** goals 任务目录与项目 `tasks/` 均实测 `ST_RDONLY=true、W_OK=false`，两处都不存在 `s457-result.md`。以下为完整报告正文。本次未修改任何文件、未运行任何 Go 命令。

---

**S457 · Freeze-06 视图／场景存量失败静态定位报告**

**1．证据范围与确定性**

已读取交接说明、goals 原件及项目副本 `x148t-result.md`、五项测试源码和相关产品调用链。两份 X148t 报告逐字节相同；本次核对的 **26 个关键源码、测试及 MyGo 文件，其 bytes/SHA-256 全部与 Freeze-06 `frozen-inputs.json` 一致**，故下述定位适用于本次失败的冻结源码。

原始证据为：

`.localtools/bodhi-continuation/a9-smallchain-20261130-06/runs/test-s455-01/commands/test-01/test.jsonl`

实读大小 **1,718,517 B**，SHA-256：

`5b5ae815297ea8794a5451e571222015d6dde67e94ca870ed258efe593153464`

| 项目 | 原始 JSONL 行 | 实际失败停点 |
|---|---:|---|
| ① 最小尺寸只读 Mindmap | 196–200 | `app_test.go:1386`，等待 runner 超时 |
| ② Markdown 预览草稿导航 | 2813–2817 | `outline_builtin_test.go:158`，找不到“草稿段落” |
| ③ Markdown 分屏导航 | 2818–2830 | `outline_builtin_test.go:207`，导航前 `old=<nil>`，导航后才创建 View |
| ④ 只读隐藏节点拒绝 | 2839–2843 | `outline_builtin_test.go:308`，等待 runner 超时 |
| ⑤ Mindmap 分屏隐藏节点 | 2848–2852 | `outline_builtin_test.go:396`，View 为 nil，大纲三项齐备 |

静态分析能够确定共同断点；原日志没有记录该门禁的布尔值，因此“运行现场门禁值”仍需定向观测补证。修复后的完整行为尚未验证。

**2．五项共享的完整前置调用链与断点**

打开文件的共同入口为：

`newTestApp → New → Open → OpenMany → openRequests → addDocumentChecked → appendTab → configureTab`

测试没有 Window／UI dispatcher 时，`openRequests` 同步执行。`appendTab` 创建 Editor 和 Tab，`configureTab` 为内置格式选择 Adapter、设置 `Mode="preview"`，此时尚未调用 `Adapter.Create`。[打开入口](native/app/app.go:1016)、[同步执行分支](native/app/app.go:1164)、[Tab 创建](native/app/app.go:804)、[内置格式模式](native/app/plugins.go:319)。

五项测试都在创建 Tester 前设置 `ShowOutline=true`。随后：

1. `ui.NewTester` **自身就会渲染初始帧**：公开包装进入 `coreNewTesterWith`，后者在返回前调用 `settle()`；`settle()` 调用 `runFrame()`。因此第④项没有显式先调用 `tester.Frame()`，也不能解释为“没有任何 UI 帧”。[包装](native/vendor/github.com/egoist/mygo/ui/api_gen.go:1794)、[初始 settle](native/vendor/github.com/egoist/mygo/ui/headless.go:307)、[帧执行](native/vendor/github.com/egoist/mygo/ui/headless.go:320)。

2. `App.View` 先调用 `sidebar`，后调用 `documentView`。`Children` 的回调同步执行，故顺序确定。[侧栏调用](native/app/view.go:47)、[正文调用](native/app/view.go:118)、[同步 Children](native/vendor/github.com/egoist/mygo/ui/element.go:851)。

3. 大纲链为：

   `sidebar → outlineSidebar → ensureOutlineSnapshot → outlineSourceFor → factory(a.editorHost(t))`

   关键调用位于 [outline.go:81](native/app/outline.go:81)；前置入口分别在 [view.go:153](native/app/view.go:153)、[outline.go:93](native/app/outline.go:93)、[outline.go:186](native/app/outline.go:186)。

4. `editorHost(t)` 调用 `editorHostForMount`，并丢弃返回的 attach 闭包。后者在 `t.View==nil` 时执行：

   ```go
   t.formatHostActive = true
   ```

   这一步只构造了供大纲工厂使用的 Host，**没有创建或挂载 View**。[Host 包装](native/app/reference.go:268)、[提前激活](native/app/reference.go:179)。

5. 同帧进入 `documentView`。`mountPhaseCurrent(false)` 要求：

   ```go
   t.formatHostActive == builderEntered
   ```

   此时 `builderEntered=false`，而大纲已将 `formatHostActive` 置为 true，因此该条件失败；`mountEntryCurrent(false)` 失败后直接返回，尚未到达 `mountAdapter.Create(host)`。[阶段条件](native/app/view.go:647)、[总门禁](native/app/view.go:658)、[早退与 Create](native/app/view.go:755)。

6. 后续帧仍无法恢复：大纲控制器命中缓存，不会撤销此前的 Host 激活；`documentView` 对“有 Adapter、无 View、preview/split”路径也不重置该标记。[大纲缓存](native/app/outline.go:71)、[帧内绑定分支](native/app/view.go:672)。

因此稳定停留在：

```text
View=nil，Mode=preview/split，formatHostActive=true
→ mountEntryCurrent(false) 失败
→ 不调用 Adapter.Create
→ 下一帧仍处于相同状态
```

这与 `OutlineSource`“检查缓冲区而不挂载 View”的契约冲突。Markdown、Mindmap 两个大纲构造函数实际上都只保存 `host.Buffer`。[契约](native/ui/editor/contract.go:77)、[Markdown 工厂](native/modules/markdownview/outline.go:30)、[Mindmap 工厂](native/modules/graphview/outline.go:22)。

**3．逐项调用链、修复写域与验证边界**

**① `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable`**

测试打开 Mindmap，设置 Doc／Editor 只读、显示大纲、安装受控 exporter，创建 760×480 Tester 并补帧，然后在 `awaitExportCall` 超时。[测试入口](native/app/app_test.go:1370)。

实际执行在上述标准挂载门禁处终止。若挂载成功，后续应为：

`editorHostForMount → MindmapAdapter.Create → newSceneView → attach → bindSourceInput → Warnings/Draw → ensureScene → Host.BeginScene → App.beginScene → engineLane.submitPreview → engineLane.run → controlledExporter.Export`

对应证据：

- Host 复制 `SceneEngine`、绑定 `BeginScene`：[reference.go:246](native/app/reference.go:246)。
- readonly 且具备 SceneEngine 时创建 `sceneView`：[adapter.go:50](native/modules/graphview/adapter.go:50)。
- 标准赋值、attach 和重新绑定：[view.go:766](native/app/view.go:766)。
- `ensureScene → BeginScene`：[scene_preview.go:62](native/modules/graphview/scene_preview.go:62)。
- 创建任务并提交：[preview_worker.go:112](native/app/preview_worker.go:112)。
- lane 入队与实际 runner 调用：[engine_lane.go:77](native/app/engine_lane.go:77)、[engine_lane.go:194](native/app/engine_lane.go:194)。
- 受控 exporter 入 channel，等待函数只等待 channel／5 秒计时：[export_worker_test.go:49](native/app/export_worker_test.go:49)、[export_worker_test.go:80](native/app/export_worker_test.go:80)。

**补充修正：** 场景请求不必等画布绘制。标准路径先调用 `t.View.Warnings()`，而 `sceneView.Warnings()` 已调用 `ensureScene()`；`Draw()` 也调用它。[view.go:806](native/app/view.go:806)、[Warnings](native/modules/graphview/scene_preview.go:236)、[Draw](native/modules/graphview/scene_preview.go:300)。

**最小产品写域候选：** `native/app/outline.go`。  
**修复形态：** 大纲工厂使用无挂载副作用的数据 Host，避免提前激活格式 Host，保留标准挂载门禁。

静态可确定：本例在 Create 前被阻断；窗口尺寸、provider 缺失分支、lane 调度都尚未到达。需运行验证：实际 runner 请求、场景回传，以及原测试后续的标签／模式按钮／画布尺寸断言。

**② `TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange`**

测试打开预览、显示大纲、渲染三帧，然后通过 helper 查找“草稿段落”；查找失败时尚未执行点击、Compose 或 outline 激活。[测试](native/app/outline_builtin_test.go:140)、[helper](native/app/outline_builtin_test.go:58)。

执行链同样在 Create 前终止。日志中的“目标章／后章”有明确的大纲来源：`outlineSidebar` 为条目建立 Label 和 Text；它们不是正文已绘制的证明。[大纲行](native/app/outline.go:146)。

挂载成功后的正文路径应为：

`Markdown Adapter.Create → View.Draw/refresh → preview-list.Rows → drawPreviewRow → block → richText`

[Adapter](native/modules/markdownview/view.go:102)、[列表](native/modules/markdownview/view.go:456)、[预览行](native/modules/markdownview/rows.go:134)、[段落绘制](native/modules/markdownview/blocks.go:33)、[RichText](native/modules/markdownview/links.go:104)。

**最小产品写域候选：** `native/app/outline.go`，同①。  
**修复形态：** 解除大纲 Host 对标准 View 挂载的提前激活。

静态可确定：现有失败无需假设 RichText 或可视区域故障；正文 View 尚未创建。需运行验证：挂载恢复后“草稿段落”是否可见，以及 Compose、flush、导航和模式保持。若届时 View 已挂载而正文仍缺失，才有依据扩大到 `markdownview` 行列表／绘制写域。

**③ `TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset`**

测试先渲染 preview，再调用 `setMode("split")`、补两帧，保存 `view := tab.View`，然后激活 outline。[测试](native/app/outline_builtin_test.go:176)。

初始预览受共同门禁阻断。`setMode` 释放 presentation／大纲，再改变模式并绑定输入；下一帧大纲重新创建，又提前激活 Host，split 仍无法挂载。[setMode](native/app/view.go:855)、[释放大纲](native/app/app.go:1797)。

导航调用链为：

`activateSelectedOutlineItem → activateOutlineTarget → flush/resolve → navigateOutlineItem`

在 preview/split 中，`navigateOutlineItem` 发现 View 为 nil，直接执行：

```go
t.View = t.Adapter.Create(a.editorHost(t))
```

该路径绕过标准挂载门禁，解释了日志中的“导航前 nil、导航后才有 Markdown View”。随后调用 `NavigateOutlineItem`，split 再通过 `Editor.Reveal` 定位 UTF-16 offset。[激活入口](native/app/outline.go:310)、[导航调用](native/app/outline.go:458)、[旁路创建](native/app/outline.go:507)、[Markdown 导航](native/modules/markdownview/outline.go:139)、[源码 reveal](native/app/outline.go:541)。

**最小产品写域候选：** 共同阻断修复仍为 `native/app/outline.go`。  
**修复形态：** 让分屏帧在导航前完成标准挂载，使导航复用现有 View。

旁路创建的 Host attach 隐患见第4节。需运行验证：导航前 View 非 nil、导航后身份相同、选择位置等于目标 UTF-16 offset；现有失败没有证明 offset 算法错误。

**④ `TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation`**

测试设置 readonly、ShowOutline 和受控 exporter 后创建 Tester，随即等待 exporter。[测试](native/app/outline_builtin_test.go:293)。

`NewTester` 已执行初始帧；共同门禁阻止创建 `sceneView`，故没有机会进入 `Warnings/Draw → ensureScene`。请求链及最小修复域与①相同。

若场景成功回传，`sceneView.NavigateOutlineItem` 会先检查场景是否可用，再通过 scene index 查目标；目标不存在时返回 `ErrOutlineReadOnlyHidden`。[场景导航](native/modules/graphview/scene_preview.go:266)。

**最小产品写域候选：** `native/app/outline.go`。  
**修复形态：** 大纲建立不激活视图 Host，允许 readonly 场景按标准路径启动。

静态可确定：现有失败没有执行到隐藏节点拒绝及无变更断言。需运行验证：受控场景的可见节点、拒绝错误，以及源码、版本、选择均保持不变。不能把当前超时归因于隐藏节点判定。

**⑤ `TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo`**

测试打开可编辑 Mindmap、切 split、显示大纲、创建 Tester 并补帧，然后检查 View 与三项 outline。[测试](native/app/outline_builtin_test.go:379)。

大纲工厂独立解析 Buffer，遍历包括折叠后代在内的树，因此能列出 root／branch／hidden；但它构造 Host 的副作用同时阻断标准 View 挂载。[大纲解析与遍历](native/modules/graphview/outline.go:30)。

本例未设置 readonly。正常创建的是可编辑 `newView`，不依赖 readonly exporter，因此“缺少受控 exporter”不能解释该失败。[Adapter 分支](native/modules/graphview/adapter.go:50)。

后续本应通过 graph `NavigateOutlineItem → collapsedAncestors → applyMindmapMutationSelection` 展开祖先，并检查选择和 undo／redo；现有失败尚未到达这些步骤。[导航实现](native/modules/graphview/outline.go:139)。

**最小产品写域候选：** `native/app/outline.go`。  
**修复形态：** 消除大纲创建对 format Host 激活状态的污染，恢复 split 标准挂载。

需运行验证：View 身份、展开事务、源码选区，以及 undo／redo 的原文和选择恢复。

**4．独立发现：导航直接创建 View 丢失 Host attach**

这是静态可确定的相邻生命周期缺陷，**不是五项失败的共同前因**：

- `editorHostForMount` 在 View 为 nil 时捕获 `owner=nil`，只有返回的 attach 闭包能把 owner 更新为新 View。[reference.go:189](native/app/reference.go:189)、[attach](native/app/reference.go:257)。
- `editorHost()` 丢弃 attach。[reference.go:279](native/app/reference.go:279)。
- outline 导航通过该包装直接创建 View，未调用 attach，也没有在该路径重新绑定 source input。[outline.go:518](native/app/outline.go:518)。
- 因而该 Host 捕获的 owner 仍为 nil；其 `Changed` 所用 current 检查失败，`SourceMutationError` 的 owner 检查也会拒绝。[current](native/app/reference.go:194)、[SourceMutationError](native/app/reference.go:205)、[Changed](native/app/reference.go:218)。

这解释了为什么“导航后出现了 View”不能证明生命周期已正确恢复。具体哪些后续用户操作受影响，仍须定向验证，不能据此宣称已发生数据丢失。

**候选写域：** `native/app/outline.go`、`native/app/view.go`、`native/app/reference.go`。  
**修复形态：** 让导航所需的惰性创建复用同一套受保护的 Create／attach／bind 流程。该项应单独审查，不能通过删除 owner、epoch、seal 门禁处理。

**5．供 Root 裁定的派单边界与受控验证**

建议先裁定一个共同根因修复域，避免按五项表象分别修改渲染器：

| 裁定项 | 候选文件 | 边界 |
|---|---|---|
| 共同阻断的最小产品修复 | `native/app/outline.go` | 大纲构造使用无挂载副作用的 Host；两个内置工厂只需 Buffer |
| 五项回归及观测断言 | `native/app/app_test.go`、`native/app/outline_builtin_test.go` | 保留原失败断言，补充挂载与身份观测 |
| 导航旁路生命周期修复 | `outline.go`、`view.go`、`reference.go` | 单独裁定是否纳入；统一 Create／attach／bind |
| 暂无证据支持的写域 | `markdownview/blocks.go`、预览列表、`graphview/scene_preview.go`、engine lane | 当前执行在这些路径前已中断 |

后续获授权的一次定向运行应使用新证据目录，并至少记录：

- 大纲工厂调用前后：`View`、`formatHostActive`；用例未挂载时，大纲创建应保持 `View=nil` 且不改变挂载激活状态。
- 标准挂载：Create 次数、attach 结果、挂载后 View 身份与 source binding 是否 current。
- 两项 readonly：请求进入 runner、回传并交付成功，再执行原有画布或隐藏节点断言。
- Markdown preview：正文实际可见后执行原 Compose／flush／导航断言。
- 两项 split：导航前 View 非 nil；导航后复用同一身份，再执行 UTF-16／选择／undo／redo 断言。
- 导航旁路若保留：单独验证新建 View 的 Host owner 与绑定有效，真实编辑能够经过既有通知链。

**共同挂载阻断、补帧无效、标题可来自大纲、以及旁路丢失 attach，均已静态定位。修复后五项能否全部通过、后续是否暴露独立问题，仍须上述受控运行；本次没有运行或通过声明。**