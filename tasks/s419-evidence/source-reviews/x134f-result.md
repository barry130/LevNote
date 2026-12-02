**X134 只读独立复审结论｜S412 / Freeze-03**

结论：**22 个 A15 身份的 13 PASS / 1 FAIL / 8 NOT_RUN 计数属实；停机、持锁和守卫记录与冻结口径一致。FAIL 定性为甲：文档编辑器与 R39 焦点遍历合同的产品集成缺口。** 失败证明预期按钮没有获焦，但日志没有记录按键后的当前焦点节点，因此不能据此断言焦点丢到了七站之外。没有证据表明这是无头焦点伪影；测试顺序、方向和起点均符合 R39。

**1. 计数与集合**

我从 [run-01 原始 JSONL](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/run-01/01-full-twenty-two.jsonl) 独立重建：冻结的 22 个身份中，14 个各有一次 `run` 和一次测试终态，结果为 **13 PASS / 1 FAIL**；其余 8 个没有 `run` 或终态，故为 **NOT_RUN**。没有测试身份 SKIP，也没有额外测试身份。日志另有 editor 包级 PASS 和 app 包级 FAIL，不能算作额外测试身份。

13 个 PASS 是：

- `ui/editor`：`TestA15TabfixIdleForwardAndBackward`、`TestA15TabfixSelectionDoesNotIndent`、`TestA15TabfixDefaultEditorStillIndents`、`TestA15TabfixModifiedTabDoesNotNavigate`、`TestA15TabfixMarkedInputRetainsOwner`、`TestA15TabfixMarklessRefusalRetainsOwner`、`TestA15TabfixForeignGroupRetainsOwner`、`TestA15TabfixPendingMultiRetainsOwner`、`TestA15TabfixNativeClientReplacementRejectsOldTab`、`TestA15TabfixNavigationGuardRejectsWithoutReplay`、`TestA15TabfixReadOnlyAndNoSuccessor`、`TestA15TabfixRepeatAndKeyUpDoNotEdit`。
- `app`：`TestA15TabfixPaletteToGenerateAndBack`。

8 个 NOT_RUN 是 `TestA15TabfixKeyboardConfirmExactlyOnce`、`TestA15TabfixKeyboardCancelWithoutSourceEdits`、`TestA15TabfixEscapeOwnershipUnchanged`、`TestA15TabfixForeignInputsBlockTraversal`、`TestA15TabfixStalePresentationCannotNavigate`、`TestA15TabfixPendingPreviewAndDisabledStops`、`TestA15TabfixFocusVisibilityLightDark760`、`TestA15TabfixNameBudgetAndPreviewSealUnchanged`。

运行命令只选择冻结的 A15 名单，虽包含 `./app/` 包路径，但有精确 `-run` 选择器；**没有执行 app 全包**。我只按 run-01 原件计数，没有拼入 S407 的 12 PASS；冻结计划也登记 `old_passes_imported: 0`。S374 九个禁跑身份与实际 run、terminal 集合的交集均为空。原始结果解析见 [results JSON](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/run-01/01-full-twenty-two.results.json)，禁跑名单见 [S374 清单](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/s374-excluded-identities.json)。

**2. FAIL 定性与证据链**

R39 Q2 明确要求这段固定路径逐站正向 Tab、再逐站逆向 Shift+Tab，且包含“文档编辑区”，见 [R39 裁定](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md:5)。失败身份的顺序和方向符合该要求；起点也不是临时手动补焦：fixture 在打开重命名前用 `tab.Editor.Focus()` 建立源编辑区焦点，重命名字段随后自动获焦，见 [测试源码](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename_tab_a15_test.go:18)。

该身份先完成 ready 预览、确认按钮、取消按钮和 List 路径；原始日志还逐站记录 List、四个折叠按钮、文档编辑区均为 `Focused:true`（第 155–164 行）。第 164 行确认文档编辑区获焦；第 165 行才发出首次 Shift+Tab；第 166–167 行显示“重新分析折叠”存在、可聚焦且未禁用，但 `Focused:false`，测试在 [第 150 行](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename_tab_a15_test.go:150) 报错。此次失败发生在循环的首个 `ready` 场景；后续 empty、noop、error 场景没有执行。

`Focused:false` 表示**目标按钮未获焦**。它不证明整个焦点系统没有焦点，也不证明焦点不在任何七站上：失败后的日志没有扫描其他节点。最后一个直接确认的焦点仍是文档编辑区。

产品源码给出了具体的事件交界：重命名名称字段有 `TabNavigation` 回调，校验通过后把导航交给 MyGo，见 [source_language_rename.go](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename.go:244)；文档编辑器没有对应回调。其 `handleInputAction` 对 Shift+Tab 将 `extend` 置真，进入 `outdent` 分支并返回已处理，见 [editor.go](/home/hatch/workspace/projects/LevNote/native/ui/editor/editor.go:1420)。MyGo 只有在按键未被处理时才进入通用 `moveFocus`，见 [input.go](/home/hatch/workspace/projects/LevNote/native/vendor/github.com/egoist/mygo/ui/input.go:1017)。编辑器自己的 A15 测试也分别验证了显式 `TabNavigation` 可双向导航，以及默认 Shift+Tab 保持编辑器焦点并执行原有编辑语义，见 [tab_navigation_a15_test.go](/home/hatch/workspace/projects/LevNote/native/ui/editor/tab_navigation_a15_test.go:59) 与 [第 96 行起](/home/hatch/workspace/projects/LevNote/native/ui/editor/tab_navigation_a15_test.go:96)。

因此，按 R39 Q2 规定的产品结果，**这是编辑器截获逆向 Tab、没有交给焦点遍历的实现缺口，归类甲**。这里的“产品缺口”是相对重命名对话框的新遍历合同；不是说编辑器默认 outdent 行为本身错误。若要维持该默认行为并取消文档编辑区这一站，则须由 Root 通过新的设计后继正式改定 oracle；现有 FAIL 不能直接归为乙。日志与源码已能解释此次失败路径，不支持将其定为丙。

**3. 执行纪律与停机核对**

- supervisor 在 fd 5 持有 `flock(LOCK_EX|LOCK_NB)`，锁路径、fd 与设备/inode 一致（88/1078）。我逐条核了 56 份试抢收据：**56/56 errno 11、独立打开、未获锁、完整等待，且子进程与 supervisor namespace 一致**。
- [全量守卫 JSONL](/home/hatch/workspace/projects/LevNote/tasks/s409-evidence/run-01/input-monitor.jsonl) 有 52 轮，每轮检查 1,540 个文件和 137 个目录；52 轮均 `ok`、零漂移、无不可读项。原始间隔登记为：耗时 0.409825266–2.823101485 秒，轮次启动间隔 0.424610462–2.894185384 秒，完成至下一轮启动空档 0.005249791–0.742580630 秒。这是串行实测记录，不是固定周期或原子快照保证。
- 辅助 `/proc` 记录有 181 轮，180 个可比较启动间隔中 85 个超过 250ms 目标；启动间隔实测 0.222047822–0.278055088 秒。不可见字段/条目观测共 3,432 次，属于重复观察，不能推成独立进程数；可见违规为零，但不据此声称全系统不存在其他 Go 进程。
- 收到真实 FAIL 后 supervisor 停止本席位进程组，没有继续后续身份或启动两组回归，符合“真实 FAIL 即停保全”。第一阶段被 supervisor 发送 SIGTERM，Go 子进程收据是 **exit -15**；supervisor 自身随后 exit 1。不能把它写成 Go 自然 exit 1。报告、收据与日志见 [S412 结果报告](/home/hatch/workspace/projects/LevNote/tasks/s412-result.md:34)。

**4. 后续建议与未运行项处置**

建议由 Root 另行授权产品侧最小修复：在重命名展示的焦点遍历期间，让文档编辑器把该段的 Tab / Shift+Tab 交给焦点遍历，同时保留对话框关闭后的默认编辑语义。R39 Q4 原写域仅限 A15 测试文件，故产品代码写域需另行明确；本复审不扩权、不修改文件。修复后应新建冻结代，不能在 S412 补跑或把本代 PASS 拼接进新成绩。

新代应从头执行完整 22 个 A15 身份；再按冻结顺序执行 app 相关/T02/颜色回归 **55 根 / 168 全深度**及 Editor 回归 **166 根 / 525 全深度**。遇到新 FAIL 仍按新代规则停止，未到达的项目留作 NOT_RUN，由后续获授权的新代完成。app 全包继续 DEFERRED，S374 九项继续禁跑。若 Root 选择保留文档编辑器对 Shift+Tab 的现有处理，则应先签发 R39 设计后继调整该站或方向，再冻结并运行新代。

本次只读审阅，未运行 Go，未修改文件，**不作片级接受**；等待 Root 核定。