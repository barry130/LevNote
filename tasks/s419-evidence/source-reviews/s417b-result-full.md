# S417B 结果：A15 Tab 产品修复源码实现

状态：唯一产品文件已按批准设计修改并停写，交 X134 做源码后像复审。未运行 Go、测试、构建或格式化工具。

## 设计依据与范围

- X134 设计复审：PASS，可实现；无需修改 `native/ui/editor/editor.go`。
- 设计包：`.localtools/bodhi-continuation/a15-tab-productfix-design-r49-20261129/`。
- `DESIGN.md` SHA-256：`05a43cdd4a1a56ecc568dc883612a441ff27c75358125345c1b6e7e84c26391a`。
- 唯一产品文件：`native/app/source_language_rename.go`。
- 报告指定的 goals 目录在本执行环境可写根之外，无法在该目录创建文件。本报告保存于 `/tmp/s417b-result.md`。

## 前像与后像

| 对象 | bytes | SHA-256 |
|---|---:|---|
| `source_language_rename.go` 前像（本席位首次编辑前保存） | 28,651 | `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` |
| `source_language_rename.go` 后像（工作区回读） | 31,463 | `e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323` |

前像与后像 SHA-256 分别对保存的前像副本和最终工作区文件计算；最终文件与后像副本的 SHA-256 相同。

## 与批准设计逐项对照

| 设计项 | 实现核对 |
|---|---|
| 展示所属编辑器接线 | 展示打开后，核对 `presentationTab/Doc/Input/Buffer/Route/Mode` 与捕获的原目标；只对 `d.original.input`（同时等于原 Tab.Editor 和 `presentationInput`）接线。安装前再次要求 `TabNavigation == nil`；既有回调时沿命令错误披露路径返回且不覆盖。源码位置约 231–297 行。 |
| 回调准入 | 回调检查当前 `d`、名称字段/Buffer、presentation 代际与有效性、原 Tab/Doc/Editor/Buffer/route/mode 身份；之后调用既有 `sourceRenameInputError()`、`sourceRenameOriginalValid(d)`，有预览时调用 `sourceRenameRequestValid`。编辑器现有 `InputActionError()` 仍先于回调执行；`editor.go` 未修改。约 261–295 行。 |
| 拒绝路径 | 回调仅返回现有准入/失效错误，不调用聚焦、输入结算、文档编辑或键重放。编辑器原有错误出口消费本次按键并披露错误；该出口未修改。通过时只返回 `nil`，交由既有 MyGo 路径移动焦点。 |
| 绑定所有权与撤销 | `tabNavigationInput` 仅在成功写入回调后记录。释放先从 `s.rename` 摘下当前 `d`，立即对该 `d` 保存的编辑器清空回调，然后释放名称字段。约 402–423 行。 |
| 四种撤销情形 | 关闭、取消、退休及新展示替换仍走现有 `releaseSourceRename()` 生命周期；本次只扩展该统一释放点。旧展示没有延迟清理路径，不能清除新展示绑定。 |
| 默认 Tab 语义 | 解绑恢复 `TabNavigation == nil`；默认缩进/反缩进处理、MyGo 焦点顺序与 vendor 均未修改。 |

## 其他文件 pin

以下 pin 在本次首次编辑前记录，并在完成回读时复核一致：

| 文件 | SHA-256（前后相同） |
|---|---|
| `native/ui/editor/editor.go` | `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb` |
| `native/app/source_language_rename_tab_a15_test.go` | `7811d1f91b12e1176c6768d4b4563611b285b66e6805b67a51d783d16711cb7d` |
| `native/ui/editor/tab_navigation_a15_test.go` | `18d0e607da2ac0f72e72426c3927239116c0d705efdf2dc81a2e08c1882a6c01` |

此次没有写入第三个产品文件、测试文件或 vendor。测试文件在席位开始时已是未跟踪工作区文件；这里的 pin 表示其席位前后字节未变化。

## 实际差异全文

```diff
--- a/native/app/source_language_rename.go
+++ b/native/app/source_language_rename.go
@@ -21,17 +21,18 @@
 // original is the OPEN target, including every directed source selection. It
 // never follows a caret or a newer snapshot. Only explicit OPEN replaces it.
 type sourceRenameDialog struct {
-	original      *sourceLanguageOwner
-	utf16Offset   int
-	byteOffset    int
-	selectedRange bool
-	field         *editor.Editor
-	buffer        *text.Buffer
-	epoch         uint64
-	request       *sourceRenameRequest
-	patch         []text.PatchEdit
-	previewRows   []sourceLanguageRow
-	focus         bool
+	original           *sourceLanguageOwner
+	utf16Offset        int
+	byteOffset         int
+	selectedRange      bool
+	field              *editor.Editor
+	buffer             *text.Buffer
+	tabNavigationInput *editor.Editor
+	epoch              uint64
+	request            *sourceRenameRequest
+	patch              []text.PatchEdit
+	previewRows        []sourceLanguageRow
+	focus              bool
 }
 
 // Each explicit preview gets its own small name snapshot and operation seal.
@@ -227,9 +228,25 @@
 	if !a.closeSourceLanguagePresentation() {
 		return errSourceLanguageSuperseded
 	}
+	if original.input == nil || original.tab == nil || original.doc == nil || original.buffer == nil ||
+		original.tab != t || original.doc != t.Doc || original.input != t.Editor || original.buffer != t.Doc.Buffer ||
+		original.route != t.sourceLanguageRoute || original.mode != t.Mode {
+		return errors.New("重命名原目标编辑器已失效")
+	}
+	if original.input.TabNavigation != nil {
+		return errors.New("原目标编辑器已有 Tab 导航回调，无法打开重命名")
+	}
 	if err := a.openSourceLanguagePresentation(); err != nil {
 		return err
 	}
+	if !a.sourceLanguagePresentationCurrent() || s.presentationTab != original.tab || s.presentationDoc != original.doc ||
+		s.presentationInput != original.input || s.presentationBuffer != original.buffer ||
+		s.presentationRoute != original.route || s.presentationMode != original.mode {
+		return errSourceLanguageSuperseded
+	}
+	if original.input.TabNavigation != nil {
+		return errors.New("原目标编辑器已有 Tab 导航回调，无法打开重命名")
+	}
 	original.session, original.activation, original.request = s.session, s.activation, s.request
 	b := text.NewWithLimit(seed, sourceRenameNameBytes)
 	b.SetHistoryLimits(32, 64<<10)
@@ -241,6 +258,43 @@
 	s.intent = sourceLanguageIntent{operation: code.ServiceRename, limits: code.DefaultServiceLimits()}
 	s.status, s.reason, s.message = sourceLanguageIdle, "", message
 	presentation := s.presentation
+	if err := a.sourceRenameOriginalValid(d); err != nil {
+		a.releaseSourceRename()
+		return err
+	}
+	sourceInput := d.original.input
+	if sourceInput == nil || sourceInput != d.original.tab.Editor || sourceInput != s.presentationInput ||
+		s.presentationTab != d.original.tab || s.presentationDoc != d.original.doc || s.presentationBuffer != d.original.buffer ||
+		s.presentationRoute != d.original.route || s.presentationMode != d.original.mode || !a.sourceLanguagePresentationCurrent() {
+		a.releaseSourceRename()
+		return errSourceLanguageSuperseded
+	}
+	if sourceInput.TabNavigation != nil {
+		a.releaseSourceRename()
+		return errors.New("原目标编辑器已有 Tab 导航回调，无法打开重命名")
+	}
+	sourceInput.TabNavigation = func() error {
+		if s.rename != d || d.field != field || d.buffer != b || field.Buffer != b ||
+			d.tabNavigationInput != sourceInput || s.presentation != presentation ||
+			!a.sourceLanguagePresentationCurrent() || d.original == nil || d.original.input != sourceInput ||
+			d.original.tab == nil || d.original.tab.Editor != sourceInput || s.presentationTab != d.original.tab ||
+			s.presentationDoc != d.original.doc || s.presentationInput != sourceInput ||
+			s.presentationBuffer != d.original.buffer || s.presentationRoute != d.original.route ||
+			s.presentationMode != d.original.mode {
+			return errors.New("重命名文档 Tab 导航已失效")
+		}
+		if err := a.sourceRenameInputError(); err != nil {
+			return err
+		}
+		if err := a.sourceRenameOriginalValid(d); err != nil {
+			return err
+		}
+		if d.request != nil {
+			return a.sourceRenameRequestValid(d.request)
+		}
+		return nil
+	}
+	d.tabNavigationInput = sourceInput
 	field.TabNavigation = func() error {
 		if s.rename != d || d.field != field || d.buffer != b || field.Buffer != b || s.presentation != presentation || !a.sourceLanguagePresentationCurrent() {
 			return errors.New("重命名名称字段已失效")
@@ -354,6 +408,10 @@
 	// Detach before releasing native geometry; field callbacks cannot retire a
 	// replacement dialog opened by another callback.
 	s.rename = nil
+	if d.tabNavigationInput != nil {
+		d.tabNavigationInput.TabNavigation = nil
+		d.tabNavigationInput = nil
+	}
 	d.request, d.patch, d.previewRows = nil, nil, nil
 	d.original = nil
 	if d.field != nil {
```

## 未运行声明与交接

未运行 Go 命令、测试、构建或格式化工具；未声称编译、行为测试或产品验收通过。实现已停写，下一步由预先具名的 X134 复审源码后像；在源码复审和后续冻结/运行授权前不继续修改或运行测试。
