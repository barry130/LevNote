# S429 · A9 基础片批次③修复交付

日期：2026-11-30。执行者：星驰，S429，续 S428/S428b 写线；A9-SHARED-HOST 单写者席位。预先具名复审者仍为 **X141**，续审编号 **X141f**。

本轮交付状态：修复代码与静态证据已写入，**待 X141f 独立复审**。没有将 X141e 的 FAIL 改记为 PASS，没有开放批次④或作片级接受。

## 1. 开工核对及实际写域

已通读 X141e 全文、第 4 节清单，以及 HANDOFF.md、native/AGENTS.md 的相关约束。goals 中的原报告与项目 `tasks/x141e-result.md` 已逐字节比较一致。开工时五件文件的字节数、完整 SHA-256 与 X141e 表全部一致；前像先保存到 `tasks/s429-evidence/before/`，再开始改动。

工程写域保持五件。本轮实际只修改 `native/app/markdown_image_reference_app_test.go`；`assets.go`、`reference.go`、readiness、bridge 四件逐字节未变。新增场景尚未运行，本轮没有足以要求改实现的运行证据，未为适应断言修改实现。工程文件通过逐文件 patch 编辑；没有 Python/批量工程源码改写。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 不在本次可写根内，当前许可仅项目目录与 `/tmp`，因此按任务允许的回退位置写入本文件 **`tasks/s429-result.md`**。没有尝试越权写 goals，也没有改动原复审报告。

## 2. X141e 第 4 节逐项对照

以下“已补”仅表示断言像已写入；全部产品测试仍为 NOT_RUN。

| 清单 | 本轮落实 | 定位（本次后像的行号） |
|---|---|---|
| 1 · O17/F2 | 在原真实表格单元格草稿中，保留同一个 View，叠加 Doc/Editor 只读、空路径、IsNew。重建当前 source binding/Host，排除旧 Host 失效掩盖优先级；连续三次断言 `ResourceDraftNotReady / source-mutation-readiness`。比较 source snapshot、stamp、version、完整选区/代际、history、dirty、View 和 Changed；所有注入 IO 入口计数为零，预约为零。 | `markdown_image_reference_app_test.go:1104`，O17 原函数内 |
| 2 · O18/F3 | provider 的 policy 由未使用字符串改为独立 lease；每个原 operation 在 provider 端捕获该 policy lease，`current` 同时检查 lease 身份、发行状态和当前 policy 值。operation/target/mount/input/policy 五轴分别旋转两次；标量状态相同仍拒绝旧请求。补全轴覆盖缺席、policy lease 缺席和 issue/current/watch/retire 回调缺席。正例穿过同一真实 View 请求、结果、发布、单 Patch 和原挂载 Changed。 | `:1289`，O18 子场景；helper 位于该文件前半部 |
| 3 · O22/O23/F3 | 使用 `beginReference` 实际返回的 cancel handle；结果在取消前取得真实 App 子预约，取消后经保存的真实 View completion 交付。覆盖同指针重复、同请求不同结果、最后 holder 释放时重入 B、A 重复结果与 B 的预约/active operation/cancel/message/Issues 隔离。截止时间改为 fixture 可控字段，并以真实 progress → poll → readiness → permission 路径检查截止前 1ns 与恰到截止；超时后仍调用真实 completion。退休后的 publication/Patch/Changed 和磁盘效果均有零效果断言。 | `:1608` O22；`:1685` O23 |
| 4 · F3 余项 | 添加 payload 长度 `16 MiB - 1`、`16 MiB`、`16 MiB + 1`：前两者可进入真实 View/Provider admission，后者在预约/Provider/IO 前以 compressed-limit 拒绝并核对 Observed/Limit/Unit。另在真实结果读完、stage 验证后、发布授权复核前撤销 policy，断言 create=1、link=0、零 Patch/Changed、结果与预约完整释放。 | O18 的 `joint-payload-16MiB…`、`joint-read-finished-policy-revoked-before-publication` |
| 5 · O14/F4 | 删除 retainedBytes 必等于 64 KiB 的错误 oracle。每轮按 retained record 的实际 JSON 长度累计核对，检查不超过预算；16 条数额上限满后，在新建文件前拒绝。加入 destination-stat、remove-stage、两者组合三条故障路径；对账 publication.Retained、全部 retained record 路径、目录实际文件、逐文件大小与 ledger.Disk；检查 Memory/Compressed、activeRecords、reservedRecordBytes 和格式父账本均已结清。 | `:861` O14；`a9AssertDisk` helper |
| 6 · F5 | 将 `publish-unknown`、`publish-receipt-error` 真正接入 O14 的测试执行分支，而不再只定义 helper mode。覆盖下表五条场景，观察真实 link 及其当时字节，核对四种阶段事实、主因/次因、ResourceError 的 Code/Stage/Cause 及 `errors.Is/As` 透传。**本次遵守禁跑纪律，没有实际运行这些 Go 场景。** | O14 的两层 mode/cleanup 子场景 |
| 7 · 身份修正 | 删除两个额外顶层 TestA9 身份。原联合交付正例、授权退休和 coverage 拒绝场景并入 O18；取消/截止及后继隔离并入 O22/O23。顶层 TestA9 名单和顺序恢复为 S421b 的原 16 个，无新顶层身份。 | `static-checks.json` 的 topLevelIdentities |

### O17 的同 View 约束

叠加失败前先保留 `draftOwner := draftTab.View`；叠加后没有 Frame、Flush、Unmark 或重建 Adapter/View。使用新捕获的真实 Host 来检查当前 source 输入合法性，再触发 captureAssetTarget；三次返回均要求草稿错误，不能由 readonly、unsaved 或旧挂载错误代替。原单独的普通块、fenced、只读、未保存、IME 场景保留。

### O18 的真实授权与正例链

受保护的 ResourceIdentity 契约没有新增字段。policy lease 在受控 provider 的原 operation 记录里捕获，`current` 通过原请求 Operation 查回，检查 `run.policy == p.policy`、已发行且未退休，以及 policyValue 当前允许。policyValue 从 approved → revoked → approved 的标量恢复不会恢复旧 lease；其他轴同样不能用相同快照复活。

coverage 从一个总布尔值细分为 operation/target/mount/input/policy 五轴，每轴缺席均拒绝。issue/current/watch/retire 缺席还分别由实际 App admission 拒绝；要求 unsupported-feature、零 Provider attempt/start、零 IO 和 source/history 不变。

正例检查 provider 保存的 request 与 App active operation 的 identity 相同；result identity 相同、worker 和 result holder 同属该 App lease。preflight/decode/commit 三个阶段必须看到同一个 `ImageReservation` 父对象。真实 link 时 readFinished 必须已真，源文本仍是 before，Changed 尚为零；随后只允许一次版本增加、一个 undo item 和原 binding 的一次事件/observer 通知。收据必须是 published/verified/synced、原 owner/binding/operation、notified；最终只保留已提交文件的实际磁盘费用。

### O22/O23 的取消、截止与后继隔离

原 O23 在取消之后才请求 `run.result` 的顺序已修正：取消后的父 root 不再接收新的子预约，故本轮先取得真实 owned artifact，再取消，再让迟到 completion 释放它。没有手动改 App stopped/holders 状态，也没有用直接调用 `result.Release` 代替 View delivery。

取消后，真实 worker 未停时及 worker 已停但最后 result 未交付时，B 都不能占用 A 的预算。实际 stop callback 和最后 completion 释放 A 后，B 才能 admission。测试用预算收紧到 A 的实际用量，低于生产 256 MiB 上限，没有放大生产内存上限来制造交叠。

O22 另在 A 最后 holder 的真实 Release 回调中重入启动 B；回调返回前 B 已持有自己的 parent。之后重复 A 的 cancel/原 completion，不得变动 B 的 active operation、费用、cancel 计数、Message、Issues 或 source/Patch/Changed。最后 B 经自己的真实 completion 成功提交，证明原交付通路仍可用。

截止场景使用受控时钟：`deadline - 1ns` 不触发，`deadline` 恰好触发 timeout/deadline 并保留 `context.DeadlineExceeded`；随后再调用实际 cancel handle 不能覆盖首因。worker/result 的真实持有费用在逻辑超时后仍保留，直到 stop 和迟到 completion 到达。该证据是函数级受控时钟与生命周期 seam，不是系统定时器、进程强杀、物理 IO 中止或实机运行证据。

### O14/F5 的阶段事实矩阵

| 注入场景 | 实际 link | Publication / Published | Verification | Durability | Cleanup | 结算后实际保留路径 |
|---|---:|---|---|---|---|---|
| destination-stat | 0 | not-published / false | not-run | not-run | removed | 无 |
| remove-stage（正常发布回执） | 1 | published / true | not-run | unconfirmed | retained | stage |
| destination-stat + remove-stage | 0 | not-published / false | not-run | not-run | failed | stage |
| publish-unknown / clean | 1 | unknown / false | not-run | not-run | unknown | final |
| publish-unknown / stage-failure | 1 | unknown / false | not-run | not-run | unknown | stage + final |
| publish-receipt-error / clean | 1 | published / true | not-run | unconfirmed | removed | 无 |
| publish-receipt-error / stage-failure | 1 | published / true | not-run | unconfirmed | retained | stage |
| publish-receipt-error / final-failure | 1 | published / true | not-run | unconfirmed | retained | final |

该表描述写入的预期断言，并非运行结果。unknown 的 Published=false 是“没有 known publication receipt”，不能解释成磁盘未发布：afterLink 观察实际链接，unknown 场景结算后还读回真实 final bytes。unknown 分支没有 stable final owner，故没有编造一个可定向清理 final 的反例场景。

publish-unknown 主错误要求 publish-failed / publish-receipt；已知回执错误要求 publish-failed / publish。两类分别保留原 publish sentinel；与 cleanup 组合时，主 Code/Stage 不被 secondary 替换，secondary 为可识别的原 `*fs.PathError`，`errors.Is` 同时找到两个原错误及 fs.ErrPermission，`errors.As` 找到原 PathError 指针，ResourceError.Cause 内的链也必须保留。收据和 ResourceError 的 publication/verification/durability/cleanup 逐项相等，TextCommitted 必须为 false。

## 3. 五件写域前后像

前像为本轮开工的 X141e 后像；后像为 S429 最终源码。完整数字来自落盘文件 read-back。

| 文件 | 前 bytes | 前 SHA-256 | 后 bytes | 后 SHA-256 | 本轮变化 |
|---|---:|---|---:|---|---|
| native/app/assets.go | 56152 | dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c | 56152 | dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c | 无 |
| native/app/reference.go | 11656 | 369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519 | 11656 | 369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519 | 无 |
| native/app/markdown_image_reference_app_test.go | 78587 | 68a7573c7ed9538ac03c043d4ccfe8bff4d11128ea0d3eb244b5403f1f7eb264 | 106256 | bd3094c0cbd0307413590aa46c48f89adb08e01210054c7dc90dccab59e7655e | helper 与 O14/O17/O18/O22/O23；删除两个额外顶层身份 |
| native/modules/markdownview/source_mutation_readiness.go | 596 | e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586 | 596 | e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586 | 无 |
| native/modules/markdownview/image_reference_controlled.go | 444 | 42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5 | 444 | 42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5 | 无 |

R51 readiness 仍只观察 v.draft；R52 bridge 仍只有一行原方法转发。生产 Host.BeginResource 保持 nil；受控 provider 仅在测试的真实 Adapter.Create 之前注入。没有 Host 新字段、生产资源 provider、替代 Changed 链或写域外实现修改。

## 4. 批次①②保护后像

以下五件只读核验，均与 S428/X141e 保护后像一致：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| native/ui/editor/contract.go | 13981 | ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914 |
| native/formats/markdown/image.go | 31147 | 0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c |
| native/formats/markdown/image_test.go | 34735 | eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83 |
| native/modules/markdownview/image_reference.go | 6112 | 9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33 |
| native/modules/markdownview/image_reference_test.go | 42132 | 5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b |

## 5. 身份与保留断言

静态名单提取结果：S429 前像 18 个、S421b 原像 16 个、S429 后像 16 个；后像名单与顺序均和 S421b 完全相同。移除的额外顶层函数为 `TestA9AssetJointViewDeliveryPublishesThroughOriginalMount`、`TestA9AssetJointAuthorityRetirementStopsTheSameOperation`；对应场景已迁入既有函数，不是删掉场景以减少身份。

O11/O13/O16/O20/O25 的完整函数文本分别与本轮前像、S421b 前像逐字比较一致；函数文本摘要见 `static-checks.json`。O12/O15/O19/O21/O24/O26 的函数体本轮也未修改；X141e 已给出的 F1/F6 PASS 依据没有变更。

没有注册身份。O11–O26 每项都保持 **NOT_REGISTERED / NOT_RUN**；此处清单是状态报告，不是身份注册表。

## 6. 静态检查、证据与未运行声明

本轮仅进行文件读取、复制前像、字节数/SHA-256、文本比较、Node 静态文本核对和 unified diff。非 Go 的词法扫描仅核对字符串/注释与括号配对，不等同于 Go parser、编译、vet 或语义正确性验证。`git diff --check -- native/app/markdown_image_reference_app_test.go` exit 0、输出为空，仅证明无该工具可识别的空白错误。

证据：

- `tasks/s429-evidence/before/`：本轮五件开工前像。
- `tasks/s429-evidence/before-manifest.json`：前像字节数和完整摘要。
- `tasks/s429-evidence/after-manifest.json`：最终源码字节数、完整摘要和 changed 标记。
- `tasks/s429-evidence/static-checks.json`：保护后像、原 16 身份、保留函数摘要、行号和 NOT_REGISTERED / NOT_RUN 逐项状态。
- `tasks/s429-evidence/full.diff`：五件写域相对本轮前像的完整 diff；四件无差异，测试文件 diff 完整收录在本文末尾。
- `tasks/s429-evidence/from-s421b.diff`：便于 X141f 整体再审的累计五件 diff；新增 readiness/bridge 按 S421b ABSENT → 当前后像表示，未把旧工程变化说成本轮增量。

**未启动 Go、gofmt、test、vet、build 或 worker；未运行任何产品测试；未占用 Go 执行槽；未做身份登记、生产接入、批次④/A10、提交或推送。** 所有新增场景均未验证编译或运行，不据静态检查宣称测试通过。仓库原有其他修改保持原样；本报告只归因上述单个测试文件的 S429 差异。

## 7. 完整本轮 diff

本节由最终工程文件与已核验前像直接生成；没有省略 diff hunk。assets.go、reference.go、readiness、bridge 四件 diff 为 0 行。

```diff
--- a/native/app/markdown_image_reference_app_test.go
+++ b/native/app/markdown_image_reference_app_test.go
@@ -225,8 +225,10 @@
 
 type a9AssetFaults struct {
 	mode string
-	saltCalls, mkdirCalls, createCalls, readCalls, fileSyncCalls, dirSyncCalls int
+	clockCalls, saltCalls, mkdirCalls, createCalls, readCalls, fileSyncCalls, dirSyncCalls, statCalls, removeCalls, claimCalls int
 	beforeClaim, beforePublish, beforeRemove func(string)
+	afterLink func(string)
+	publishFailure, statFailure, removeStageFailure, removePublishedFailure error
 	linkCalls int
 }
 
@@ -259,6 +261,7 @@
 	fixed := time.Date(2026, time.November, 26, 0, 0, 0, 0, time.UTC)
 	ops := assetIO{
 		now: func() (time.Time, error) {
+			fault.clockCalls++
 			if fault.mode == "clock" { return time.Time{}, errors.New("injected clock failure") }
 			return fixed, nil
 		},
@@ -273,7 +276,14 @@
 			fault.mkdirCalls++
 			return os.MkdirAll(path, mode)
 		},
-		lstat: os.Lstat,
+		lstat: func(path string) (os.FileInfo, error) {
+			fault.statCalls++
+			if fault.mode == "destination-stat" && strings.HasSuffix(path, ".png") {
+				if fault.statFailure != nil { return nil, fault.statFailure }
+				return nil, errors.New("injected destination stat failure")
+			}
+			return os.Lstat(path)
+		},
 		createTmp: func(directory string) (assetFile, error) {
 			fault.createCalls++
 			file, err := os.CreateTemp(directory, ".levnote-a9-stage-")
@@ -288,8 +298,15 @@
 			return os.ReadFile(path)
 		},
 		remove: func(path string) error {
-			if fault.mode == "remove-stage" && strings.Contains(filepath.Base(path), ".levnote-a9-stage-") { return errors.New("injected staging cleanup failure") }
-			if (fault.mode == "remove-published" || fault.mode == "read-published-remove") && strings.HasSuffix(path, ".png") { return errors.New("injected owned-file cleanup failure") }
+			fault.removeCalls++
+			if (fault.mode == "remove-stage" || fault.removeStageFailure != nil) && strings.Contains(filepath.Base(path), ".levnote-a9-stage-") {
+				if fault.removeStageFailure != nil { return fault.removeStageFailure }
+				return errors.New("injected staging cleanup failure")
+			}
+			if (fault.mode == "remove-published" || fault.mode == "read-published-remove" || fault.removePublishedFailure != nil) && strings.HasSuffix(path, ".png") {
+				if fault.removePublishedFailure != nil { return fault.removePublishedFailure }
+				return errors.New("injected owned-file cleanup failure")
+			}
 			return os.Remove(path)
 		},
 		syncDir: func(directory string) error {
@@ -309,6 +326,7 @@
 	// identities against inode reuse. This is controlled-seam evidence, not a
 	// Windows/external-process race guarantee or a production IO implementation.
 	ops.claim = func(path string, id os.FileInfo, directory string, dirID os.FileInfo) (*assetOwnedFile, error) {
+		fault.claimCalls++
 		if fault.beforeClaim != nil { fault.beforeClaim(path) }
 		file, err := os.Open(path)
 		if err != nil { return nil, err }
@@ -357,14 +375,20 @@
 			if fault.beforePublish != nil { fault.beforePublish(destination) }
 			if authorized == nil || !authorized() || !current() { return evidence, errAssetMutationStale }
 			if err := ops.link(path, destination); err != nil { return evidence, err }
+			if fault.afterLink != nil { fault.afterLink(destination) }
 			if fault.mode == "publish-unknown" {
 				evidence.Publication = "unknown"
+				if fault.publishFailure != nil { return evidence, fault.publishFailure }
 				return evidence, errors.New("publication occurred but its receipt is unavailable")
 			}
 			evidence.Publication = "published"
 			owner, err := ops.claim(destination, pinned, directory, parent)
 			evidence.Owner = owner
-			if fault.mode == "publish-receipt-error" { err = errors.Join(err, errors.New("known publication receipt failure")) }
+			if fault.mode == "publish-receipt-error" {
+				failure := fault.publishFailure
+				if failure == nil { failure = errors.New("known publication receipt failure") }
+				err = errors.Join(err, failure)
+			}
 			return evidence, err
 		}
 		return capability, nil
@@ -411,12 +435,14 @@
 type a9JointRun struct {
 	provider *a9JointProvider
 	request editor.ResourceRequest
+	operation, policy *editor.ResourceLease // captured provider-side lifecycle leases
 	start func() error
 	stopped, progress func()
 	retain func(assetCharge) (func(), error)
 	complete func(*editor.ResourceResult, error)
 	workStopped, readFinished, canceled bool
 	cancels, releases int
+	completions int
 }
 
 type a9JointProvider struct {
@@ -424,9 +450,9 @@
 	tab *Tab
 	host editor.Host
 	owner editor.View
-	coverage bool
-	policy string
-	target, mount, input *editor.ResourceLease
+	coverage map[string]bool
+	policyValue string
+	target, mount, input, policy *editor.ResourceLease
 	issued map[*editor.ResourceLease]bool
 	operations map[*editor.ResourceLease]*a9JointRun
 	runs []*a9JointRun
@@ -441,14 +467,28 @@
 	return lease
 }
 
+func (p *a9JointProvider) coversLifecycle() bool {
+	for _, axis := range []string{"operation", "target", "mount", "input", "policy"} {
+		if !p.coverage[axis] { return false }
+	}
+	return true
+}
+
 func (p *a9JointProvider) rotate(axis string) {
 	switch axis {
 	case "operation":
-		for lease := range p.operations { p.issued[lease] = false }
+		for lease, run := range p.operations {
+			p.issued[lease] = false
+			run.operation = p.issueLease()
+		}
 	case "mount":
 		p.issued[p.mount] = false; p.mount = p.issueLease()
 	case "input":
 		p.issued[p.input] = false; p.input = p.issueLease()
+	case "policy":
+		p.policyValue = "revoked"
+		p.issued[p.policy] = false; p.policy = p.issueLease()
+		p.policyValue = "approved" // scalar ABA does not restore the old lease
 	default:
 		p.issued[p.target] = false; p.target = p.issueLease()
 	}
@@ -456,9 +496,11 @@
 
 func (p *a9JointProvider) current(owner editor.View, request editor.ResourceRequest) error {
 	id := request.Identity()
-	if !p.coverage { return assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
+	if !p.coversLifecycle() { return assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
+	run := p.operations[id.Operation]
 	if owner != p.owner || p.tab.View != owner || !p.issued[id.Operation] || !p.issued[id.TargetLease] ||
-		!p.issued[id.InputLease] || !p.issued[id.MountLease] || id.TargetLease != p.target || id.InputLease != p.input || id.MountLease != p.mount {
+		!p.issued[id.InputLease] || !p.issued[id.MountLease] || id.TargetLease != p.target || id.InputLease != p.input || id.MountLease != p.mount ||
+		run == nil || run.operation != id.Operation || run.policy != p.policy || !p.issued[run.policy] || p.policyValue != "approved" {
 		return assetError(editor.ResourceStaleOwner, "controlled-authority", id.Path, nil)
 	}
 	return nil
@@ -467,7 +509,7 @@
 func (p *a9JointProvider) authority() *assetResourceAuthority {
 	return &assetResourceAuthority{
 		issue: func(id editor.ResourceIdentity, source, payload, mime string, selections text.SelectionSet) (editor.ResourceRequest, error) {
-			if !p.coverage { return editor.ResourceRequest{}, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
+			if !p.coversLifecycle() || !p.issued[p.policy] || p.policyValue != "approved" { return editor.ResourceRequest{}, assetError(editor.ResourceUnsupportedFeature, "lifecycle-coverage", id.Path, nil) }
 			target, err := captureAssetTarget(p.a, p.tab, p.owner, p.host)
 			if err != nil { return editor.ResourceRequest{}, err }
 			if id.Buffer != target.buffer || id.Stamp != target.stamp || id.Version != target.version || id.SelectionGeneration != target.selectionGeneration ||
@@ -479,7 +521,7 @@
 			id.Operation, id.TargetLease, id.InputLease, id.MountLease = p.issueLease(), p.target, p.input, p.mount
 			request := editor.NewResourceRequest(id, source, payload, mime, selections)
 			if p.operations == nil { p.operations = make(map[*editor.ResourceLease]*a9JointRun) }
-			p.operations[id.Operation] = &a9JointRun{provider: p, request: request}
+			p.operations[id.Operation] = &a9JointRun{provider: p, request: request, operation: id.Operation, policy: p.policy}
 			return request, nil
 		},
 		current: p.current,
@@ -538,6 +580,7 @@
 	run.readFinished = true // present runs strictly after read completion
 	run.progress()
 	if err == nil { err = run.provider.current(run.provider.owner, run.request) }
+	run.completions++
 	run.complete(result, err) // only the original View callback, never present
 }
 
@@ -552,6 +595,7 @@
 	changes *int
 	path string
 	now time.Time
+	deadline time.Time
 }
 
 func a9NewJointFixture(t *testing.T) *a9JointFixture {
@@ -567,8 +611,11 @@
 	seal, valid := captureEditorTerminalSeal(tab.Editor)
 	host, attach := a.editorHostForMount(tab, func() { *changes++ }, seal, valid)
 	if !valid || host.BeginResource != nil { t.Fatal("production host unexpectedly has a resource provider") }
-	provider := &a9JointProvider{a: a, tab: tab, coverage: true, policy: "approved"}
+	provider := &a9JointProvider{a: a, tab: tab, policyValue: "approved", coverage: map[string]bool{
+		"operation": true, "target": true, "mount": true, "input": true, "policy": true,
+	}}
 	provider.target, provider.mount, provider.input = provider.issueLease(), provider.issueLease(), provider.issueLease()
+	provider.policy = provider.issueLease()
 	host.BeginResource = provider.begin // exclusively BEFORE the actual Create
 	tab.View = tab.Adapter.Create(host)
 	if _, ok := tab.View.(*markdownview.View); !ok || !attach(tab.View) { t.Fatal("controlled real Markdown mount did not attach") }
@@ -579,7 +626,8 @@
 	f := &a9JointFixture{a: a, tab: tab, tester: tester, host: host, provider: provider, changes: changes, path: path,
 		fault: &a9AssetFaults{}, now: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)}
 	ops := a9AssetIO(filepath.Dir(path), f.fault)
-	ops.now = func() (time.Time, error) { return f.now, nil }
+	f.deadline = f.now.Add(time.Minute)
+	ops.now = func() (time.Time, error) { f.fault.clockCalls++; return f.now, nil }
 	f.coordinator = newAssetCoordinator(ops, &assetLedger{})
 	t.Cleanup(func() {
 		for _, run := range provider.runs { run.stopWork() }
@@ -596,8 +644,13 @@
 
 func (f *a9JointFixture) tryBegin(t *testing.T, done func(assetCommitReceipt, error)) (func(), *a9JointRun, error) {
 	t.Helper()
+	return f.tryPayload(t, string(a9AssetPNG(t)), f.provider.authority(), done)
+}
+
+func (f *a9JointFixture) tryPayload(t *testing.T, payload string, authority *assetResourceAuthority, done func(assetCommitReceipt, error)) (func(), *a9JointRun, error) {
+	t.Helper()
 	target := a9AssetTargetFor(t, f.a, f.tab, f.host)
-	cancel, err := f.coordinator.beginReference(target, string(a9AssetPNG(t)), "image/png", f.now.Add(time.Minute), f.provider.authority(), done)
+	cancel, err := f.coordinator.beginReference(target, payload, "image/png", f.deadline, authority, done)
 	if err != nil { return nil, nil, err }
 	return cancel, f.provider.runs[len(f.provider.runs)-1], nil
 }
@@ -605,15 +658,32 @@
 func a9AssertDisk(t *testing.T, publication assetPublication, ledger *assetLedger) {
 	t.Helper()
 	var actual int64
+	paths := make(map[string]bool)
 	for _, record := range ledger.retained {
 		for _, objectPath := range strings.Split(record.Path, "\n") {
 			if objectPath == "" { continue }
+			if paths[objectPath] { t.Fatalf("retained path counted twice: %s", objectPath) }
+			paths[objectPath] = true
 			info, err := os.Stat(objectPath)
 			if err != nil { t.Fatalf("retained object is not on disk: %q (%v)", objectPath, err) }
 			actual += info.Size()
 		}
 	}
 	if actual != ledger.used.Disk { t.Fatalf("actual disk=%d ledger=%d objects=%+v", actual, ledger.used.Disk, publication.Retained) }
+	entries, err := os.ReadDir(publication.Directory)
+	if err != nil && !errors.Is(err, fs.ErrNotExist) { t.Fatal(err) }
+	if len(entries) != len(paths) { t.Fatalf("unaccounted on-disk objects: entries=%v retained=%v", entries, paths) }
+	for _, entry := range entries {
+		if !paths[filepath.Join(publication.Directory, entry.Name())] { t.Fatalf("unrecorded disk path: %s", entry.Name()) }
+	}
+	for _, object := range publication.Retained {
+		info, err := os.Stat(object.Path)
+		if !paths[object.Path] || err != nil || info.Size() != object.Bytes { t.Fatalf("publication/record/disk path or size disagrees: %+v %v", object, err) }
+	}
+	if ledger.used.Memory != 0 || ledger.used.Compressed != 0 || ledger.activeRecords != 0 || ledger.reservedRecordBytes != 0 ||
+		ledger.format != nil && ledger.format.Used() != (markdown.ImageCharge{}) {
+		t.Fatalf("settled worker/result/diagnostic reservations leaked: %+v", ledger)
+	}
 	var exactBytes int
 	for _, record := range ledger.retained {
 		raw, err := json.Marshal(record)
@@ -622,6 +692,28 @@
 	if exactBytes != ledger.retainedBytes || exactBytes > assetRecordBytesLimit { t.Fatal("diagnostic bytes are not the exact retained representation", exactBytes, ledger.retainedBytes) }
 }
 
+func a9AssertNoAssetIO(t *testing.T, fault *a9AssetFaults) {
+	t.Helper()
+	if fault.clockCalls != 0 || fault.saltCalls != 0 || fault.mkdirCalls != 0 || fault.createCalls != 0 || fault.readCalls != 0 ||
+		fault.fileSyncCalls != 0 || fault.dirSyncCalls != 0 || fault.statCalls != 0 || fault.removeCalls != 0 || fault.claimCalls != 0 || fault.linkCalls != 0 {
+		t.Fatalf("refused admission touched asset IO: %+v", fault)
+	}
+}
+
+func a9AssertJointUnpatched(t *testing.T, f *a9JointFixture, run *a9JointRun) {
+	t.Helper()
+	id, buffer := run.request.Identity(), f.tab.Doc.Buffer
+	if buffer.String() != run.request.Source() || buffer.ChangeStamp() != id.Stamp || buffer.Version() != id.Version ||
+		buffer.SelectionGeneration() != id.SelectionGeneration || !equalAssetSelections(buffer.SelectionSet(), run.request.Selections()) ||
+		buffer.History().UndoDepth != 0 || buffer.History().RedoDepth != 0 || f.tab.Doc.Dirty() || *f.changes != 0 ||
+		f.fault.linkCalls != 0 || f.coordinator.ledger.used.Disk != 0 {
+		t.Fatalf("retired joint request published/Patched/notified: id=%+v ledger=%+v fault=%+v", id, f.coordinator.ledger, f.fault)
+	}
+	directory := strings.TrimSuffix(f.path, filepath.Ext(f.path)) + ".assets"
+	entries, err := os.ReadDir(directory)
+	if err != nil && !errors.Is(err, fs.ErrNotExist) || len(entries) != 0 { t.Fatalf("retired request retained disk paths: %v %v", entries, err) }
+}
+
 func TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors(t *testing.T) {
 	for _, mode := range []string{"clock", "salt", "read-first", "short-write", "close", "file-sync", "directory-sync", "identity"} {
 		a, tab, _, host, changes, path := a9AssetAppFixture(t, false)
@@ -778,8 +870,8 @@
 		a9AssertDisk(t, publication, ledger)
 		fault.readCalls = 0
 	}
-	if *changes != 0 || len(ledger.retained) != assetRecordLimit || ledger.retainedBytes != assetRecordBytesLimit {
-		t.Fatalf("orphan records did not reserve exact bounded capacity: records=%d bytes=%d", len(ledger.retained), ledger.retainedBytes)
+	if *changes != 0 || len(ledger.retained) != assetRecordLimit || ledger.retainedBytes <= 0 || ledger.retainedBytes > assetRecordBytesLimit {
+		t.Fatalf("orphan records exceeded actual JSON capacity: records=%d bytes=%d", len(ledger.retained), ledger.retainedBytes)
 	}
 	last := ledger.retained[len(ledger.retained)-1]
 	if last.Path == "" || !filepath.IsAbs(last.Path) || !last.DetailTruncated || last.DetailOriginalBytes <= assetDetailLimit ||
@@ -789,6 +881,103 @@
 	creates := fault.createCalls
 	_, err := coordinator.publish(func() bool { return host.SourceMutationError(tab.View) == nil }, path, "image/png", a9AssetPNG(t))
 	if err == nil || fault.createCalls != creates { t.Fatal("full diagnostic table did not refuse before filesystem creation", err) }
+
+	for _, mode := range []string{"destination-stat", "remove-stage", "destination-stat-and-remove-stage"} {
+		t.Run(mode, func(t *testing.T) {
+			_, failureTab, _, failureHost, failureChanges, failurePath := a9AssetAppFixture(t, false)
+			failure := &a9AssetFaults{mode: mode}
+			statCause := &fs.PathError{Op: "lstat", Path: failurePath + ".assets/destination.png", Err: fs.ErrPermission}
+			cleanupCause := errors.New("controlled staging cleanup failure")
+			if strings.Contains(mode, "destination-stat") { failure.mode, failure.statFailure = "destination-stat", statCause }
+			if strings.Contains(mode, "remove-stage") { failure.removeStageFailure = cleanupCause }
+			failureLedger := &assetLedger{}
+			c := newAssetCoordinator(a9AssetIO(filepath.Dir(failurePath), failure), failureLedger)
+			before := failureTab.Doc.Buffer.Snapshot()
+			p, err := c.publish(func() bool { return failureHost.SourceMutationError(failureTab.View) == nil }, failurePath, "image/png", a9AssetPNG(t))
+			var resource *editor.ResourceError
+			if err == nil || !errors.As(err, &resource) || !failureTab.Doc.Buffer.EqualSnapshot(before) || *failureChanges != 0 {
+				t.Fatalf("failure crossed text boundary or lost diagnostics: %+v %v", p, err)
+			}
+			if strings.Contains(mode, "destination-stat") {
+				var pathError *fs.PathError
+				if p.Published || p.State != "not-published" || failure.linkCalls != 0 || resource.Code != editor.ResourceIOFailed ||
+					resource.Stage != "destination-stat" || !errors.Is(err, statCause) || !errors.Is(err, fs.ErrPermission) || !errors.As(err, &pathError) || pathError != statCause {
+					t.Fatalf("destination stat primary was retried/published/replaced: %+v %+v %v", failure, p, err)
+				}
+			} else if !p.Published || p.State != "published" || failure.linkCalls != 1 || resource.Code != editor.ResourcePublishFailed || resource.Stage != "publish" {
+				t.Fatalf("stage cleanup failure lost the known publication: %+v %v", p, err)
+			}
+			retained := strings.Contains(mode, "remove-stage")
+			if p.Orphan != retained || retained && (len(p.Retained) != 1 || !strings.Contains(filepath.Base(p.Retained[0].Path), ".levnote-a9-stage-") ||
+				p.Retained[0].Bytes != int64(len(a9AssetPNG(t))) || !errors.Is(err, cleanupCause)) {
+				t.Fatalf("staging cleanup/actual object facts disagree: %+v %v", p, err)
+			}
+			wantCleanup, wantDurability := "removed", "not-run"
+			if retained { wantCleanup = "failed" }
+			if p.Published { wantCleanup, wantDurability = "retained", "unconfirmed" }
+			if p.Cleanup != wantCleanup || p.Durability != wantDurability || p.Verification != "not-run" || !retained && len(p.Retained) != 0 ||
+				resource.Publication != p.State || resource.Verification != p.Verification || resource.Durability != p.Durability || resource.Cleanup != p.Cleanup {
+				t.Fatalf("failure/cleanup stage facts disagree: %+v %+v", p, resource)
+			}
+			if failure.saltCalls != 1 || failure.createCalls != 1 { t.Fatal("non-collision failure retried a candidate", failure) }
+			a9AssertDisk(t, p, failureLedger)
+		})
+	}
+
+	// Publication evidence and an error are independent. The actual link is
+	// observed before receipt loss, and primary/secondary errors keep identity.
+	for _, mode := range []string{"publish-unknown", "publish-receipt-error"} {
+		for _, cleanup := range []string{"clean", "stage-failure", "final-failure"} {
+			if mode == "publish-unknown" && cleanup == "final-failure" { continue } // no final owner receipt exists
+			t.Run(mode+"/"+cleanup, func(t *testing.T) {
+				_, receiptTab, _, receiptHost, receiptChanges, receiptPath := a9AssetAppFixture(t, false)
+				primary := errors.New("controlled publication receipt error")
+				secondary := &fs.PathError{Op: "remove", Path: receiptPath + ".assets/retained", Err: fs.ErrPermission}
+				fault := &a9AssetFaults{mode: mode, publishFailure: primary}
+				if cleanup == "stage-failure" { fault.removeStageFailure = secondary }
+				if cleanup == "final-failure" { fault.removePublishedFailure = secondary }
+				linked := ""
+				fault.afterLink = func(path string) {
+					linked = path
+					if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("real publication did not occur before receipt failure", err) }
+				}
+				ledger := &assetLedger{}
+				c := newAssetCoordinator(a9AssetIO(filepath.Dir(receiptPath), fault), ledger)
+				before := receiptTab.Doc.Buffer.Snapshot()
+				p, err := c.publish(func() bool { return receiptHost.SourceMutationError(receiptTab.View) == nil }, receiptPath, "image/png", a9AssetPNG(t))
+				var resource *editor.ResourceError
+				if linked == "" || linked != p.Path || fault.linkCalls != 1 || !errors.As(err, &resource) || resource.Code != editor.ResourcePublishFailed ||
+					!errors.Is(err, primary) || !errors.Is(resource.Cause, primary) || !receiptTab.Doc.Buffer.EqualSnapshot(before) || *receiptChanges != 0 {
+					t.Fatalf("publication/error/text facts disagree: %+v %+v %v", fault, p, err)
+				}
+				wantState, wantStage, wantDurability, wantCleanup := "published", "publish", "unconfirmed", "removed"
+				wantOrphan, wantObjects := cleanup != "clean", 0
+				if wantOrphan { wantCleanup, wantObjects = "retained", 1 }
+				if mode == "publish-unknown" {
+					wantState, wantStage, wantDurability, wantCleanup = "unknown", "publish-receipt", "not-run", "unknown"
+					wantOrphan = true
+					wantObjects++
+					if got, err := os.ReadFile(p.Path); err != nil || !bytes.Equal(got, a9AssetPNG(t)) { t.Fatal("unknown receipt was falsely treated as unpublished/cleanable", err) }
+				}
+				if p.Published != (wantState == "published") || p.State != wantState || p.Verification != "not-run" || p.Durability != wantDurability ||
+					p.Cleanup != wantCleanup || p.Orphan != wantOrphan || len(p.Retained) != wantObjects || resource.Stage != wantStage ||
+					resource.Publication != p.State || resource.Verification != p.Verification || resource.Durability != p.Durability || resource.Cleanup != p.Cleanup || resource.TextCommitted {
+					t.Fatalf("stage facts were inferred from error alone: publication=%+v diagnostic=%+v", p, resource)
+				}
+				var pathError *fs.PathError
+				if cleanup != "clean" {
+					if !errors.Is(err, secondary) || !errors.Is(err, fs.ErrPermission) || !errors.As(err, &pathError) || pathError != secondary ||
+						!errors.Is(resource.Cause, secondary) || resource.Code != editor.ResourcePublishFailed || resource.Stage != wantStage {
+						t.Fatal("cleanup secondary replaced the publication primary or broke Is/As", err)
+					}
+				} else if errors.As(err, &pathError) { t.Fatal("clean publication failure fabricated a cleanup cause", err) }
+				for _, object := range p.Retained {
+					if !filepath.IsAbs(object.Path) || object.Bytes != int64(len(a9AssetPNG(t))) { t.Fatal("retained object is not the actual full path/size", object) }
+				}
+				a9AssertDisk(t, p, ledger)
+			})
+		}
+	}
 }
 
 func TestA9AssetTransactionCommitsOneUndoableReference(t *testing.T) {
@@ -1004,6 +1193,49 @@
 	if draftErr == nil || draftTarget.buffer != nil || draftBuffer.String() != body || draftBuffer.History() != draftHistory {
 		t.Fatal("independent cell draft was not refused without changing source")
 	}
+
+	// Keep this SAME live View and its open cell editor while stacking both
+	// later admission failures. Re-capture the real host/binding after changing
+	// metadata so that a stale-host error cannot hide the draft priority.
+	draftOwner := draftTab.View
+	draftTab.Doc.ReadOnly, draftTab.Editor.ReadOnly = true, true
+	draftTab.Doc.Path, draftTab.Doc.IsNew = "", true
+	draftApp.revokeSourceInput(draftTab)
+	draftApp.bindSourceInput(draftTab)
+	stackedSeal, stackedOK := captureEditorTerminalSeal(draftTab.Editor)
+	stackedChanges := 0
+	stackedHost, stackedAttach := draftApp.editorHostForMount(draftTab, func() { stackedChanges++ }, stackedSeal, stackedOK)
+	if !stackedOK || !stackedAttach(draftOwner) || stackedHost.SourceMutationError(draftOwner) != nil || draftTab.View != draftOwner {
+		t.Fatal("stacked draft lost its real View or current source attachment")
+	}
+	stackedSnapshot := draftBuffer.Snapshot()
+	stackedStamp, stackedVersion := draftBuffer.ChangeStamp(), draftBuffer.Version()
+	stackedSelection, stackedGeneration := draftBuffer.SelectionSet(), draftBuffer.SelectionGeneration()
+	stackedDirty := draftTab.Doc.Dirty()
+	stackedFault := &a9AssetFaults{}
+	stackedCoordinator := newAssetCoordinator(a9AssetIO(root, stackedFault), &assetLedger{})
+	for attempt := 0; attempt < 3; attempt++ {
+		attemptErr := func() error {
+			target, err := captureAssetTarget(draftApp, draftTab, draftOwner, stackedHost)
+			if err != nil { return err }
+			_, err = stackedCoordinator.insertReference(target, a9AssetPNG(t), "image/png")
+			return err
+		}()
+		var resource *editor.ResourceError
+		if !errors.As(attemptErr, &resource) || resource.Code != editor.ResourceDraftNotReady || resource.Stage != "source-mutation-readiness" {
+			t.Fatalf("same-View draft+readonly+unsaved priority changed: %+v %v", resource, attemptErr)
+		}
+	}
+	a9AssertNoAssetIO(t, stackedFault)
+	if !draftBuffer.EqualSnapshot(stackedSnapshot) || draftBuffer.ChangeStamp() != stackedStamp || draftBuffer.Version() != stackedVersion ||
+		!equalAssetSelections(draftBuffer.SelectionSet(), stackedSelection) || draftBuffer.SelectionGeneration() != stackedGeneration ||
+		draftBuffer.History() != draftHistory || draftTab.Doc.Dirty() != stackedDirty || stackedChanges != 0 ||
+		draftTab.View != draftOwner || stackedCoordinator.ledger.used != (assetCharge{}) || stackedCoordinator.ledger.activeRecords != 0 {
+		t.Fatal("stacked draft refusal changed source/Patch/history/selection/Changed/reservations")
+	}
+	if info, ok := draftTester.AccessByRole(ui.RoleTextField, markdownCellBodyEditor); !ok || info.Value != "新草稿" {
+		t.Fatalf("pure stacked admission consumed the independent draft: %+v", info)
+	}
 	_ = path
 
 	// Readiness is independent of the recovery snapshot: a clean ordinary
@@ -1100,6 +1332,147 @@
 			t.Fatalf("%s invalidation crossed the IO or reporting boundary: %v", axis, err)
 		}
 	}
+
+	t.Run("joint-positive-original-mount", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		binding, beforeHistory := f.tab.inputBinding, f.tab.Doc.Buffer.History()
+		event := binding.event
+		var receipt assetCommitReceipt
+		var got error
+		done := 0
+		cancel, run := f.begin(t, func(r assetCommitReceipt, err error) { done++; receipt, got = r, err })
+		op := f.coordinator.active[f.tab]
+		if op == nil || op.request.Identity() != run.request.Identity() || op.target.owner != f.tab.View || run.complete == nil {
+			t.Fatal("provider did not receive the same real View/App request")
+		}
+		parent := op.lease
+		phases := make(map[string]bool)
+		f.coordinator.io.phase = func(phase string, root *markdown.ImageReservation) {
+			if root != parent.root { t.Fatal("joint read/publication/Patch switched parent reservation") }
+			phases[phase] = true
+		}
+		linked := false
+		f.fault.afterLink = func(path string) {
+			linked = true
+			if !run.readFinished || f.tab.Doc.Buffer.String() != run.request.Source() || *f.changes != 0 { t.Fatal("publication did not follow read and precede Patch/Changed") }
+		}
+		result := run.result(t, string(a9AssetPNG(t)))
+		if result.Identity() != run.request.Identity() || parent.holders != 1 || parent.workers != 1 { t.Fatal("result lost request/parent ownership") }
+		run.dispatch(result, nil, true)
+		id := run.request.Identity()
+		if got != nil || done != 1 || !linked || !phases["preflight"] || !phases["decode"] || !phases["commit"] ||
+			!receipt.Publication || !receipt.TextCommitted || receipt.PublicationState != "published" || receipt.Verification != "verified" || receipt.Durability != "synced" ||
+			receipt.Owner != f.tab.View || receipt.Binding != binding || receipt.Operation != parent.id || receipt.Notification != "notified" ||
+			receipt.Before != run.request.Source() || receipt.BeforeStamp != id.Stamp || receipt.BeforeVersion != id.Version || receipt.AfterVersion != id.Version+1 ||
+			receipt.After != f.tab.Doc.Buffer.String() || receipt.HistoryAfter.UndoDepth != beforeHistory.UndoDepth+1 ||
+			*f.changes != 1 || binding.event != event+1 || run.completions != 1 || run.releases != 1 || run.cancels != 0 ||
+			!parent.released || parent.holders != 0 || parent.workers != 0 || f.coordinator.active[f.tab] != nil ||
+			f.coordinator.ledger.used != (assetCharge{Disk: int64(len(a9AssetPNG(t)))}) {
+			t.Fatalf("joint chain did not make exactly one original Patch/Changed: receipt=%+v err=%v parent=%+v", receipt, got, parent)
+		}
+		if gotBytes, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(gotBytes, a9AssetPNG(t)) { t.Fatal("joint publication bytes mismatch", err) }
+		cancel() // completed operation must not cancel a later request or reclaim committed disk
+		if run.cancels != 0 || f.coordinator.ledger.used.Disk != int64(len(a9AssetPNG(t))) { t.Fatal("completed handle revoked committed publication") }
+	})
+
+	for _, axis := range []string{"operation", "target", "mount", "input", "policy"} {
+		t.Run("joint-aba/"+axis, func(t *testing.T) {
+			f := a9NewJointFixture(t)
+			var got error
+			done := 0
+			cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
+			result := run.result(t, string(a9AssetPNG(t)))
+			id, snapshot := run.request.Identity(), f.tab.Doc.Buffer.Snapshot()
+			owner, binding, policyValue := f.tab.View, f.tab.inputBinding, f.provider.policyValue
+			oldOperation, oldTarget, oldMount, oldInput, oldPolicy := run.operation, f.provider.target, f.provider.mount, f.provider.input, f.provider.policy
+			f.provider.rotate(axis)
+			f.provider.rotate(axis) // same visible scalar state, fresh authority after each transition
+			if run.request.Identity() != id || !f.tab.Doc.Buffer.EqualSnapshot(snapshot) || f.tab.View != owner || f.tab.inputBinding != binding || f.provider.policyValue != policyValue ||
+				axis == "operation" && run.operation == oldOperation || axis == "target" && f.provider.target == oldTarget ||
+				axis == "mount" && f.provider.mount == oldMount || axis == "input" && f.provider.input == oldInput || axis == "policy" && f.provider.policy == oldPolicy {
+				t.Fatal("ABA fixture did not restore scalars while rotating the selected authority", axis)
+			}
+			if f.provider.current(owner, run.request) == nil { t.Fatal("retired lease was authorized after scalar ABA", axis) }
+			run.dispatch(result, nil, true)
+			var resource *editor.ResourceError
+			if !errors.As(got, &resource) || resource.Code != editor.ResourceStaleOwner || done != 1 || run.cancels != 1 || run.releases != 1 ||
+				run.completions != 1 || f.fault.createCalls != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
+				t.Fatalf("ABA crossed the actual View completion boundary: axis=%s got=%v run=%+v", axis, got, run)
+			}
+			a9AssertJointUnpatched(t, f, run)
+			cancel()
+		})
+	}
+
+	for _, missing := range []string{"coverage", "coverage-operation", "coverage-target", "coverage-mount", "coverage-input", "coverage-policy", "policy-lease", "issue", "current", "watch", "retire"} {
+		t.Run("joint-missing/"+missing, func(t *testing.T) {
+			f := a9NewJointFixture(t)
+			snapshot, history, version := f.tab.Doc.Buffer.Snapshot(), f.tab.Doc.Buffer.History(), f.tab.Doc.Buffer.Version()
+			authority := f.provider.authority()
+			switch missing {
+			case "coverage": f.provider.coverage = nil
+			case "coverage-operation", "coverage-target", "coverage-mount", "coverage-input", "coverage-policy":
+				f.provider.coverage[strings.TrimPrefix(missing, "coverage-")] = false
+			case "policy-lease": f.provider.issued[f.provider.policy] = false
+			case "issue": authority.issue = nil
+			case "current": authority.current = nil
+			case "watch": authority.watch = nil
+			case "retire": authority.retire = nil
+			}
+			cancel, run, err := f.tryPayload(t, string(a9AssetPNG(t)), authority, nil)
+			var resource *editor.ResourceError
+			if !errors.As(err, &resource) || resource.Code != editor.ResourceUnsupportedFeature || cancel != nil || run != nil ||
+				f.provider.attempts != 0 || f.provider.starts != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 || *f.changes != 0 {
+				t.Fatalf("missing lifecycle capability reached provider or leaked admission: missing=%s err=%v", missing, err)
+			}
+			if !f.tab.Doc.Buffer.EqualSnapshot(snapshot) || f.tab.Doc.Buffer.History() != history || f.tab.Doc.Buffer.Version() != version { t.Fatal("missing capability changed the original source/history") }
+			a9AssertNoAssetIO(t, f.fault)
+		})
+	}
+
+	for _, delta := range []int{-1, 0, 1} {
+		t.Run(fmt.Sprintf("joint-payload-16MiB%+d", delta), func(t *testing.T) {
+			f := a9NewJointFixture(t)
+			payload := strings.Repeat("x", int(markdown.ImageMaxCompressed)+delta)
+			cancel, run, err := f.tryPayload(t, payload, f.provider.authority(), nil)
+			if delta > 0 {
+				var resource *editor.ResourceError
+				if !errors.As(err, &resource) || resource.Code != editor.ResourceCompressedLimit || resource.Stage != "payload" ||
+					resource.Observed != int64(len(payload)) || resource.Limit != 16<<20 || resource.Unit != "bytes" || cancel != nil || run != nil ||
+					f.provider.attempts != 0 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
+					t.Fatalf("16MiB+1 was not refused before reservation/provider: %+v %v", resource, err)
+				}
+				a9AssertNoAssetIO(t, f.fault)
+				return
+			}
+			// Admission only: these opaque bytes are not asserted to be a valid PNG.
+			if err != nil || cancel == nil || run == nil || run.request.Payload() != payload || f.provider.starts != 1 ||
+				f.coordinator.ledger.used.Compressed != int64(len(payload)) { t.Fatal("payload boundary was rejected or undercharged", err) }
+			cancel()
+			run.stopWork()
+			a9AssertJointUnpatched(t, f, run)
+			if f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("boundary admission leaked after real cancel/stop") }
+		})
+	}
+
+	t.Run("joint-read-finished-policy-revoked-before-publication", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		var got error
+		done, seam := 0, 0
+		_, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
+		f.fault.beforePublish = func(string) {
+			seam++
+			if !run.readFinished || !run.workStopped || f.fault.readCalls != 1 || f.fault.linkCalls != 0 { t.Fatal("revocation seam is not after read/stage verification and before publication") }
+			f.provider.rotate("policy")
+		}
+		run.dispatch(run.result(t, string(a9AssetPNG(t))), nil, true)
+		var resource *editor.ResourceError
+		if seam != 1 || done != 1 || !errors.As(got, &resource) || resource.Code != editor.ResourceStaleOwner ||
+			f.fault.createCalls != 1 || run.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 {
+			t.Fatalf("post-read revocation did not refuse the same transaction: got=%v seam=%d run=%+v", got, seam, run)
+		}
+		a9AssertJointUnpatched(t, f, run)
+	})
 }
 
 func TestA9AssetCallbackReentryCannotWriteSuccessor(t *testing.T) {
@@ -1245,95 +1618,158 @@
 		tab.Doc.Buffer.String() != source || *changes != 1 || !receipt.TextCommitted {
 		t.Fatal("duplicate completion created a second Patch, history entry, or Changed")
 	}
-	released := 0
-	result := editor.NewResourceResult(editor.ResourceIdentity{}, "owned", "image/png", nil, func() { released++ })
-	result.Release()
-	result.Release()
-	if released != 1 { t.Fatalf("transferred result release count = %d", released) }
-	lateReleased := 0
-	lateResult := editor.NewResourceResult(editor.ResourceIdentity{}, "late", "image/png", nil, func() { lateReleased++ })
-	lateLease := &assetLedger{}
-	lateReservation, err := lateLease.begin(assetCharge{Memory: 1, Compressed: 1})
-	if err != nil { t.Fatal(err) }
-	lateReservation.cancel() // cancellation retires commit authority, not result ownership
-	lateResult.Release()
-	lateResult.Release() // duplicate late completion only repeats an idempotent release
-	lateReservation.stop(false)
-	if lateReleased != 1 || lateLease.used != (assetCharge{}) || lateLease.activeRecords != 0 {
-		t.Fatal("retired duplicate completion did not release exactly its own transferred result")
-	}
+	t.Run("real-view-success-duplicates", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		done := 0
+		var got error
+		_, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
+		first, duplicate := run.result(t, string(a9AssetPNG(t))), run.result(t, string(a9AssetPNG(t)))
+		run.dispatch(first, nil, true)
+		creates, history, stamp, version, source := f.fault.createCalls, f.tab.Doc.Buffer.History(), f.tab.Doc.Buffer.ChangeStamp(), f.tab.Doc.Buffer.Version(), f.tab.Doc.Buffer.String()
+		event := f.tab.inputBinding.event
+		run.dispatch(first, nil, false) // repeated pointer through the real View callback
+		run.dispatch(duplicate, nil, false) // distinct transferred artifact, same request
+		if got != nil || done != 1 || run.completions != 3 || run.releases != 2 || run.cancels != 0 || *f.changes != 1 ||
+			f.fault.createCalls != creates || f.tab.Doc.Buffer.History() != history || f.tab.Doc.Buffer.ChangeStamp() != stamp || f.tab.Doc.Buffer.Version() != version ||
+			f.tab.Doc.Buffer.String() != source || f.tab.inputBinding.event != event || f.coordinator.ledger.activeRecords != 0 ||
+			f.coordinator.ledger.used != (assetCharge{Disk: int64(len(a9AssetPNG(t)))}) {
+			t.Fatalf("real duplicate completion replayed publication/Patch/Changed or leaked result: err=%v run=%+v", got, run)
+		}
+	})
+
+	t.Run("real-cancel-late-duplicates-and-successor", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		doneA, doneB := 0, 0
+		var gotA, gotB error
+		cancelA, runA := f.begin(t, func(_ assetCommitReceipt, err error) { doneA++; gotA = err })
+		// Actual artifacts must be reserved before the logical cancellation.
+		first, second := runA.result(t, string(a9AssetPNG(t))), runA.result(t, string(a9AssetPNG(t)))
+		cancelA()
+		cancelA()
+		var resource *editor.ResourceError
+		if doneA != 1 || !errors.As(gotA, &resource) || resource.Code != editor.ResourceCanceled || !errors.Is(gotA, context.Canceled) || runA.cancels != 1 {
+			t.Fatalf("actual cancel handle did not retire the original operation once: %v %+v", gotA, runA)
+		}
+		runA.stopWork()
+		runA.dispatch(first, nil, false)
+		if runA.releases != 1 || f.coordinator.ledger.activeRecords != 1 || f.coordinator.ledger.used.Memory == 0 { t.Fatal("first late completion released another retained artifact") }
+		var runB *a9JointRun
+		var cancelB func()
+		// Reenter at the FINAL real holder release: A's App reservation is free,
+		// while A's original View completion has not yet returned.
+		f.provider.releaseHook = func(run *a9JointRun) {
+			if run == runA && run.releases == 2 {
+				cancelB, runB = f.begin(t, func(_ assetCommitReceipt, err error) { doneB++; gotB = err })
+			}
+		}
+		runA.dispatch(second, nil, false)
+		if runB == nil || cancelB == nil { t.Fatal("successor did not start at the real final-release barrier") }
+		parentB, usedB := f.coordinator.active[f.tab], f.coordinator.ledger.used
+		message, issues := "B owns its live message", len(f.a.Issues)
+		f.a.Message = message
+		cancelA()
+		runA.dispatch(first, nil, false)
+		runA.dispatch(second, nil, false)
+		if doneA != 1 || doneB != 0 || runA.releases != 2 || runA.cancels != 1 || runA.completions != 4 || runB.cancels != 0 ||
+			f.coordinator.active[f.tab] != parentB || f.coordinator.ledger.used != usedB || f.coordinator.ledger.activeRecords != 1 ||
+			f.a.Message != message || len(f.a.Issues) != issues || f.fault.createCalls != 0 {
+			t.Fatalf("late A completion changed successor B authority/reservations/reporting: A=%+v B=%+v", runA, runB)
+		}
+		a9AssertJointUnpatched(t, f, runA)
+		runB.dispatch(runB.result(t, string(a9AssetPNG(t))), nil, true)
+		if gotB != nil || doneB != 1 || *f.changes != 1 || runB.releases != 1 || runB.cancels != 0 { t.Fatal("successor B did not retain its own original completion/Changed", gotB) }
+		cancelB()
+	})
 }
 
 func TestA9AssetCanceledRunningWorkRetainsReservation(t *testing.T) {
-	f := a9NewJointFixture(t)
-	cancel, run := f.begin(t, nil)
-	firstCharge := f.coordinator.ledger.used.Memory
-	if firstCharge == 0 || run.start == nil || run.readFinished {
-		t.Fatalf("real View operation did not start: charge=%d run=%+v", firstCharge, run)
-	}
-	// Retire the operation through its actual returned handle. The worker has
-	// not stopped yet, so the parent reservation remains occupied.
-	cancel()
-	f.coordinator.ledger.limits = assetCharge{Memory: firstCharge*2 - 1, Compressed: 32 << 20, Disk: 32 << 20}
-	if _, _, err := f.tryBegin(t, nil); err == nil {
-		t.Fatal("B entered while canceled A still held its actual reservation")
-	}
-	// A real provider stop callback releases worker charge, but a transferred
-	// result still holds the same parent reservation.
-	result := run.result(t, string(a9AssetPNG(t)))
-	run.stopWork()
-	if run.workStopped == false || f.coordinator.ledger.used.Memory <= firstCharge {
-		t.Fatalf("worker stop released a held result too early: used=%+v first=%d", f.coordinator.ledger.used, firstCharge)
-	}
-	if _, _, err := f.tryBegin(t, nil); err == nil {
-		t.Fatal("B entered while the last transferred result was still held")
-	}
-	result.Release()
-	if f.coordinator.ledger.used.Memory != 0 || f.coordinator.ledger.activeRecords != 0 {
-		t.Fatalf("last result release did not release the real parent: %+v", f.coordinator.ledger)
-	}
-	// An explicit retry after the barrier may start a fresh operation.
-	nextCancel, next := f.begin(t, nil)
-	nextCancel()
-	next.stopWork()
-}
-
-func TestA9AssetJointViewDeliveryPublishesThroughOriginalMount(t *testing.T) {
-	f := a9NewJointFixture(t)
-	var receipt assetCommitReceipt
-	var got error
-	_, run := f.begin(t, func(r assetCommitReceipt, err error) { receipt, got = r, err })
-	run.dispatch(run.result(t, string(a9AssetPNG(t))), nil, true)
-	if got != nil || !receipt.Publication || !receipt.TextCommitted || *f.changes != 1 || receipt.Owner != f.tab.View {
-		t.Fatalf("real View result did not reach the original App transaction: receipt=%+v err=%v changes=%d", receipt, got, *f.changes)
-	}
-	if gotBytes, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(gotBytes, a9AssetPNG(t)) {
-		t.Fatalf("joint publication bytes mismatch: %s (%v)", receipt.Path, err)
-	}
-}
-
-func TestA9AssetJointAuthorityRetirementStopsTheSameOperation(t *testing.T) {
-	f := a9NewJointFixture(t)
-	var retired error
-	f.provider.retireHook = func(run *a9JointRun) {
-		if run != nil && run.complete != nil { retired = assetError(editor.ResourceStaleOwner, "controlled-retire", f.path, nil) }
-	}
-	cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { retired = err })
-	// ABA on the target lease retires the original request. The next progress
-	// seam observes the real provider state before any asset IO starts.
-	f.provider.rotate("target")
-	run.dispatch(nil, nil, false)
-	if retired == nil || f.provider.starts != 1 || f.fault.createCalls != 0 || *f.changes != 0 {
-		t.Fatalf("retired request crossed the View/App write boundary: err=%v starts=%d creates=%d changes=%d", retired, f.provider.starts, f.fault.createCalls, *f.changes)
-	}
-	if cancel != nil { cancel() }
-	// Missing lifecycle coverage is a refusal at admission, before a provider
-	// attempt or any filesystem operation.
-	f2 := a9NewJointFixture(t)
-	f2.provider.coverage = false
-	if _, _, err := f2.tryBegin(t, nil); err == nil || f2.provider.attempts != 0 || f2.fault.createCalls != 0 {
-		t.Fatalf("missing lifecycle coverage was not refused at admission: err=%v attempts=%d creates=%d", err, f2.provider.attempts, f2.fault.createCalls)
-	}
+	t.Run("cancel-worker-and-held-result-barriers", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		cancel, run := f.begin(t, nil)
+		firstCharge := f.coordinator.ledger.used.Memory
+		if firstCharge == 0 || run.start == nil || run.readFinished {
+			t.Fatalf("real View operation did not start: charge=%d run=%+v", firstCharge, run)
+		}
+		result := run.result(t, string(a9AssetPNG(t)))
+		// Retire the operation through its actual returned handle. The worker has
+		// not stopped yet, so the parent reservation remains occupied. Tighten
+		// the test budget to actual A usage, below the production 256 MiB cap.
+		cancel()
+		f.coordinator.ledger.limits = assetCharge{Memory: f.coordinator.ledger.used.Memory, Compressed: 32 << 20, Disk: 32 << 20}
+		if _, _, err := f.tryBegin(t, nil); err == nil {
+			t.Fatal("B entered while canceled A still held its actual reservation")
+		}
+		// A real provider stop callback releases worker charge, but a transferred
+		// result still holds the same parent reservation.
+		run.stopWork()
+		if run.workStopped == false || f.coordinator.ledger.used.Memory <= firstCharge {
+			t.Fatalf("worker stop released a held result too early: used=%+v first=%d", f.coordinator.ledger.used, firstCharge)
+		}
+		if _, _, err := f.tryBegin(t, nil); err == nil {
+			t.Fatal("B entered while the last transferred result was still held")
+		}
+		run.dispatch(result, nil, false) // canceled operation still receives its ACTUAL View completion
+		run.dispatch(result, nil, false)
+		if f.coordinator.ledger.used.Memory != 0 || f.coordinator.ledger.activeRecords != 0 {
+			t.Fatalf("last result release did not release the real parent: %+v", f.coordinator.ledger)
+		}
+		a9AssertJointUnpatched(t, f, run)
+		if run.cancels != 1 || run.releases != 1 || run.completions != 2 { t.Fatal("canceled View completion was not released exactly once", run) }
+		// An explicit retry after the barrier may start a fresh operation.
+		nextCancel, next := f.begin(t, nil)
+		nextResult := next.result(t, string(a9AssetPNG(t)))
+		usedB, activeB := f.coordinator.ledger.used, f.coordinator.active[f.tab]
+		cancel()
+		run.dispatch(result, nil, false)
+		if f.coordinator.ledger.used != usedB || f.coordinator.active[f.tab] != activeB || next.cancels != 0 { t.Fatal("retired A consumed successor B's real reservation") }
+		nextCancel()
+		next.dispatch(nextResult, nil, true)
+		next.dispatch(nextResult, nil, false)
+		a9AssertJointUnpatched(t, f, next)
+		if next.cancels != 1 || next.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("successor cancel/real completion leaked or changed source") }
+	})
+
+	t.Run("deadline-at-boundary-late-completion-and-successor", func(t *testing.T) {
+		f := a9NewJointFixture(t)
+		f.deadline = f.now.Add(10 * time.Millisecond)
+		var got error
+		done := 0
+		cancel, run := f.begin(t, func(_ assetCommitReceipt, err error) { done++; got = err })
+		result := run.result(t, string(a9AssetPNG(t)))
+		charge := f.coordinator.ledger.used
+		f.now = f.deadline.Add(-time.Nanosecond)
+		run.progress()
+		if done != 0 || run.cancels != 0 || f.coordinator.ledger.used != charge { t.Fatal("deadline fired before its actual boundary") }
+		f.now = f.deadline
+		run.progress() // actual App poll -> readiness -> permission deadline path
+		var resource *editor.ResourceError
+		if done != 1 || !errors.As(got, &resource) || resource.Code != editor.ResourceTimeout || resource.Stage != "deadline" ||
+			!errors.Is(got, context.DeadlineExceeded) || run.cancels != 1 || run.workStopped || f.coordinator.ledger.used != charge || f.coordinator.ledger.activeRecords != 1 {
+			t.Fatalf("deadline did not revoke authority while retaining live worker/result charge: %v run=%+v ledger=%+v", got, run, f.coordinator.ledger)
+		}
+		cancel() // real handle after timeout cannot change the timeout identity
+		if done != 1 || run.cancels != 1 || !errors.Is(got, context.DeadlineExceeded) { t.Fatal("cancel overwrote the first deadline cause") }
+		run.dispatch(result, nil, true)
+		run.dispatch(result, nil, false)
+		a9AssertJointUnpatched(t, f, run)
+		if run.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("late deadline completion leaked its parent") }
+		f.deadline = f.now.Add(20 * time.Millisecond)
+		cancelB, runB := f.begin(t, nil)
+		resultB := runB.result(t, string(a9AssetPNG(t)))
+		usedB, activeB := f.coordinator.ledger.used, f.coordinator.active[f.tab]
+		message, issues := "deadline successor owns this message", len(f.a.Issues)
+		f.a.Message = message
+		run.dispatch(result, nil, false)
+		cancel()
+		if f.coordinator.ledger.used != usedB || f.coordinator.active[f.tab] != activeB || runB.cancels != 0 ||
+			f.a.Message != message || len(f.a.Issues) != issues || done != 1 || run.releases != 1 {
+			t.Fatal("timed-out A completion affected successor B")
+		}
+		cancelB()
+		runB.dispatch(resultB, nil, true)
+		a9AssertJointUnpatched(t, f, runB)
+		if runB.cancels != 1 || runB.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("deadline successor cleanup leaked") }
+	})
 }
 
 func TestA9AssetCrashWindowMatchesDeclaredRecoveryContract(t *testing.T) {
```
