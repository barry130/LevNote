# S458b · A9 R53 Q1/Q2 审计续作报告

执行者：星驰，S458b。日期：2026-11-30。预先具名的独立静态复审者仍为 **X148（X148u，待复审）**；本报告不代签独审。

**结论：两项在接手时均已完成，证据与盘上像一致；S458b 无需补修，未写入任何工程源码或测试。未发现相对所核基线的额外产品改动，未触发停手报告条件。** 这里的“已完成”指静态实现与授权机制相符，不是测试 PASS、运行放行或 A9 关闭。

已先读取 HANDOFF、适用 AGENTS、goals 的 s458-brief.txt / s458b-brief.txt、R53 Q1/Q2 原文及 X148t 结果，再核查 S458 before/after/diff 和实际实现。goals 任务目录实测 **ST_RDONLY=true、W_OK=false**，且不在可写根；按任务允许的回退，将报告写入 **tasks/s458b-result.md**。本次仅新增本报告和 tasks/s458b-evidence/，保留原 tasks/s458-evidence/ 全部原件。

**基线、证据一致性与范围审计。**

- Freeze-06 权威清单：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/frozen-inputs.json`，6,956,046 B，SHA-256 `c2588fc2f24ce74b2399b4b7e26a44971189895cc49f15d93fc3e00efdf39d7a`。S458 清单 568 项的路径、bytes、SHA-256 与 Freeze-06 六产品根全部一致；两件 `.before` 也逐件匹配其冻结 pin。因此本报告的 before 与 diff 基线确为 Freeze-06。
- 两件 S458 `.after` 与当前文件都做了直接字节比较，均相等；从 `.before` 到当前像重生成的两份 unified diff 与 S458 原 `.diff` **逐字节相同**。不是仅以文件大小或短哈希判断。
- 六产品根当前仍为 **568 件**，无新增或缺失；其中 **566 件不变、仅两件授权增量**。合计从 **6,950,881 B** 到 **6,951,925 B**，增加 **1,044 B**。另外逐项核对 Freeze-06 中全部 **1,410 件 native 输入**，也仅这两件内容变化；vendor、dependency-patches、examples 成员集合无变化。
- `assets.go` 保持 **56,197 B / SHA-256 `013ed2422548b196673f6f3185dee3737b608f50c9f6123348d16de8e47aaa52`**，R51 admission 顺序未动；S454 已接受的 cleanup / retired-report 改动相对于 Freeze-06 没有被覆盖。
- 四个 picker 目标身份所在的 `native/app/open_documents_test.go` 整件与 S458 / Freeze-06 相同：**30,122 B / SHA-256 `a70444047ded384477f2dfde2e83fe98ac53f06304633f4f65304a19ccc5444c`**。未修改这些测试来达标。Q1 所在测试文件的全部顶层 Test 名称及 `t.Run` 行一致；该文件目标函数之外逐字节不变。新增语句不创建、删除或重命名子例。
- Git 工作树已有多项历史修改及未跟踪材料；没有将相对 HEAD 的历史差异误记成 S458 增量。上面的范围结论针对 S458 before / Freeze-06 产品输入，不宣称整个仓库干净，也不重新验收其他任务。

| 裁定项 | 接手状态 | 本次处理 | 交付状态 |
|---|---|---|---|
| Q1，原 IME 组合保留断言 | 已完成（静态） | 核对会话句柄、原组合提交与所有前置断言；无需补改 | 已完成（静态），运行未验证 |
| Q2，当前文档 picker flush 错误早退 | 已完成（静态） | 核对指定分支、请求身份、防后继误关及焦点恢复机制；无需补改 | 已完成（静态），四身份未实跑 |

**Q1 机制对照 R53。**

R53 要求“三次 admission 检查期间保持同一编辑器、同一份未提交组合”，保留 `ResourceDraftNotReady/source-mutation-readiness` 和全部零副作用断言；若采用已提交值，则在所有检查之后提交“原组合”，不得重新输入期望文本。

当前 `markdown_image_reference_app_test.go:1189–1193` 在既有 `replaceMarkdownCellDraft(..., "新草稿")` 后立即捕获 `ui.TesterTextInputCapture`；原 helper 的 `Compose` 创建的是未提交组合。随后仍在同一 `draftOwner` / cell editor 上做三次 admission，`1223–1241` 的错误码、stage、IO、源 Snapshot、ChangeStamp、Version、SelectionSet、SelectionGeneration、History、dirty、Changed、View 和 ledger used/activeRecords 断言全部保留。已直接比较从 `stackedSnapshot` 到零副作用断言结束的整块文本，前后完全相同。

`1242–1253` 才进入 R53 允许的已提交值备选路径：先要求新 `Capture()` 与检查前 `draftComposition` 相等，再要求 `EndFor(draftComposition)` 成功；此调用**没有文本参数**，不能通过重输“新草稿”掩盖丢失。其后只显式 `Frame()`，读取原输入框 `.Value == "新草稿"`。捕获包含 Tester、native adapter、cancel lease 与 composition session；`EndFor` 校验持有关系并调用原会话 `UnmarkText`，底层 `widgetTextInput.UnmarkText` 使用现有 `ed.commitCompose()` 提交预编辑文本。故替换 editor/session 会被捕获身份检查拒绝，组合被消费或文本被破坏会由原组合提交/Value 检查暴露。这项保留的是内容验证，不是“输入框存在/有焦点”替代断言。

静态依据：`native/vendor/github.com/egoist/mygo/ui/headless.go:1045–1053,1160–1173,1261–1269`、`internal/platform/text_input.go:343–404`、`ui/editor_input.go:257–265`。本次没有运行上述方法或测试体。

**Q2 机制对照 R53。**

R53 仅准修“选中当前文档、收到 flushSeamErrorReported 后的早退分支”，要求仍属当前 picker 才关闭并恢复原编辑上下文；仍返回拒绝、保留草稿、错误不重复报告，重入后不得误关后继或抢焦点。

当前 `open_documents.go:303–309` 的唯一增量是在该分支中加入 `currentRequest() && a.claimFlushRefusal(flushRefusalOpenDocuments, scope)`，成立才调用既有 `a.closeOpenDocuments()`，随后仍 `return false`。`currentRequest` 校验既有 family token、scope 尚未终结、生命周期和 picker open/generation；若重入更换请求 token、关闭再开 picker 改变 generation 或生命周期变化，条件拒绝，旧栈不会调用 close 或排焦点请求。`claimFlushRefusal` 将本 scope 标记已终结，只负责一次收尾。

错误仍由 `flushTabResult` 的既有 seam 报告；新增分支没有 `report`，也没有额外 Flush、release、source/history/draft 操作或直接 Focus。既有 close 只取消 picker 的 pending focus、清理临时列表并递增 generation；下个 UI 帧由 MyGo overlay 的 `restoreFocus` 将焦点交回仍挂载 opener。沿用既有焦点机制，未自行重建编辑器或强行选择标签。静态依据：`open_documents.go:105–115,240–247,260–270,300–309`，`app.go:291–324,2335–2352`，`native/vendor/github.com/egoist/mygo/ui/scope.go:131–155`。

| 必须后续实跑的 Q2 身份 | 本会话结果 |
|---|---|
| `TestOpenDocumentsAdmissionAndReentrantIdentity` | NOT_RUN |
| `TestOpenDocumentsAdmissionAndReentrantIdentity/same/fail` | NOT_RUN |
| `TestOpenDocumentsRealMarkdownDraftBarriersAndFocus` | NOT_RUN |
| `TestOpenDocumentsRealMarkdownDraftBarriersAndFocus/failed-same` | NOT_RUN |

**前后像与 SHA-256。** 表中 before = Freeze-06 = 原 S458 before；after = 原 S458 after = S458b 接手盘上像 = 本次最终盘上像。S458b 自身没有新增源码差异。

| 文件 | before bytes | before SHA-256 | after bytes | after SHA-256 | Δ B |
|---|---:|---|---:|---|---:|
| `native/app/markdown_image_reference_app_test.go` | 108,033 | `b2f3094cf9a432369135f7f0937225a4ea76e238a78af1de855700c05dd92b56` | 108,817 | `9a38cbff3fe258bf71d942b408937cff880bda8568df5364a78f46d68f173002` | +784 |
| `native/app/open_documents.go` | 15,112 | `d207cb5ab11470aeb97224388837172873ab577a4806af0baf2fcab47ae4622d` | 15,372 | `7227dbf69d213a2a5eb0a115d7a0447f20eb4614c66c8858bdb412559c691adf` | +260 |

原逐文件快照及 diff：`tasks/s458-evidence/`，保持原样；本次保存相同 before/after 与 diff 到 `tasks/s458b-evidence/`。该目录的 `audit.json` 记录原证据全部文件 pins、检查结果及未运行状态；`product-inputs-readback.json` 保存 568 件当前内容 pins；`freeze06-to-current.diff` 为下列完整 unified diff 的独立副本。

**相对 Freeze-06 的完整 diff（两件、无省略）。**

```diff
--- a/native/app/markdown_image_reference_app_test.go
+++ b/native/app/markdown_image_reference_app_test.go
@@ -1187,6 +1187,10 @@
 	cell := requireMarkdownCellAccess(t, draftTester, ui.RoleCell, markdownCellBodyName)
 	openMarkdownCellPointer(t, draftTester, cell, markdownCellBodyEditor)
 	replaceMarkdownCellDraft(t, draftTester, markdownCellBodyEditor, "新草稿")
+	var draftComposition ui.TesterTextInputCapture
+	if err := draftTester.TextInputNoFrame(func(input *ui.TesterTextInput) { draftComposition = input.Capture() }); err != nil {
+		t.Fatal(err)
+	}
 	draftSeal, draftSealOK := captureEditorTerminalSeal(draftTab.Editor)
 	draftHost, draftAttach := draftApp.editorHostForMount(draftTab, nil, draftSeal, draftSealOK)
 	if !draftSealOK || !draftAttach(draftTab.View) { t.Fatal("draft owner host did not attach") }
@@ -1235,6 +1239,16 @@
 		draftTab.View != draftOwner || stackedCoordinator.ledger.used != (assetCharge{}) || stackedCoordinator.ledger.activeRecords != 0 {
 		t.Fatal("stacked draft refusal changed source/Patch/history/selection/Changed/reservations")
 	}
+	// AccessInfo.Value exposes confirmed text only. After every pure-check
+	// assertion, confirm the ORIGINAL native session without supplying text;
+	// a replaced editor/session must fail rather than recreate the expected draft.
+	if err := draftTester.TextInputNoFrame(func(input *ui.TesterTextInput) {
+		if input.Capture() != draftComposition { t.Fatal("pure stacked admission replaced the composing editor/session") }
+		if !input.EndFor(draftComposition) { t.Fatal("pure stacked admission did not retain the original composition") }
+	}); err != nil {
+		t.Fatal(err)
+	}
+	draftTester.Frame()
 	if info, ok := draftTester.AccessByRole(ui.RoleTextField, markdownCellBodyEditor); !ok || info.Value != "新草稿" {
 		t.Fatalf("pure stacked admission consumed the independent draft: %+v", info)
 	}
--- a/native/app/open_documents.go
+++ b/native/app/open_documents.go
@@ -301,6 +301,11 @@
 		result := a.flushTabResult(origin, "选择已打开文档")
 		switch result.kind {
 		case flushSeamErrorReported:
+			if currentRequest() && a.claimFlushRefusal(flushRefusalOpenDocuments, scope) {
+				// The seam already reported the refusal. Close only this picker;
+				// MyGo restores its still-mounted opener without discarding the draft.
+				a.closeOpenDocuments()
+			}
 			return false
 		case flushAuthorityLost:
 			if !currentRequest() {
```

**未运行与交接。** 本次 Go 调用 **0**，gofmt 调用 **0**；未执行 test / vet / build、定向测试、程序启动或 UI 实跑，也未执行任何已有 guard、launcher、旧 run。上面所有证据均来自静态读取、文件字节比较、SHA-256 与文本差异核对。Q1 测试身份和 Q2 四身份均为本会话 NOT_RUN，不能据此宣称 PASS。

Freeze-06 的 test FAIL、A9 15 PASS / 1 FAIL / 17 NOT_RUN、vet/build NOT_RUN 历史不变。本次未创建 Freeze-07、未续跑 test-s455-01、未更改 A17 或其余失败。下一步交预先具名的 X148 / X148u 独立静态复审；之后的冻结与分阶段运行仍按 R53 另行授权。本报告没有代替独审、测试回执或运行授权。
