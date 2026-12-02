# S454b / X148r 续审交付

日期：2026-11-30  
范围：A9 四项缺陷的 Freeze-05 续作复审与最小修复  
Go：未运行。

## 审计结论

先以 `.localtools/bodhi-continuation/a9-smallchain-20261130-05/freeze-readback-02.json` 的 Freeze-05 pins 重建产品树基线，再核对当前盘面。产品树共核对 568 个冻结文件；只有下列三件指定写域文件与冻结像不一致，且差异均属于 S454 四项修复：

- `native/app/assets.go`
- `native/app/app_test.go`
- `native/app/markdown_image_reference_app_test.go`

`native/app/workspace.go` 仍与冻结像一致（16,912 bytes，SHA-256 `942738899a8a55ba4ab82ac1cbdcd25dfb222b613d86696ffbc7a883f0807a29`）。其余产品树文件也均与冻结 pins 一致。盘上已有的历史源码/证据目录未被本续作修改；未发现相对 Freeze-05 产品树的四项之外改动，未回滚任何文件。

## 四项逐项状态

### 1. cleanup 孤儿摘要（`native/app/assets.go`）— 已完成

X148q §2 判定的故障是：发布后校验错误与清理错误用 `errors.Join` 组合后，旧实现以组合错误串重建 `Detail`/`DetailSHA256`，ledger 清空 `Cause` 后无法核对真实的 published verification cause。

当前代码 `assetError`（约 339–365 行）沿 `errors.Join` 的首个实际 cause 取摘要；`assetFacts`（约 377–389 行）在已有 `ResourceError` 被包装时保留其既有 Detail、截断标志、原始长度和摘要，只更新 Cause/发布事实。因而保留完整 orphan 路径，同时 ledger 清空 Cause 后仍能由摘要身份核对实际校验原因。

### 2. admission 顺序（`native/app/assets.go`）— 已完成

X148q §2 判定的故障是：`:722` 附近先执行 `SourceMutationError`，遮住同一 View 同时存在的草稿拒绝原因及 R51 优先级。

当前 `readinessError`（约 721–747 行）的顺序是：identity/host 与 authority 检查 → `SourceMutationReadinessError`（draft）→ mounted `SourceMutationError` → composing/input 检查 → readonly → unsaved → mode/selection。该调整只调用纯检查 seam，没有 flush 草稿、文件 IO 或其他副作用。

### 3. 只读思维导图预览 frame（`native/app/app_test.go`）— 已完成

X148q §2 将失败定位为测试编排：创建 `ui.Tester` 后没有 frame，受控 exporter 请求尚未被驱动。

`TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable` 在等待 exporter 前新增 `tester.Frame()`（约 1385 行）；测试名称、子例结构与断言均未改动。

### 4. retired report 清理生命周期（`native/app/markdown_image_reference_app_test.go`）— 已完成

X148q §3 判定的挂起来自只设置 `a.shuttingDown` 后，`t.Cleanup(a.Shutdown)` 再次进入 `workspace.go` 的等待分支，而没有第一次 Shutdown 去关闭 `shutdownJoined`。

`TestA9AssetRetiredReportCannotReachSuccessor` 现在调用 `a.Shutdown()`（约 1919 行），走完整的 shutdown/join 生命周期；测试仍检查旧报告只写入原 App issue sink、不得改 successor message，且 shutdown 后迟到报告不能再写入。`workspace.go` 未改动。

## Freeze-05 前后像

| 文件 | Freeze-05 | S454b 当前 |
|---|---:|---:|
| `native/app/assets.go` | 56,152 bytes / `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` | 56,197 bytes / `013ed2422548b196673f6f3185dee3737b608f50c9f6123348d16de8e47aaa52` |
| `native/app/app_test.go` | 60,186 bytes / `7d77b79407c0ecf2d3eff9651db6630d16d7ce4584e2567f65ac5a536259e61c` | 60,202 bytes / `54998cde573bb474a8b64c9fba29bab67ee52b83fabc1a74822dafe05d13f762` |
| `native/app/markdown_image_reference_app_test.go` | 108,047 bytes / `b58271d46a714ecf35afdd0cb76c1bfe72267baab41787e4435af9e52b109e38` | 108,033 bytes / `b2f3094cf9a432369135f7f0937225a4ea76e238a78af1de855700c05dd92b56` |

## 相对冻结像的完整 diff

### `native/app/assets.go`

```diff
--- Freeze-05/native/app/assets.go
+++ S454b/native/app/assets.go
@@ -340,7 +340,16 @@
 	if cause == nil {
 		cause = errors.New("资源处理失败")
 	}
-	detail := cause.Error()
+	var detailCause func(error) error
+	detailCause = func(value error) error {
+		var joined interface{ Unwrap() []error }
+		if errors.As(value, &joined) {
+			causes := joined.Unwrap()
+			if len(causes) > 0 && causes[0] != nil { return detailCause(causes[0]) }
+		}
+		return value
+	}
+	detail := detailCause(cause).Error()
 	raw := []byte(detail)
 	result := &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: code, Stage: stage,
 		Policy: editor.ResourcePolicyID, Path: path, Detail: detail, Cause: cause}
@@ -371,10 +380,7 @@
 	if !errors.As(err, &detail) { detail = assetError(editor.ResourceIOFailed, "asset", p.Path, err) } else {
 		copy := *detail
 		if err != detail {
-			combined := assetError(copy.Code, copy.Stage, copy.Path, err)
 			copy.Cause = err
-			copy.Detail, copy.DetailTruncated = combined.Detail, combined.DetailTruncated
-			copy.DetailOriginalBytes, copy.DetailSHA256 = combined.DetailOriginalBytes, combined.DetailSHA256
 		}
 		detail = &copy
 	}
@@ -719,6 +725,11 @@
 		if err := t.authority(); err != nil { return err }
 		if !t.identityCurrent() { return stale() }
 	}
+	readiness, ok := t.owner.(interface { SourceMutationReadinessError() error })
+	if !ok { return assetError(editor.ResourceDraftNotReady, "readiness-unavailable", t.path, nil) }
+	err := readiness.SourceMutationReadinessError()
+	if !t.identityCurrent() { return stale() }
+	if err != nil { return err }
 	// Preserve the mounted Editor's actual input error, without wrapping it.
 	if err := t.host.SourceMutationError(t.owner); err != nil { return err }
 	if !t.identityCurrent() { return stale() }
@@ -728,11 +739,6 @@
 		if !t.identityCurrent() { return stale() }
 		if composing { return assetError(editor.ResourceInputNotReady, "admission", t.path, nil) }
 	}
-	readiness, ok := t.owner.(interface { SourceMutationReadinessError() error })
-	if !ok { return assetError(editor.ResourceDraftNotReady, "readiness-unavailable", t.path, nil) }
-	err := readiness.SourceMutationReadinessError()
-	if !t.identityCurrent() { return stale() }
-	if err != nil { return err }
 	if t.docReadOnly || t.readOnly { return assetError(editor.ResourceReadOnly, "admission", t.path, nil) }
 	if t.isNew || t.path == "" { return assetError(editor.ResourceUnsavedDocument, "admission", t.path, nil) }
```

### `native/app/app_test.go`

```diff
--- Freeze-05/native/app/app_test.go
+++ S454b/native/app/app_test.go
@@ -1382,6 +1382,7 @@
 	runner := newControlledExporter()
 	a.exporter = runner
 	tester := ui.NewTester(a.View, 760, 480)
+	tester.Frame()
 	call, job := awaitExportCall(t, runner), a.previewJob
 	call.response <- previewSuccess()
 	awaitPreviewDone(t, job)
```

### `native/app/markdown_image_reference_app_test.go`

```diff
--- Freeze-05/native/app/markdown_image_reference_app_test.go
+++ S454b/native/app/markdown_image_reference_app_test.go
@@ -1916,7 +1916,7 @@
 		t.Fatal("bounded diagnostic lost the original cause identity or full path")
 	}
 	before := len(a.Issues)
-	a.shuttingDown.Store(true)
+	a.Shutdown()
 	if newAssetReportSession(a, oldTab, oldOwner).retire(diagnostic) || len(a.Issues) != before {
 		t.Fatal("shutdown allowed late completion to mutate UI issue state")
 	}
```

以上 diff 是三件文件相对 Freeze-05 像的完整差异；没有改动 `workspace.go` 或其他产品文件。

## 验证边界

只做了文件内容、字节数、SHA-256、冻结清单与产品树基线的静态核对。按任务要求未运行 Go、`go test`、`go vet`、`go build` 或其他 Go 命令；因此本报告不宣称测试通过。
