**X148u 静态复审：PASS。Q1、Q2 两项可接受，可进入 Freeze-07 准备；本结论不构成 Go 运行授权或测试通过证明。**

复审者：星驰，X148 续审。日期：2026-11-30。全程只读，未运行 Go、gofmt、测试、vet、build 或旧运行脚本。

**1．写域与字节纪律：PASS**

独立读取 Freeze-06 清单并复算当前文件，没有仅采用 S458b 的审计结论：

- 六产品根的成员集合仍为 **568 件**，无新增、无缺失；**566 件逐字节内容 pin 不变，仅两件授权文件变化**。
- Freeze-06 中全部 **1,410 件 native 输入**也仅这两件变化；vendor、dependency-patches、examples 的成员集合均未变化。
- 产品总字节数由 **6,950,881 B** 增至 **6,951,925 B**，恰增加 **1,044 B**。
- 两件 before 均匹配 Freeze-06 pin；S458、S458b 的 before/after 快照分别与基线和当前盘上像直接字节相等。

| 文件 | Freeze-06 | 当前后像 |
|---|---|---|
| `markdown_image_reference_app_test.go` | 108,033 B；`b2f3094cf9a432369135f7f0937225a4ea76e238a78af1de855700c05dd92b56` | 108,817 B；`9a38cbff3fe258bf71d942b408937cff880bda8568df5364a78f46d68f173002` |
| `open_documents.go` | 15,112 B；`d207cb5ab11470aeb97224388837172873ab577a4806af0baf2fcab47ae4622d` | 15,372 B；`7227dbf69d213a2a5eb0a115d7a0447f20eb4614c66c8858bdb412559c691adf` |

对[完整 diff](/home/hatch/workspace/projects/LevNote/tasks/s458b-evidence/freeze06-to-current.diff)逐 hunk 校验上下文并在内存回放，两个输出均与当前文件**逐字节相等**；从 before/current 重新生成的 unified diff，也与 S458、S458b 的逐文件 diff 及合并 diff 逐字节一致。合并 diff 为 **2,438 B**，SHA-256：

`f73e5f70bbf8e1ed07fd5f449c54ef6c79dd48c8eac6ea2ca2f3472aae3e27cb`

身份与子例结构未变：Q1 文件的 **18 个顶层 Test 名称及唯一一处 `t.Run` 行完全相同**，目标函数之外逐字节不变。其余测试文件未变。四个 picker 目标身份所在的整个 [open_documents_test.go](/home/hatch/workspace/projects/LevNote/native/app/open_documents_test.go:434)匹配冻结 pin：**30,122 B**，SHA-256 `a70444047ded384477f2dfde2e83fe98ac53f06304633f4f65304a19ccc5444c`。没有修改测试达标。

**2．Q1 原 IME 组合断言：PASS**

[测试新增捕获](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1189)紧跟既有 `replaceMarkdownCellDraft(..., "新草稿")`。该 helper 使用 `Compose` 创建预编辑组合；三次 admission 之间没有再次输入、提交、取消或推进 UI 帧。实际 readiness 实现只观察 `v.draft` 并返回错误，不消费组合。

[三次检查及零副作用断言](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1217)整块与 Freeze-06 完全相同，保留了：

- 每次均为 `ResourceDraftNotReady/source-mutation-readiness`；
- 源 Snapshot、ChangeStamp、Version、SelectionSet、SelectionGeneration、History、dirty、Changed 和同一 View 不变；
- 全部被计数 IO 为零，ledger used 与 activeRecords 为零。

[末尾新增验证](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1242)发生在上述断言全部完成之后：先比较当前 `Capture()` 与原捕获相等，再调用**不接受文本参数**的 `EndFor(draftComposition)`，随后才 `Frame()` 并检查 `.Value == "新草稿"`。没有重输期望文本，也没有用焦点或存在性代替内容比较。

沿实际调用链核验，捕获及 `EndFor` 约束原 Tester、adapter、lease、composition session；平台层继续检查原组合的所有权和 generation/stamp。因此被替换、取消或提前结算的组合不能靠重新取得后继客户端蒙混通过。

`assets.go` 整件保持冻结内容，R51 顺序未动：**56,197 B**，SHA-256 `013ed2422548b196673f6f3185dee3737b608f50c9f6123348d16de8e47aaa52`。

有一项**非阻断的报告说明更正**：S458b 将底层提交路径描述为 MyGo `widgetTextInput.commitCompose()`，这不是该单元格的实际路径。实际为 `drawDraft → draft.View → nativeInputClient.UnmarkText → Editor.UnmarkText → settleSingleInput → EndCompositionGroup`。见 [nativeInputClient](/home/hatch/workspace/projects/LevNote/native/ui/editor/native_input.go:310)与[组合结算](/home/hatch/workspace/projects/LevNote/native/ui/editor/confirmed_change.go:323)。真实机制满足 R53；后继记录应补充此更正，保留原审计材料。

**3．Q2 picker 早退分支：PASS**

[唯一产品增量](/home/hatch/workspace/projects/LevNote/native/app/open_documents.go:300)位于选中当前文档的 `flushSeamErrorReported` 分支；新增条件成立才关闭 picker，随后仍无条件 `return false`。文件其他分支与 Freeze-06 完全一致。

重入保护逐路径成立：

| 情形 | 旧调用栈的结果 |
|---|---|
| 原请求、原 picker 仍有效 | `currentRequest()` 与 claim 均通过，关闭该 picker |
| 同 generation 内重入另一次 activation | family token 已替换，旧 scope 失效 |
| 关闭后重开 picker，即使复用原 handles | generation 已变化，旧请求不能关闭后继 |
| picker 已关闭 | `p.open` 检查拒绝 |
| shutdown、restore、config 或 source session 边界改变 | lifecycle 检查拒绝 |
| scope 已终结 | current/claim 拒绝重复收尾 |

判据见 [currentRequest](/home/hatch/workspace/projects/LevNote/native/app/open_documents.go:260)与[令牌及生命周期实现](/home/hatch/workspace/projects/LevNote/native/app/app.go:291)。检查、claim 和 close 之间没有新的外部回调；`CancelFocus` 仅清理待应用焦点请求，不执行焦点回调，因此没有在检查后再次重入、误关后继的窗口。

错误仍由既有 `flushTabResult` seam 报告；新增分支没有第二次 report、额外 Flush、release、文档修改或直接 Focus。close 只清 picker 临时状态并递增 generation；原编辑上下文通过既有 [overlay restoreFocus](/home/hatch/workspace/projects/LevNote/native/vendor/github.com/egoist/mygo/ui/scope.go:145)恢复，且仅在原焦点已消失、opener 仍挂载时恢复。后继请求不经过旧栈 close，也不会被旧栈取消焦点请求。

**4．接受与 Freeze-07 边界**

两项静态接受，**没有源码最小修正项**。可进入新冻结代准备，但必须落实 [R53 冻结与运行规定](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r53-20261130.md:26)：

- 新建 Freeze-07、新证据及分阶段独立 run 目录，不续跑 `test-s455-01`。
- 保留六产品根、28 条 test 命令、全深度身份和原 SKIP/A8 合同；**其余 27 包先行，完整 app 包最后只跑一次**。
- 新命令顺序、五项允许的失败特征、限定判定器须在运行前钉存并独立预检；**严格审计与限定判定分开钉存、分别出账**。
- A9 33 身份及 Q2 四身份必须实跑通过；其余 27 包全部退出 0。app 如失败，只有全部 FAIL 同时匹配 R53 指定身份及现象，且完整性、守卫均合格，才可记“A9 限定通过；app 全套 FAIL”。新失败、同名异因、超时或证据不全均停止。
- 后续 test、vet、build 仍须分段具名授权和独立复审。

本次相关运行结果全部为 **NOT_RUN**。Freeze-06 原有 FAIL、A9 **15 PASS / 1 FAIL / 17 NOT_RUN** 及 vet/build NOT_RUN 历史保持不变。

**报告未能落盘：**goals 任务目录与项目 `tasks/` 均实测 `ST_RDONLY=true、W_OK=false`，两处均无 `x148u-result.md`。未尝试绕过只读权限；以上为完整可复制的 X148u 报告。