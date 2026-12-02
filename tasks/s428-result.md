# S428b · A9 基础片批次③接续修复报告

日期：2026-11-30（UTC）。执行者：星驰，S428b，续 S421/S421b/S426/S427/S428；写者席位：A9-SHARED-HOST。预先具名复审者：X141。

## 结论与范围

我先逐文件读回盘上现状，再在 S428 已有修改上继续补写；没有回滚或重做 S428 已完成内容。R51、R52、S428 任务书和 X141d 第 5 节均已消费。五文件写域保持为：

- `native/app/assets.go`
- `native/app/reference.go`
- `native/app/markdown_image_reference_app_test.go`
- `native/modules/markdownview/source_mutation_readiness.go`
- `native/modules/markdownview/image_reference_controlled.go`

盘上 S428 基线核对结果：`assets.go` `97d45f79…`、`reference.go` `369c3cbf…`、测试文件 `5f238dba…`，readiness `e58126e7…`，bridge `42fa855c…`。两个新增文件已存在，未被覆盖；形状逐项符合 R51/R52：readiness 只读取 `v.draft` 并返回 `ResourceDraftNotReady`，不捕获、刷新、Flush、Unmark、Report、恢复或调度；bridge 的唯一导出方法签名与 R52 完全一致，方法体只有一行转发，不包装回调、错误或句柄，不发 lease、不增状态。

`reference.go` 在 S428 基线已具备所需接线，S428b 未改：`editorHostForMount` 生成真实 Host，生产 `BeginResource` 保持 nil；App 测试在真实 `Adapter.Create` 之前给该 Host 设置受控 provider，再经真实 owner/attach/binding 路径挂载。没有新增 Host 字段、生产 provider、全局开关或替代 Changed 链。

## X141d 第 5 节逐项对照

| 项 | 责任 | S428 已完成 | S428b 本轮补充 | 终态 |
|---|---|---|---|---|
| F1 | 读回后身份、发布前授权、稳定归属清理、真实回执 | `verifyPublished` 在读回前后检查文件和目录身份；`assetOwnedFile` 只做受控归属发布/清理；发布状态进入收据 | 对发布证据路径和清理耐久事实再收紧；真实回读替换、目录替换及 cleanable/retained orphan 用例保留 | 完成静态实现与 O19 反例 |
| F2 | 任意独立草稿 readiness、错误优先级、seam 后复核、O17 | 新 readiness 文件、`captureAssetTarget.readinessError` 的身份/输入→草稿→只读/未保存顺序 | 增加真实普通块 clean draft 与 fenced draft 反例；保持真实单元格 draft 和 idle 路径 | 完成 |
| F3 | 真实 View gate、16 MiB、同父预约、退休/截止/取消/最后结果释放 | bridge、`beginReference`、真实 Adapter/Create 前 provider 注入、同一 `ImageReservation` 父账本及 `ResourceResult.Release` 路径 | `permission`/`poll` 在真实进度 seam 退休授权；补真实 joint delivery、ABA/coverage 缺席、worker stop 与 held-result barrier | 完成静态调用链；未运行 |
| F4 | 实存对象、完整路径、磁盘计费逐项对账 | staging/final 子预约、碰撞重试、受控 identity claim、retained object | 诊断槽在创建对象前预留；actual `Issues` retained paths 与 ledger.disk 对账；发布路径变更不静默接受 | 完成静态实现与 O14 |
| F5 | publication/verification/durability/cleanup、主次因、归属、格式映射 | `assetFacts`、`assetPublication`、`ResourceError` 原 code/stage/observed/limit/unit、operation 收据 | pre-Patch 收据先保存 before/selection/stamp/version/history；orphan 记录使用最终事实和实际 retained path | 完成 |
| F6 | 原 session、后继 Message、Issues 完整路径/摘要/截断元数据 | `assetReportSession` 与 JSON 诊断记录 | O26 改为 `var retained *editor.ResourceError` + `errors.As(diagnostic, &retained)`；测试旧 Tab 仍打开、后继 Tab 活跃，并检查实际 Issues path、`detailTruncated` | 完成 |
| 测试七项 | O12/O14/O15/O17/O18/O19/O21/O22/O23/O24/O26；保留 O11/O13/O16/O20/O25 | S428 已有真实 App/Adapter/Buffer/IO、发布后替换、changed、通知、格式和保存断言 | O12 将 directory-sync 认作已发布后事实；O14 对账；O15 增加允许裁剪旧 history 的披露；O17 ordinary/fenced；O18 joint View delivery/ABA/coverage；O21 检查真实 900ms recovery timer；O22/O23 走真实 provider worker/result barrier；O26 修正 target 类型 | 已补齐静态断言像 |

O11、O13、O16、O20、O25 的原断言逐字保留。没有新增顶层测试身份。

## 真实调用链

生产路径仍不安装资源 provider：

```text
editorHostForMount(t, ...) -> Host{SourceMutationError, Changed, BeginResource:nil}
  -> Adapter.Create(host)
  -> mounted *markdownview.View{host: copied Host}
```

App 受控测试路径在 Create 之前设置同一个真实 Host 的已有字段：

```text
editorHostForMount
  -> host.BeginResource = a9JointProvider.begin
  -> tab.Adapter.Create(host)
  -> markdownview.View.BeginImageReferenceResource (R52 bridge)
  -> View.beginImageReferenceResource
  -> resourceRequestHasAuthority(real View/Buffer/stamp/selection/leases)
  -> host.BeginResource(owner, request, View operation deliver)
  -> a9JointProvider.begin (signed operation/target/input/mount leases)
  -> assetReferenceOperation.watch(start/stop/progress/retainResult)
  -> provider result
  -> View markdownResourceOperation.deliver
  -> App present callback
  -> insertReferenceReserved (same parent lease; decode/preflight/commit children)
  -> publishReserved / stable claim / post-read identity checks
  -> ApplyPatchUTF16
  -> original mounted Host.Changed / consumeSourceChange
  -> commit receipt and ResourceResult.Release
  -> last worker stop + last result release -> parent reservation release
```

Retirement is revocation before provider cancellation. `poll` checks the provider's live authority before a result can enter App IO; deadline `permission` retires the operation; View delivery rejects stale/late results and releases ownership; App `finish` cannot cancel an already completed View read, but rechecks write authority before each publish/Patch seam. A successful Patch remains recorded as committed even if Changed/notification loses authority afterwards.

The joint tests use the actual mounted View and provider callbacks. The positive case reaches real publication, Patch and original Changed. The ABA case rotates the provider target lease, retires on the next progress seam, performs zero asset IO and zero Changed. Missing lifecycle coverage refuses before provider attempt. The cancellation case uses the actual returned cancel handle; worker stop alone does not release a held `ResourceResult`, and a successor starts only after the result is released.

## 五文件写域前后像

“前像”下列 S421b 三文件来自 `tasks/s428-evidence/before/`；新增文件在 S421b 时 ABSENT。S428 接续前像另保存在 `tasks/s428-evidence/continuation-before/`，用于区分 S428 与 S428b。

| 文件 | S421b 前 bytes / SHA-256 | S428b 后 bytes / SHA-256 | S428b 变化归属 |
|---|---:|---|---|
| `native/app/assets.go` | 37,684 / `a440aa797b045c0dbcd5903363bddce8746a0fdf1f70a11105569ce88ab9eccc` | 56,152 / `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` | S428 主体；S428b 继续补预约、事实和退休 seam |
| `native/app/reference.go` | 11,656 / `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | 11,656 / `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | S428b 核验；未改 |
| `native/app/markdown_image_reference_app_test.go` | 58,599 / `86436e7bae04dcb29fcea271879dbceb16ac3197b915df81cf9941a4a5e32d23` | 78,587 / `68a7573c7ed9538ac03c043d4ccfe8bff4d11128ea0d3eb244b5403f1f7eb264` | S428 主体；S428b 继续补 O12/O14/O15/O17/O18/O21/O23/O26 |
| `native/modules/markdownview/source_mutation_readiness.go` | ABSENT | 596 / `e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586` | S428 create-only，R51 |
| `native/modules/markdownview/image_reference_controlled.go` | ABSENT | 444 / `42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5` | S428 create-only，R52 |

S428 接续前像（S428b 未改前）为：`assets.go` 53,786 bytes / `97d45f79d8c695984eb9f4b73d5c0b609e3f197c91db2eb9e5bfa1e18d25ff4f`；`reference.go` 不变；测试 71,292 bytes / `5f238dbadb78da90b6f074b9cd2a6ae73afbbaf567fbc133619b52660759e438`；两新增文件分别为上表后像。

## 批次①②保护后像复核

本轮未修改、未覆盖、未写入下列五件；当前 bytes/SHA-256 与保护后像一致：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31,147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | 6,112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | 42,132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |

S428b 另保存接续前像于 `tasks/s428-evidence/continuation-before/`；五件保护文件没有出现在该写域中。

## 完整相对 S421b diff

以下四个 unified diff 是本轮五文件写域相对 S421b 前像的完整工程 diff；`reference.go` 的 diff 为空，故明确列为 0 行：

--- tasks/s428-evidence/before/native/app/assets.go	2026-11-30 08:25:20.546001952 +0800
+++ native/app/assets.go	2026-11-30 08:51:47.825256918 +0800
@@ -3,12 +3,14 @@
 import (
 	"context"
 	"crypto/sha256"
+	"encoding/json"
 	"errors"
 	"fmt"
 	"io"
 	"io/fs"
 	"math"
 	"os"
+	"strings"
 	"time"
 	"unicode/utf8"
 
@@ -39,12 +41,35 @@
 	remove    func(string) error
 	syncDir   func(string) error
 	sameFile  func(os.FileInfo, os.FileInfo) bool
+	// claim owns a stable file AND parent capability. Its methods must not
+	// resolve a checked path again through an untrusted parent. A provider that
+	// cannot supply this guarantee is incomplete; remove/link are never a
+	// fallback. The controlled test provider has no concurrent filesystem actor.
+	claim func(string, os.FileInfo, string, os.FileInfo) (*assetOwnedFile, error)
+	phase func(string, *markdown.ImageReservation) // optional controlled observation, reentrant
+}
+
+type assetRemoval struct {
+	Removed bool // separate from directory durability
+	Path string // actual retained object, including a moved parent
+}
+
+type assetPublishEvidence struct {
+	Publication string // not-published, published, or unknown; never inferred from err
+	Path string
+	Owner *assetOwnedFile
+}
+
+type assetOwnedFile struct {
+	remove func() (assetRemoval, error)
+	publish func(string, func() bool) (assetPublishEvidence, error)
+	close func() error
 }
 
 const (
 	assetRecordLimit       = 16
 	assetRecordBytesLimit  = 64 << 10
-	assetRecordReserveSize = 4 << 10
+	assetRecordReserveSize = 16 << 10 // maximum exact serialized diagnostic slot
 	assetDetailLimit       = 512
 	assetMaxClockSkew      = 24 * time.Hour
 )
@@ -72,6 +97,8 @@
 	activeRecords int
 	retained      []editor.ResourceError
 	retainedBytes int
+	reservedRecordBytes int
+	format *markdown.ImageLedger
 	next          uint64
 }
 
@@ -83,20 +110,33 @@
 	stopped   bool
 	released  bool
 	retainDisk bool
-	deadline  time.Time
+	root *markdown.ImageReservation
+	ctx context.Context
+	cancelContext context.CancelFunc
+	workers, holders int
+	stopRequested bool
+	recorded bool
+	recordBudget int
+	ownership []*assetOwnedFile
 }
 
 func (l *assetLedger) begin(charge assetCharge) (*assetLease, error) {
 	if l == nil || l.activeRecords+len(l.retained) >= assetRecordLimit ||
-		(l.activeRecords+len(l.retained)+1)*assetRecordReserveSize > assetRecordBytesLimit ||
+		l.retainedBytes+l.reservedRecordBytes+assetRecordReserveSize > assetRecordBytesLimit ||
 		!l.fits(charge) {
 		return nil, &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: editor.ResourceAggregateLimit,
 			Stage: "reserve", Policy: editor.ResourcePolicyID, Cause: errors.New("图像资源预约额度已满")}
 	}
+	if l.next == ^uint64(0) { return nil, assetError(editor.ResourceBusy, "operation-sequence", "", nil) }
+	if l.format == nil { l.format = markdown.NewImageLedger() }
 	l.next++
+	root, err := l.format.Begin(fmt.Sprintf("app-a9-%d", l.next))
+	if err != nil { return nil, assetFormatError("", err) }
 	l.activeRecords++
+	l.reservedRecordBytes += assetRecordReserveSize
 	l.used, _ = assetChargeAdd(l.used, charge)
-	return &assetLease{ledger: l, id: l.next, charge: charge}, nil
+	ctx, cancel := context.WithCancel(context.Background())
+	return &assetLease{ledger: l, id: l.next, charge: charge, root: root, ctx: ctx, cancelContext: cancel, recordBudget: assetRecordReserveSize}, nil
 }
 
 func (l *assetLedger) fits(add assetCharge) bool {
@@ -110,30 +150,29 @@
 func (r *assetLease) cancel() {
 	if r != nil && !r.released {
 		r.canceled = true
+		r.root.Cancel()
+		r.cancelContext()
 	}
 }
 
-func (r *assetLease) expire(now time.Time) bool {
-	if r == nil || r.released || r.canceled || r.deadline.IsZero() || now.Before(r.deadline) {
-		return false
-	}
-	r.canceled = true // revoke commit permission; do not claim the worker stopped
-	return true
-}
-
 func (r *assetLease) stop(retainDisk bool) {
 	if r == nil || r.released {
 		return
 	}
-	r.stopped = true
-	r.retainDisk = retainDisk
+	r.stopRequested = true
+	r.retainDisk = r.retainDisk || retainDisk
 	r.releaseStopped()
 }
 
 func (r *assetLease) releaseStopped() {
-	if r == nil || r.released || !r.stopped {
+	if r == nil || r.released || !r.stopRequested || r.workers != 0 || r.holders != 0 {
 		return
 	}
+	if err := r.root.ReleaseStopped(); err != nil { return }
+	r.stopped = true
+	r.cancelContext()
+	owners := r.ownership
+	r.ownership = nil
 	if r.retainDisk {
 		r.ledger.used.Memory -= r.charge.Memory
 		r.ledger.used.Compressed -= r.charge.Compressed
@@ -144,7 +183,12 @@
 		r.ledger.used.Disk -= r.charge.Disk
 	}
 	r.ledger.activeRecords--
-	r.released = true
+	r.ledger.reservedRecordBytes -= r.recordBudget
+	r.recordBudget = 0
+	r.released = true // before capability close may reenter and start B
+	for _, owner := range owners {
+		if owner != nil && owner.close != nil { _ = owner.close() }
+	}
 }
 
 func (r *assetLease) addDisk(n int64) error {
@@ -185,19 +229,62 @@
 }
 
 func (r *assetLease) record(err *editor.ResourceError) {
-	if r == nil || err == nil || r.released {
+	if r == nil || err == nil || r.released || r.recorded {
 		return
 	}
-	if len(r.ledger.retained) >= assetRecordLimit || r.ledger.retainedBytes+assetRecordReserveSize > assetRecordBytesLimit {
+	// Serialize the exact bounded value, not the unbounded Cause graph. The
+	// immediate returned error retains Cause; the session record has its digest.
+	value := *err
+	value.Cause = nil
+	raw, marshalErr := json.Marshal(value)
+	if marshalErr != nil || len(raw) > r.recordBudget || len(r.ledger.retained) >= assetRecordLimit ||
+		r.ledger.retainedBytes+r.ledger.reservedRecordBytes-r.recordBudget+len(raw) > assetRecordBytesLimit {
 		return
 	}
-	r.ledger.retained = append(r.ledger.retained, *err)
-	r.ledger.retainedBytes += assetRecordReserveSize
-	r.ledger.used.Memory -= r.charge.Memory
-	r.ledger.used.Compressed -= r.charge.Compressed
-	r.charge.Memory, r.charge.Compressed = 0, 0
-	r.ledger.activeRecords--
-	r.released = true
+	r.ledger.retained = append(r.ledger.retained, value)
+	r.recorded = true
+	r.ledger.retainedBytes += len(raw)
+	r.ledger.reservedRecordBytes -= r.recordBudget
+	r.recordBudget = 0
+	r.stop(true)
+}
+
+// Reserve the worst escaped representation BEFORE creating either object.
+// Two retained names (stage/final) and bounded details fit this exact slot;
+// ordinary paths keep the smaller admission slot. Records charge actual JSON.
+func (r *assetLease) reserveDiagnostic(path, directory string) error {
+	paths, _ := json.Marshal(path + "\n" + directory + "/.levnote-a9-stage-" + strings.Repeat("x", 192))
+	budget := max(assetRecordReserveSize, len(paths)+8192)
+	if r == nil || r.released || r.ledger.retainedBytes+r.ledger.reservedRecordBytes-r.recordBudget+budget > assetRecordBytesLimit {
+		return assetError(editor.ResourceAggregateLimit, "diagnostic-reserve", path, nil)
+	}
+	r.ledger.reservedRecordBytes += budget-r.recordBudget
+	r.recordBudget = budget
+	return nil
+}
+
+// A provider registers actual stop and result-ownership events against this
+// same parent. Neither cancellation nor a completion callback invokes these.
+func (r *assetLease) retainResult(charge assetCharge) (func(), error) {
+	if r == nil || r.released || charge.Memory < 0 || charge.Compressed < 0 || charge.Disk != 0 ||
+		!r.ledger.fits(charge) { return nil, assetError(editor.ResourceAggregateLimit, "result-reserve", "", nil) }
+	holder, err := r.root.ReserveChild(markdown.ImageCharge{Memory: charge.Memory, Compressed: charge.Compressed}, 0)
+	if err != nil { return nil, assetFormatError("", err) }
+	r.ledger.used, _ = assetChargeAdd(r.ledger.used, charge)
+	r.charge, _ = assetChargeAdd(r.charge, charge)
+	r.holders++
+	released := false
+	return func() {
+		if released { return }
+		released = true // before any successor may be started by Release
+		_ = holder.ReleaseStopped()
+		r.ledger.used.Memory -= charge.Memory
+		r.ledger.used.Compressed -= charge.Compressed
+		r.charge.Memory -= charge.Memory
+		r.charge.Compressed -= charge.Compressed
+		r.holders--
+		r.releaseStopped()
+	}, nil
 }
 
 type assetPublication struct {
@@ -209,8 +296,13 @@
 	Committed  bool
 	Orphan     bool
 	lease      *assetLease
+	State, Verification, Durability, Cleanup string
+	owner *assetOwnedFile
+	Retained []assetRetainedObject
 }
 
+type assetRetainedObject struct { Path string; Bytes int64 }
+
 type assetCommitReceipt struct {
 	Publication, TextCommitted bool
 	Notification               string
@@ -221,12 +313,20 @@
 	BeforeVersion, AfterVersion uint64
 	HistoryBefore, HistoryAfter text.HistoryStatus
 	Cleanup                    string
+	Operation uint64
+	Owner editor.View
+	Binding *sourceInputBinding
+	SelectionGeneration uint64
+	PublicationState, Verification, Durability string
+	HistoryTrimmed bool
+	Retained []assetRetainedObject
 }
 
 type assetCoordinator struct {
 	io     assetIO
 	ledger *assetLedger
 	clock0 time.Time
+	active map[*Tab]*assetReferenceOperation
 }
 
 func newAssetCoordinator(ioOps assetIO, ledger *assetLedger) *assetCoordinator {
@@ -244,6 +344,7 @@
 	raw := []byte(detail)
 	result := &editor.ResourceError{Schema: editor.ResourceDiagnosticSchema, Code: code, Stage: stage,
 		Policy: editor.ResourcePolicyID, Path: path, Detail: detail, Cause: cause}
+	result.DetailOriginalBytes, result.DetailSHA256 = int64(len(raw)), sha256.Sum256(raw)
 	if len(raw) > assetDetailLimit {
 		end := assetDetailLimit
 		for end > 0 && !utf8.Valid(raw[:end]) { end-- }
@@ -255,6 +356,33 @@
 	return result
 }
 
+func assetFormatError(path string, cause error) *editor.ResourceError {
+	var format *markdown.ImageError
+	if !errors.As(cause, &format) { return assetError(editor.ResourceInvalidInput, "format", path, cause) }
+	err := assetError(editor.ResourceCode(format.Code), format.Stage, path, cause)
+	err.Observed, err.Limit, err.Unit = format.Observed, format.Limit, format.Unit
+	err.ByteRange = editor.ResourceRange{Start: format.Range.Start, End: format.Range.End}
+	return err
+}
+
+func assetFacts(p assetPublication, err error) error {
+	if err == nil { return nil }
+	var detail *editor.ResourceError
+	if !errors.As(err, &detail) { detail = assetError(editor.ResourceIOFailed, "asset", p.Path, err) } else {
+		copy := *detail
+		if err != detail {
+			combined := assetError(copy.Code, copy.Stage, copy.Path, err)
+			copy.Cause = err
+			copy.Detail, copy.DetailTruncated = combined.Detail, combined.DetailTruncated
+			copy.DetailOriginalBytes, copy.DetailSHA256 = combined.DetailOriginalBytes, combined.DetailSHA256
+		}
+		detail = &copy
+	}
+	detail.Publication, detail.Verification, detail.Durability, detail.Cleanup = p.State, p.Verification, p.Durability, p.Cleanup
+	if detail.Path == "" { detail.Path = p.Path }
+	return detail
+}
+
 func (c *assetCoordinator) current(ok func() bool) bool { return ok != nil && ok() }
 
 func (c *assetCoordinator) publish(ok func() bool, document, mime string, payload []byte) (assetPublication, error) {
@@ -265,26 +393,29 @@
 	if err != nil { return assetPublication{}, err }
 	finished := false
 	defer func() { if !finished && !reservation.released { reservation.stop(false) } }()
-	now, first, err := c.firstPath(document, mime)
+	if !c.current(ok) { return assetPublication{}, assetError(editor.ResourceStaleOwner, "admission", document, nil) }
+	now, first, err := c.firstPath(document, mime, ok)
 	if err != nil { return assetPublication{}, err }
 	publication, publishErr := c.publishReserved(ok, document, mime, payload, now, first, reservation)
 	finished = reservation.released || publication.Published
 	return publication, publishErr
 }
 
-func (c *assetCoordinator) firstPath(document, mime string) (time.Time, markdown.ImageAssetPath, error) {
+func (c *assetCoordinator) firstPath(document, mime string, checks ...func() bool) (time.Time, markdown.ImageAssetPath, error) {
 	if c == nil || !c.io.complete() {
 		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "provider", "", nil)
 	}
 	now, err := c.io.now()
 	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "clock", "", err) }
+	if len(checks) != 0 && !c.current(checks[0]) { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceStaleOwner, "clock", document, nil) }
 	if !c.clock0.IsZero() && (now.Before(c.clock0.Add(-assetMaxClockSkew)) || now.After(c.clock0.Add(assetMaxClockSkew))) {
 		return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceInvalidRequest, "clock", "", errors.New("资源时钟超出允许范围"))
 	}
 	salt, err := c.io.salt()
 	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceIOFailed, "salt", "", err) }
+	if len(checks) != 0 && !c.current(checks[0]) { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourceStaleOwner, "salt", document, nil) }
 	plan, err := markdown.PlanImageAssetPath(document, mime, now, salt)
-	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetError(editor.ResourcePathUnrepresentable, "path", "", err) }
+	if err != nil { return time.Time{}, markdown.ImageAssetPath{}, assetFormatError(document, err) }
 	return now, plan, nil
 }
 
@@ -297,241 +428,201 @@
 	return c.publishReserved(ok, document, mime, payload, now, first, reservation)
 }
 
-func (c *assetCoordinator) publishReserved(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath, reservation *assetLease) (assetPublication, error) {
-	if c == nil || !c.io.complete() || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed ||
-		!c.current(ok) {
-		return assetPublication{}, assetError(editor.ResourceStaleOwner, "admission", "", nil)
-	}
-	if len(payload) > assetRecordBytesLimit {
-		return assetPublication{}, assetError(editor.ResourceCompressedLimit, "admission", "", nil)
-	}
-	publication := assetPublication{lease: reservation, Size: int64(len(payload))}
-	finished := false
+func (c *assetCoordinator) publishReserved(ok func() bool, document, mime string, payload []byte, now time.Time, first markdown.ImageAssetPath, reservation *assetLease) (p assetPublication, resultErr error) {
+	p = assetPublication{lease: reservation, Size: int64(len(payload)), State: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
+	settle := func(err error) (assetPublication, error) { return p, err }
+	// Install before admission: publishFrom has already reserved at this point.
 	defer func() {
-		if !finished && !reservation.released {
-			reservation.stop(false)
+		if resultErr != nil {
+			if p.State == "published" && p.Durability == "not-run" { p.Durability = "unconfirmed" }
+			resultErr = assetFacts(p, resultErr)
+			if p.Orphan && reservation != nil {
+				var diagnostic *editor.ResourceError
+				if errors.As(resultErr, &diagnostic) {
+					copy := *diagnostic
+					var paths []string
+					for _, object := range p.Retained { paths = append(paths, object.Path) }
+					copy.Path = strings.Join(paths, "\n")
+					reservation.record(&copy)
+				}
+			}
+			if reservation != nil { reservation.stop(p.Orphan) }
 		}
 	}()
-	formatLedger := markdown.NewImageLedger()
-	request, err := formatLedger.Begin(fmt.Sprintf("app-a9-%d", reservation.id))
-	if err != nil {
-		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "reserve", "", err)
-	}
-	asset, err := markdown.ValidateImage(context.Background(), mime, string(payload), request)
-	if err != nil {
-		_ = request.ReleaseStopped()
-		return assetPublication{}, assetError(editor.ResourceInvalidInput, "decode", "", err)
-	}
-	if err := asset.Release(); err != nil {
-		_ = request.ReleaseStopped()
-		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "release-decode", "", err)
-	}
-	if err := request.ReleaseStopped(); err != nil {
-		return assetPublication{}, assetError(editor.ResourceAggregateLimit, "release-decode", "", err)
-	}
-	if !c.current(ok) {
-		return assetPublication{}, assetError(editor.ResourceStaleOwner, "pre-io", "", nil)
-	}
-	if first.PhysicalPath == "" {
-		return assetPublication{}, assetError(editor.ResourcePathUnrepresentable, "path", "", nil)
-	}
-	var dirInfo os.FileInfo
+	fail := func(code editor.ResourceCode, stage, path string, err error) error { return assetError(code, stage, path, err) }
+	if c == nil || reservation == nil || !c.io.complete() || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
+		return settle(fail(editor.ResourceUnsupportedFeature, "admission", document, nil))
+	}
+	if !c.current(ok) || reservation.canceled { return settle(fail(editor.ResourceStaleOwner, "admission", document, nil)) }
+	decode, err := reservation.root.ReserveChild(markdown.ImageCharge{}, 0)
+	if err != nil { return settle(assetFormatError(document, err)) }
+	if c.io.phase != nil { c.io.phase("decode", reservation.root) }
+	if !c.current(ok) { _ = decode.ReleaseStopped(); return settle(fail(editor.ResourceStaleOwner, "decode", document, nil)) }
+	asset, err := markdown.ValidateImage(reservation.ctx, mime, string(payload), decode)
+	if err != nil { _ = decode.ReleaseStopped(); return settle(assetFormatError(document, err)) }
+	releaseErr := asset.Release()
+	releaseErr = errors.Join(releaseErr, decode.ReleaseStopped())
+	if releaseErr != nil { return settle(assetFormatError(document, releaseErr)) }
+	if !c.current(ok) || reservation.canceled { return settle(fail(editor.ResourceStaleOwner, "decode", document, nil)) }
+	if first.PhysicalPath == "" { return settle(fail(editor.ResourcePathUnrepresentable, "path", document, nil)) }
 	for candidate := 0; candidate < markdown.ImageMaxNameCandidates; candidate++ {
-		if !c.current(ok) {
-			return publication, assetError(editor.ResourceStaleOwner, "candidate", first.PhysicalPath, nil)
-		}
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "candidate", document, nil)) }
 		plan := first
 		if candidate > 0 {
 			salt, saltErr := c.io.salt()
-			if saltErr != nil {
-				return publication, assetError(editor.ResourceIOFailed, "salt", first.PhysicalPath, saltErr)
-			}
-			var planErr error
-			plan, planErr = markdown.PlanImageAssetPath(document, mime, now, salt)
-			if planErr != nil {
-				return publication, assetError(editor.ResourcePathUnrepresentable, "path", "", planErr)
-			}
+			if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "salt", document, saltErr)) }
+			if saltErr != nil { return settle(fail(editor.ResourceIOFailed, "salt", document, saltErr)) }
+			plan, err = markdown.PlanImageAssetPath(document, mime, now, salt)
+			if err != nil { return settle(assetFormatError(document, err)) }
 		}
-		if candidate == 0 {
-			if err := c.io.mkdirAll(plan.PhysicalDirectory, 0700); err != nil {
-				return publication, assetError(editor.ResourceIOFailed, "mkdir", plan.PhysicalDirectory, err)
-			}
-			if !c.current(ok) {
-				return publication, assetError(editor.ResourceStaleOwner, "mkdir", plan.PhysicalDirectory, nil)
+		p.Path, p.Href, p.Directory = plan.PhysicalPath, plan.Href, plan.PhysicalDirectory
+		if err := reservation.reserveDiagnostic(p.Path, p.Directory); err != nil { return settle(err) }
+		if err := c.io.mkdirAll(p.Directory, 0700); err != nil { return settle(fail(editor.ResourceIOFailed, "mkdir", p.Directory, err)) }
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "mkdir", p.Directory, nil)) }
+		dirID, err := c.io.lstat(p.Directory)
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "directory", p.Directory, err)) }
+		if err != nil || dirID == nil || !dirID.IsDir() || dirID.Mode()&os.ModeSymlink != 0 { return settle(fail(editor.ResourcePathUnsafe, "directory", p.Directory, err)) }
+		p.DirectoryID = dirID
+		if err := reservation.addDisk(p.Size); err != nil { return settle(err) }
+		stage, err := c.io.createTmp(p.Directory)
+		if err != nil || stage == nil {
+			reservation.releaseDisk(p.Size)
+			return settle(fail(editor.ResourceIOFailed, "stage-create", p.Directory, err))
+		}
+		stagePath := stage.Name()
+		stageCharge := int64(0) // createTmp's newly-created empty file
+		reservation.releaseDisk(p.Size)
+		stageID, statErr := stage.Stat()
+		stageOwner, claimErr := c.io.claim(stagePath, stageID, p.Directory, dirID)
+		if stageOwner != nil { reservation.ownership = append(reservation.ownership, stageOwner) }
+		// Cleanup uses a capability, never check-then-remove through a path.
+		cleanupStage := func() error {
+			removed, removeErr := c.removeOwned(stageOwner, stagePath)
+			if removed.Removed {
+				reservation.releaseDisk(stageCharge)
+				if !p.Orphan { p.Cleanup = "removed" }
+			} else {
+				p.Orphan, p.Cleanup = true, "retained"
+				if removed.Path != "" { stagePath = removed.Path }
+				p.Retained = append(p.Retained, assetRetainedObject{stagePath, stageCharge})
 			}
-			dirInfo, err = c.io.lstat(plan.PhysicalDirectory)
-			if err != nil || dirInfo == nil || !dirInfo.IsDir() || dirInfo.Mode()&os.ModeSymlink != 0 {
-				if err == nil { err = errors.New("资产目录不是普通目录") }
-				return publication, assetError(editor.ResourcePathUnsafe, "directory", plan.PhysicalDirectory, err)
+			if removeErr != nil {
+				if removed.Removed { p.Durability = "failed" } else { p.Cleanup = "failed" }
 			}
+			return removeErr
 		}
-		if !sameAssetIdentity(c.io, dirInfo, plan.PhysicalDirectory) || !c.current(ok) {
-			return publication, assetError(editor.ResourceStaleOwner, "directory-identity", plan.PhysicalDirectory, nil)
-		}
-		if err := reservation.addDisk(int64(len(payload))); err != nil { return publication, err } // staged bytes
-		stage, createErr := c.io.createTmp(plan.PhysicalDirectory)
-		if createErr != nil || stage == nil {
-			if createErr == nil { createErr = errors.New("IO provider returned no staging file") }
-			return publication, assetError(editor.ResourceIOFailed, "stage-create", plan.PhysicalDirectory, createErr)
-		}
-		stagePath := stage.Name()
-		stageInfo, stageErr := stage.Stat()
-		if stageErr != nil || stageInfo == nil || !sameAssetIdentity(c.io, stageInfo, stagePath) {
+		stageFailure := func(primary error) error {
 			closeErr := stage.Close()
-			if stageErr == nil { stageErr = errors.New("暂存文件身份不匹配") }
-			publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-			publication.Orphan = true
-			reservation.record(assetError(editor.ResourceVerificationFailed, "stage-identity", stagePath, errors.Join(stageErr, closeErr)))
-			finished = true
-			return publication, assetError(editor.ResourceVerificationFailed, "stage-identity", stagePath, errors.Join(stageErr, closeErr))
+			cleanupErr := cleanupStage()
+			return errors.Join(primary, closeErr, cleanupErr)
 		}
-		if !c.current(ok) {
-			_ = stage.Close()
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "stale-stage-cleanup", stagePath, cleanupErr))
-				finished = true
-			}
-			return publication, assetError(editor.ResourceStaleOwner, "stage-create", plan.PhysicalPath, nil)
+		if statErr != nil || claimErr != nil || stageID == nil || stageOwner == nil || stageOwner.remove == nil || stageOwner.publish == nil {
+			return settle(fail(editor.ResourceVerificationFailed, "stage-identity", stagePath, stageFailure(errors.Join(statErr, claimErr))))
 		}
-		written, writeErr := stage.Write(payload)
-		if writeErr == nil && written != len(payload) { writeErr = io.ErrShortWrite }
-		if writeErr == nil && !c.current(ok) { writeErr = errors.New("操作授权在暂存写入时失效") }
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "stage-create", stagePath, stageFailure(errAssetMutationStale))) }
+		if err := reservation.addDisk(p.Size); err != nil { return settle(stageFailure(err)) }
+		stageCharge = p.Size
+		n, writeErr := stage.Write(payload)
+		if n >= 0 && int64(n) < stageCharge { reservation.releaseDisk(stageCharge-int64(n)); stageCharge = int64(n) }
+		if writeErr == nil && n != len(payload) { writeErr = io.ErrShortWrite }
+		if !c.current(ok) { writeErr = errors.Join(writeErr, errAssetMutationStale) }
 		if writeErr == nil { writeErr = stage.Sync() }
-		if writeErr == nil && !c.current(ok) { writeErr = errors.New("操作授权在暂存同步时失效") }
+		if !c.current(ok) { writeErr = errors.Join(writeErr, errAssetMutationStale) }
 		closeErr := stage.Close()
-		if writeErr == nil { writeErr = closeErr }
-		if writeErr != nil {
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-write-cleanup", stagePath, cleanupErr))
-				finished = true
-			}
-			return publication, assetError(editor.ResourceIOFailed, "stage-write", plan.PhysicalPath, errors.Join(writeErr, cleanupErr))
+		if !c.current(ok) { closeErr = errors.Join(closeErr, errAssetMutationStale) }
+		if err := errors.Join(writeErr, closeErr); err != nil {
+			cleanupErr := cleanupStage()
+			return settle(fail(editor.ResourceIOFailed, "stage-write", stagePath, errors.Join(err, cleanupErr)))
 		}
 		staged, readErr := c.io.readFile(stagePath)
-		if readErr != nil || !sameAssetBytes(staged, payload) {
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-verify-cleanup", stagePath, cleanupErr))
-				finished = true
-			}
-			if readErr == nil { readErr = errors.New("暂存字节校验不一致") }
-			return publication, assetError(editor.ResourceVerificationFailed, "stage-verify", plan.PhysicalPath, errors.Join(readErr, cleanupErr))
+		if !c.current(ok) { readErr = errors.Join(readErr, errAssetMutationStale) }
+		if readErr != nil || !sameAssetBytes(staged, payload) || !sameAssetIdentity(c.io, stageID, stagePath) || !c.current(ok) {
+			if readErr == nil { readErr = errors.New("暂存字节或身份校验失败") }
+			cleanupErr := cleanupStage()
+			return settle(fail(editor.ResourceVerificationFailed, "stage-verify", stagePath, errors.Join(readErr, cleanupErr)))
 		}
-		if !c.current(ok) || !sameAssetIdentity(c.io, dirInfo, plan.PhysicalDirectory) {
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "prepublish-cleanup", stagePath, cleanupErr))
-				finished = true
-			}
-			return publication, assetError(editor.ResourceStaleOwner, "prepublish", plan.PhysicalPath, cleanupErr)
+		if err := reservation.addDisk(p.Size); err != nil { return settle(errors.Join(err, cleanupStage())) }
+		existing, statErr := c.io.lstat(p.Path)
+		// In particular this check is AFTER destination lstat and BEFORE publish.
+		if !c.current(ok) {
+			reservation.releaseDisk(p.Size)
+			return settle(fail(editor.ResourceStaleOwner, "destination-stat", p.Path, cleanupStage()))
 		}
-		if err := reservation.addDisk(int64(len(payload))); err != nil { // final name is separately charged before publication
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) }
-			return publication, errors.Join(err, cleanupErr)
-		}
-		// A pre-existing directory at the candidate path is also an occupied
-		// destination. Treat it like an explicit collision and retry the next
-		// candidate; never pass it to cleanup as if it were our file.
-		if existing, statErr := c.io.lstat(plan.PhysicalPath); statErr == nil && existing != nil {
-			reservation.releaseDisk(int64(len(payload)))
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr != nil {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr))
-				finished = true
-				return publication, assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr)
-			}
-			if !c.current(ok) { return publication, assetError(editor.ResourceStaleOwner, "collision", plan.PhysicalPath, nil) }
-			continue
-		} else if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
-			reservation.releaseDisk(int64(len(payload)))
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			return publication, assetError(editor.ResourceIOFailed, "destination-stat", plan.PhysicalPath, errors.Join(statErr, cleanupErr))
-		}
-		linkErr := c.io.link(stagePath, plan.PhysicalPath)
-		if errors.Is(linkErr, fs.ErrExist) {
-			reservation.releaseDisk(int64(len(payload))) // no final file was created
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr != nil {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr))
-				finished = true
-				return publication, assetError(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, cleanupErr)
-			}
-			reservation.releaseDisk(int64(len(payload))) // stage removed
-			if !c.current(ok) { return publication, assetError(editor.ResourceStaleOwner, "collision", plan.PhysicalPath, nil) }
+		if statErr == nil && existing != nil {
+			reservation.releaseDisk(p.Size)
+			if err := cleanupStage(); err != nil { return settle(fail(editor.ResourceCleanupFailed, "collision-cleanup", stagePath, err)) }
 			continue
 		}
-		if linkErr != nil {
-			cleanupErr := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory)
-			if cleanupErr == nil { reservation.releaseDisk(int64(len(payload))) } else {
-				publication.Path, publication.Directory, publication.DirectoryID = stagePath, plan.PhysicalDirectory, dirInfo
-				publication.Orphan = true
-				reservation.record(assetError(editor.ResourceCleanupFailed, "stage-cleanup", stagePath, cleanupErr))
-				finished = true
-			}
-			return publication, assetError(editor.ResourcePublishFailed, "publish", plan.PhysicalPath, errors.Join(linkErr, cleanupErr))
+		if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
+			reservation.releaseDisk(p.Size)
+			return settle(fail(editor.ResourceIOFailed, "destination-stat", p.Path, errors.Join(statErr, cleanupStage())))
 		}
-		publication.Path, publication.Href, publication.Directory = plan.PhysicalPath, plan.Href, plan.PhysicalDirectory
-		publication.DirectoryID, publication.FileID, publication.Published = dirInfo, stageInfo, true
-		if err := c.removeOwnedTemp(stagePath, stageInfo, dirInfo, plan.PhysicalDirectory); err != nil {
-			publication.Orphan = true
-			reservation.record(assetError(editor.ResourceCleanupFailed, "stage-cleanup", stagePath, err))
-			finished = true
-			return publication, assetError(editor.ResourceCleanupFailed, "stage-cleanup", publication.Path, err)
-		}
-		reservation.releaseDisk(int64(len(payload))) // stage no longer exists; final remains charged
-		if err := c.verifyPublished(ok, publication, payload); err != nil {
-			publication.Orphan = !c.cleanupPublication(publication)
-			if publication.Orphan {
-				reservation.record(assetError(editor.ResourceVerificationFailed, "postpublish", publication.Path, err))
-				finished = true
-			} else {
-				reservation.stop(false)
-				finished = true
-			}
-			return publication, assetError(editor.ResourceVerificationFailed, "postpublish", publication.Path, err)
+		expectedPath := p.Path
+		evidence, publishErr := stageOwner.publish(p.Path, ok)
+		p.State = evidence.Publication
+		if evidence.Path != "" && evidence.Path != expectedPath {
+			p.Path = evidence.Path
+			publishErr = errors.Join(assetError(editor.ResourceVerificationFailed, "publication-path", evidence.Path, nil), publishErr)
 		}
-		if err := c.io.syncDir(plan.PhysicalDirectory); err != nil {
-			publication.Orphan = !c.cleanupPublication(publication)
-			if publication.Orphan {
-				reservation.record(assetError(editor.ResourceDurabilityFailed, "directory-sync", publication.Path, err))
-				finished = true
-			} else {
-				reservation.stop(false)
-				finished = true
+		p.owner = evidence.Owner
+		if p.State != "published" && p.State != "not-published" { p.State = "unknown" }
+		p.Published = p.State == "published"
+		if p.owner != nil { reservation.ownership = append(reservation.ownership, p.owner) }
+		p.FileID = stageID
+		if p.State == "not-published" { reservation.releaseDisk(p.Size) }
+		cleanupErr := cleanupStage()
+		if p.State == "not-published" && errors.Is(publishErr, fs.ErrExist) && cleanupErr == nil && c.current(ok) { continue }
+		if p.State == "unknown" {
+			p.Orphan, p.Cleanup = true, "unknown"
+			p.Retained = append(p.Retained, assetRetainedObject{p.Path, p.Size})
+			return settle(fail(editor.ResourcePublishFailed, "publish-receipt", p.Path, errors.Join(publishErr, cleanupErr)))
+		}
+		postFailure := func(primary error) error {
+			if p.Published {
+				removed, err := c.removeOwned(p.owner, p.Path)
+				if removed.Removed {
+					reservation.releaseDisk(p.Size)
+					if err != nil { p.Durability = "failed" }
+				} else {
+					p.Orphan = true
+					path := removed.Path
+					if path == "" { path = p.Path }
+					p.Retained = append(p.Retained, assetRetainedObject{path, p.Size})
+				}
+				if !p.Orphan { p.Cleanup = "removed" } else { p.Cleanup = "retained" }
+				return errors.Join(primary, err)
 			}
-			return publication, assetError(editor.ResourceDurabilityFailed, "directory-sync", publication.Path, err)
+			return primary
+		}
+		if publishErr != nil || cleanupErr != nil || !p.Published {
+			if p.Durability == "failed" { return settle(fail(editor.ResourceDurabilityFailed, "directory-sync", p.Path, postFailure(errors.Join(publishErr, cleanupErr)))) }
+			return settle(fail(editor.ResourcePublishFailed, "publish", p.Path, postFailure(errors.Join(publishErr, cleanupErr))))
 		}
-		finished = true
-		return publication, nil
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "publish", p.Path, postFailure(errAssetMutationStale))) }
+		if err := c.verifyPublished(ok, p, payload); err != nil {
+			p.Verification = "failed"
+			return settle(fail(editor.ResourceVerificationFailed, "postpublish", p.Path, postFailure(err)))
+		}
+		p.Verification = "verified"
+		syncErr := c.io.syncDir(p.Directory)
+		if syncErr != nil {
+			p.Durability = "failed"
+			return settle(fail(editor.ResourceDurabilityFailed, "directory-sync", p.Path, postFailure(syncErr)))
+		}
+		p.Durability = "synced"
+		if !c.current(ok) { return settle(fail(editor.ResourceStaleOwner, "directory-sync", p.Path, postFailure(errAssetMutationStale))) }
+		return settle(nil)
 	}
-	return publication, assetError(editor.ResourcePublishFailed, "name-candidates", first.PhysicalPath, errors.New("八个资产名称均已占用"))
+	return settle(fail(editor.ResourcePublishFailed, "name-candidates", first.PhysicalPath, errors.New("八个资产名称均已占用")))
 }
 
 func (ioOps assetIO) complete() bool {
 	return ioOps.now != nil && ioOps.salt != nil && ioOps.mkdirAll != nil && ioOps.lstat != nil &&
-		ioOps.createTmp != nil && ioOps.link != nil && ioOps.readFile != nil && ioOps.remove != nil &&
-		ioOps.syncDir != nil && ioOps.sameFile != nil
+		ioOps.createTmp != nil && ioOps.readFile != nil && ioOps.syncDir != nil && ioOps.sameFile != nil && ioOps.claim != nil
 }
 
 func sameAssetIdentity(ioOps assetIO, expected os.FileInfo, path string) bool {
-	if expected == nil || ioOps.lstat == nil || ioOps.sameFile == nil {
-		return false
-	}
+	if expected == nil || ioOps.lstat == nil || ioOps.sameFile == nil { return false }
 	current, err := ioOps.lstat(path)
 	return err == nil && current != nil && ioOps.sameFile(expected, current)
 }
@@ -540,47 +631,39 @@
 	return len(got) == len(want) && sha256.Sum256(got) == sha256.Sum256(want)
 }
 
-func (c *assetCoordinator) removeOwnedTemp(path string, fileID, dirID os.FileInfo, directory string) error {
-	currentDir, err := c.io.lstat(directory)
-	if err != nil || currentDir == nil || dirID == nil || !c.io.sameFile(dirID, currentDir) {
-		if err == nil { err = errors.New("资产目录身份已变化") }
-		return err
-	}
-	currentFile, err := c.io.lstat(path)
-	if errors.Is(err, fs.ErrNotExist) { return nil }
-	if err != nil || currentFile == nil || fileID == nil || !c.io.sameFile(fileID, currentFile) {
-		if err == nil { err = errors.New("资产文件身份已变化") }
-		return err
-	}
-	if err := c.io.remove(path); err != nil { return err }
-	return c.io.syncDir(directory)
+func (c *assetCoordinator) removeOwned(owner *assetOwnedFile, path string) (assetRemoval, error) {
+	if owner == nil || owner.remove == nil { return assetRemoval{Path: path}, errors.New("缺少稳定归属清理能力") }
+	removed, err := owner.remove()
+	// Removed and durability are independent facts. Never record a removed
+	// staging name as an orphan just because its directory sync failed.
+	if removed.Removed { err = errors.Join(err, c.io.syncDir(directoryOfAsset(path))) }
+	return removed, err
+}
+
+func directoryOfAsset(path string) string {
+	at := strings.LastIndexAny(path, "/\\")
+	if at < 0 { return "" }
+	return path[:at]
 }
 
 func (c *assetCoordinator) verifyPublished(ok func() bool, p assetPublication, payload []byte) error {
-	if !c.current(ok) { return errors.New("发布后操作授权已失效") }
-	dir, err := c.io.lstat(p.Directory)
-	if err != nil || dir == nil || p.DirectoryID == nil || !c.io.sameFile(p.DirectoryID, dir) {
-		if err == nil { err = errors.New("资产目录身份已变化") }
-		return err
-	}
-	file, err := c.io.lstat(p.Path)
-	if err != nil || file == nil || p.FileID == nil || !c.io.sameFile(p.FileID, file) {
-		if err == nil { err = errors.New("资产文件身份已变化") }
-		return err
-	}
+	if !c.current(ok) { return errAssetMutationStale }
+	if !sameAssetIdentity(c.io, p.DirectoryID, p.Directory) || !c.current(ok) { return errors.New("资产目录身份已变化") }
+	if !sameAssetIdentity(c.io, p.FileID, p.Path) || !c.current(ok) { return errors.New("资产文件身份已变化") }
 	got, err := c.io.readFile(p.Path)
-	if err != nil || !sameAssetBytes(got, payload) {
-		if err == nil { err = errors.New("发布后字节校验不一致") }
-		return err
-	}
-	if !c.current(ok) { return errors.New("校验后操作授权已失效") }
+	if err != nil { return err }
+	if !sameAssetBytes(got, payload) { return errors.New("发布后字节校验失败") }
+	if !c.current(ok) { return errAssetMutationStale }
+	// Read success cannot certify identity. Check both AGAIN after readback.
+	if !sameAssetIdentity(c.io, p.DirectoryID, p.Directory) || !c.current(ok) { return errors.New("读回后目录身份已变化") }
+	if !sameAssetIdentity(c.io, p.FileID, p.Path) || !c.current(ok) { return errors.New("读回后文件身份已变化") }
 	return nil
 }
 
 func (c *assetCoordinator) cleanupPublication(p assetPublication) bool {
 	if !p.Published || p.lease == nil { return false }
-	err := c.removeOwnedTemp(p.Path, p.FileID, p.DirectoryID, p.Directory)
-	if err != nil { return false }
+	removed, _ := c.removeOwned(p.owner, p.Path)
+	if !removed.Removed { return false }
 	p.lease.releaseDisk(p.Size)
 	return true
 }
@@ -600,6 +683,7 @@
 	selection text.SelectionSet
 	path, name, mode string
 	readOnly, docReadOnly, isNew bool
+	authority func() error // live provider permission, never inferred from delivery
 }
 
 func captureAssetTarget(a *App, t *Tab, owner editor.View, host editor.Host) (assetTarget, error) {
@@ -607,33 +691,15 @@
 		t.Doc.Buffer == nil || t.Editor.Buffer != t.Doc.Buffer || t.View != owner || !a.tabIsOpen(t) || a.Current() != t {
 		return assetTarget{}, assetError(editor.ResourceStaleOwner, "capture", "", nil)
 	}
-	if err := host.SourceMutationError(owner); err != nil { return assetTarget{}, err }
-	if t.Doc.IsNew || t.Doc.Path == "" { return assetTarget{}, assetError(editor.ResourceUnsavedDocument, "admission", t.Doc.Path, nil) }
-	if t.Doc.ReadOnly || t.Editor.ReadOnly { return assetTarget{}, assetError(editor.ResourceReadOnly, "admission", t.Doc.Path, nil) }
-	if t.Mode != "preview" { return assetTarget{}, assetError(editor.ResourceModeUnsupported, "admission", t.Doc.Path, nil) }
-	if t.ByteInspector || t.inputBinding == nil || t.Doc.Buffer.InGroup() { return assetTarget{}, assetError(editor.ResourceInputNotReady, "admission", t.Doc.Path, nil) }
-	if composer, ok := owner.(editor.Composer); ok && composer.CompositionActive() {
-		return assetTarget{}, assetError(editor.ResourceInputNotReady, "admission", t.Doc.Path, errors.New("当前输入仍在组合中"))
-	}
-	if draft, ok := owner.(interface {
-		CaptureSessionDraft(int) (editor.SessionDraft, bool, error)
-	}); ok {
-		_, present, err := draft.CaptureSessionDraft(4 << 20)
-		if present || err != nil {
-			return assetTarget{}, assetError(editor.ResourceDraftNotReady, "admission", t.Doc.Path, err)
-		}
-	}
-	if len(t.Doc.Buffer.SelectionSet().Ranges) != 1 { return assetTarget{}, assetError(editor.ResourceInvalidRequest, "selection", t.Doc.Path, nil) }
-	if guard, ok := owner.(editor.HostFindFocusGuard); ok {
-		if err := guard.HostFindFocusError(); err != nil { return assetTarget{}, err }
-	}
-	return assetTarget{app: a, tab: t, owner: owner, host: host, buffer: t.Doc.Buffer, input: t.Editor, view: owner,
+	target := assetTarget{app: a, tab: t, owner: owner, host: host, buffer: t.Doc.Buffer, input: t.Editor, view: owner,
 		adapter: t.Adapter, binding: t.inputBinding, stamp: t.Doc.Buffer.ChangeStamp(), version: t.Doc.Buffer.Version(),
 		selectionGeneration: t.Doc.Buffer.SelectionGeneration(), selection: t.Doc.Buffer.SelectionSet(), path: t.Doc.Path,
-		name: t.Name, mode: t.Mode, readOnly: t.Editor.ReadOnly, docReadOnly: t.Doc.ReadOnly, isNew: t.Doc.IsNew}, nil
+		name: t.Name, mode: t.Mode, readOnly: t.Editor.ReadOnly, docReadOnly: t.Doc.ReadOnly, isNew: t.Doc.IsNew}
+	if err := target.readinessError(); err != nil { return assetTarget{}, err }
+	return target, nil
 }
 
-func (t assetTarget) current() bool {
+func (t assetTarget) identityCurrent() bool {
 	a, tab := t.app, t.tab
 	if a == nil || tab == nil || a.shuttingDown.Load() || a.restoring || !a.tabIsOpen(tab) || a.Current() != tab || tab.View != t.owner ||
 		tab.Doc == nil || tab.Editor != t.input || tab.Doc.Buffer != t.buffer || tab.Editor.Buffer != t.buffer ||
@@ -643,21 +709,39 @@
 		t.buffer.SelectionGeneration() != t.selectionGeneration || !equalAssetSelections(t.buffer.SelectionSet(), t.selection) {
 		return false
 	}
-	if t.host.SourceMutationError == nil || t.host.SourceMutationError(t.owner) != nil {
-		return false
-	}
-	if composer, ok := t.owner.(editor.Composer); ok && composer.CompositionActive() {
-		return false
-	}
-	if draft, ok := t.owner.(interface {
-		CaptureSessionDraft(int) (editor.SessionDraft, bool, error)
-	}); ok {
-		_, present, err := draft.CaptureSessionDraft(4 << 20)
-		if present || err != nil { return false }
-	}
 	return true
 }
 
+func (t assetTarget) readinessError() error {
+	stale := func() error { return assetError(editor.ResourceStaleOwner, "admission", t.path, errAssetMutationStale) }
+	if !t.identityCurrent() || t.host.SourceMutationError == nil { return stale() }
+	if t.authority != nil {
+		if err := t.authority(); err != nil { return err }
+		if !t.identityCurrent() { return stale() }
+	}
+	// Preserve the mounted Editor's actual input error, without wrapping it.
+	if err := t.host.SourceMutationError(t.owner); err != nil { return err }
+	if !t.identityCurrent() { return stale() }
+	if t.tab.ByteInspector || t.binding == nil || t.buffer.InGroup() { return assetError(editor.ResourceInputNotReady, "admission", t.path, nil) }
+	if composer, ok := t.owner.(editor.Composer); ok {
+		composing := composer.CompositionActive()
+		if !t.identityCurrent() { return stale() }
+		if composing { return assetError(editor.ResourceInputNotReady, "admission", t.path, nil) }
+	}
+	readiness, ok := t.owner.(interface { SourceMutationReadinessError() error })
+	if !ok { return assetError(editor.ResourceDraftNotReady, "readiness-unavailable", t.path, nil) }
+	err := readiness.SourceMutationReadinessError()
+	if !t.identityCurrent() { return stale() }
+	if err != nil { return err }
+	if t.docReadOnly || t.readOnly { return assetError(editor.ResourceReadOnly, "admission", t.path, nil) }
+	if t.isNew || t.path == "" { return assetError(editor.ResourceUnsavedDocument, "admission", t.path, nil) }
+	if t.mode != "preview" { return assetError(editor.ResourceModeUnsupported, "admission", t.path, nil) }
+	if len(t.selection.Ranges) != 1 || t.selection.Primary != 0 { return assetError(editor.ResourceInvalidRequest, "selection", t.path, nil) }
+	return nil
+}
+
+func (t assetTarget) current() bool { return t.readinessError() == nil }
+
 func equalAssetSelections(a, b text.SelectionSet) bool {
 	if a.Primary != b.Primary || len(a.Ranges) != len(b.Ranges) { return false }
 	for i := range a.Ranges { if a.Ranges[i] != b.Ranges[i] { return false } }
@@ -665,93 +749,153 @@
 }
 
 func (c *assetCoordinator) insertReference(target assetTarget, payload []byte, mime string) (assetCommitReceipt, error) {
-	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "admission", target.path, nil) }
+	if err := target.readinessError(); err != nil { return assetCommitReceipt{}, err }
 	if c == nil || len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
 		return assetCommitReceipt{}, assetError(editor.ResourceCompressedLimit, "admission", target.path, nil)
 	}
 	operationLease, reserveErr := c.ledger.begin(assetCharge{Memory: int64(len(payload)) + (128 << 20) + (24 << 20) + (1 << 20), Compressed: int64(len(payload))})
 	if reserveErr != nil { return assetCommitReceipt{}, reserveErr }
+	return c.insertReferenceReserved(target, payload, mime, operationLease)
+}
+
+// This synchronous asset stage is also used by the controlled View operation;
+// its result and decoder/planners are children of THAT operation's parent.
+// The caller of beginReference never falls back to the byte-only entry above.
+func (c *assetCoordinator) insertReferenceReserved(target assetTarget, payload []byte, mime string, operationLease *assetLease) (receipt assetCommitReceipt, resultErr error) {
+	historySession := newAssetReportSession(target.app, target.tab, target.owner)
+	historySession.canMessage = func() bool { return assetNotificationOwnerCurrent(target) }
+	receipt = assetCommitReceipt{Operation: operationLease.id, Owner: target.owner, Binding: target.binding,
+		SelectionGeneration: target.selectionGeneration, PublicationState: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
+	publication := assetPublication{lease: operationLease, State: "not-published", Verification: "not-run", Durability: "not-run", Cleanup: "not-needed"}
+	receipt.Before, receipt.BeforeSelection = target.buffer.String(), target.buffer.SelectionSet()
+	receipt.BeforeStamp, receipt.BeforeVersion, receipt.HistoryBefore = target.stamp, target.version, target.buffer.History()
+	defer func() {
+		if publication.lease != nil {
+			receipt.Publication, receipt.Path, receipt.Href = publication.Published, publication.Path, publication.Href
+			receipt.PublicationState, receipt.Verification, receipt.Durability = publication.State, publication.Verification, publication.Durability
+			receipt.Retained = append([]assetRetainedObject(nil), publication.Retained...)
+			if !receipt.TextCommitted { receipt.Cleanup = publication.Cleanup }
+			resultErr = assetFacts(publication, resultErr)
+		}
+		if resultErr != nil {
+			var resource *editor.ResourceError
+			if errors.As(resultErr, &resource) {
+				copy := *resource
+				copy.Operation = fmt.Sprintf("app-a9-%d", operationLease.id)
+				copy.TextCommitted, copy.Notification = receipt.TextCommitted, receipt.Notification
+				resultErr = &copy
+			}
+		}
+	}()
 	leaseHandedOff := false
 	defer func() { if !leaseHandedOff && !operationLease.released { operationLease.stop(false) } }()
+	if err := target.readinessError(); err != nil { return receipt, err }
+	if target.buffer.LenBytes() > markdown.ImageMaxSource { return receipt, assetError(editor.ResourceSourceLimit, "source", target.path, nil) }
+	if err := operationLease.root.Replace(markdown.ImageCharge{Memory: int64(3*len(payload)+6*target.buffer.LenBytes()) + (1 << 20), Compressed: int64(len(payload))}); err != nil {
+		return receipt, assetFormatError(target.path, err)
+	}
 	primary := target.selection.Ranges[target.selection.Primary]
 	left, right := min(primary.Anchor, primary.Head), max(primary.Anchor, primary.Head)
 	if target.buffer.SelectionGeneration() != target.selectionGeneration || target.buffer.InGroup() {
-		return assetCommitReceipt{}, assetError(editor.ResourceInputNotReady, "selection", target.path, nil)
+		return receipt, assetError(editor.ResourceInputNotReady, "selection", target.path, nil)
 	}
 	// Reject an invalid/no-op target before opening, creating, or publishing any
 	// file. A collision changes only the href; the final candidate is parsed
 	// again before Patch.
-	now, first, err := c.firstPath(target.path, mime)
-	if err != nil { return assetCommitReceipt{}, err }
-	preflightLedger := markdown.NewImageLedger()
-	preflightRequest, err := preflightLedger.Begin(fmt.Sprintf("app-preflight-%p", target.buffer))
-	if err != nil { return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "reserve-plan", "", err) }
+	now, first, err := c.firstPath(target.path, mime, target.current)
+	if err != nil { return receipt, err }
+	if err := target.readinessError(); err != nil { return receipt, err }
+	preflightRequest, err := operationLease.root.ReserveChild(markdown.ImageCharge{}, 0)
+	if err != nil { return receipt, assetFormatError(target.path, err) }
+	if c.io.phase != nil { c.io.phase("preflight", operationLease.root) }
+	if err := target.readinessError(); err != nil { _ = preflightRequest.ReleaseStopped(); return receipt, err }
 	preflight, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, first.Href, preflightRequest)
 	if err != nil {
 		_ = preflightRequest.ReleaseStopped()
-		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "preflight", "", err)
+		return receipt, assetFormatError(target.path, err)
 	}
 	if err := preflight.Release(); err != nil {
 		_ = preflightRequest.ReleaseStopped()
-		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", "", err)
+		return receipt, assetFormatError(target.path, err)
 	}
 	if err := preflightRequest.ReleaseStopped(); err != nil {
-		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", "", err)
+		return receipt, assetFormatError(target.path, err)
 	}
-	publication, err := c.publishReserved(target.current, target.path, mime, payload, now, first, operationLease)
+	publication, err = c.publishReserved(target.current, target.path, mime, payload, now, first, operationLease)
 	leaseHandedOff = publication.Published || operationLease.released
-	if err != nil { return assetCommitReceipt{}, err }
+	if err != nil {
+		if readinessErr := target.readinessError(); readinessErr != nil { err = errors.Join(readinessErr, err) }
+		return receipt, err
+	}
 	cleanupOnFailure := true
 	defer func() {
 		if cleanupOnFailure {
-			if c.cleanupPublication(publication) {
+			removed, cleanupErr := c.removeOwned(publication.owner, publication.Path)
+			if removed.Removed {
+				publication.lease.releaseDisk(publication.Size)
+				publication.Cleanup = "removed"
+				if cleanupErr != nil { publication.Durability = "failed" }
 				publication.lease.stop(false)
 			} else {
 				publication.Orphan = true
-				publication.lease.record(assetError(editor.ResourceCleanupFailed, "precommit-cleanup", publication.Path,
-					errors.New("未能安全清理未提交资产；保留完整路径和磁盘预约")))
+				publication.Cleanup = "retained"
+				retainedPath := removed.Path
+				if retainedPath == "" { retainedPath = publication.Path }
+				publication.Retained = append(publication.Retained, assetRetainedObject{retainedPath, publication.Size})
+			}
+			resultErr = errors.Join(resultErr, cleanupErr)
+			if publication.Orphan {
+				var diagnostic *editor.ResourceError
+				if errors.As(assetFacts(publication, resultErr), &diagnostic) {
+					copy := *diagnostic
+					copy.Path = publication.Retained[len(publication.Retained)-1].Path
+					publication.lease.record(&copy)
+				}
 			}
 		}
 	}()
-	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "pre-patch", publication.Path, nil) }
-	root := markdown.NewImageLedger()
-	reservation, err := root.Begin(fmt.Sprintf("app-commit-%p", target.buffer))
-	if err != nil { return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "plan", publication.Path, err) }
+	if err := target.readinessError(); err != nil { return receipt, err }
+	reservation, err := operationLease.root.ReserveChild(markdown.ImageCharge{}, 0)
+	if err != nil { return receipt, assetFormatError(publication.Path, err) }
+	if c.io.phase != nil { c.io.phase("commit", operationLease.root) }
+	if err := target.readinessError(); err != nil { _ = reservation.ReleaseStopped(); return receipt, err }
 	plan, err := markdown.PlanImageReference(target.buffer.String(), markdown.SourceRange{Start: left, End: right}, publication.Href, reservation)
 	if err != nil {
 		_ = reservation.ReleaseStopped()
-		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "plan", publication.Path, err)
+		return receipt, assetFormatError(publication.Path, err)
 	}
 	beforePlanned, afterPlanned, oldText, syntax := plan.Before, plan.After, plan.OldText, plan.Syntax
 	if err := plan.Release(); err != nil {
 		_ = reservation.ReleaseStopped()
-		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", publication.Path, err)
+		return receipt, assetFormatError(publication.Path, err)
 	}
 	if err := reservation.ReleaseStopped(); err != nil {
-		return assetCommitReceipt{}, assetError(editor.ResourceAggregateLimit, "release-plan", publication.Path, err)
+		return receipt, assetFormatError(publication.Path, err)
 	}
-	if !target.current() { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "pre-patch", publication.Path, nil) }
+	if err := target.readinessError(); err != nil { return receipt, err }
 	before := target.buffer.String()
-	if before != beforePlanned { return assetCommitReceipt{}, assetError(editor.ResourceStaleOwner, "plan-source", publication.Path, nil) }
+	if before != beforePlanned { return receipt, assetError(editor.ResourceStaleOwner, "plan-source", publication.Path, nil) }
 	beforeSelection := target.buffer.SelectionSet()
 	beforeStamp, beforeVersion, beforeHistory := target.buffer.ChangeStamp(), target.buffer.Version(), target.buffer.History()
 	afterUnits, convErr := markdown.ImageByteToUTF16(syntax, len(syntax))
-	if convErr != nil { return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "selection", publication.Path, convErr) }
+	if convErr != nil { return receipt, assetFormatError(publication.Path, convErr) }
 	afterCaret := left + afterUnits
+	if err := target.readinessError(); err != nil { return receipt, err }
 	changed, patchErr := target.buffer.ApplyPatchUTF16(target.version, target.selectionGeneration,
 		[]text.PatchEdit{{Start: left, End: right, OldText: oldText, NewText: syntax}},
 		text.SelectionSet{Ranges: []text.Range{{Anchor: afterCaret, Head: afterCaret}}, Primary: 0})
 	if patchErr != nil || !changed {
 		if patchErr == nil { patchErr = errors.New("文档引用没有发生变更") }
-		return assetCommitReceipt{}, assetError(editor.ResourceInvalidRequest, "patch", publication.Path, patchErr)
+		return receipt, assetError(editor.ResourceInvalidRequest, "patch", publication.Path, patchErr)
 	}
 	// Freeze all commit facts before Changed can close/rebind the owner.
-	receipt := assetCommitReceipt{Publication: true, TextCommitted: true, Notification: "pending", Path: publication.Path,
+	receipt = assetCommitReceipt{Publication: true, TextCommitted: true, Notification: "pending", Path: publication.Path,
 		Href: publication.Href, Before: before, After: afterPlanned, BeforeRange: text.Range{Anchor: primary.Anchor, Head: primary.Head},
 		AfterRange: text.Range{Anchor: left, Head: afterCaret}, BeforeSelection: beforeSelection,
 		AfterSelection: target.buffer.SelectionSet(), BeforeStamp: beforeStamp, AfterStamp: target.buffer.ChangeStamp(),
 		BeforeVersion: beforeVersion, AfterVersion: target.buffer.Version(), HistoryBefore: beforeHistory, HistoryAfter: target.buffer.History(),
-		Cleanup: "retained-committed"}
+		Cleanup: "retained-committed", Operation: operationLease.id, Owner: target.owner, Binding: target.binding,
+		SelectionGeneration: target.selectionGeneration, HistoryTrimmed: target.buffer.History().Truncated}
 	publication.Committed = true
 	cleanupOnFailure = false
 	if target.host.Changed != nil { target.host.Changed() }
@@ -761,6 +905,10 @@
 		receipt.Notification = "authority-lost"
 	}
 	publication.lease.stop(true)
+	if receipt.HistoryTrimmed {
+		historySession.retire(assetError(editor.ResourceSourceLimit, "history-trim", target.path,
+			errors.New("图片引用已提交；撤销预算裁剪了较早的历史，当前插入仍可撤销")))
+	}
 	return receipt, nil
 }
 
@@ -774,20 +922,197 @@
 	return true
 }
 
-func (a *App) reportAssetRetired(t *Tab, owner editor.View, err error) {
-	if a == nil || err == nil || a.shuttingDown.Load() { return }
-	if a.tabIsOpen(t) && t.View == owner {
-		a.report(err)
+// assetResourceAuthority is an explicit per-operation lifecycle capability,
+// not a provider installed on Host. Only controlled App tests supply one. Each
+// callback is reentrant; the consumer must check the original target afterwards.
+// watch registers stop/progress and retained-result events BEFORE Adapter's
+// BeginResource starts. It must cover every target/mount/input/policy transition
+// (including ABA), and must emit stop even on a failed begin. Missing coverage
+// refuses the operation; no scalar snapshot or ResourceResult grants permission.
+type assetResourceAuthority struct {
+	issue func(editor.ResourceIdentity, string, string, string, text.SelectionSet) (editor.ResourceRequest, error)
+	current func(editor.View, editor.ResourceRequest) error
+	watch func(editor.ResourceRequest, func() error, func(), func(), func(assetCharge) (func(), error)) error
+	retire func(editor.ResourceRequest)
+}
+
+type assetReferenceOperation struct {
+	coordinator *assetCoordinator
+	target assetTarget
+	request editor.ResourceRequest
+	authority *assetResourceAuthority
+	lease *assetLease
+	cancelView func()
+	deadline time.Time
+	retired, terminal, inTransaction bool
+	failed error
+	receipt assetCommitReceipt
+	done func(assetCommitReceipt, error)
+	session *assetReportSession
+}
+
+func (op *assetReferenceOperation) permission() error {
+	if op == nil || op.terminal || op.retired { return assetError(editor.ResourceStaleOwner, "write-authority", "", errAssetMutationStale) }
+	now, err := op.coordinator.io.now()
+	if err != nil { return assetError(editor.ResourceIOFailed, "deadline-clock", op.target.path, err) }
+	if op.retired || op.terminal || !op.target.identityCurrent() { return assetError(editor.ResourceStaleOwner, "deadline-clock", op.target.path, errAssetMutationStale) }
+	if !op.deadline.IsZero() && !now.Before(op.deadline) {
+		timeout := assetError(editor.ResourceTimeout, "deadline", op.target.path, context.DeadlineExceeded)
+		op.retire(timeout)
+		return timeout
+	}
+	err = op.authority.current(op.target.owner, op.request)
+	if op.retired || op.terminal || !op.target.identityCurrent() { return assetError(editor.ResourceStaleOwner, "write-authority", op.target.path, errAssetMutationStale) }
+	if err != nil {
+		op.retire(err)
+		return err
+	}
+	return err
+}
+
+func (op *assetReferenceOperation) poll() {
+	if op == nil || op.terminal || op.retired { return }
+	if err := op.authority.current(op.target.owner, op.request); err != nil {
+		op.retire(err)
+		return
+	}
+	if err := op.target.readinessError(); err != nil { op.retire(err) }
+}
+
+func (op *assetReferenceOperation) retire(err error) {
+	if op == nil || op.terminal || op.retired { return }
+	op.retired, op.failed = true, err
+	op.lease.cancel()
+	if !op.inTransaction { op.lease.stop(false) }
+	cancel := op.cancelView
+	op.cancelView = nil
+	// Revocation is visible before either callback can start successor B.
+	op.authority.retire(op.request)
+	if cancel != nil { cancel() }
+	if !op.inTransaction { op.finish(op.receipt, err, nil) }
+}
+
+func (op *assetReferenceOperation) finish(receipt assetCommitReceipt, err error, result *editor.ResourceResult) {
+	if op == nil || op.terminal {
+		if result != nil { result.Release() }
 		return
 	}
+	op.terminal, op.receipt, op.failed = true, receipt, err
+	op.cancelView = nil // a completed View read cannot revoke subsequent writes
+	op.lease.stop(receipt.TextCommitted || len(receipt.Retained) != 0)
+	if result != nil { result.Release() }
+	op.authority.retire(op.request)
+	if err != nil { op.session.retire(err) }
+	if op.done != nil { op.done(receipt, err) }
+	if op.coordinator.active[op.target.tab] == op { delete(op.coordinator.active, op.target.tab) }
+}
+
+// beginReference is UI-only, nonblocking. It returns the actual operation's
+// cancellation handle, which also retires writes AFTER the View finished its
+// read. All source edits still pass insertReferenceReserved and original Changed.
+func (c *assetCoordinator) beginReference(target assetTarget, payload, mime string, deadline time.Time, authority *assetResourceAuthority, done func(assetCommitReceipt, error)) (func(), error) {
+	if err := target.readinessError(); err != nil { return nil, err }
+	gate, ok := target.owner.(interface {
+		BeginImageReferenceResource(editor.ResourceRequest, func(*editor.ResourceResult), func(error)) (func(), error)
+	})
+	if c == nil || !c.io.complete() || !ok || target.host.BeginResource == nil || authority == nil ||
+		authority.issue == nil || authority.current == nil || authority.watch == nil || authority.retire == nil {
+		return nil, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", target.path, nil)
+	}
+	if len(payload) == 0 || int64(len(payload)) > markdown.ImageMaxCompressed {
+		err := assetError(editor.ResourceCompressedLimit, "payload", target.path, nil)
+		err.Observed, err.Limit, err.Unit = int64(len(payload)), markdown.ImageMaxCompressed, "bytes"
+		return nil, err
+	}
+	if target.buffer.LenBytes() > markdown.ImageMaxSource { return nil, assetError(editor.ResourceSourceLimit, "source", target.path, nil) }
+	lease, err := c.ledger.begin(assetCharge{Memory: int64(3*len(payload)+6*target.buffer.LenBytes()) + (153 << 20), Compressed: int64(len(payload))})
+	if err != nil { return nil, err }
+	if err := lease.root.Replace(markdown.ImageCharge{Memory: int64(len(payload)+target.buffer.LenBytes()), Compressed: int64(len(payload))}); err != nil {
+		lease.stop(false)
+		return nil, assetFormatError(target.path, err)
+	}
+	primary := target.selection.Ranges[target.selection.Primary]
+	source := target.buffer.String()
+	identity := editor.ResourceIdentity{Buffer: target.buffer, Policy: editor.ResourcePolicyID, Path: target.path, Name: target.name,
+		Encoding: string(target.tab.Doc.Encoding), BOM: target.tab.Doc.BOM, ReadOnly: target.docReadOnly, Mode: target.mode, Adapter: "markdown",
+		MountEpoch: target.tab.formatHostEpoch, AdapterGeneration: target.tab.OutlineFactoryGeneration,
+		Version: target.version, Stamp: target.stamp, SelectionGeneration: target.selectionGeneration,
+		UTF16Range: editor.ResourceRange{Start: min(primary.Anchor, primary.Head), End: max(primary.Anchor, primary.Head)},
+		SourceSHA256: sha256.Sum256([]byte(source))}
+	left, leftErr := markdown.ImageUTF16ToByte(source, identity.UTF16Range.Start)
+	right, rightErr := markdown.ImageUTF16ToByte(source, identity.UTF16Range.End)
+	if err := errors.Join(leftErr, rightErr); err != nil { lease.stop(false); return nil, assetFormatError(target.path, err) }
+	identity.ByteRange = editor.ResourceRange{Start: left, End: right}
+	identity.SyntaxSHA256 = sha256.Sum256([]byte(source[left:right]))
+	request, err := authority.issue(identity, source, payload, mime, target.selection)
+	if err != nil { lease.stop(false); return nil, err }
+	issued := request.Identity()
+	identity.Operation, identity.TargetLease, identity.InputLease, identity.MountLease = issued.Operation, issued.TargetLease, issued.InputLease, issued.MountLease
+	if identity != issued || issued.Operation == nil || issued.TargetLease == nil || issued.InputLease == nil || issued.MountLease == nil ||
+		request.Source() != source || request.Payload() != payload || request.MIME() != mime || !equalAssetSelections(request.Selections(), target.selection) {
+		authority.retire(request)
+		lease.stop(false)
+		return nil, assetError(editor.ResourceStaleOwner, "issued-request", target.path, nil)
+	}
+	if err := target.readinessError(); err != nil { authority.retire(request); lease.stop(false); return nil, err }
+	op := &assetReferenceOperation{coordinator: c, target: target, request: request, authority: authority, lease: lease, deadline: deadline, done: done,
+		session: newAssetReportSession(target.app, target.tab, target.owner)}
+	op.target.authority = op.permission
+	if err := op.target.readinessError(); err != nil { authority.retire(request); lease.stop(false); return nil, err }
+	if c.active == nil { c.active = make(map[*Tab]*assetReferenceOperation) }
+	if prior := c.active[target.tab]; prior != nil && !prior.terminal && !prior.retired { authority.retire(request); lease.stop(false); return nil, assetError(editor.ResourceBusy, "operation", target.path, nil) }
+	c.active[target.tab] = op
+	op.session.canMessage = func() bool { return c.active[target.tab] == op }
+	started, stopped := false, false
+	err = authority.watch(request, func() error {
+		if started || op.terminal || op.retired || lease.released { return assetError(editor.ResourceStaleOwner, "work-start", target.path, nil) }
+		started = true
+		lease.workers++
+		return nil
+	}, func() {
+		if stopped || !started { return }
+		stopped = true
+		lease.workers--
+		lease.releaseStopped()
+	}, op.poll, lease.retainResult)
+	if err != nil {
+		op.retire(err)
+		return nil, err
+	}
+	if err := op.target.readinessError(); err != nil { op.retire(err); return nil, err }
+	cancelView, err := gate.BeginImageReferenceResource(request, func(result *editor.ResourceResult) {
+		if op.terminal || op.retired { result.Release(); return }
+		if err := op.target.readinessError(); err != nil { op.retire(err); result.Release(); return }
+		op.inTransaction = true
+		// This is the artifact transferred by the real View gate. No request
+		// payload shortcut, second buffer, or synthetic Changed route is used.
+		receipt, insertErr := c.insertReferenceReserved(op.target, []byte(result.Payload()), result.MIME(), lease)
+		op.inTransaction = false
+		if !receipt.TextCommitted && op.failed != nil { insertErr = errors.Join(op.failed, insertErr) }
+		op.finish(receipt, insertErr, result)
+	}, func(err error) { op.retire(err) })
+	if err != nil { op.retire(err); return nil, err }
+	if op.retired || op.terminal {
+		if cancelView != nil { cancelView() }
+		return nil, assetError(editor.ResourceStaleOwner, "begin-return", target.path, nil)
+	}
+	op.cancelView = cancelView
+	if !started { err := assetError(editor.ResourceUnsupportedFeature, "work-coverage", target.path, nil); op.retire(err); return nil, err }
+	if err := op.target.readinessError(); err != nil { op.retire(err); return nil, err }
+	return func() { op.retire(assetError(editor.ResourceCanceled, "cancel", target.path, context.Canceled)) }, nil
+}
+
+func (a *App) reportAssetRetired(t *Tab, owner editor.View, err error) {
+	if a == nil || err == nil || a.shuttingDown.Load() { return }
 	// A retired operation may append to its running-session issue sink, but it
 	// cannot replace the successor tab's Message through an old Host.Report.
-	message := err.Error()
-	if len(message) > assetDetailLimit {
-		end := assetDetailLimit
-		for end > 0 && !utf8.ValidString(message[:end]) { end-- }
-		message = message[:end]
-	}
+	var resource *editor.ResourceError
+	if !errors.As(err, &resource) { resource = assetError(editor.ResourceIOFailed, "retired", "", err) }
+	value := *resource
+	value.Cause = nil
+	raw, marshalErr := json.Marshal(value)
+	message := string(raw)
+	if marshalErr != nil { message = fmt.Sprintf("%s path=%q detailSHA256=%x originalBytes=%d truncated=%t", resource.Error(), resource.Path, resource.DetailSHA256, resource.DetailOriginalBytes, resource.DetailTruncated) }
 	a.Issues = append(a.Issues, message)
 	if overflow := len(a.Issues) - issueHistoryLimit; overflow > 0 {
 		a.Issues = append([]string(nil), a.Issues[overflow:]...)
@@ -800,15 +1125,21 @@
 	terminal bool
 	owner    editor.View
 	tab      *Tab
+	message string
+	canMessage func() bool
 }
 
 func newAssetReportSession(a *App, tab *Tab, owner editor.View) *assetReportSession {
-	return &assetReportSession{app: a, tab: tab, owner: owner}
+	s := &assetReportSession{app: a, tab: tab, owner: owner}
+	if a != nil { s.message = a.Message }
+	return s
 }
 
 func (s *assetReportSession) retire(err error) bool {
 	if s == nil || s.terminal || s.app == nil || err == nil || s.app.shuttingDown.Load() { return false }
 	s.terminal = true
+	if s.app.Current() == s.tab && s.app.tabIsOpen(s.tab) && s.tab.View == s.owner && s.app.Message == s.message &&
+		(s.canMessage == nil || s.canMessage()) { s.app.Message = err.Error() }
 	s.app.reportAssetRetired(s.tab, s.owner, err)
 	return true
 }
--- tasks/s428-evidence/before/native/app/markdown_image_reference_app_test.go	2026-11-30 08:25:20.550306208 +0800
+++ native/app/markdown_image_reference_app_test.go	2026-11-30 09:03:50.012254066 +0800
@@ -2,10 +2,14 @@
 
 import (
 	"bytes"
+	"context"
 	"crypto/sha256"
 	"encoding/base64"
+	"encoding/json"
 	"errors"
 	"fmt"
+	"image"
+	"image/png"
 	"io/fs"
 	"os"
 	"path/filepath"
@@ -17,6 +21,7 @@
 	"levnote.local/native/core/document"
 	"levnote.local/native/core/text"
 	"levnote.local/native/formats/markdown"
+	"levnote.local/native/modules/markdownview"
 	"levnote.local/native/ui/editor"
 )
 
@@ -221,6 +226,8 @@
 type a9AssetFaults struct {
 	mode string
 	saltCalls, mkdirCalls, createCalls, readCalls, fileSyncCalls, dirSyncCalls int
+	beforeClaim, beforePublish, beforeRemove func(string)
+	linkCalls int
 }
 
 type a9AssetTestFile struct {
@@ -250,7 +257,7 @@
 func a9AssetIO(root string, fault *a9AssetFaults) assetIO {
 	if fault == nil { fault = &a9AssetFaults{} }
 	fixed := time.Date(2026, time.November, 26, 0, 0, 0, 0, time.UTC)
-	return assetIO{
+	ops := assetIO{
 		now: func() (time.Time, error) {
 			if fault.mode == "clock" { return time.Time{}, errors.New("injected clock failure") }
 			return fixed, nil
@@ -273,7 +280,7 @@
 			if err != nil { return nil, err }
 			return &a9AssetTestFile{File: file, fault: fault}, nil
 		},
-		link: func(oldPath, newPath string) error { return os.Link(oldPath, newPath) },
+		link: func(oldPath, newPath string) error { fault.linkCalls++; return os.Link(oldPath, newPath) },
 		readFile: func(path string) ([]byte, error) {
 			fault.readCalls++
 			if fault.mode == "read-first" && fault.readCalls == 1 { return nil, errors.New("injected first read failure") }
@@ -281,6 +288,7 @@
 			return os.ReadFile(path)
 		},
 		remove: func(path string) error {
+			if fault.mode == "remove-stage" && strings.Contains(filepath.Base(path), ".levnote-a9-stage-") { return errors.New("injected staging cleanup failure") }
 			if (fault.mode == "remove-published" || fault.mode == "read-published-remove") && strings.HasSuffix(path, ".png") { return errors.New("injected owned-file cleanup failure") }
 			return os.Remove(path)
 		},
@@ -295,6 +303,73 @@
 			return fault.mode != "identity" && a != nil && b != nil && os.SameFile(a, b)
 		},
 	}
+	// This test provider exclusively controls a serialized temporary namespace.
+	// Hooks run BEFORE a capability's critical section; no user callback runs
+	// between its final identity test and its filesystem effect. Open handles pin
+	// identities against inode reuse. This is controlled-seam evidence, not a
+	// Windows/external-process race guarantee or a production IO implementation.
+	ops.claim = func(path string, id os.FileInfo, directory string, dirID os.FileInfo) (*assetOwnedFile, error) {
+		if fault.beforeClaim != nil { fault.beforeClaim(path) }
+		file, err := os.Open(path)
+		if err != nil { return nil, err }
+		dir, err := os.Open(directory)
+		if err != nil { _ = file.Close(); return nil, err }
+		pinned, pinErr := file.Stat()
+		parent, parentErr := dir.Stat()
+		if pinErr != nil || parentErr != nil || !ops.sameFile(pinned, id) || !ops.sameFile(parent, dirID) {
+			_ = file.Close(); _ = dir.Close()
+			return nil, errors.New("controlled claim refused replaced identity")
+		}
+		locate := func() string {
+			parents, _ := os.ReadDir(filepath.Dir(directory))
+			for _, entry := range parents {
+				candidateDir := filepath.Join(filepath.Dir(directory), entry.Name())
+				info, _ := os.Lstat(candidateDir)
+				if info == nil || !os.SameFile(info, parent) { continue }
+				children, _ := os.ReadDir(candidateDir)
+				for _, child := range children {
+					candidate := filepath.Join(candidateDir, child.Name())
+					info, _ := os.Lstat(candidate)
+					if info != nil && os.SameFile(info, pinned) { return candidate }
+				}
+			}
+			return path
+		}
+		current := func() bool {
+			liveParent, e1 := os.Lstat(directory)
+			liveFile, e2 := os.Lstat(path)
+			return e1 == nil && e2 == nil && liveParent.Mode()&os.ModeSymlink == 0 && liveFile.Mode()&os.ModeSymlink == 0 &&
+				os.SameFile(parent, liveParent) && os.SameFile(pinned, liveFile)
+		}
+		closed := false
+		capability := &assetOwnedFile{close: func() error {
+			if closed { return nil }; closed = true
+			return errors.Join(file.Close(), dir.Close())
+		}}
+		capability.remove = func() (assetRemoval, error) {
+			if fault.beforeRemove != nil { fault.beforeRemove(path) }
+			if !current() { return assetRemoval{Path: locate()}, errors.New("controlled removal refused replaced identity") }
+			err := ops.remove(path)
+			return assetRemoval{Removed: err == nil, Path: path}, err
+		}
+		capability.publish = func(destination string, authorized func() bool) (assetPublishEvidence, error) {
+			evidence := assetPublishEvidence{Publication: "not-published", Path: destination}
+			if fault.beforePublish != nil { fault.beforePublish(destination) }
+			if authorized == nil || !authorized() || !current() { return evidence, errAssetMutationStale }
+			if err := ops.link(path, destination); err != nil { return evidence, err }
+			if fault.mode == "publish-unknown" {
+				evidence.Publication = "unknown"
+				return evidence, errors.New("publication occurred but its receipt is unavailable")
+			}
+			evidence.Publication = "published"
+			owner, err := ops.claim(destination, pinned, directory, parent)
+			evidence.Owner = owner
+			if fault.mode == "publish-receipt-error" { err = errors.Join(err, errors.New("known publication receipt failure")) }
+			return evidence, err
+		}
+		return capability, nil
+	}
+	return ops
 }
 
 func a9AssetAppFixture(t *testing.T, bom bool) (*App, *Tab, *ui.Tester, editor.Host, *int, string) {
@@ -330,6 +405,223 @@
 	return target
 }
 
+// The controlled provider owns only lifecycle events, the real View delivery
+// callback, and result construction. All accounting callbacks below come from
+// the App operation; no provider counter substitutes for an App reservation.
+type a9JointRun struct {
+	provider *a9JointProvider
+	request editor.ResourceRequest
+	start func() error
+	stopped, progress func()
+	retain func(assetCharge) (func(), error)
+	complete func(*editor.ResourceResult, error)
+	workStopped, readFinished, canceled bool
+	cancels, releases int
+}
+
+type a9JointProvider struct {
+	a *App
+	tab *Tab
+	host editor.Host
+	owner editor.View
+	coverage bool
+	policy string
+	target, mount, input *editor.ResourceLease
+	issued map[*editor.ResourceLease]bool
+	operations map[*editor.ResourceLease]*a9JointRun
+	runs []*a9JointRun
+	starts, attempts int
+	retireHook, cancelHook, releaseHook func(*a9JointRun)
+}
+
+func (p *a9JointProvider) issueLease() *editor.ResourceLease {
+	lease := editor.NewResourceLease()
+	if p.issued == nil { p.issued = make(map[*editor.ResourceLease]bool) }
+	p.issued[lease] = true
+	return lease
+}
+
+func (p *a9JointProvider) rotate(axis string) {
+	switch axis {
+	case "operation":
+		for lease := range p.operations { p.issued[lease] = false }
+	case "mount":
+		p.issued[p.mount] = false; p.mount = p.issueLease()
+	case "input":
+		p.issued[p.input] = false; p.input = p.issueLease()
+	default:
+		p.issued[p.target] = false; p.target = p.issueLease()
+	}
+}
+
+func (p *a9JointProvider) current(owner editor.View, request editor.ResourceRequest) error {
+	id := request.Identity()
+	if !p.coverage { return assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
+	if owner != p.owner || p.tab.View != owner || !p.issued[id.Operation] || !p.issued[id.TargetLease] ||
+		!p.issued[id.InputLease] || !p.issued[id.MountLease] || id.TargetLease != p.target || id.InputLease != p.input || id.MountLease != p.mount {
+		return assetError(editor.ResourceStaleOwner, "controlled-authority", id.Path, nil)
+	}
+	return nil
+}
+
+func (p *a9JointProvider) authority() *assetResourceAuthority {
+	return &assetResourceAuthority{
+		issue: func(id editor.ResourceIdentity, source, payload, mime string, selections text.SelectionSet) (editor.ResourceRequest, error) {
+			if !p.coverage { return editor.ResourceRequest{}, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
+			target, err := captureAssetTarget(p.a, p.tab, p.owner, p.host)
+			if err != nil { return editor.ResourceRequest{}, err }
+			if id.Buffer != target.buffer || id.Stamp != target.stamp || id.Version != target.version || id.SelectionGeneration != target.selectionGeneration ||
+				id.Path != target.path || id.Mode != target.mode || id.ReadOnly != target.docReadOnly || id.Policy != editor.ResourcePolicyID ||
+				id.MountEpoch != p.tab.formatHostEpoch || id.AdapterGeneration != p.tab.OutlineFactoryGeneration ||
+				source != target.buffer.String() || id.SourceSHA256 != sha256.Sum256([]byte(source)) || !equalAssetSelections(selections, target.selection) {
+				return editor.ResourceRequest{}, assetError(editor.ResourceStaleOwner, "controlled-issue", id.Path, nil)
+			}
+			id.Operation, id.TargetLease, id.InputLease, id.MountLease = p.issueLease(), p.target, p.input, p.mount
+			request := editor.NewResourceRequest(id, source, payload, mime, selections)
+			if p.operations == nil { p.operations = make(map[*editor.ResourceLease]*a9JointRun) }
+			p.operations[id.Operation] = &a9JointRun{provider: p, request: request}
+			return request, nil
+		},
+		current: p.current,
+		watch: func(request editor.ResourceRequest, start func() error, stopped, progress func(), retain func(assetCharge) (func(), error)) error {
+			if err := p.current(p.owner, request); err != nil { return err }
+			run := p.operations[request.Identity().Operation]
+			if run == nil { return errors.New("unsigned operation") }
+			run.start, run.stopped, run.progress, run.retain = start, stopped, progress, retain
+			return nil
+		},
+		retire: func(request editor.ResourceRequest) {
+			lease := request.Identity().Operation
+			if !p.issued[lease] { return }
+			p.issued[lease] = false
+			if p.retireHook != nil { p.retireHook(p.operations[lease]) }
+		},
+	}
+}
+
+func (p *a9JointProvider) begin(owner editor.View, request editor.ResourceRequest, complete func(*editor.ResourceResult, error)) (func(), error) {
+	p.attempts++
+	if err := p.current(owner, request); err != nil { return nil, err }
+	run := p.operations[request.Identity().Operation]
+	if run == nil || run.start == nil || run.stopped == nil || run.retain == nil { return nil, errors.New("missing work-stop coverage") }
+	if err := run.start(); err != nil { return nil, err }
+	run.complete = complete
+	p.runs = append(p.runs, run)
+	p.starts++
+	return func() {
+		if run.canceled { return }
+		run.canceled = true; run.cancels++
+		p.issued[request.Identity().Operation] = false
+		if p.cancelHook != nil { p.cancelHook(run) }
+	}, nil
+}
+
+func (run *a9JointRun) stopWork() {
+	if run.workStopped { return }
+	run.workStopped = true // an actual controlled work-stop event, not App state
+	run.stopped()
+}
+
+func (run *a9JointRun) result(t *testing.T, payload string) *editor.ResourceResult {
+	t.Helper()
+	release, err := run.retain(assetCharge{Memory: int64(len(payload)), Compressed: int64(len(payload))})
+	if err != nil { t.Fatal(err) }
+	return editor.NewResourceResult(run.request.Identity(), payload, run.request.MIME(), nil, func() {
+		release() // real App holder release; may finally free the real parent
+		run.releases++
+		if run.provider.releaseHook != nil { run.provider.releaseHook(run) }
+	})
+}
+
+func (run *a9JointRun) dispatch(result *editor.ResourceResult, err error, stop bool) {
+	if stop { run.stopWork() }
+	run.readFinished = true // present runs strictly after read completion
+	run.progress()
+	if err == nil { err = run.provider.current(run.provider.owner, run.request) }
+	run.complete(result, err) // only the original View callback, never present
+}
+
+type a9JointFixture struct {
+	a *App
+	tab *Tab
+	tester *ui.Tester
+	host editor.Host
+	provider *a9JointProvider
+	coordinator *assetCoordinator
+	fault *a9AssetFaults
+	changes *int
+	path string
+	now time.Time
+}
+
+func a9NewJointFixture(t *testing.T) *a9JointFixture {
+	t.Helper()
+	a, tab, tester, _, _, path := a9AssetAppFixture(t, false)
+	// Recreate through the real adapter after supplying the real mount Host.
+	// No adapter pointer swap and no mutation of markdownview's private host.
+	a.revokeSourceInput(tab)
+	tab.View.Release()
+	tab.View = nil
+	tab.formatHostEpoch++
+	changes := new(int)
+	seal, valid := captureEditorTerminalSeal(tab.Editor)
+	host, attach := a.editorHostForMount(tab, func() { *changes++ }, seal, valid)
+	if !valid || host.BeginResource != nil { t.Fatal("production host unexpectedly has a resource provider") }
+	provider := &a9JointProvider{a: a, tab: tab, coverage: true, policy: "approved"}
+	provider.target, provider.mount, provider.input = provider.issueLease(), provider.issueLease(), provider.issueLease()
+	host.BeginResource = provider.begin // exclusively BEFORE the actual Create
+	tab.View = tab.Adapter.Create(host)
+	if _, ok := tab.View.(*markdownview.View); !ok || !attach(tab.View) { t.Fatal("controlled real Markdown mount did not attach") }
+	provider.owner, provider.host = tab.View, host
+	a.bindSourceInput(tab)
+	tester.Frame()
+	if err := host.SourceMutationError(tab.View); err != nil { t.Fatal(err) }
+	f := &a9JointFixture{a: a, tab: tab, tester: tester, host: host, provider: provider, changes: changes, path: path,
+		fault: &a9AssetFaults{}, now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
+	ops := a9AssetIO(filepath.Dir(path), f.fault)
+	ops.now = func() (time.Time, error) { return f.now, nil }
+	f.coordinator = newAssetCoordinator(ops, &assetLedger{})
+	t.Cleanup(func() {
+		for _, run := range provider.runs { run.stopWork() }
+	})
+	return f
+}
+
+func (f *a9JointFixture) begin(t *testing.T, done func(assetCommitReceipt, error)) (func(), *a9JointRun) {
+	t.Helper()
+	cancel, run, err := f.tryBegin(t, done)
+	if err != nil { t.Fatal(err) }
+	return cancel, run
+}
+
+func (f *a9JointFixture) tryBegin(t *testing.T, done func(assetCommitReceipt, error)) (func(), *a9JointRun, error) {
+	t.Helper()
+	target := a9AssetTargetFor(t, f.a, f.tab, f.host)
+	cancel, err := f.coordinator.beginReference(target, string(a9AssetPNG(t)), "image/png", f.now.Add(time.Minute), f.provider.authority(), done)
+	if err != nil { return nil, nil, err }
+	return cancel, f.provider.runs[len(f.provider.runs)-1], nil
+}
+
+func a9AssertDisk(t *testing.T, publication assetPublication, ledger *assetLedger) {
+	t.Helper()
+	var actual int64
+	for _, record := range ledger.retained {
+		for _, objectPath := range strings.Split(record.Path, "\n") {
+			if objectPath == "" { continue }
+			info, err := os.Stat(objectPath)
+			if err != nil { t.Fatalf("retained object is not on disk: %q (%v)", objectPath, err) }
+			actual += info.Size()
+		}
+	}
+	if actual != ledger.used.Disk { t.Fatalf("actual disk=%d ledger=%d objects=%+v", actual, ledger.used.Disk, publication.Retained) }
+	var exactBytes int
+	for _, record := range ledger.retained {
+		raw, err := json.Marshal(record)
+		if err != nil { t.Fatal(err) }; exactBytes += len(raw)
+	}
+	if exactBytes != ledger.retainedBytes || exactBytes > assetRecordBytesLimit { t.Fatal("diagnostic bytes are not the exact retained representation", exactBytes, ledger.retainedBytes) }
+}
+
 func TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors(t *testing.T) {
 	for _, mode := range []string{"clock", "salt", "read-first", "short-write", "close", "file-sync", "directory-sync", "identity"} {
 		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
@@ -410,8 +702,11 @@
 		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
 		if err == nil || tab.Doc.Buffer.String() != before || *changes != 0 { t.Fatalf("%s did not refuse without Changed: pub=%+v err=%v", mode, publication, err) }
 		if mode == "read-published" && !publication.Published { t.Fatal("postpublish verification failure was falsely reported unpublished") }
+		if mode == "directory-sync" && (!publication.Published || publication.Durability != "failed" || publication.Cleanup != "removed") {
+			t.Fatalf("post-publication directory sync lost its publication facts: %+v", publication)
+		}
 		if mode == "read-published" && publication.Orphan { t.Fatal("cleanable postpublish failure was not cleaned") }
-		if mode != "read-published" && publication.Published { t.Fatalf("%s published after an earlier stage failure", mode) }
+		if mode != "read-published" && mode != "directory-sync" && publication.Published { t.Fatalf("%s published after an earlier stage failure", mode) }
 		_ = a
 	}
 }
@@ -479,6 +774,8 @@
 	for attempt := 0; attempt < assetRecordLimit; attempt++ {
 		publication, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
 		if err == nil || !publication.Published || !publication.Orphan { t.Fatalf("orphan receipt missing: %+v %v", publication, err) }
+		if len(publication.Retained) != 1 || publication.Retained[0].Path == "" { t.Fatalf("orphan did not retain the actual object: %+v", publication) }
+		a9AssertDisk(t, publication, ledger)
 		fault.readCalls = 0
 	}
 	if *changes != 0 || len(ledger.retained) != assetRecordLimit || ledger.retainedBytes != assetRecordBytesLimit {
@@ -578,6 +875,19 @@
 	if readDirErr != nil || len(assetEntries) != 0 || limitedFault.createCalls == 0 {
 		t.Fatalf("failed history admission retained a published asset: entries=%d creates=%d err=%v", len(assetEntries), limitedFault.createCalls, readDirErr)
 	}
+
+	// A new record may trim an older record only when the resulting receipt and
+	// user-facing notice say so; silently losing the older undo item is not an
+	// admission success.
+	trimApp, trimTab, _, trimHost, _, trimPath := a9AssetAppFixture(t, false)
+	if err := trimTab.Doc.Buffer.ReplaceUTF16(0, 0, "前"); err != nil { t.Fatal(err) }
+	trimTab.Doc.Buffer.SetHistoryLimits(1, 1<<20)
+	if err := trimTab.Doc.Buffer.SetSelectionSet(text.SelectionSet{Ranges: []text.Range{{Anchor: 4, Head: 5}}, Primary: 0}); err != nil { t.Fatal(err) }
+	trimTarget := a9AssetTargetFor(t, trimApp, trimTab, trimHost)
+	trimReceipt, err := newAssetCoordinator(a9AssetIO(filepath.Dir(trimPath), &a9AssetFaults{}), &assetLedger{}).insertReference(trimTarget, a9AssetPNG(t), "image/png")
+	if err != nil || !trimReceipt.HistoryTrimmed || !trimReceipt.HistoryAfter.Truncated || trimReceipt.HistoryAfter.UndoDepth != 1 || !strings.Contains(trimApp.Message, "撤销预算") {
+		t.Fatalf("accepted history trim was not disclosed: receipt=%+v message=%q err=%v", trimReceipt, trimApp.Message, err)
+	}
 }
 
 func TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset(t *testing.T) {
@@ -695,6 +1005,53 @@
 		t.Fatal("independent cell draft was not refused without changing source")
 	}
 	_ = path
+
+	// Readiness is independent of the recovery snapshot: a clean ordinary
+	// block is still an open editor and must refuse a competing source write.
+	ordinaryRoot := t.TempDir()
+	ordinaryPath := filepath.Join(ordinaryRoot, "ordinary.md")
+	if err := os.WriteFile(ordinaryPath, []byte("普通块\n"), 0600); err != nil { t.Fatal(err) }
+	ordinaryApp := newTestApp(t, filepath.Join(ordinaryRoot, "config"))
+	ordinaryApp.Open(ordinaryPath)
+	ordinaryTester := ui.NewTester(ordinaryApp.View, 1180, 780)
+	ordinaryTester.Frame()
+	ordinaryRect, ok := ordinaryTester.Find("普通块")
+	if !ok { t.Fatal("ordinary block was not rendered") }
+	ordinaryTester.ClickAt(ordinaryRect.X+ordinaryRect.W/2, ordinaryRect.Y+ordinaryRect.H/2)
+	ordinaryTester.Frame()
+	ordinaryTester.ClickAt(ordinaryRect.X+ordinaryRect.W/2, ordinaryRect.Y+ordinaryRect.H/2)
+	ordinaryTester.Frame()
+	ordinaryTab := ordinaryApp.Current()
+	ordinarySeal, ordinarySealOK := captureEditorTerminalSeal(ordinaryTab.Editor)
+	ordinaryHost, ordinaryAttach := ordinaryApp.editorHostForMount(ordinaryTab, nil, ordinarySeal, ordinarySealOK)
+	if !ordinarySealOK || !ordinaryAttach(ordinaryTab.View) { t.Fatal("ordinary draft host did not attach") }
+	var ordinaryResource *editor.ResourceError
+	if _, err := captureAssetTarget(ordinaryApp, ordinaryTab, ordinaryTab.View, ordinaryHost); err == nil || !errors.As(err, &ordinaryResource) || ordinaryResource.Code != editor.ResourceDraftNotReady {
+		t.Fatalf("clean ordinary draft was admitted: %v", err)
+	}
+
+	// Fenced blocks use the same readiness gate even though they have a
+	// different editor implementation and no cell recovery snapshot.
+	fencedRoot := t.TempDir()
+	fencedPath := filepath.Join(fencedRoot, "fenced.md")
+	if err := os.WriteFile(fencedPath, []byte("```go\nold\n```\n"), 0600); err != nil { t.Fatal(err) }
+	fencedApp := newTestApp(t, filepath.Join(fencedRoot, "config"))
+	fencedApp.Open(fencedPath)
+	fencedTester := ui.NewTester(fencedApp.View, 1180, 780)
+	fencedTester.Frame()
+	fencedRect, ok := fencedTester.Find("go")
+	if !ok { t.Fatal("fenced block was not rendered") }
+	fencedTester.ClickAt(fencedRect.X+fencedRect.W/2, fencedRect.Y+fencedRect.H/2)
+	fencedTester.Frame()
+	fencedTester.ClickAt(fencedRect.X+fencedRect.W/2, fencedRect.Y+fencedRect.H/2)
+	fencedTester.Frame()
+	fencedTab := fencedApp.Current()
+	fencedSeal, fencedSealOK := captureEditorTerminalSeal(fencedTab.Editor)
+	fencedHost, fencedAttach := fencedApp.editorHostForMount(fencedTab, nil, fencedSeal, fencedSealOK)
+	if !fencedSealOK || !fencedAttach(fencedTab.View) { t.Fatal("fenced draft host did not attach") }
+	if _, err := captureAssetTarget(fencedApp, fencedTab, fencedTab.View, fencedHost); err == nil {
+		t.Fatalf("fenced draft was admitted: %v", err)
+	}
 }
 
 func TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges(t *testing.T) {
@@ -847,6 +1204,7 @@
 
 func TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange(t *testing.T) {
 	a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
+	h := newAutoProbeClock(a)
 	binding := tab.inputBinding
 	event, stamp := binding.event, binding.stamp
 	lastBefore, validBefore := tab.Editor.LastInputDelivery()
@@ -861,6 +1219,9 @@
 	host.Changed()
 	if binding.event != event+1 || *changes != 1 { t.Fatal("duplicate same-stamp Changed was not suppressed") }
 	if !a.persistPending { t.Fatal("source recovery scheduling was not retained after the mounted change") }
+	if len(h.recovery) != 1 || h.recovery[0].delay != autosaveDelay {
+		t.Fatalf("real mounted change did not arm the independent recovery timer: %+v", h.recovery)
+	}
 	// A retired source binding has no fallback observer route through the old
 	// Host closure.
 	retiredEvent, retiredChanges := binding.event, *changes
@@ -904,28 +1265,75 @@
 }
 
 func TestA9AssetCanceledRunningWorkRetainsReservation(t *testing.T) {
-	ledger := &assetLedger{limits: assetCharge{Memory: 10, Compressed: 10, Disk: 10}}
-	first, err := ledger.begin(assetCharge{Memory: 6, Compressed: 4})
-	if err != nil { t.Fatal(err) }
-	first.deadline = time.Unix(100, 0)
-	if first.expire(time.Unix(99, 0)) || !first.expire(time.Unix(100, 0)) || !first.canceled || first.stopped {
-		t.Fatal("logical deadline did not revoke only commit authority")
-	}
-	if ledger.used != (assetCharge{Memory: 6, Compressed: 4}) { t.Fatalf("running A reservation was released by timeout: %+v", ledger.used) }
-	if _, err := ledger.begin(assetCharge{Memory: 5}); err == nil { t.Fatal("B entered while canceled A still held its actual reservation") }
-	first.stopped = true // actual worker stop and final result release barrier
-	first.releaseStopped()
-	if ledger.used != (assetCharge{}) || !first.released { t.Fatalf("stopped A did not release exactly its own token: %+v", ledger.used) }
-	second, err := ledger.begin(assetCharge{Memory: 5, Compressed: 3})
-	if err != nil { t.Fatal(err) }
-	if err := second.replace(assetCharge{Memory: 2, Compressed: 3, Disk: 4}); err != nil { t.Fatal(err) }
-	want := assetCharge{Memory: 2, Compressed: 3, Disk: 4}
-	if ledger.used != want { t.Fatalf("artifact reservation was not transferred atomically: %+v", ledger.used) }
-	first.cancel()
-	first.stop(false)
-	if ledger.used != want { t.Fatal("duplicate A cancel/release changed B reservation", ledger.used) }
-	second.stop(false)
-	if ledger.used != (assetCharge{}) { t.Fatal("final stopped result reservation leaked", ledger.used) }
+	f := a9NewJointFixture(t)
+	cancel, run := f.begin(t, nil)
+	firstCharge := f.coordinator.ledger.used.Memory
+	if firstCharge == 0 || run.start == nil || run.readFinished {
+		t.Fatalf("real View operation did not start: charge=%d run=%+v", firstCharge, run)
+	}
+	// Retire the operation through its actual returned handle. The worker has
+	// not stopped yet, so the parent reservation remains occupied.
+	cancel()
+	f.coordinator.ledger.limits = assetCharge{Memory: firstCharge*2 - 1, Compressed: 32 << 20, Disk: 32 << 20}
+	if _, _, err := f.tryBegin(t, nil); err == nil {
+		t.Fatal("B entered while canceled A still held its actual reservation")
+	}
+	// A real provider stop callback releases worker charge, but a transferred
+	// result still holds the same parent reservation.
+	result := run.result(t, string(a9AssetPNG(t)))
+	run.stopWork()
+	if run.workStopped == false || f.coordinator.ledger.used.Memory <= firstCharge {
+		t.Fatalf("worker stop released a held result too early: used=%+v first=%d", f.coordinator.ledger.used, firstCharge)
+	}
+	if _, _, err := f.tryBegin(t, nil); err == nil {
+		t.Fatal("B entered while the last transferred result was still held")
+	}
+	result.Release()
+	if f.coordinator.ledger.used.Memory != 0 || f.coordinator.ledger.activeRecords != 0 {
+		t.Fatalf("last result release did not release the real parent: %+v", f.coordinator.ledger)
+	}
+	// An explicit retry after the barrier may start a fresh operation.
+	nextCancel, next := f.begin(t, nil)
+	nextCancel()
+	next.stopWork()
+}
+
+func TestA9AssetJointViewDeliveryPublishesThroughOriginalMount(t *testing.T) {
+	f := a9NewJointFixture(t)
+	var receipt assetCommitReceipt
+	var got error
+	_, run := f.begin(t, func(r assetCommitReceipt, err error) { receipt, got = r, err })
+	run.dispatch(run.result(t, string(a9AssetPNG(t))), nil, true)
+	if got != nil || !receipt.Publication || !receipt.TextCommitted || *f.changes != 1 || receipt.Owner != f.tab.View {
+		t.Fatalf("real View result did not reach the original App transaction: receipt=%+v err=%v changes=%d", receipt, got, *f.changes)
+	}
+	if gotBytes, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(gotBytes, a9AssetPNG(t)) {
+		t.Fatalf("joint publication bytes mismatch: %s (%v)", receipt.Path, err)
+	}
+}
+
+func TestA9AssetJointAuthorityRetirementStopsTheSameOperation(t *testing.T) {
+	f := a9NewJointFixture(t)
+	var retired error
+	f.provider.retireHook = func(run *a9JointRun) {
+		if run != nil && run.complete != nil { retired = assetError(editor.ResourceStaleOwner, "controlled-retire", f.path, nil) }
+	}
+	cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { retired = err })
+	// ABA on the target lease retires the original request. The next progress
+	// seam observes the real provider state before any asset IO starts.
+	f.provider.rotate("target")
+	run.dispatch(nil, nil, false)
+	if retired == nil || f.provider.starts != 1 || f.fault.createCalls != 0 || *f.changes != 0 {
+		t.Fatalf("retired request crossed the View/App write boundary: err=%v starts=%d creates=%d changes=%d", retired, f.provider.starts, f.fault.createCalls, *f.changes)
+	}
+	if cancel != nil { cancel() }
+	// Missing lifecycle coverage is a refusal at admission, before a provider
+	// attempt or any filesystem operation.
+	f2 := a9NewJointFixture(t)
+	f2.provider.coverage = false
+	if _, _, err := f2.tryBegin(t, nil); err == nil || f2.provider.attempts != 0 || f2.fault.createCalls != 0 {
+		t.Fatalf("missing lifecycle coverage was not refused at admission: err=%v attempts=%d creates=%d", err, f2.provider.attempts, f2.fault.createCalls)
+	}
 }
 
 func TestA9AssetCrashWindowMatchesDeclaredRecoveryContract(t *testing.T) {
@@ -1015,19 +1423,26 @@
 }
 
 func TestA9AssetRetiredReportCannotReachSuccessor(t *testing.T) {
-	a, oldTab, _, _, _, _ := a9AssetAppFixture(t, false)
+	a, oldTab, _, _, _, oldPath := a9AssetAppFixture(t, false)
 	oldOwner := oldTab.View
+	successorPath := filepath.Join(filepath.Dir(oldPath), "successor.md")
+	if err := os.WriteFile(successorPath, []byte("successor"), 0600); err != nil { t.Fatal(err) }
+	a.Open(successorPath)
+	if a.Current() == oldTab || len(a.Tabs) < 2 { t.Fatal("successor did not become active while old tab stayed open") }
 	a.Message = "successor message stays"
-	a.Tabs = nil // old operation has retired; keep the original App issue sink alive
+	issuesBefore := len(a.Issues)
 	cause := errors.New(strings.Repeat("原始失败原因🙂", 100))
 	diagnostic := assetError(editor.ResourceCleanupFailed, "retired", filepath.Join(t.TempDir(), "完整路径.png"), cause)
 	session := newAssetReportSession(a, oldTab, oldOwner)
 	if !session.retire(diagnostic) || session.retire(diagnostic) || a.Message != "successor message stays" ||
-		len(a.Issues) != 1 || !strings.Contains(a.Issues[0], "cleanup-failed") {
+		len(a.Issues) != issuesBefore+1 || !strings.Contains(a.Issues[len(a.Issues)-1], "cleanup-failed") ||
+		!strings.Contains(a.Issues[len(a.Issues)-1], diagnostic.Path) ||
+		!strings.Contains(a.Issues[len(a.Issues)-1], "DetailTruncated") ||
+		!strings.Contains(a.Issues[len(a.Issues)-1], "DetailOriginalBytes") {
 		t.Fatal("retired operation did not report exactly once to its original live App issue sink")
 	}
-	var retained editor.ResourceError
-	if !errors.As(diagnostic, &retained) || retained.Path == "" || retained.Cause != cause ||
+	var retained *editor.ResourceError
+	if !errors.As(diagnostic, &retained) || retained == nil || retained.Path == "" || retained.Cause != cause ||
 		!retained.DetailTruncated || retained.DetailOriginalBytes != int64(len(cause.Error())) ||
 		retained.DetailSHA256 != sha256.Sum256([]byte(cause.Error())) {
 		t.Fatal("bounded diagnostic lost the original cause identity or full path")
--- /dev/null	2026-11-30 08:38:19.960613774 +0800
+++ native/modules/markdownview/source_mutation_readiness.go	2026-11-30 08:34:40.844659979 +0800
@@ -0,0 +1,18 @@
+package markdownview
+
+import "levnote.local/native/ui/editor"
+
+// SourceMutationReadinessError is a UI-thread-only, repeatable observation.
+// An open independent editor is a draft even when clean or outside a table.
+// A nil answer says only that no independent draft is open; it grants no write.
+func (v *View) SourceMutationReadinessError() error {
+	if v != nil && v.draft != nil {
+		return &editor.ResourceError{
+			Schema: editor.ResourceDiagnosticSchema,
+			Code: editor.ResourceDraftNotReady,
+			Stage: "source-mutation-readiness",
+			Policy: editor.ResourcePolicyID,
+		}
+	}
+	return nil
+}
--- /dev/null	2026-11-30 08:38:19.960613774 +0800
+++ native/modules/markdownview/image_reference_controlled.go	2026-11-30 08:34:49.953659908 +0800
@@ -0,0 +1,9 @@
+package markdownview
+
+import "levnote.local/native/ui/editor"
+
+// BeginImageReferenceResource exposes only the existing read gate. The caller
+// still owns write authorization, cancellation after delivery and every result.
+func (v *View) BeginImageReferenceResource(request editor.ResourceRequest, present func(*editor.ResourceResult), disclose func(error)) (func(), error) {
+	return v.beginImageReferenceResource(request, present, disclose)
+}

## 未运行与交付位置

没有启动 Go、gofmt、test、vet、build 或 worker；没有产品运行验证、身份登记、Go 槽占用、生产 `BeginResource` 接入、批次④、A10、Git 提交/推送或片级接受。O11–O26 全部保持 `NOT_REGISTERED / NOT_RUN`。本轮只做了逐文件读取、散列、静态 diff 和源码/测试写入；`git diff --check` 未报告空白错误，不把它当作 Go 编译或测试证据。

目标 goals 目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 检查为只读，未尝试越权写入；完整报告已保存于项目目录 [`tasks/s428-result.md`](tasks/s428-result.md)，文件名按要求保持 `s428-result.md`，可由有权限的归档方复制到 goals 任务目录。X141 独立静态整体复审仍是下一步；本报告不宣称运行通过或片级接受。
