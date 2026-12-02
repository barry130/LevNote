已按 X141 最小清单修复批次②，仅改动 `image_reference.go` 与 `image_reference_test.go`。开工时两文件均匹配 S413 后像；批次①三文件收尾哈希也与基线一致。

| 清单项 | 改动位置 | 新增断言 |
|---|---|---|
| 1 | 测试 provider 独立签发并记录 operation、target、mount、input lease | O05 逐类拒绝伪造 lease；O06 覆盖 lease 退休及 B→A→B 后旧 lease 仍无效 |
| 2 | O08 与独立的 `logicalTimeout()` 回调路径 | 超时撤销授权；请求仍运行时保留预约、未自动重试，迟到结果才释放预约 |
| 3 | O09 错误矩阵 | missing、permission、invalid、decode、budget、canceled、timeout 分别核对 stage/code/cause/range；每项只披露一次，并检查源码、选择、历史、草稿、IME 与焦点不变 |
| 4 | O07 迟到回调场景 | A 的迟到结果释放自身且不影响 B；B 随后仍可完成，状态与报告不受影响 |
| 5 | `image_reference.go` 终态处理；O07 回归场景 | 覆盖完成后 cancel，以及 `ResourceResult.Release` 重入 cancel 和再次投递 |
| 6 | 未改 `linkReleased` | 结论见下文 |

终态处理存在待修缺陷：原流程在外部 `Release()` 后才设 `finished`，且完成后仍留有 provider cancel 句柄。现已在所有终态路径的外部释放或回调前锁定终态、清除取消句柄，并令 `retire()` 对已完成操作直接返回。对应的完整产品代码差异：

```diff
@@
 func (op *markdownResourceOperation) current() bool {
     return op != nil && op.active && !op.finished && !op.retired && op.view != nil &&
         op.view.linkReleased == op.viewRelease && resourceRequestHasAuthority(op.view, op.request)
 }
 
+func (op *markdownResourceOperation) finish() {
+    if op == nil || op.finished {
+        return
+    }
+    // Lock the terminal state before any result release or caller callback can
+    // reenter this operation. A completed request must never call provider cancel.
+    op.finished = true
+    op.active = false
+    op.cancelProvider = nil
+}
+
@@
     if op.finished || op.retired || !op.current() {
+        op.finish()
         if result != nil {
             result.Release()
         }
-        op.finished = true
         return
     }
     if err != nil {
+        op.finish()
         if result != nil {
             result.Release()
         }
-        op.finished = true
         if !resourceAuthorityRetired(err) && op.disclose != nil {
             op.disclose(err)
         }
         return
     }
     if result == nil {
-        op.finished = true
+        op.finish()
         if op.disclose != nil {
             op.disclose(markdownResourceFailure(editor.ResourceInvalidRequest, "completion", errMarkdownResourceAuthority))
         }
         return
     }
     if result.Identity() != op.request.Identity() {
+        op.finish()
         result.Release()
-        op.finished = true
         return
     }
-    op.finished = true
+    op.finish()
     if op.present == nil {
         result.Release()
         return
@@
 func (op *markdownResourceOperation) retire() {
-    if op == nil || op.retired {
+    if op == nil || op.finished || op.retired {
@@
     }
     if op.finished {
-        op.cancelProvider = cancel
-        op.retire()
         return nil, markdownResourceFailure(editor.ResourceUnsupportedFeature, "provider", errMarkdownResourceSynchronous)
     }
```

`linkReleased` 仍是 `uint64`，理论上同一 View 经历 \(2^{64}\) 次递增会回绕并复用代际。本批未扩大写域去改 `view.go`；将其记录为已知理论界限。

新后像：

- `image_reference.go`：6,112 bytes，SHA-256 `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33`
- `image_reference_test.go`：42,132 bytes，SHA-256 `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b`

O05–O10 保持 **NOT_REGISTERED / NOT_RUN**。未运行 Go、gofmt、测试、vet、build 或 worker，也未登记身份。静态核对了两文件哈希、尾随空白及批次①三文件哈希；批次①基线仍匹配。X141 独立复审尚未发生。

指定的 goals 任务目录不可写，因此未能将报告保存为该目录下的 `s418-result.md`；本答复包含完整交付报告。