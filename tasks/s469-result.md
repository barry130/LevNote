# S469 结果：A17 导航旁路独立源码片（R61-Q2）

状态口径：旁路已作源码修复，运行未验。旁路债与五个原失败身份均保持 OPEN。独审者：X154。

## 前像 / 后像 pin

| 文件 | 字节数 | SHA-256 |
|---|---:|---|
| 前像 `native/app/outline.go` | 17,803 | `0fffaead8ec0f806e0d969e5838e16df0dd8d790ba16ac589f49bd548869ece0` |
| 后像 `native/app/outline.go` | 17,702 | `9a82ea28fd8319aa07d4e2342f41d15cb6cc945efd40aebdf70c7adaca6c5478` |

`outline.go` 前像与授权基线完全匹配。S465 第 81 行修复在本次前像中存在，本次改动未触及该处。除 `native/app/outline.go` 外，没有修改产品文件；本报告是任务要求的记录文件。

## 三要件逐项自证

1. **已有 View 原样复用**：`native/app/outline.go:518-523` 直接对 `t.View` 断言 `editor.OutlineNavigator` 并调用导航；不创建或替换 View。`Adapter.Create` 是否存在不再影响已挂载 View 的复用。
2. **无 View 时安全退出**：`native/app/outline.go:515-517` 在 `t.View == nil` 时返回既有的 `editor.ErrOutlineUnsupported`。不调用 `Create`，也不创建或丢弃 attach 闭包，等同于没有可导航视图。导航入口周围仍有当前 Tab 与上下文身份检查（`native/app/outline.go:451-463`）。
3. **不复制或削弱标准挂载检查**：本次没有改动 `native/app/view.go` 的标准挂载路径。owner、epoch、seal 及 attach/bind 检查仍只由该标准路径负责；旁路没有新增创建或挂载路径，也没有复制这些检查。

## 单文件可满足性

可以。缺口仅是导航函数在 `View` 为空时自行创建，而标准挂载本身已负责创建、attach、绑定及 owner/epoch/seal 检查。移除旁路创建并安全返回即可满足三项要求，无需增域申请。

## 完整 diff（前像 → 后像）

```diff
--- a/native/app/outline.go
+++ b/native/app/outline.go
@@ -512,11 +512,8 @@
 		}
 		return a.revealOutlineOffset(t, item.Offset)
 	case "preview", "split":
-		if t.Adapter == nil || t.Adapter.Create == nil {
-			return editor.ErrOutlineUnsupported
-		}
 		if t.View == nil {
-			t.View = t.Adapter.Create(a.editorHost(t))
+			return editor.ErrOutlineUnsupported
 		}
 		navigator, ok := t.View.(editor.OutlineNavigator)
 		if !ok {
```

未运行 Go 命令；运行与测试状态未验。
