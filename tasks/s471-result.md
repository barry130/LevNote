# S471 · A10-S1 P09 身份名与覆盖修正

日期：2026-12-01。范围仅 `native/modules/graphview/tags_reorder_ui_test.go`；按派工要求未运行任何 Go 命令，未改正式注册表。

目标文件开工前现场 pin：4,801 字节，SHA-256 `8a9c7b8a3d5fea335c95eb3f210d734a8f3b30a6b415116a6fe2d77e3e1e3637`。该值与 `tasks/s468-result.md` 记录的 S468 后像一致。

## 修正

- 子例名由 `CancelOutsideScroll` 精确改为预留身份 `CancelOutsideScrollZoom`。
- 在这个单一 `t.Run` 内顺序走四种真实 Tester 输入：`CancelPress`、按下后移到控件外并在外部释放、`Scroll`、`Pinch`。每次均从实际标签按钮捕获按下动作，再检查动作已退休且 Buffer 源文本与 History 未变。
- 四情景使用普通循环，没有增加子测试身份；其他测试断言未改。
- 可达性依据：vendored `ui.Tester` 实现了 `CancelPress`、`Move`、`Scroll`、`Pinch`；标签按钮处理 pointer-up cancel，标签面板处理 scroll/zoom 并调用 `invalidateTagActions`。移出时 UI 继续把释放送到按下控件；测试在移出后的外部释放处断言取消且不编辑。

## 后像与静态检查

目标文件后像：5,557 字节，SHA-256 `17fe8e4b781258e8ad5cbd9d5f2468195a6554a421ee8383fdfeda48a090eecf`。diff 仅涉及该目标文件的预留子例；报告文件为本交付记录。

没有运行 Go、gofmt、测试、vet 或 build。52 个身份继续 **NOT_REGISTERED / NOT_RUN**。本报告只记录源码静态修正，不声称测试可编译或通过。

具名独审者 X156 的复审尚未发生；本报告不替代其对本修正及 X153 项 4 闭合情况的独立结论。

## 完整源码 diff

```diff
@@
-	t.Run("CancelOutsideScroll", func(t *testing.T) {
-		v := reorderSourceView(tagsFixture(), nil)
-		_ = openReorderPanel(t, v, 760, 480)
-		g := reorderTarget(v, 1, tagMoveDown)
-		v.tagPress = g
-		v.graphInspectorScrollInput(ui.InputEvent{Kind: ui.InputZoom})
-		if v.tagPress.active { t.Fatal("zoom did not retire the captured action") }
+	t.Run("CancelOutsideScrollZoom", func(t *testing.T) {
+		for _, scenario := range []string{"pointer cancel", "move-out", "scroll", "zoom"} {
+			v := reorderSourceView(tagsFixture(), nil)
+			tester := openReorderPanel(t, v, 760, 480)
+			bounds, ok := tester.Find(tagActionLabel(tagMoveDown, 1))
+			if !ok { t.Errorf("%s: reorder action is not visible", scenario); continue }
+			x, y := bounds.X+bounds.W/2, bounds.Y+bounds.H/2
+			tester.Press(x, y)
+			if !v.tagPress.active { t.Errorf("%s: pointer did not capture reorder action", scenario); continue }
+			before, history := v.host.Buffer.String(), v.host.Buffer.History()
+			switch scenario {
+			case "pointer cancel":
+				tester.CancelPress()
+			case "move-out":
+				tester.Move(10, 10)
+				tester.Release(10, 10)
+			case "scroll":
+				tester.Scroll(x, y, 0, 32)
+				tester.Release(x, y)
+			case "zoom":
+				tester.Pinch(x, y, 1.1)
+				tester.Release(x, y)
+			}
+			if v.tagPress.active || v.host.Buffer.String() != before || v.host.Buffer.History() != history {
+				t.Errorf("%s: retained or applied the pressed action", scenario)
+			}
+		}
 	})
```
