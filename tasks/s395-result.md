**S395（星驰）｜两项 oracle 已按授权修正并停写：ReadyButtons 改为固定七站、正向六个单 Tab／逆向六个 Shift+Tab 的即时逐站断言；ForeignInputs 仅 source-preedit 清理后改为旧目标失效、面板／名称节点消失、精确提示与无源提交／分析／旧动作重放。22 身份逐项均为 NOT_RUN（下表），相关 app／T02／颜色／Editor 回归也均 NOT_RUN，没有 Go JSONL 终态或新 PASS／FAIL。新建 1,472 项实际后像冻结清单，R37 的 28 项、四文件停写后像及 S374 pin 均核同；尚未启动 Go、未持有运行槽。停止原因是 source-retained 原清理后断言与静态代际合同不符，后继设计要求该场景在运行前核定并具名复审；已向控制方提请核定，未擅改该场景或绕过门。仍缺此项控制结论、X134 对实际后像／场景合同的前置核定、22 身份与回归实跑、X134 结果独审及片级接受。A15-K12-TAB-001 保持 OPEN。**

授权为本次 S395 用户派工与 R39 Q2／Q4；执行者为 S395。独立复审者 X134（星驰）已由 Bodhi 在 S387 简报预先任命。已读取 X134 的实际报告，**其 PASS 仅覆盖 S387 三件设计文档**，不覆盖本次测试后像、具体场景合同或运行结果；本执行者没有自称已独审。

已实读 R39、R37、S387 后继三件、S384 报告与相关诊断事实、S368b 报告及更正补充。原件均未改写。S368b 的 20 PASS／2 FAIL 等历史成绩没有纳入本轮成绩；原 source-preedit 失败发生在 cleanup／Frame 之后，两次屏障检查此前通过，未再沿用被更正的失败时点描述。

实际报告为工程 [tasks/s395-result.md](/home/hatch/workspace/projects/LevNote/tasks/s395-result.md)，证据为 [tasks/s395-evidence/](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/)。指定 goals 路径 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s395-result.md` 不在本会话可写根内，审批策略为 never，且没有可用归档工具；**尚未写入 goals，须控制方归档，不能记为 goals 已交付**。

工程写域与后像可审：

| 项目 | 实际结果 |
|---|---|
| 唯一工程写文件 | `native/app/source_language_rename_tab_a15_test.go` |
| 唯一变更函数 | `TestA15TabfixReadyButtonsAndListSequence`、`TestA15TabfixForeignInputsBlockTraversal` |
| 修改方式 | 先逐文件读取，再 apply_patch；未用脚本批量改工程源码 |
| 原文件 | 18,242 B；SHA-256 `ebb6b1f384cdc2bb0faf0d4f182cf865f40ce264c84900d45051ae5bc20e87a6` |
| 停写后像 | 21,762 B；SHA-256 `4fed602fbc823bb24ed85d54efb23042fa04ebb18e35f8e7acb5ad5211a9aeb1` |
| 编码／EOL | 前后均 UTF-8 无 BOM、LF，末尾换行保留 |
| 非授权部分 | imports、其他函数逐字节相同；屏障循环及其断言逐字节相同；其它四场景的 setup／cleanup 逐字节相同 |
| 只读范围回核 | 比较 8,434 个原文件，唯一内容变化是上述授权测试文件；0 缺失、其它原件内容均相同 |

对应原件为 [write-stop.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/write-stop.json)、[authorized-only.diff](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/authorized-only.diff)、前像／停写副本及 [post-write-integrity.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/post-write-integrity.json)。8,434 项覆盖当时 native 全部普通文件、原／后继设计目录、S368b 与 S384 证据；该内容比对不冒充运行期独占或独立审查。

ReadyButtons 对 ready／empty／noop／error 四个独立 fixture 保留原确认按钮可用性及名称／生成／确认／取消路线。到取消后明确断言初始站，再以十二条显式 a15Tab 调用验证七站往返：

`取消重命名 → List → 折叠当前块 → 展开当前块 → 展开全部 → 重新分析折叠 → 文档编辑区`

每个调用只派发一个键，立即调用现有焦点与状态 helper；逆向严格倒序六键回取消。没有循环找终点、手工补焦、隐藏按钮、改焦点组或激活折叠动作。原 List helper 保持原字节，List 仍只占一站。上述是实现后的静态核对，四场景均尚未实跑。

ForeignInputs 的 source-preedit 分支在开始组合前保存源状态、旧 SourceTarget、名称 Buffer／字段及 presentation；复用现有受控 analyzer-start seam 并立即释放等待，仅观察真实分析启动。组合建立之后包装源 OnChange 计数，仍调用原宿主回调。原两次屏障按键及断言保持原文。原源 Editor Escape 清理后验证输入屏障已消退且保存的 SourceTarget 校验失败；Frame 后验证旧 dialog／owner／字段及回调已释放、presentation 关闭、名称 AT 节点缺席、精确提示为“重命名原目标已变化；请重新打开重命名”。源临时文本只允许一次回滚通知，除合法单调版本／选区代际外的原源状态、历史、磁盘均保持；分析启动、队列、task／pending／action 均不得出现。再做一个有界后续 Frame，重复退休断言并检查 request／activation 不再变化，以检验旧动作没有恢复重放。没有自动 OPEN 或精确 opener 焦点承诺。该分支尚未实跑，不预签通过。

运行前发现并保留的合同差异为 **source-retained**：

| 观察对象 | 静态事实／限制 |
|---|---|
| 原测试 setup | 原源 Buffer 上 `SetMarkedText(MaxBytes+1)`，不更换 owner |
| 原清理后 oracle | 原源 Editor Escape，Frame，然后要求“本文件符号新名称”仍存在且获焦 |
| 实际代码链 | `editor.go::retainCompositionError` 在首个 size-limit 拒绝时设置 compositionBuffer 并推进 compositionGeneration；`cancelInputAction` 调用 `clearComposition`，后者再次推进 generation |
| 严格目标合同 | `language.go::CheckSourceTarget` 始终比较 composition 身份；字节未变不能恢复旧目标。清理后 `checkSourceRenameFrame` 可按失效原目标退休旧面板 |
| 结论边界 | 这是执行者的静态差异报告，尚无该场景运行终态；没有把 source-preedit 的新退休断言套用于 source-retained，也没有修改产品或放松目标校验 |

依据与逐项说明见 [scenario-contract-preflight.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/scenario-contract-preflight.json)。name-group 只清名称 Buffer 的 ordinary group，find／goto 只清各自宿主组合标志，原 fixture 不包含源编辑或源目标替换；三者的现有焦点 oracle 均保留，未预签结果。

停止执行的明文来源是后继 [test-cases.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:495) 的 source-retained `cleanup_expectation_freeze`：**“后续修正前从实际冻结源码确认该 fixture 的 retained transport 代际是否已推进，并由 X134 复核具体保留/退休预期，冻结后才能运行……未确认合同则停止该项修正/执行并交控制方。”** 同文件 [freeze_rule](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:538) 要求其它四场景在运行前具体验证并具名复审。X134 设计报告明确保留该运行前核定门，且说明设计 PASS 不授予运行资格。因此本轮只完成授权修正和可审冻结准备，未将静态差异改成新 oracle 或凭执行者自查启动 Go。已通过会话异步问题向控制方报告实际差异并请求该项核定；该结论仍待提供。

新代冻结和白名单准备完成，均 create-only 保存于本次证据目录：

| 对象 | 实际核对结果／范围 |
|---|---|
| R37 28 项 | 28／28 与允许的既有 pin 相等；本次授权测试文件不在这 28 项内，另按新后像绑定 |
| `workbench_chrome.go` | 8,521 B；SHA-256 `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec`，未回滚或替换旧登记 |
| 四文件停写核对 | 两产品文件及 Editor 测试沿原停写 pin；app A15 测试绑定本轮 21,762 B 后像；4／4 相符 |
| S374 | 八文件当前内容均与保存后像相同；九个新增测试名逐名在源码声明且事前排除 |
| 当前冻结 | 1,472 项：六产品根、vendor、依赖补丁、模块文件、wrapper／env／Go 主可执行文件及工具、裁定／后继／相关旧证据与本次固定计划等实际字节／stat |
| 完整定向集合 | 新设计 22 唯一顶层身份＝当前两个 A15 测试文件的声明；0 新子例 |
| app 回归 | 当前六份相关既有测试源码＋syntax 颜色身份重新核定：55 顶层／168 父子身份；T02、主题／颜色包含其中 |
| Editor 回归 | 当前既有源码重新核定：166 顶层／525 父子身份；唯一允许的既有 SKIP 为 TestRenderAcceptance |
| 子例名单依据 | 仅在相关现有测试源码 SHA 与旧冻结相等、当前根声明集合也相等之后复用子例名字作为新 EXPECTED 集合；没有复用任何旧实跑成绩 |
| 输入再核 | 冻结后另一次全清单 SHA／stat 检查全部相等；未进入 Go 运行期，不宣称运行守卫已验证 |

原件为 [inputs-28-check.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/inputs-28-check.json)、[four-stopped-check.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/four-stopped-check.json)、[frozen-inputs.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/frozen-inputs.json)、[execution-plan-frozen.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/execution-plan-frozen.json)、[regression-current-source-check.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/regression-current-source-check.json)。

计划入口仅为 `bash .localtools/native-go.sh`，精确带 `$` 的逐名选择器；没有 app 全包后过滤。计划已按本次“真实 FAIL 即停”要求使用 `-failfast`，若将来获准执行而遇真实 FAIL，则保留该终态并停止新代，未执行项如实为 NOT_RUN，不接续回归或修断言重跑。该停止政策尚未实际触发，不能据静态预测登记 FAIL。唯一槽计划为 `/tmp/levnote-native-go.slot.lock` 的 flock，加 `/proc` 宿主／本地 PID 对应及进程组采样、父 wait、输入守卫；冲突先等待记录，运行时漂移或重叠停保全。

**实际槽纪律记录：本轮未启动 Go，未申请或持续占有 Go 运行槽，没有冲突等待、运行重叠或 Go 子进程退出码可报告。** 只读 `/proc` 快照未发现 Go 进程，见 [pre-run-readonly-check.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/pre-run-readonly-check.json)；这张快照不证明未来运行独占。没有伪造 slot-acquired／JSONL／exit 文件。未来开跑还须重新复核清单与名单、满足上述核定门，实际取得并保持锁；此处准备不替代真实运行。

22 身份的本轮逐项账如下。所有 NOT_RUN 都是未启动状态，**不是 JSONL 中的 Go 终态**，更不是 SKIP；原始测试 JSONL 尚不存在。

| 包 | 身份 | S395 状态 |
|---|---|---|
| ui/editor | TestA15TabfixIdleForwardAndBackward | NOT_RUN |
| ui/editor | TestA15TabfixSelectionDoesNotIndent | NOT_RUN |
| ui/editor | TestA15TabfixDefaultEditorStillIndents | NOT_RUN |
| ui/editor | TestA15TabfixModifiedTabDoesNotNavigate | NOT_RUN |
| ui/editor | TestA15TabfixMarkedInputRetainsOwner | NOT_RUN |
| ui/editor | TestA15TabfixMarklessRefusalRetainsOwner | NOT_RUN |
| ui/editor | TestA15TabfixForeignGroupRetainsOwner | NOT_RUN |
| ui/editor | TestA15TabfixPendingMultiRetainsOwner | NOT_RUN |
| ui/editor | TestA15TabfixNativeClientReplacementRejectsOldTab | NOT_RUN |
| ui/editor | TestA15TabfixNavigationGuardRejectsWithoutReplay | NOT_RUN |
| ui/editor | TestA15TabfixReadOnlyAndNoSuccessor | NOT_RUN |
| ui/editor | TestA15TabfixRepeatAndKeyUpDoNotEdit | NOT_RUN |
| app | TestA15TabfixPaletteToGenerateAndBack | NOT_RUN |
| app | TestA15TabfixReadyButtonsAndListSequence | NOT_RUN |
| app | TestA15TabfixKeyboardConfirmExactlyOnce | NOT_RUN |
| app | TestA15TabfixKeyboardCancelWithoutSourceEdits | NOT_RUN |
| app | TestA15TabfixEscapeOwnershipUnchanged | NOT_RUN |
| app | TestA15TabfixForeignInputsBlockTraversal | NOT_RUN |
| app | TestA15TabfixStalePresentationCannotNavigate | NOT_RUN |
| app | TestA15TabfixPendingPreviewAndDisabledStops | NOT_RUN |
| app | TestA15TabfixFocusVisibilityLightDark760 | NOT_RUN |
| app | TestA15TabfixNameBudgetAndPreviewSealUnchanged | NOT_RUN |

机器账为 [execution-status.json](/home/hatch/workspace/projects/LevNote/tasks/s395-evidence/execution-status.json)。既有 app 168 及 Editor 525 均为**计划身份数**，本轮执行数均为 0；T02 两项、颜色、主题、截图均未实跑。没有新增测试 SKIP，也没有把原允许 SKIP 预填为本轮终态。S374 三个 app／六个 Scene 身份从名单排除，实际也全部未执行；未对 GraphView 包下命令。app 全包继续 DEFERRED，旧 156 对比度成绩不重算、不扩大口径。

本轮没有修改产品、vendor 或其它测试，没有运行 Go／gofmt／test／vet／build、GUI／worker、打包或正式轮，没有 commit／push。GIT_HOLD、G1–G5、X61 及原有接受边界保持不变。两项改动与静态冻结可交 X134 检查；本轮未完成用户要求的实跑部分，原因与未执行集合已经如实保全。控制方处理 source-retained 未裁差异及运行前核定后，才能接续新代完整 22／回归、原始 JSONL 独审与 Root 片级接受。
