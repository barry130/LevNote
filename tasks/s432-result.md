# S432 · A9 基础片批次③：X148-F1 修复交付

日期：2026-11-30。修复者：星驰，S432，续 S429 写线。预先具名复审者：**X148（续审）**。

**修复已落盘，静态对照完成，等待 X148 续审。** 本报告不签整片接受、冻结或 Go 运行令。工程修改仅一件：`native/app/markdown_image_reference_app_test.go`，只涉及 O14、O18、O22、O23 的场景包装及清理。

## 1. 开工核验、范围与存放位置

已通读 goals 中 X148 报告，重点核对第 4 节；项目 `tasks/x148-result.md` 与 goals 原报告经 `cmp` 逐字节一致。另读 HANDOFF.md、native/AGENTS.md、S429 交付及 S381 身份合同。旧暂停记录由本次明确派工限定恢复，不恢复其他工作。

开工先独立计算十二件文件的字节数、完整 SHA-256 与文件类型；**12/12 全匹配 X148 采用的闭合后像**，均为普通文件、非符号链接、nlink=1，才保存前像并开始修改。X148 所引用清单 `tasks/s431-evidence/after-manifest.json` 自身 SHA-256 也匹配 `ec09b975fd4cdbd3235fdf219e5af10f6b0f6730881b9322fe783afbdf2bcecf`。前像原始核验记录见 `tasks/s432-evidence/before-manifest.json`。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 不在本轮可写根内；许可只包含项目目录和 `/tmp`。依派工的回退条款，报告实际写入 **`tasks/s432-result.md`**，证据写入 **`tasks/s432-evidence/`**，未尝试越权写 goals。没有覆盖 X148、S429 或其他旧证据。

## 2. 目标文件前后像

| 像 | bytes | SHA-256 | 保存位置 |
|---|---:|---|---|
| 前像（X141f / S429） | 106,256 | `bd3094c0cbd0307413590aa46c48f89adb08e01210054c7dc90dccab59e7655e` | `tasks/s432-evidence/before/markdown_image_reference_app_test.go` |
| S432 后像 | 108,070 | `6eaf29eff095b3dd643a90f515c0ecaad8bb12e1c8fae031781909d8c0c52830` | `tasks/s432-evidence/after/markdown_image_reference_app_test.go` |

两个保存副本均为实际文件内容；后像与工程目标经回读逐字节相同。全文由 1,891 行变为 1,925 行。完整差异相对上述开工前像生成，**不是相对 Git HEAD 的累计旧差异**。

## 3. 11 处消除对照与断言保留

下表原行号均指 106,256 B 前像，现行号均指 S432 后像。场景标签仅为本报告对照旧子例使用，代码没有据此注册或命名测试。

| Oracle | 原 t.Run 行 | 现普通块范围 | 现结构／枚举 | 场景组 前→后 | 原模板直接 Fatal 位点／断言 helper |
|---|---:|---|---|---:|---|
| O14 | 886 | 886–926 | 故障 mode 普通循环内局部块 | 3→3 | 6 / `a9AssertDisk` |
| O14 | 932 | 934–982 | mode × cleanup 双循环内局部块，保留原排除组合 | 5→5 | 7 / `a9AssertDisk` |
| O18 | 1336 | 1340–1383 | 顺序局部块：原挂载正例 | 1→1 | 7 / `无` |
| O18 | 1379 | 1386–1414 | axis 普通循环内局部块 | 5→5 | 3 / `a9AssertJointUnpatched` |
| O18 | 1408 | 1418–1443 | missing 普通循环内局部块 | 11→11 | 2 / `a9AssertNoAssetIO` |
| O18 | 1434 | 1447–1474 | delta 普通循环内局部块 | 3→3 | 3 / `a9AssertNoAssetIO, a9AssertJointUnpatched` |
| O18 | 1458 | 1477–1497 | 顺序局部块：读后撤权 | 1→1 | 2 / `a9AssertJointUnpatched` |
| O22 | 1621 | 1643–1663 | 顺序局部块：成功重复完成 | 1→1 | 1 / `无` |
| O22 | 1640 | 1665–1710 | 顺序局部块：取消、迟到及后继 | 1→1 | 5 / `a9AssertJointUnpatched` |
| O23 | 1686 | 1714–1761 | 顺序局部块：worker／holder 屏障 | 1→1 | 8 / `a9AssertJointUnpatched, a9AssertJointUnpatched` |
| O23 | 1732 | 1763–1806 | 顺序局部块：deadline 边界及后继 | 1→1 | 6 / `a9AssertJointUnpatched, a9AssertJointUnpatched` |

合计 **11 处调用 → 0 处；33 个原子例场景断言组 → 33 个无名场景断言组**：O14 8→8、O18 21→21、O22 2→2、O23 2→2。原模板中的直接 Fatal 位点和 helper 调用均保留，表中位点数是源码计数，分支内位点不代表实际执行次数。新增清理失败的 Fatal 检查另计，没有替换原断言。

静态比较逐个提取前像的 11 个子例函数体和后像的 11 个普通块；仅规范化以下明确差异后，逐 token 完全相同：去掉测试调用包装／普通块外壳，去掉新增场景末清理，将 O14 为清理而接收的 App 变量还原为 `_`，将载荷超限的 `continue` 还原为原子例的 `return`。每组规范化摘要见 `scene-mapping.json`。再对整文件做同样限定的归一比较，循环枚举、排除条件、原断言条件及消息、回调、事务步骤、原有显式取消及释放顺序均相同。

### 逐场景 33→33 对照

| 序号 | Oracle | 原子例／枚举值（仅证据标签） | 改后无名场景入口 | 断言组 |
|---:|---|---|---:|---|
| 1 | O14 | `destination-stat` | 886 | 1→1，完整保留 |
| 2 | O14 | `remove-stage` | 886 | 1→1，完整保留 |
| 3 | O14 | `destination-stat-and-remove-stage` | 886 | 1→1，完整保留 |
| 4 | O14 | `publish-unknown/clean` | 934 | 1→1，完整保留 |
| 5 | O14 | `publish-unknown/stage-failure` | 934 | 1→1，完整保留 |
| 6 | O14 | `publish-receipt-error/clean` | 934 | 1→1，完整保留 |
| 7 | O14 | `publish-receipt-error/stage-failure` | 934 | 1→1，完整保留 |
| 8 | O14 | `publish-receipt-error/final-failure` | 934 | 1→1，完整保留 |
| 9 | O18 | `joint-positive-original-mount` | 1340 | 1→1，完整保留 |
| 10 | O18 | `joint-aba/operation` | 1386 | 1→1，完整保留 |
| 11 | O18 | `joint-aba/target` | 1386 | 1→1，完整保留 |
| 12 | O18 | `joint-aba/mount` | 1386 | 1→1，完整保留 |
| 13 | O18 | `joint-aba/input` | 1386 | 1→1，完整保留 |
| 14 | O18 | `joint-aba/policy` | 1386 | 1→1，完整保留 |
| 15 | O18 | `joint-missing/coverage` | 1418 | 1→1，完整保留 |
| 16 | O18 | `joint-missing/coverage-operation` | 1418 | 1→1，完整保留 |
| 17 | O18 | `joint-missing/coverage-target` | 1418 | 1→1，完整保留 |
| 18 | O18 | `joint-missing/coverage-mount` | 1418 | 1→1，完整保留 |
| 19 | O18 | `joint-missing/coverage-input` | 1418 | 1→1，完整保留 |
| 20 | O18 | `joint-missing/coverage-policy` | 1418 | 1→1，完整保留 |
| 21 | O18 | `joint-missing/policy-lease` | 1418 | 1→1，完整保留 |
| 22 | O18 | `joint-missing/issue` | 1418 | 1→1，完整保留 |
| 23 | O18 | `joint-missing/current` | 1418 | 1→1，完整保留 |
| 24 | O18 | `joint-missing/watch` | 1418 | 1→1，完整保留 |
| 25 | O18 | `joint-missing/retire` | 1418 | 1→1，完整保留 |
| 26 | O18 | `joint-payload-16MiB-1` | 1447 | 1→1，完整保留 |
| 27 | O18 | `joint-payload-16MiB+0` | 1447 | 1→1，完整保留 |
| 28 | O18 | `joint-payload-16MiB+1` | 1447 | 1→1，完整保留 |
| 29 | O18 | `joint-read-finished-policy-revoked-before-publication` | 1477 | 1→1，完整保留 |
| 30 | O22 | `real-view-success-duplicates` | 1643 | 1→1，完整保留 |
| 31 | O22 | `real-cancel-late-duplicates-and-successor` | 1665 | 1→1，完整保留 |
| 32 | O23 | `cancel-worker-and-held-result-barriers` | 1714 | 1→1，完整保留 |
| 33 | O23 | `deadline-at-boundary-late-completion-and-successor` | 1763 | 1→1，完整保留 |

O14 的第三个故障组合仍同时核对主错误和清理次错误；五个回执／清理组合保留真实 link、路径、字节、Is/As 因果链、publication/verification/durability/cleanup 事实及磁盘账。O18 保留同父预约正例、五轴 ABA、十一项能力缺席、16 MiB −1/0/+1 及读后撤权，正例的 Patch／Changed／history／ledger 断言未动。O22 保留重复指针与不同 artifact、真实取消、最后 holder 释放时重入 B 及 B 的成功完成。O23 保留 worker/holder 双屏障、迟到重复完成、deadline 前一纳秒／等于截止时刻、首错误身份及后继隔离。

### fixture 与清理隔离

每个普通块／每次循环迭代都在块内重新调用 `a9AssetAppFixture` 或 `a9NewJointFixture`：重新获得独立 `t.TempDir` 根、config、App、Tab/真实 View/host、Buffer、计数器；联合场景还重建 provider、lease、coverage/issued/operations map、coordinator、ledger、clock/deadline 和回调闭包。没有把上一次场景的 fault、authority、快照、result 或账本移到循环外复用。O14 新接收先前丢弃的 App 返回值仅用于清理。

所有原断言和既有场景内清理完成后，再执行场景末清理：联合场景按原 Cleanup 的顺序停止该 fixture 全部 run，随后 `App.Shutdown()`，最后删除该 fixture 的独立临时目录；O14 无联合 worker，按 Shutdown → 删除临时目录收尾。因而下一场景不继承上一场景仍运行的 App／受控工作或遗留文件。现有 `t.Cleanup` 未改，保留失败退出的兜底；`stopWork` 有 `workStopped` 闩，Shutdown 有 `shuttingDown/shutdownJoined` 闩，父测试结束时再次调用不会重复执行原清理主体。

载荷 +1 场景原 `return` 只退出子例；去包装后改成**先清理再 `continue`**，继续 delta 循环，并最终进入后面的读后撤权块。没有把它保留为退出 O18 的 `return`。原始的成功／取消／超时断言都在新增 teardown 之前，未借 cleanup 使断言变绿。

## 4. 身份、历史区与未改区域

历史区从文件开头到 `const a9AssetSource` 前的 8,234 B 逐字节相同；SHA-256 `28fcd60eebc03cbd074acec047e7e24e27f25a68426384ccdd665a14c56dc1c4`。历史 `t.Run(format, ...)` 仍在第 49 行，连同其完整函数逐字保留。全文现仅此 1 处历史调用；A9 全区为 0。未新增任何函数、命名 helper 测试、Parallel、Skip 或等价身份机制。

只改 O14/O18/O22/O23；其余 12 个 App TestA9 的完整函数区块逐字节不变，所有其他既有 helper/方法区块也相同，逐项摘要记在 `static-checks.json` 的 `unchangedFunctionChunks`。四件 A9 测试文件的顶层身份经 S381 名单逐名核对仍为 4+6+16+7=33；每个 A9 函数体都没有 Run 调用。App 的以下 16 个身份名称、顺序与前像完全一致；状态栏只是报告，不是登记。

| Oracle | 顶层 Test 名 | 后像行号 | 登记／执行 |
|---|---|---:|---|
| O11 | `TestA9AssetPublishNeverOverwritesOrRetriesOtherErrors` | 717 | NOT_REGISTERED / NOT_RUN |
| O12 | `TestA9AssetStageShortWriteCloseAndVerificationFailures` | 788 | NOT_REGISTERED / NOT_RUN |
| O13 | `TestA9AssetPublishedBeforeCommitFailureCleansOnlyOwnIdentity` | 806 | NOT_REGISTERED / NOT_RUN |
| O14 | `TestA9AssetCleanupFailureRecordsActualOrphan` | 861 | NOT_REGISTERED / NOT_RUN |
| O15 | `TestA9AssetTransactionCommitsOneUndoableReference` | 987 | NOT_REGISTERED / NOT_RUN |
| O16 | `TestA9AssetUndoRedoAndSaveFailureKeepCommittedAsset` | 1086 | NOT_REGISTERED / NOT_RUN |
| O17 | `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | 1108 | NOT_REGISTERED / NOT_RUN |
| O18 | `TestA9AssetDeliveryRejectsOwnerPathPolicyAndBaselineChanges` | 1293 | NOT_REGISTERED / NOT_RUN |
| O19 | `TestA9AssetCallbackReentryCannotWriteSuccessor` | 1500 | NOT_REGISTERED / NOT_RUN |
| O20 | `TestA9AssetCommittedBeforeChangedReentryKeepsAsset` | 1577 | NOT_REGISTERED / NOT_RUN |
| O21 | `TestA9AssetChangedUsesMountedObserverAndConsumeSourceChange` | 1600 | NOT_REGISTERED / NOT_RUN |
| O22 | `TestA9AssetNotificationAndCompletionAreExactlyOnce` | 1630 | NOT_REGISTERED / NOT_RUN |
| O23 | `TestA9AssetCanceledRunningWorkRetainsReservation` | 1713 | NOT_REGISTERED / NOT_RUN |
| O24 | `TestA9AssetCrashWindowMatchesDeclaredRecoveryContract` | 1809 | NOT_REGISTERED / NOT_RUN |
| O25 | `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` | 1851 | NOT_REGISTERED / NOT_RUN |
| O26 | `TestA9AssetRetiredReportCannotReachSuccessor` | 1895 | NOT_REGISTERED / NOT_RUN |

## 5. 其余十一件保护后像

以下 11 件开工及收尾均与 X148 清单逐字节摘要匹配；本轮未写入这些文件。

| 文件 | bytes（前＝后） | SHA-256（前＝后） |
|---|---:|---|
| `native/app/assets.go` | 56152 | `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` |
| `native/app/reference.go` | 11656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/modules/markdownview/source_mutation_readiness.go` | 596 | `e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586` |
| `native/modules/markdownview/image_reference_controlled.go` | 444 | `42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5` |
| `native/ui/editor/contract.go` | 13981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | 6112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | 42132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |
| `native/formats/markdown/export.go` | 42788 | `4be0bce2147c525685e0bfc11a347e7347eda07238a7cd999d8f5244c946ba94` |
| `native/formats/markdown/export_bytes_test.go` | 46008 | `479a38345ada26236f917b0c24daae48b9dd6f5899aa294ebfd1c002ea4506b5` |

生产实现、R51/R52、Host 安装边界均未动；未触碰 A8 承载文件或运行白名单。X148 的 watch 限定继续有效：O24 只为函数级 crash-window 模型；O30 为受控资源预算模型；O33 为受控生命周期／fake artifact；测试 IO 不证明 Windows／外部进程竞态或生产 IO；`linkReleased` 回绕理论边界不豁免 provider lease 退休。没有新增实际粘贴、真实 Mermaid、Windows 或 Root 接受主张。

## 6. 静态检查与未运行声明

执行范围：读取及比较文件、保存证据副本、bytes/SHA-256/lstat 核对、非 Go 的 Python 文本／词法／括号比较、生成 unified diff，以及 `git diff --check -- native/app/markdown_image_reference_app_test.go`（exit 0，无输出）。`static_check.py` 不修改工程源码，可从项目根用 `python3 tasks/s432-evidence/static_check.py` 复核其原有检查；它会重新生成静态证据，不是 Go 测试工具。后补的未改函数原文摘要也已保存到 static-checks.json。

**没有运行 Go、gofmt、go list/version、test、vet、build、产品或 worker；没有调用 native-go wrapper、占用 Go 执行槽、注册身份、修改身份计划、提交或推送。O11–O26 全部维持 NOT_REGISTERED / NOT_RUN，A9 33 项也未被本轮执行。** 词法及括号比较不是 Go parser、编译或语义验证；不据此宣称测试通过。

本轮工程源码使用逐文件 patch 编辑；没有 Python/批量工程源码改写。Python 只读取工程文件并写本轮报告和证据。仓库已有其他修改不归因本轮。后像待预先具名的 X148 独立续审；只有后续具名审查才可判断 X148-F1 是否闭合及冻结条件。

## 7. 证据索引

- `tasks/s432-evidence/before/markdown_image_reference_app_test.go`：完整前像。
- `tasks/s432-evidence/after/markdown_image_reference_app_test.go`：完整后像。
- `tasks/s432-evidence/before-manifest.json`：X148 清单自身指纹、开工十二件核验。
- `tasks/s432-evidence/after-manifest.json`：收尾十二件指纹及 changed 标记。
- `tasks/s432-evidence/scene-mapping.json`：11 处模板、逐条 33 场景、原断言位点及规范化摘要。
- `tasks/s432-evidence/static-checks.json`：33 顶层／0 A9 子例、16 App 身份和状态、历史区与未改函数摘要。
- `tasks/s432-evidence/static_check.py`：非 Go 的静态比较脚本。
- `tasks/s432-evidence/whitespace-check.txt`：空白检查命令、exit、双流。
- `tasks/s432-evidence/full.diff`：完整单文件统一差异，亦全文收录如下。

## 8. 完整 diff

```diff
--- a/native/app/markdown_image_reference_app_test.go
+++ b/native/app/markdown_image_reference_app_test.go
@@ -883,8 +883,8 @@
 	if err == nil || fault.createCalls != creates { t.Fatal("full diagnostic table did not refuse before filesystem creation", err) }
 
 	for _, mode := range []string{"destination-stat", "remove-stage", "destination-stat-and-remove-stage"} {
-		t.Run(mode, func(t *testing.T) {
-			_, failureTab, _, failureHost, failureChanges, failurePath := a9AssetAppFixture(t, false)
+		{ // Unnamed failure scene; rebuild and close its own App/temp namespace.
+			failureApp, failureTab, _, failureHost, failureChanges, failurePath := a9AssetAppFixture(t, false)
 			failure := &a9AssetFaults{mode: mode}
 			statCause := &fs.PathError{Op: "lstat", Path: failurePath + ".assets/destination.png", Err: fs.ErrPermission}
 			cleanupCause := errors.New("controlled staging cleanup failure")
@@ -921,7 +921,9 @@
 			}
 			if failure.saltCalls != 1 || failure.createCalls != 1 { t.Fatal("non-collision failure retried a candidate", failure) }
 			a9AssertDisk(t, p, failureLedger)
-		})
+			failureApp.Shutdown()
+			if err := os.RemoveAll(filepath.Dir(failurePath)); err != nil { t.Fatal(err) }
+		}
 	}
 
 	// Publication evidence and an error are independent. The actual link is
@@ -929,8 +931,8 @@
 	for _, mode := range []string{"publish-unknown", "publish-receipt-error"} {
 		for _, cleanup := range []string{"clean", "stage-failure", "final-failure"} {
 			if mode == "publish-unknown" && cleanup == "final-failure" { continue } // no final owner receipt exists
-			t.Run(mode+"/"+cleanup, func(t *testing.T) {
-				_, receiptTab, _, receiptHost, receiptChanges, receiptPath := a9AssetAppFixture(t, false)
+			{ // Unnamed receipt/cleanup scene; no mutable fixture crosses iterations.
+				receiptApp, receiptTab, _, receiptHost, receiptChanges, receiptPath := a9AssetAppFixture(t, false)
 				primary := errors.New("controlled publication receipt error")
 				secondary := &fs.PathError{Op: "remove", Path: receiptPath + ".assets/retained", Err: fs.ErrPermission}
 				fault := &a9AssetFaults{mode: mode, publishFailure: primary}
@@ -975,7 +977,9 @@
 					if !filepath.IsAbs(object.Path) || object.Bytes != int64(len(a9AssetPNG(t))) { t.Fatal("retained object is not the actual full path/size", object) }
 				}
 				a9AssertDisk(t, p, ledger)
-			})
+				receiptApp.Shutdown()
+				if err := os.RemoveAll(filepath.Dir(receiptPath)); err != nil { t.Fatal(err) }
+			}
 		}
 	}
 }
@@ -1333,7 +1337,7 @@
 		}
 	}
 
-	t.Run("joint-positive-original-mount", func(t *testing.T) {
+	{ // Unnamed positive scene through the original mount.
 		f := a9NewJointFixture(t)
 		binding, beforeHistory := f.tab.inputBinding, f.tab.Doc.Buffer.History()
 		event := binding.event
@@ -1373,10 +1377,13 @@
 		if gotBytes, err := os.ReadFile(receipt.Path); err != nil || !bytes.Equal(gotBytes, a9AssetPNG(t)) { t.Fatal("joint publication bytes mismatch", err) }
 		cancel() // completed operation must not cancel a later request or reclaim committed disk
 		if run.cancels != 0 || f.coordinator.ledger.used.Disk != int64(len(a9AssetPNG(t))) { t.Fatal("completed handle revoked committed publication") }
-	})
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
 
 	for _, axis := range []string{"operation", "target", "mount", "input", "policy"} {
-		t.Run("joint-aba/"+axis, func(t *testing.T) {
+		{ // Unnamed ABA scene; each axis gets fresh leases, App and ledger.
 			f := a9NewJointFixture(t)
 			var got error
 			done := 0
@@ -1401,11 +1408,14 @@
 			}
 			a9AssertJointUnpatched(t, f, run)
 			cancel()
-		})
+			for _, run := range f.provider.runs { run.stopWork() }
+			f.a.Shutdown()
+			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+		}
 	}
 
 	for _, missing := range []string{"coverage", "coverage-operation", "coverage-target", "coverage-mount", "coverage-input", "coverage-policy", "policy-lease", "issue", "current", "watch", "retire"} {
-		t.Run("joint-missing/"+missing, func(t *testing.T) {
+		{ // Unnamed missing-capability scene; rebuild before removing one capability.
 			f := a9NewJointFixture(t)
 			snapshot, history, version := f.tab.Doc.Buffer.Snapshot(), f.tab.Doc.Buffer.History(), f.tab.Doc.Buffer.Version()
 			authority := f.provider.authority()
@@ -1427,11 +1437,14 @@
 			}
 			if !f.tab.Doc.Buffer.EqualSnapshot(snapshot) || f.tab.Doc.Buffer.History() != history || f.tab.Doc.Buffer.Version() != version { t.Fatal("missing capability changed the original source/history") }
 			a9AssertNoAssetIO(t, f.fault)
-		})
+			for _, run := range f.provider.runs { run.stopWork() }
+			f.a.Shutdown()
+			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+		}
 	}
 
 	for _, delta := range []int{-1, 0, 1} {
-		t.Run(fmt.Sprintf("joint-payload-16MiB%+d", delta), func(t *testing.T) {
+		{ // Unnamed payload-boundary scene; independent fixture for every delta.
 			f := a9NewJointFixture(t)
 			payload := strings.Repeat("x", int(markdown.ImageMaxCompressed)+delta)
 			cancel, run, err := f.tryPayload(t, payload, f.provider.authority(), nil)
@@ -1443,7 +1456,10 @@
 					t.Fatalf("16MiB+1 was not refused before reservation/provider: %+v %v", resource, err)
 				}
 				a9AssertNoAssetIO(t, f.fault)
-				return
+				for _, run := range f.provider.runs { run.stopWork() }
+				f.a.Shutdown()
+				if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+				continue
 			}
 			// Admission only: these opaque bytes are not asserted to be a valid PNG.
 			if err != nil || cancel == nil || run == nil || run.request.Payload() != payload || f.provider.starts != 1 ||
@@ -1452,10 +1468,13 @@
 			run.stopWork()
 			a9AssertJointUnpatched(t, f, run)
 			if f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("boundary admission leaked after real cancel/stop") }
-		})
-	}
-
-	t.Run("joint-read-finished-policy-revoked-before-publication", func(t *testing.T) {
+			for _, run := range f.provider.runs { run.stopWork() }
+			f.a.Shutdown()
+			if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+		}
+	}
+
+	{ // Unnamed post-read, pre-publication policy-revocation scene.
 		f := a9NewJointFixture(t)
 		var got error
 		done, seam := 0, 0
@@ -1472,7 +1491,10 @@
 			t.Fatalf("post-read revocation did not refuse the same transaction: got=%v seam=%d run=%+v", got, seam, run)
 		}
 		a9AssertJointUnpatched(t, f, run)
-	})
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
 }
 
 func TestA9AssetCallbackReentryCannotWriteSuccessor(t *testing.T) {
@@ -1618,7 +1640,7 @@
 		tab.Doc.Buffer.String() != source || *changes != 1 || !receipt.TextCommitted {
 		t.Fatal("duplicate completion created a second Patch, history entry, or Changed")
 	}
-	t.Run("real-view-success-duplicates", func(t *testing.T) {
+	{ // Unnamed successful real-View duplicate-completion scene.
 		f := a9NewJointFixture(t)
 		done := 0
 		var got error
@@ -1635,9 +1657,12 @@
 			f.coordinator.ledger.used != (assetCharge{Disk: int64(len(a9AssetPNG(t)))}) {
 			t.Fatalf("real duplicate completion replayed publication/Patch/Changed or leaked result: err=%v run=%+v", got, run)
 		}
-	})
-
-	t.Run("real-cancel-late-duplicates-and-successor", func(t *testing.T) {
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
+
+	{ // Unnamed cancel/late-duplicate scene with its own successor.
 		f := a9NewJointFixture(t)
 		doneA, doneB := 0, 0
 		var gotA, gotB error
@@ -1679,11 +1704,14 @@
 		runB.dispatch(runB.result(t, string(a9AssetPNG(t))), nil, true)
 		if gotB != nil || doneB != 1 || *f.changes != 1 || runB.releases != 1 || runB.cancels != 0 { t.Fatal("successor B did not retain its own original completion/Changed", gotB) }
 		cancelB()
-	})
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
 }
 
 func TestA9AssetCanceledRunningWorkRetainsReservation(t *testing.T) {
-	t.Run("cancel-worker-and-held-result-barriers", func(t *testing.T) {
+	{ // Unnamed cancellation/worker/result-barrier scene.
 		f := a9NewJointFixture(t)
 		cancel, run := f.begin(t, nil)
 		firstCharge := f.coordinator.ledger.used.Memory
@@ -1727,9 +1755,12 @@
 		next.dispatch(nextResult, nil, false)
 		a9AssertJointUnpatched(t, f, next)
 		if next.cancels != 1 || next.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("successor cancel/real completion leaked or changed source") }
-	})
-
-	t.Run("deadline-at-boundary-late-completion-and-successor", func(t *testing.T) {
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
+
+	{ // Unnamed deadline-boundary/late-completion scene with a fresh fixture.
 		f := a9NewJointFixture(t)
 		f.deadline = f.now.Add(10 * time.Millisecond)
 		var got error
@@ -1769,7 +1800,10 @@
 		runB.dispatch(resultB, nil, true)
 		a9AssertJointUnpatched(t, f, runB)
 		if runB.cancels != 1 || runB.releases != 1 || f.coordinator.ledger.used != (assetCharge{}) || f.coordinator.ledger.activeRecords != 0 { t.Fatal("deadline successor cleanup leaked") }
-	})
+		for _, run := range f.provider.runs { run.stopWork() }
+		f.a.Shutdown()
+		if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }
+	}
 }
 
 func TestA9AssetCrashWindowMatchesDeclaredRecoveryContract(t *testing.T) {
```
