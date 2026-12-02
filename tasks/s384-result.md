**两项均建议归为测试 oracle 缺陷，证据强（S368b 原始双阶段日志＋同断言隔离副本重现＋当帧 AT/焦点链/生命周期快照＋源码闭环），没有发现需要修正产品 Tab 路线或环境的证据。① ReadyButtonsAndListSequence：一次 Tab 实际到“折叠当前块”，设计包漏计源 Editor 的四个既有折叠按钮；最小修正面为 S315b `TARGET-SPEC.md` §3、对应测试清单及 `native/app/source_language_rename_tab_a15_test.go` 的边界 oracle，须由 Root 签后继。② ForeignInputsBlockTraversal：失败实际在取消 source preedit 后的 Frame，不在第一次导航；旧 SourceTarget 已失效，产品按既有合同关闭 presentation。最小修正面为同一测试文件的清理后 oracle（原 :237–238），应按旧目标是否仍有效区分恢复预期，不放宽产品 target 代际检查。尚不能确定 Root 是否另有意改变产品焦点政策或取消组合后的目标延续政策；本报告不替 Root 授权，后续未到达场景及 Windows 物理输入/IME/UIA 均无新增结论。**

S384｜星驰｜2026-11-29。只诊断；未改工程产品/测试源码、未改任何断言、未补 Focus/Click、未提交 Git。报告实际写在工程 `tasks/s384-result.md`，证据在 `tasks/s384-evidence/`。任务卡另指 goals 的 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s384-result.md`；该目录不在本会话可写根内，且没有归档工具，因此未写入 goals，须控制方归档。没有将工程落点冒称 goals 已交付。

**原件与取证范围。** 已读 HANDOFF、native/AGENTS、S368/S368b、S315b 设计包的 TARGET-SPEC/CURRENT-BEHAVIOR/FILE-SCOPE/REGRESSION-PLAN/test-cases，以及相关产品、Editor、vendor 源码。S368b run-03 的两项身份原始事件逐行只读提取在 [s368b-two-identities-extract.json](s384-evidence/s368b-two-identities-extract.json)，保留原路径和行号；原 JSONL 没有改写。

新运行在 [tree/](s384-evidence/tree/) 的独立普通文件副本上完成。1,399 件复制前像逐字节核对；只向副本测试插入观察调用及向副本 vendor 新增诊断函数，原语句和断言保留。诊断函数只读取当前 AT 树、focusOrder/group/tabStop、focused/focusChain、名称/源字段及 owner/presentation 状态，不派键、不移焦、不 settle 输入、不改 owner。增加的 `sourceRenameOriginalValid` 观察与现有校验相同，不采集新 SourceTarget；不据此修复旧目标。完整插入差异为 [diagnostic-only.diff](s384-evidence/diagnostic-only.diff)，新诊断函数在 [s384_diagnostic.go](s384-evidence/tree/native/vendor/github.com/egoist/mygo/ui/s384_diagnostic.go)。19 份原始快照均保留；[snapshot-summary.json](s384-evidence/snapshot-summary.json) 为派生索引。

**第一项：明确落在折叠按钮，不能再归因于 List 的 AT active descendant。**

S368b run-03 `01-gap-nine.jsonl` :23–27、`02-full-twenty-two.jsonl` :152–156 分别记录：List 的选中 row 已获 AT 焦点，随后要求“文档编辑区”失败。原日志未保存完整 AT 树，不能声称直接从旧日志知道实际落点。本次同输入相关源码、同断言的隔离重现补齐了这个缺口：

| 瞬间 | toolkit focused | AT Focus / 名称 | 证据 |
|---|---:|---|---|
| 取消→List 后 | 8991093869632110256 | 3207045875043055652 / `x → next · 1:19` | [08.json](s384-evidence/run-01-snapshots/08.json) |
| 下一次 Tab 前 | 8991093869632110256 | 同一 row | [09.json](s384-evidence/run-01-snapshots/09.json) |
| 下一次 Tab 后、原断言前 | 1357236724829276047 | 同 ID / `折叠当前块` | [10.json](s384-evidence/run-01-snapshots/10.json) |

最后快照的 AT 节点为 Button（platform Role=2，对应 ui.RoleButton=4），Bounds={X:260,Y:370,W:100,H:36}；`modal=0`、focusVisible=true。toolkit 和 AT 对实际按钮完全一致。完整 toolkit 祖先链为 `[1357236724829276047,13671127891003993198,129605765344249519,5787567320658542840,7561318531833391546,1]`；AT 树会略去无语义的祖先，不要求这两条链长度相同。源编辑区是另一 ID `8208993473051630297`，Bounds={X:252,Y:433,W:508,H:80}，确实未获焦。

同一当帧 focusOrder 的局部连续段为：`取消重命名 → List → 折叠当前块 → 展开当前块 → 展开全部 → 重新分析折叠 → 文档编辑区`。这些节点均 `tab_stop=true`、group=0，四个折叠按钮也在 Tab **之前**的 09.json 中存在；不是按 Tab 临时生成的窗口，也不是 disabled stop 或逐行 Tab。List 时 AT focus 报 row 是 vendor `ui/access.go::accessTree` 的选择行投射；离开 List 后该投射已经结束。

静态链路（行号为本次工程原件）：

- `native/app/plugins.go:336` 调用 `installConfiguredSourceFolding`；`source_folding.go:90` 为匹配的 Go 源安装 provider。`Adapter==nil` 仅说明走 source fallback，不表示没有折叠 provider。
- `native/app/view.go:80` 构建语言面板，随后 `documentView`；`:693` 附近的 nil Adapter 分支仍调用 `t.Editor.View`。
- `native/ui/editor/editor.go:187–191` 在 editor-input Box **之前**调用 foldControls；`folding.go:669–678` 明确构建上述四个 `ui.Button`，仅用 `e.compositionMulti` 决定禁用。`:226` 附近随后才构建“文档编辑区”Focusable Box。
- vendor `ui/runtime.go:1477` 依构造顺序登记未禁用的 focusable；`focusgroup.go:78` 给出 tabStop 规则；`input.go:1017` 将未消费的 Tab 交 `moveFocus`，`:1078` 起选择下一合法 stop。本次从 List 到第一折叠按钮符合该算法。

S315b [TARGET-SPEC.md](../.localtools/bodhi-continuation/a15-tabfix-design-20261127/TARGET-SPEC.md) §3 确实写“从 List 正向离开 → 到源‘文档编辑区’”，并声称从真实构造提出独立 oracle，但同节同时限定“按 toolkit 真实顺序”，要求独审确认，源码不能支持则交设计后继。固定 fixture 的“无额外面板”没有关掉 Editor 自带折叠按钮。这是设计 oracle 的遗漏，经新增测试照抄后暴露；不是把预期标签改用另一种 AT 读取方式就能解决。

建议 Root 签发精确后继：保留真实 Go provider、按钮可达性和普通 toolkit 顺序，局部边界改为以上固定连续段及其逆向，每步一键、未知 stop 即失败；同步 S315b TARGET-SPEC 与 test-cases/REGRESSION-PLAN 中边界描述及新增测试。不能把测试改成无限 Tab 到找到编辑区，也不能为了旧 oracle 在产品中隐藏按钮、改 focus group 或手工 Focus。本次并未执行这条更正路线，后续 empty/noop/error 仍因首场景 Fatal 没有到达。

**第二项：`:238` 是清理后的生命周期 oracle，题面“第一次导航后缺节点”不符合原始流。**

S368b `02-full-twenty-two.jsonl` :226、:227 **两次**记录原测试 `:233` 名称字段 found=true、Focused=true，随后 :228–229 才记录 `:238` found=false；`01-gap-nine.jsonl` 中顺序相同。工程原测试 :231–236 是 Tab/Shift+Tab 循环，:237 为 `cleanup(); tester.Frame()`，:238 才断言“恢复后仍在名称字段”。因此原失败不是 source-preedit 阻挡失效，也不是首次导航导致字段消失。

本次独立快照给出相同链条（下表中的 gen 为 Editor compositionGeneration；版本与选区代际是 Buffer 单调身份，不是字节内容）：

| 阶段 | presentation / activation / request | gen / version / selectionGen | 名称节点与旧目标 |
|---|---|---|---|
| fixture，设置 preedit 前 [01.json](s384-evidence/run-02-snapshots/01.json) | 2 / 1 / 2 | 0 / 0 / 1 | 可见、获焦；旧目标有效 |
| source preedit 后 [02.json](s384-evidence/run-02-snapshots/02.json) | 2 / 1 / 2 | 1 / 1 / 3 | 可见；输入屏障拒绝 |
| Tab 后 [04.json](s384-evidence/run-02-snapshots/04.json) | 2 / 1 / 3 | 1 / 1 / 3 | 同一字段仍获焦，source 不变 |
| Shift+Tab 后 [06.json](s384-evidence/run-02-snapshots/06.json) | 2 / 1 / 4 | 1 / 1 / 3 | 同一字段仍获焦，source 不变 |
| cleanup 后、Frame 前 [08.json](s384-evidence/run-02-snapshots/08.json) | 2 / 1 / 4 | 2 / 2 / 4 | 输入错误已清；旧目标明确 stale；上一帧 AT 节点仍在 |
| cleanup 后 Frame [09.json](s384-evidence/run-02-snapshots/09.json) | 3 / 2 / 5 | 2 / 2 / 4 | visible=false、presentation_current=false、rename=nil、owner=nil、名称 found=false |

08.json 的源字节已恢复为 `package p; func f(x int){ _=x }`、原选区 Anchor=Head=18、UndoDepth=RedoDepth=0；但旧 target 保存的 version=0、selectionGen=1、compositionGen=0，与当前 2/4/2 不同，`sourceRenameOriginalValid` 返回 `source target is stale or belongs to another editor`。这是有意防止 ABA 的身份语义，不能用“文本回来了”推导旧目标复活。

原始 Error 出口使 request 从 2→3→4，owner 指针也可被同一 original 的副本替换（`invalidateSourceRenamePreview`），但 rename dialog/field 和 presentation 没有换窗口。两次拒绝时源/名称状态的原测试断言均通过；允许的错误披露仍在。不能把 request 增加误判成运行了分析，也不能宣称 owner 指针全程不变。

源码闭环：`editor.go::SetMarkedText/markedInputAction` 开始组合，`native_input.go:388–425` 获取组并推进 generation；cleanup 是**测试直接发给源 Editor** 的 Escape，`editor.go:493–529` 取消组、clearComposition 并回滚临时内容；`native_input.go:438–452` 再推进 generation。`language.go:158–181` 的 CheckSourceTarget 无条件严格比较 revision/composition 身份，并在 requireSelection 时比较完整选区代际。名称 field 的 TabNavigation 在 `source_language_rename.go:244–257` 先过输入门再核原目标；输入未完成时 `checkSourceRenameFrame:377–380` 明确保留字段，输入恢复后 `:382–385` 发现旧目标失效便 retire 并 close。`source_language.go:242–255` release rename/清 owner/推进 activation 和 request；`source_language_ui.go:166–174` close presentation。下一帧不再构建字段，名称语义节点自然缺席，并披露 `重命名原目标已变化；请重新打开重命名`。

09.json 保留旧 toolkit focused ID `3160643769064471417`，但当前 AT Focus=0，AT 树中无该字段；这是面板退休后残留 ID 的观察，**不能称焦点已自动返回源或命名为新的产品失焦缺陷**。本片取消/退休后没有精确 opener 恢复合同。Tester.Access 读取同一个 Tester 最后一帧的语义树；不是错误窗口、modal 遮挡或晚到另一窗口，而是测试在合法退休帧对已销毁字段要求存在。

S315b §2 要求 SourceTarget 原选择等检查“不放宽”，§4 要求组合态与原 owner 边界及不重放旧 Tab；test-cases 的 ForeignInputs oracle 只要求**屏障期间**保字段/源状态及允许错误披露。产品 `checkSourceRenameFrame` 的注释更明确：pending 期间保留 native owner 和 accessible field，settled 后失效原目标要求显式 OPEN。原 :238 将“恢复后不重放 Tab”额外写成“旧字段必须还活着”，与上述合同相冲突。

建议在测试侧分离两个判据：屏障期间继续保留两次准确按键和原状态/错误断言；source-preedit 清理后断言旧 target/presentation 的合法退休、提示与未发生源提交/分析/旧动作重放，若继续导航应另显式 OPEN 建立新目标。其它 name-group/find/goto 等恢复预期按各自是否使原目标代际变化判断，不能将所有场景统一改为“字段不存在”。本次未运行到其它四场景，不能凭静态建议签其结果。若 Root 反而希望 source preedit 取消后保留旧名称窗口，需要另行产品设计与 owner 重绑定授权，不应修松 `language.go::CheckSourceTarget` 来迁就该断言。

**执行、输入身份与结论边界。**

两条新命令逐项单独执行，精确 `-run ^Test…$ ./app/`，均为 `-json -p 1 -parallel 1 -count=1 -timeout=180s -shuffle=off`，不含 failfast，不跑第三身份。原断言保留导致两项各自真实 FAIL、exit=1，未改签 PASS。run-01 原 :142 因新增观察行变为副本 :147；run-02 原 :238 对应副本 :251。[complete.json](s384-evidence/complete.json) 核对各一次 run/终态；[run-01.jsonl](s384-evidence/run-01.jsonl)、[run-02.jsonl](s384-evidence/run-02.jsonl)、各自 stderr、exit、command/launch/completion 全部保留。Fontconfig 不可写 cache 提示留在原输出；没有据它归因，也没有修环境换成绩。未另下 vet/build 命令；`go test` 自带编译/默认 vet 属本次测试子进程。

shell 从开始至父 wait 结束持续持 `flock -n 9` 于 `/tmp/levnote-native-go.slot.lock`；另一独立 open-description 竞争锁 exit=1。运行前、阶段前后与运行中 `/proc` comm/cmdline/stat 扫描，按宿主 PPid＋NSpid 绑定本命令宿主进程组，403 个样本无外来 Go 组，结束扫描为空。见 [slot.json](s384-evidence/slot.json)、[proc-monitor.jsonl](s384-evidence/proc-monitor.jsonl)、[slot-reconciliation.json](s384-evidence/slot-reconciliation.json)。时间窗约 06:16:20–06:18:09 UTC；采样有间隔，不冒称连续无盲区进程审计。

副本与工程原件运行前后 stat/SHA 均核同，1,399 个工程输入原件未改；副本与原件差异仅诊断插入和一个新增副本 vendor 函数，见 [original-integrity-and-copy-delta.json](s384-evidence/original-integrity-and-copy-delta.json)。另按 S368b 原冻结 1,452 件只读回核：1,451 件相同，唯一漂移为 `native/core/i18n/inventory_test.go`（其它任务已存在的测试后像）；本次没有更改/回滚该文件，也没执行 core/i18n 包测试。所有本次复制的 app、Editor、vendor、产品依赖与两项行为相关输入仍与 S368b 原冻结一致，详见 [s368b-input-reconciliation.json](s384-evidence/s368b-input-reconciliation.json)。因此本报告是新当前副本诊断，不能称整个 S368b 1,452 件输入完全同冻结重验。

A15-K12-TAB-001 仍 OPEN。本报告提出可复核的归因及最小修正面，没有修正、接受、独审签署或后续场景通过声明。下一步由 Root 裁定设计/测试修正授权及新冻结验证。
