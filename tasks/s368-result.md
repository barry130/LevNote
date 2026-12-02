**修复尚未完成，交付为停线 WIP。** 两处产品修复及 22 个指定测试身份已落地；实跑逐项终态为 **13 PASS、1 FAIL、8 NOT_RUN**（下表完整列出），不是 22 项通过。仍缺 List 焦点观测修订后的运行、其余八项运行、受影响全包回归、同源独审及后续接受；运行期间发现只读依赖漂移，依“设计与现状不符即停”的约束停止，没有自行改设计口径。156 条对比度数学非回退核验为 156 PASS，原低值及 HOLD 不关闭。A15-K12-TAB-001 保持 OPEN。

S368 / 星驰，2026-11-29。报告在仓库 tasks/s368-result.md；证据在 tasks/s368-evidence/。已消费 S315b 设计包各规格、22 身份及 156 基线、A15 -02 准备包、-03 后继和 X87 的 a15-rereview-result.md、R2-16 及 native/AGENTS.md。X87 PASS 仅为 -03 准备包修订层，不是产品接受。本次按用户新指令实施，不等待 A7 行为验收。

本次只写以下四个工程文件，以 apply_patch 逐文件修改；没有脚本批改源码。原两份产品文件均为 UTF-8 无 BOM、纯 LF；停线后仍保持该编码/BOM/EOL，未改原行字节。

| 文件 | 增量 |
|---|---|
| native/ui/editor/editor.go | 增加默认 nil 的 TabNavigation；准确无修饰 Tab / 仅 Shift+Tab 先过 InputActionError，再调当前宿主门一次；拒绝保原错误并消费，通过则沿原 finish 返回 false 给 toolkit。保留 Escape 和普通 Editor 缩进。 |
| native/app/source_language_rename.go | 名称字段唯一 opt-in；捕获 dialog/field/buffer/presentation，依次核当前身份、输入门、原源 owner 和当前 request；不捕获会自然更新的 epoch/request，不排动作或调用 Focus。release 清回调。 |
| native/ui/editor/tab_navigation_a15_test.go | 12 个新顶层身份，无子测试。 |
| native/app/source_language_rename_tab_a15_test.go | 10 个新顶层身份，无子测试；真实 palette 自动字段初焦，之后通过 Tester.Key 导航，不用 Click/Focus 补救。 |

产品净增 35 行，没有删除原产品行。现有测试文件及其断言未改。两个新增测试文件与设计清单精确重名核验为 22/22，无额外身份。

**停线差异 S368-DRIFT-01。** 开工核对时设计包 source-evidence.json 的 28 个 live pin 全部相符。后续等待 Go 槽并核验颜色源时，发现 native/app/workbench_chrome.go 从设计 SHA256 `a26dab5690c0768ca2c3e1237ffd41d665356c06ea3097beb4a29b32cf612258` 变成 `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec`，8547 → 8521 bytes，mtime 为本轮期间 2026-11-29 13:29:03 +08:00。差异是 activity-search 的 ShowPlugins 分支删除了 `a.ShowPlugins = false`；这不是本任务的写入，未修改、回滚或采纳其产品政策。

设计包 FILE-SCOPE.md 明列 workbench_chrome.go 为只读依赖，并写明“任何前像漂移都需要新设计后继/重新签发，不覆盖已封存pin”。已按此停止新源码修改和后续 Go；未因为这一处不涉及颜色就自行忽略完整输入身份。最小接续条件是 Root 对该实际共享依赖后像重新签发/交代串行写窗及独占 Go 槽，然后在新证据代跑剩余验证。原设计包及 A7 候选、validation6 均未写入。详见 readonly-dependency-drift.diff 和 source-after.json。

**逐项真实终态。** 下列 PASS/FAIL 仅来自 green-01.jsonl 的每个 Package::Test 终态，不从退出码推导；ui/editor 包实际 PASS，app 包实际 FAIL。两个包前缀分别为 levnote.local/native/ui/editor 与 levnote.local/native/app；零新 SKIP。最后八项已编译进入 App 测试二进制，但因 -failfast 没有执行，不能写成 FAIL 或 PASS。

| 包 | 测试身份 | 结果 |
|---|---|---|
| ui/editor | TestA15TabfixIdleForwardAndBackward | PASS |
| ui/editor | TestA15TabfixSelectionDoesNotIndent | PASS |
| ui/editor | TestA15TabfixDefaultEditorStillIndents | PASS |
| ui/editor | TestA15TabfixModifiedTabDoesNotNavigate | PASS |
| ui/editor | TestA15TabfixMarkedInputRetainsOwner | PASS |
| ui/editor | TestA15TabfixMarklessRefusalRetainsOwner | PASS |
| ui/editor | TestA15TabfixForeignGroupRetainsOwner | PASS |
| ui/editor | TestA15TabfixPendingMultiRetainsOwner | PASS |
| ui/editor | TestA15TabfixNativeClientReplacementRejectsOldTab | PASS |
| ui/editor | TestA15TabfixNavigationGuardRejectsWithoutReplay | PASS |
| ui/editor | TestA15TabfixReadOnlyAndNoSuccessor | PASS |
| ui/editor | TestA15TabfixRepeatAndKeyUpDoNotEdit | PASS |
| app | TestA15TabfixPaletteToGenerateAndBack | PASS |
| app | TestA15TabfixReadyButtonsAndListSequence | FAIL |
| app | TestA15TabfixKeyboardConfirmExactlyOnce | NOT_RUN |
| app | TestA15TabfixKeyboardCancelWithoutSourceEdits | NOT_RUN |
| app | TestA15TabfixEscapeOwnershipUnchanged | NOT_RUN |
| app | TestA15TabfixForeignInputsBlockTraversal | NOT_RUN |
| app | TestA15TabfixStalePresentationCannotNavigate | NOT_RUN |
| app | TestA15TabfixPendingPreviewAndDisabledStops | NOT_RUN |
| app | TestA15TabfixFocusVisibilityLightDark760 | NOT_RUN |
| app | TestA15TabfixNameBudgetAndPreviewSealUnchanged | NOT_RUN |

真实行为 RED 在未修改两个产品文件的 live 前像上执行：同一 PaletteToGenerateAndBack 身份在“Tab edited the name instead of navigating”处 FAIL，非编译失败。原 stdout/stderr/exit 保存在 red.*；这次没有另建独立原前像工作树，不能称隔离前像 RED。修复后该身份实际 PASS，覆盖自动名称初焦→生成→名称→面板外已打开文档→名称，以及正反名称选区，源文档不变。

green-01 的 FAIL 在 ready 预览的“取消→List”观测处：List 的语义 Focused=false。测试错误地将 AT 焦点等同容器焦点。只读核对 vendor ui/access.go 的 accessTree 可见，List choosing rows 会将可访问焦点转到所选 row，而 buildList 仍令 owner 持工具包焦点。因此仅修订新增测试 helper，同时要求选中 row.Focused/Selected 及 tester.Focused(该 row 内的已知标签)，空 List 仍要求容器 Focused。没有改变预期 Tab 路线、产品 List 或 disabled 规则。该 helper 修订发生在停线前，尚未重跑；原 FAIL 原样保留，不得据源码推断改签 PASS。App 完成、取消、Escape、owner、预算及可见 ring 尚没有本轮运行结论。

**Go 槽与执行边界。** 所有实际 Go 调用只用 bash .localtools/native-go.sh，包选择仅 ./app/ 与 ./ui/editor/，没有 ./...。准确 argv 在 evidence/commands.txt。RED 使用 -json -count=1 -timeout=180s；GREEN 使用 -json -p 1 -parallel 1 -count=1 -timeout=300s -failfast。两次真实退出码均 1，逐项结果另账。

首次 RED 前通过 /proc/*/exe 枚举得到空集合，但本环境该读取不可靠；它不能证明独占。后续改用 comm/cmdline。GREEN 启动前真实 comm/cmdline 检查为空；运行中观察到 S369 的私有 A13 副本分别有 Go PID 7936、14060，其中第二轮与本任务 Go PID 14011 重叠，原件分别留在 go-slot-conflict*.json。GREEN 结束后准备重跑时仍检测到 PID 14060，故没有启动 green-02，留存等待快照。在等待期发现 S368-DRIFT-01，按设计停止。没有向其他会话发信号，曾准备在冲突时停止自己的 RED，但进程枚举时该次已自然结束、未发出 kill。两次运行均不满足完整的独占 Go 槽证据，不能用作正式门禁或同冻结接受。

日志含 Fontconfig 的“No writable cache directories”原始提示，未删除。尝试系统 gofmt 时 shell 返回 127（command not found），没有运行 formatter，没有改源；未绕开唯一 Go 入口调用原始 Go 工具。测试源码已由 GREEN 编译，但未做格式化验收，最新 helper 尚未重新编译。没有运行受影响全包、vet/build、正式轮、GUI/worker、打包或签生产件。

**156 条非回退。** contrast-156.json 完整逐 ID 保存原记录、未舍入比值、独立 sRGB/alpha 重算、delta 和结果，156 PASS/0 FAIL；最大浮点差约 1.78e-15。基线 CSV 与 -02 原件逐字节相同，SHA256 `0cea4b5b03a867819bea05558446c082357248d25612e3b8e3455a5b1fd253c5`。主题、syntax、Editor 绘制、paint/color 原 pin 相符；vendor widgets/theme 与候选原字节相同；虽 workbench_chrome.go 整文件漂移，workbenchActivity 颜色消费函数仍逐字节一致，差异仅为上述行为行。此项仅证明原 156 数值及颜色消费无回退，不证明新可达停点 ring、遮挡、真实 DPI 或无障碍通过。108 文字记录、48 非文字记录、其中 30 个低值及原 NOT_ASSESSED/HOLD 均保留。

交接证据含产品前像、四文件停线副本、28 源后像核验、22 项机器可读结果、原始运行流/退出码及槽冲突记录。最终仍需同一重新签发输入下的完整 22 项、既有两包回归、T02/颜色测试、独审及按后续授权执行的门禁；Windows 物理键盘/IME/UIA/读屏/DPI 留 B4/B6。没有把本次局部 PASS 作为 A15/B6 接受，也没有触碰 A9/A10/A11、A13 写域或修改 A7/validation6 历史材料。
