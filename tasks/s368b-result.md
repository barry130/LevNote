# S368b｜星驰｜A15 Tab 接续验证｜2026-11-29

**9 项补查完成：7 PASS / 2 FAIL；随后同一冻结输入、同一持续持有的独占 Go 槽下，完整 22 身份新全跑完成：20 PASS / 2 FAIL / 0 SKIP / 0 NOT_RUN。两阶段失败均为 `TestA15TabfixReadyButtonsAndListSequence` 和 `TestA15TabfixForeignInputsBlockTraversal`，其余逐身份结果列于下表。各阶段实际执行集合与事前白名单相等，S374 的 3 个 app 新身份、6 个 Scene 新身份均未执行。仍缺两项失败的后续裁定/修正后验证、控制方具名的独审与接受；app 全包回归按 R37 延后，A15-K12-TAB-001 仍 OPEN。本次没有修改任何产品/测试源码，没有改断言换取通过。**

本报告实际落点为工程 `tasks/s368b-result.md`，证据为 `tasks/s368b-evidence/`。任务卡要求的 goals 归档绝对位置为 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s368b-result.md`；它不在本会话允许写入的工程与 `/tmp` 根内，且没有额外的任务归档工具，**尚未写入该 goals 目录，须由控制方归档，不能记为已交入 goals**。

## 签发、冻结与未授出的接受

已读 R37 Q2 全段、S368 报告及原始 `red.*` / `green-01.*`、修订 List helper、28 项登记、S374 报告和 `after.json`。本次运行依据为用户对 S368b 的明确接续派工；R37 本身未被冒充运行令。使用 live 工程实际后像，不写 A7 候选、validation6、旧证据或任何生产签署。未调用 Git、commit、push、gofmt、vet、独立 build、A8 RED/GREEN、GUI/worker、打包或正式轮。测试正常编译 app 及依赖不等于执行被排除的 S374 测试。

28 项输入逐项核对，全部满足重新签发口径。其中两个产品文件绑定 S368 停写后像，其余只读项沿原 pin，`workbench_chrome.go` 单列新 pin，不覆盖旧登记：**8,521 B / `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec`**。S374 八文件实际字节也全部与其保存后像相同。四文件如下：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/ui/editor/editor.go` | 41493 | `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb` |
| `native/app/source_language_rename.go` | 28651 | `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` |
| `native/ui/editor/tab_navigation_a15_test.go` | 11908 | `18d0e607da2ac0f72e72426c3927239116c0d705efdf2dc81a2e08c1882a6c01` |
| `native/app/source_language_rename_tab_a15_test.go` | 18242 | `ebb6b1f384cdc2bb0faf0d4f182cf865f40ce264c84900d45051ae5bc20e87a6` |

有效运行代为 **run-03**。其运行前冻结清单共 1,452 件，覆盖六产品根、vendor、补丁资料、Go 模块文件、唯一入口及环境脚本、Go 主可执行件、S368/S374 原件等。`inputs-28-check.json` 逐项保存 expected/actual；`four-stopped-check.json` 保存四文件对停写副本核对；`frozen-inputs.json` 保存完整本次清单。每条命令前后重算全部清单 SHA-256；运行期间以 inotify 观察输入写入/增删/移动并核 stat 元组，结束及报告前再次核对，零输入变化。三代之间这 1,452 件字节也完全相等。没有在新运行中回填或回滚 S374。

执行者为本次具名的星驰 / S368b。当前派工没有给出独立审阅者姓名，执行者没有自行冒名绑定或把自查称为独审。冻结/重算是本次执行证据，**不是已有独审签署或产品接受**；控制方具名独审仍欠。

## 有效运行顺序与 JSONL 终态

所有 Go 均经 `bash .localtools/native-go.sh`；事前 `execution-plan-frozen.json` 保存精确 argv 和逐名白名单。四条测试命令均使用 `test -json -p 1 -parallel 1 -count=1 -timeout=300s -shuffle=off`，父监督上限每条 900s；以 `$` 收口的精确名称选择，不使用 `-failfast`，不运行 app 全包再过滤。第一条仅选 9 个补查身份，第二条重新完整选择全部 22 个身份；它们是两个独立阶段，未拼接成绩。两阶段失败各自留在原 JSONL；没有改码、补焦点或放宽 expected，再继续取得用户要求的其他身份终态及原已排定的既有回归。

| 顺序 | 阶段 | 事前白名单与实际核对 | 逐身份终态 | Go 退出码 |
|---|---|---|---|---:|
| 1 | 9 项缺口补查 | 全深度 9 = 9 | 7 PASS / 2 FAIL | 1 |
| 2 | 22 身份完整新全跑 | 全深度 22 = 22 | 20 PASS / 2 FAIL | 1 |
| 3 | 相关既有 app / T02 / 颜色 | 55 顶层、168 全深度 = 168 | 168 PASS | 0 |
| 4 | ui/editor 既有回归 | 顶层 166 = 166；原有子例全部运行并逐名留存，共 525 个父子身份 | 524 PASS / 1 原有 SKIP | 0 |

app 阶段的 168 包含父身份及子身份，不是 168 个顶层测试。ui/editor 的 524/1 同样包含父子身份；唯一 SKIP 为既有 `TestRenderAcceptance`，原条件是未设置 `LEVNOTE_EDITOR_SCREENSHOT_DIR`，本次未开启额外验收截图任务、未新增 SKIP。ui/editor 事前冻结完整 166 顶层及其现有子例执行政策；525 个全深度实际身份逐名保存在审计原件中，没有把其动态子例冒称事前已逐名枚举。

四阶段 JSONL 均在 [run-03/](s368b-evidence/run-03/)，对应 `*-audit.json`、`*.stderr`、`*.exit`、`*-command.json`、`*-launch.json` 和 `*-completion.json` 全部保留。执行者另用独立解析脚本重读 JSONL 核对，结果见 [final-reconciliation.json](s368b-evidence/final-reconciliation.json)：每个实际 run 身份恰有一个终态、零多跑、零缺项；app 跨阶段 union 为事前允许的 178 个父子身份（65 顶层），亦精确相等。**该独立重解析仍是同一执行者自查，不是外部独审。**

## 新两阶段逐身份账

本表两列仅分别来自 run-03 的补查 JSONL 和 22 全跑 JSONL。补查未选入的 13 项不从旧账挪用；它们在第二阶段均重新实跑。无新增 `t.Run`，22 身份都是顶层。

| 包 | 身份 | 9 项补查 | 22 身份新全跑 |
|---|---|---|---|
| `ui/editor` | `TestA15TabfixIdleForwardAndBackward` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixSelectionDoesNotIndent` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixDefaultEditorStillIndents` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixModifiedTabDoesNotNavigate` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixMarkedInputRetainsOwner` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixMarklessRefusalRetainsOwner` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixForeignGroupRetainsOwner` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixPendingMultiRetainsOwner` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixNativeClientReplacementRejectsOldTab` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixNavigationGuardRejectsWithoutReplay` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixReadOnlyAndNoSuccessor` | 未选入此阶段 | PASS |
| `ui/editor` | `TestA15TabfixRepeatAndKeyUpDoNotEdit` | 未选入此阶段 | PASS |
| `app` | `TestA15TabfixPaletteToGenerateAndBack` | 未选入此阶段 | PASS |
| `app` | `TestA15TabfixReadyButtonsAndListSequence` | FAIL | FAIL |
| `app` | `TestA15TabfixKeyboardConfirmExactlyOnce` | PASS | PASS |
| `app` | `TestA15TabfixKeyboardCancelWithoutSourceEdits` | PASS | PASS |
| `app` | `TestA15TabfixEscapeOwnershipUnchanged` | PASS | PASS |
| `app` | `TestA15TabfixForeignInputsBlockTraversal` | FAIL | FAIL |
| `app` | `TestA15TabfixStalePresentationCannotNavigate` | PASS | PASS |
| `app` | `TestA15TabfixPendingPreviewAndDisabledStops` | PASS | PASS |
| `app` | `TestA15TabfixFocusVisibilityLightDark760` | PASS | PASS |
| `app` | `TestA15TabfixNameBudgetAndPreviewSealUnchanged` | PASS | PASS |

机器可读新账为 [results-22-new.json](s368b-evidence/results-22-new.json)。**S368 旧账独立保持 13 PASS / 1 FAIL / 8 NOT_RUN**，保留于原 `tasks/s368-evidence/results-22.json` 及本次只读重核的 `old-ledger-separate.json`；旧 RED 行为失败、green-01 原失败、当时槽冲突及停线理由均未被改写。

## 两项新失败：事实与停止修正边界

1. **`TestA15TabfixReadyButtonsAndListSequence`**：补查与全跑都在 `scenario ready` 的下一步失败。修订后的 helper 已在“取消→预览 List”通过，原始输出给出选中 row `Focused=true / Selected=true` 且容器 toolkit focus 检查通过；随后一次 Tab 的 oracle 要求“文档编辑区”，实际该字段 `Focused=false`，在 `source_language_rename_tab_a15_test.go:142` 失败。该字段当帧 Bounds 为 `X=252,Y=433,W=508,H=80`；未以这一矩形自行推断焦点到了哪儿或归因。后续 empty/noop/error 分支因本身份 Fatal 未展开，不能由这个顶层 FAIL 说成四场景均已覆盖。原 green-01 的 List helper 失败仍是旧失败，本次不是对其倒签 PASS。
2. **`TestA15TabfixForeignInputsBlockTraversal`**：补查与全跑都在首个 `source-preedit` 场景、第一次导航后的名称字段检查失败，位置 `:238`；`tester.Access("本文件符号新名称")` 返回未找到、零值语义节点。未将这推导为确定的产品根因，也没有修改 fixture、错误出口或 owner 断言。source-retained、name-group、find、goto 等该身份后续循环未到达，仍不能宣称已覆盖。

两项都在两个新阶段独立重现，逐项终态完整但不是通过。后续需要有权者对实际焦点路线、source-preedit 引起的 presentation/owner 生命周期与独立 oracle 裁定；若需改产品或测试，应另签写权及新冻结代。本执行者已停止在验证证据，不做任何源码修正或额外探索性 Go 重跑。

## S374 排除核对与回归边界

开跑前从 S374 的 `after.json` 按 `added_top_level_names` 枚举，并逐名核对实际源码声明各一处。以下全为排除项，不以宽前缀运行：

| 包 | 禁止执行的新身份 |
|---|---|
| app | `TestHostFindFocusAdmissionOrderAndOwnedErrors` |
| app | `TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects` |
| app | `TestHostFindFocusRequestDoesNotCrossCurrentOwner` |
| modules/graphview | `TestSceneHostFindFocusReadyLoadedLabel` |
| modules/graphview | `TestSceneHostFindFocusLoadingFailureAndMissingProvider` |
| modules/graphview | `TestSceneHostFindFocusRefreshReleaseAndLateCompletion` |
| modules/graphview | `TestSceneHostFindFocusBufferIdentityAndVersion` |
| modules/graphview | `TestSceneHostFindFocusTruncationAndReadableDetail` |
| modules/graphview | `TestSceneHostFindFocusRepeatedObservationPreservesState` |

排除清单见 `run-03/s374-excluded-identities.json`。所有有效 JSONL 的 run/terminal 全集合交集为空；前两次中止代原 JSONL 也没有执行这些身份。没有对 GraphView 测试包下命令，没有 A8 RED/GREEN/vet/build。S374 代码仅作为实际并行后像/依赖编译存在，**不构成 A8 行为接受**。

相关 app 白名单事前按 `source_language_rename_test.go`、`source_language_rename_controls_test.go`、`source_language_rename_lifecycle_test.go`、`source_language_lifecycle_test.go`、`command_palette_test.go`、`workbench_theme_test.go` 的具名既有测试及 `TestSyntaxPalettesMeetContrastAndFollowTheme` 冻结，父子全名见 `execution-plan-frozen.json`。T02 两项 `TestCommandPaletteKeyboardFilterExecuteAndEscape`、`TestCommandPaletteStaleActionAndModalLifecycle` 均 PASS；`TestWorkbenchThemeReadableColors` 及 light/dark、另外两个主题持久化测试和 syntax 颜色测试均 PASS。

新 `TestA15TabfixFocusVisibilityLightDark760` 在两个新阶段均 PASS，各自保存浅/深主题五停点共 10 张 PNG，目录独立，未覆盖；它们是现有 Tester/ring 断言和模型截图，不是物理输入、真实 DPI、UIA/读屏或整体无障碍接受。**156 对比度非回退不重跑、不重算、不扩大口径**：仅保留 S368 的 156/156 原成绩及其原低值/HOLD，作为独立旧账。app 全包回归明确为 **DEFERRED**，待 A8-S1 执行获准后由控制方另排。

## Go 槽、守卫恢复与三代原件

每代启动前均先由 shell 持 `flock -n 9` 于 `/tmp/levnote-native-go.slot.lock`，fd 9 跨整个 Python 监督生命周期持有；没有并行启动 Go。run-03 的另一个独立 open-file-description 竞争锁返回 1，说明不能同时取得锁。运行前与每阶段前/后扫描 `/proc` 的 comm/cmdline/stat/status，父 wait 结束才进入下一条。有效代共 154 次运行中采样，无外部 host process group；inotify 无输入写事件，父 wait 与最终摘要核对完成。具体守卫与原始采样在 `slot-*.json`、`namespace-and-lock-preflight.json`、`host-process-group-selftest.json`、`proc-monitor.jsonl` 和逐阶段 proc 原件。

原环境中 `Popen.pid` 使用内层 PID，而挂载的 `/proc` 暴露宿主 PID；`/proc/<go>/ns/pid` 又可能不可读。先后两次证据守卫中止全部保留，没有掩去，也未把它们拼入有效成绩：

- **初代（证据根目录）**：误把本次 local PID 7 / host PID 35239 的同一条完整 argv 判成 foreign，启动后约 0.08 秒终止本进程组，wait = -15，stdout/stderr 均零字节、零测试 run/terminal。原文件虽名为 `STOP-go-slot-overlap.json`，内容实际是本命令的 host/local PID 别名，**不是已证明的真实外部重叠**。执行器错误及更正解释另存 `first-generation-classification.json`，原件不改。
- **run-02**：改用命名空间信息后，因读取 `/proc/36651/ns/pid` 权限拒绝而 fail closed，终止本进程组，wait = -15。JSONL 已出现 List 身份的一次 run，**无任何测试终态**；不能称没启动测试，也不能称有 PASS/FAIL。原件及 `STOP.json` 保留，原因另存 `second-generation-classification.json`。没有足够证据把这一代签成独占验证。
- **run-03**：新建 create-only 目录，输入不变；用自身宿主 PPid 与 `NSpid[-1]` 绑定直属子进程，随后按内核全局 `/proc/stat` process group 识别所有本命令后代，不依赖目标进程的 exe/ns symlink。开 Go 前以两个独立 sleep 进程组实测绑定与区分，并验证竞争锁拒绝。所有产品测试只从此代 JSONL 计成绩，时间窗为 2026-11-29 **06:05:18–06:05:45 UTC**（测试 JSONL 的 +08:00 时标为同一时刻）。这是 100ms 等待加读取耗时的进程采样与 flock 证据，不宣称连续无盲区的宿主进程审计。

日志中原 Fontconfig “No writable cache directories”输出完整保留；没有删除或改作测试终态。初代与 run-02 不构成额外产品修订，守卫脚本只在新证据目录中迭代，原文件均未覆盖。

## 交回与仍欠项目

- 本片交付：28 项/四停写后像与 S374 后像核同；9 项补查完整终态；同一有效冻结/持锁窗内 22 项完整新终态；精确 app 白名单及 S374 排除核对；相关既有 app、ui/editor、T02 与颜色回归；原中止/失败及截图、双流、退出码、父 wait/进程与输入守卫原件。
- 未交付/仍欠：两项新 FAIL 的有权裁定与必要修正后重新冻结验证；控制方具名独审者及同源独审/接受；app 全包回归；后续另签的集成门与 Windows 物理键盘、IME、UIA/读屏/DPI；goals 归档。
- `A15-K12-TAB-001 = OPEN`。本报告没有接受 A15/B6、A8、A7、A17/L5、Windows/发行或 X61，也没有触碰 GIT_HOLD。

最后核对见 [final-reconciliation.json](s368b-evidence/final-reconciliation.json)，新账见 [results-22-new.json](s368b-evidence/results-22-new.json)，逐件新证据摘要见 [evidence-index-final.json](s368b-evidence/evidence-index-final.json)。
