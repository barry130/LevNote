# S465 结果：A17 独立源码片——outline 工厂挂载阻断修复（R59-Q2）

日期：2026-12-01  
范围：仅 `native/app/outline.go` 第 81 行的大纲工厂 Host 构造。  
状态：共同阻断已作源码修复，运行未验。五个原失败身份均保持 `OPEN`。独审者：X150（本报告未自审，待另一会话独立审查）。

## 修改与文件 pin

将大纲工厂收到的 Host 改为在调用点构造的只含文档数据元信息的 `editor.Host`，不再调用 `a.editorHost(t)`。

- 文件：`native/app/outline.go`
- 字节数：17803
- SHA-256：`0fffaead8ec0f806e0d969e5838e16df0dd8d790ba16ac589f49bd548869ece0`
- 编码：UTF-8

## 四点自证

1. **工厂仍取得当前文档 Buffer。** 调用点明确传 `Buffer: t.Doc.Buffer`。大纲数据源没有换成 View、快照或其他缓冲区。内置 Markdown 与 Mindmap 工厂分别在 `native/modules/markdownview/outline.go` 的 `newOutlineSource`、`native/modules/graphview/outline.go` 的 `newMindmapOutlineSource` 中保存 `host.Buffer`；已安装源码大纲工厂在 `native/modules/modules.go` 中将 Host 交给 `sourceview.NewOutline`，后者同样以 `host.Buffer` 建立数据源。

2. **调用点构造前后 `tab.View`、`formatHostActive` 与 epoch 不变。** 新表达式仅读取 `t.Doc.Buffer`、`t.Doc.ReadOnly`、`t.Doc.Path` 并构造普通 Host；它不读写 `t.View`、`t.formatHostActive` 或 `t.formatHostEpoch`，也不调用任何挂载 Host 构造器。此前 `native/app/reference.go` 的 `editorHostForMount` 在 `t.View == nil` 时会设置 `t.formatHostActive = true`，现调用不再进入该函数。内置与已安装大纲工厂仅保存 Buffer/config，不修改 Tab 挂载状态。这里是静态源码结论，未运行验证。

3. **标准挂载仍独占 Create/attach 路径，大纲不再提前触发或阻断它。** `native/app/view.go` 的 `documentView` 仍先经 `mountEntryCurrent(false)` 检查，再构造 `editorHostForMount` Host，并顺序调用 `mountAdapter.Create(host)`、`attachCreatedView(createdView)`、`a.bindSourceInput(t)`。大纲调用既不创建 View，也不置 `formatHostActive`；因此 S457 所述“Host 构造先激活、随后标准挂载的 `mountPhaseCurrent(false)`/`mountEntryCurrent(false)` 失败”的共同阻断前因已从大纲路径移除。导航旁路（`outline.go` 约第 519 行）丢弃 attach 闭包的问题留待 A17，不在本片处理。

4. **owner、epoch、seal 门禁未改。** 本片源码 diff 只有第 81 行一个调用表达式替换；`reference.go` 中的 owner/attachment/terminal-seal 检查和 `view.go` 中的 epoch、seal、挂载阶段检查均不在改动范围，全文 diff 如下，可供 X150 独立核对。

## 完整源码 diff

```diff
diff --git a/native/app/outline.go b/native/app/outline.go
index cba91db..d9718fb 100644
--- a/native/app/outline.go
+++ b/native/app/outline.go
@@ -78,7 +78,7 @@ func (a *App) outlineSourceFor(t *Tab) (editor.OutlineSource, error) {
 	if a.OutlineSource != nil || a.OutlineTabID != 0 || a.OutlineBuffer != nil {
 		a.releaseOutline()
 	}
-	source := factory(a.editorHost(t))
+	source := factory(editor.Host{Buffer: t.Doc.Buffer, ReadOnly: t.Doc.ReadOnly, Path: t.Doc.Path})
 	if source == nil {
 		return nil, editor.ErrOutlineUnsupported
 	}
```

源码文件 SHA-256 对应修改后的 17803 字节文件；以上 diff 是本片产品源码的完整 diff。

## 原失败身份状态

以下五项按 R59-Q2 均保持 `OPEN`，没有据源码静态修复关闭：

- `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable`
- `TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange`
- `TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset`
- `TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation`
- `TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo`

## 验证边界

未运行任何 Go 命令（test、vet、build 均未运行）。只做了源码读取、grep、Git diff、文件类型/字节数/SHA-256 静态核对。状态口径仅为：**共同阻断已作源码修复，运行未验**。下一步由具名独审者 X150 对本报告所列 diff 与四点依据独立审查；后续运行与五项回归留待 A17 集成轮授权。
