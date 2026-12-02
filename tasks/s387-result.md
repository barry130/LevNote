**S387｜星驰｜2026-11-29：三件设计修订版已齐备，create-only 保存于新后继目录。与 S315b 原规格的差异为：① §3 将 List 外边界修正为“取消重命名 → List → 折叠当前块 → 展开当前块 → 展开全部 → 重新分析折叠 → 文档编辑区”，正反各六次单键、逐站断言；② 仅 source-preedit 的 cleanup 后 oracle 改为旧目标/面板合法退休、名称节点消失、精确提示及无提交/分析/旧动作重放，其它四场景按各自代际合同单列，屏障期间两次按键断言不变；③ 回归计划按 R39/R37 改为同代完整 22 身份＋相关既有 app/T02/颜色/editor 白名单回归，S374 九个新身份禁跑，app 全包继续延后；④ 将原“未实现/未运行”的历史状态与本轮“只编制、未运行”分开标注，其余规格逐条标明沿用。仍缺 X134 独立复审、测试文件修正与新代重跑；后两项待 S382b 闭合后另派，本轮没有修改测试或运行 Go，A15-K12-TAB-001 仍 OPEN。goals 任务目录中的报告归档尚未完成，实际报告位于工程 tasks/s387-result.md。**

执行者：**S387（星驰）**。独立复审者：**X134（星驰）**，由控制方 **Bodhi 在本简报中预先任命**，适用于本设计及后续测试修正；后续修正会话另派。本报告如实登记事前任命，不将执行者文档自查算作 X134 独审，不预填其结论或 Root 接受。

实际设计交付目录为 [a15-tabfix-design-successor-r39-20261129](../.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/)。本轮仅创建以下三件和本报告，没有覆盖既有文件：

| 设计件 | 本轮内容 | 字节数 | SHA-256 |
|---|---|---:|---|
| [TARGET-SPEC.md](../.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/TARGET-SPEC.md) | §1/§2 原合同逐条沿用；§3 固定七站与六步正反向表；§4 分开屏障期间、source-preedit 清理后与其它四场景代际合同 | 14503 | `4da6f13dd36d0f051e705c0cbf7dc8fd2c06127c756921d72590135d4de9195c` |
| [test-cases.json](../.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json) | 原 22 顶层/0 嵌套身份保留；仅两项 oracle 修订，显式保留 original_oracle；正反每步 dispatch_count=1，ForeignInputs 五场景分别列项；状态历史化说明 | 33905 | `45d04952bd461082c04030b37fc69e55f7d20aefa9fe88820ef1ceb838464cfc` |
| [REGRESSION-PLAN.md](../.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/REGRESSION-PLAN.md) | 22 同冻结代全跑、R37 Q2 白名单/延后范围、九项禁跑全名、重新冻结/独占槽/原始 JSONL 独审门；本轮无运行授权 | 9680 | `6e975c6388cf16b0072d8ea241f2bacbe1dfb5b09bee4aa34b24b126875149dc` |

已实读授权原件：[R39 Q2/Q4 全段](../.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md)、[R37 Q2](../.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md)。简报的 `a7-candidate/root-ruling-r39-20261129.md` 在工程根同名目录不存在；实际读到的是上述 `.localtools/bodhi-continuation/a7-candidate/` 原件，没有把根目录缺席冒称已读。已读 S315b 三件原设计、[S384 报告](s384-result.md)全部焦点/生命周期连续证据及其引用的 run-01 09/10、run-02 04/06/08/09 快照，并只读核对相关 Editor/宿主源码以分清原代际合同。没有运行旧包的验证器或重写旧证据。

焦点修订依据是 R39 Q2 的固定连续段和 S384 09/10.json 的 focusOrder/实际按钮落点。`Adapter == nil` 并不删除源 Editor 的折叠 provider；后继明确禁止循环找终点、手工补焦、隐藏按钮、改焦点组，List 仍只占一站。原名称/生成/确认可用性/取消路线、默认 Editor 缩进、输入屏障、Escape owner、SourceTarget 严格校验、opener 不新增保证等合同均逐条沿用。

生命周期修订依据是 R39 Q2 与 S384 run-02：两次导航拒绝时字段均存在并获焦，失败在 cleanup/Frame 后。旧目标 version/selectionGen/compositionGen 为 0/1/0，清理后当前身份为 2/4/2；文本回滚不能复活身份。后继要求提示“重命名原目标已变化；请重新打开重命名”，继续必须显式 OPEN。无提交/分析/重放按实际计数判断，不把 request 退休递增或 owner 副本替换误认作分析。其它 `source-retained`、`name-group`、`find`、`goto` 单列自己的清理 owner、代际检查与预期约束，不能把“字段消失”通用化；其具体代际前提在后续实际冻结后像中须事前核实，不准运行后自适应改 oracle，也不凭本轮文档签结果。

文档自查完成，均为静态检查，不是产品测试：JSON 可解析；22 个 package::test 唯一，12 Editor＋10 app；原 package/test/identity/proposed_file/subtests/scenarios 全部相同；20 项 oracle 逐字保留，变更集合精确等于 ReadyButtons/ForeignInputs 两项；正反各六步与七站数组一致；ForeignInputs 五场景及两次屏障键齐全；新目录恰为三件，14 处 Markdown 相对文件链接均可解析。原状态、schema/collision_scan 的历史性及其后继元数据变化均显式注明，没有冒称重新做过 S315b 重名扫描。

写入前后对 **6,869 个只读文件**做 SHA-256 核对，范围为 `native/` 全部当时普通文件（含产品、vendor、测试）、S315b 原包全部普通文件、R39/R37 原件及 S384 报告，结果 **0 内容变化 / 0 缺失**。这不是运行期产品冻结或整个仓库所有旧证据的完整审计。原三件 pin 保持：

| S315b 原件（只读） | 字节数 | SHA-256 |
|---|---:|---|
| TARGET-SPEC.md | 7721 | `c6bf1cb906e0a75e6aaed3a6b35b254e431b4937cc348f15a2bd61bc4080555d` |
| test-cases.json | 14826 | `202f2c77822137623558cb3790b5fcaa30de9b6ef6c7412539e123ca3a3b31fb` |
| REGRESSION-PLAN.md | 4569 | `371b7234f3d851af47ccb245277377c7f7cbd11d79a81a09210e55810ecb2fb3` |

本轮未修改产品、vendor、任何测试源码、原封存设计或旧证据；未运行 Go/gofmt/test/vet/build、GUI/worker、打包或正式轮，未 commit/push。仅使用只读 Git 状态检查识别已有工作，未回滚或归入本轮。未占 Go 槽、未接续 S382b 冻结运行。S368b 两项历史 FAIL、X131 后置复审与 `NOT_NAMED_BY_CONTROL` 原记录均不回填，S384 诊断不改签 PASS。

后续顺序按简报和 R39：控制方确认 S382b 闭合后另派单写者修正两项测试；停写后按实际后像新冻清单、复核 R37 的四文件/28 项输入及 S374 后像、事前冻结白名单和排除全集；独占槽内完整 22 身份新跑，再做 R37 范围相关回归，由 X134 从原始 JSONL 核身份/终态/排除集合。漂移或槽位重叠即停。app 全包继续 DEFERRED；Windows 真键盘/IME/UIA/读屏/DPI、opener 独立片及最终集成门均未关闭。

任务简报指定 goals 任务目录为报告输出路径 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s387-result.md`。本会话文件系统仅允许写工程 `/home/hatch/workspace/projects/LevNote` 与 `/tmp`，且审批策略为 never，没有可用归档工具；因此没有尝试越权写 goals。已将完整报告保存于本工程 `tasks/s387-result.md`，须控制方归档到指定 goals 路径，不能记为 goals 已交付。以上设计三件已经落盘可审，归档限制不影响它们的实际工程落点。
