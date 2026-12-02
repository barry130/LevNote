**X134（星驰）独立复审｜2026-11-29**  
**总 verdict：PASS。五项均通过，结论限于 S387 的三件设计后继文档。**

本次仅作只读检查、JSON 静态解析、新旧字段比对和 SHA-256 核验；未修改任何文件，未运行 Go。

1. **R39 口径符合性：PASS**

   后继 §3 的连续段与 R39 Q2 **逐字一致**：

   `取消重命名 → List → 折叠当前块 → 展开当前块 → 展开全部 → 重新分析折叠 → 文档编辑区`

   正向六次 Tab、逆向六次 Shift+Tab 均逐步列明。JSON 中十二步全部满足 `dispatch_count=1`、`assert_immediately=true`，目标站与七站数组及其逆序完全对应。多出、缺失、错序即失败，List 只占一站；循环找终点、手工补焦、隐藏按钮、改焦点组四项禁令均明文保留。

   依据：[R39 Q2](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md:5)、[后继 §3](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/TARGET-SPEC.md:49)、[JSON boundary_oracle](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:232)。

2. **生命周期 oracle：PASS**

   屏障期间仍分别派发一次 Tab、一次 Shift+Tab，并在每次之后检查同一名称字段存在且获焦、源与名称状态未被导航改变、原错误原因披露及未代取消外来 owner。

   仅 `source-preedit` 的清理后判据明确要求：旧目标失效、旧 presentation 退休、旧面板与名称节点消失，精确提示为 **“重命名原目标已变化；请重新打开重命名”**，没有源重命名提交、分析启动或旧动作重放；继续导航必须显式 `OPEN`。这与当前宿主 `checkSourceRenameFrame` 的退休逻辑一致。

   `source-retained`、`name-group`、`find`、`goto` 均有独立的 setup、cleanup、代际合同和结果状态，未统一套用“字段消失”。其中 `source-retained` 的具体保留／退休预期留作实际冻结源码的**运行前核定门**，未冒称已确定或已通过；其它场景也明确禁止运行后改选分支判过。

   依据：[后继 §4](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/TARGET-SPEC.md:80)、[屏障断言及五类合同](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:445)、[宿主生命周期逻辑](/home/hatch/workspace/projects/LevNote/native/app/source_language_rename.go:367)。

3. **变更集精确性：PASS**

   独立解析确认：JSON 可解析，无重复对象键；共 **22 个唯一身份，12 Editor＋10 app，0 嵌套身份**。与原清单逐一比对后，身份顺序及 `package/test/identity/proposed_file/subtests/scenarios` 全部相同。

   **20 项 oracle 字符串逐字保留**。变更集合恰为：

   - `TestA15TabfixReadyButtonsAndListSequence`
   - `TestA15TabfixForeignInputsBlockTraversal`

   两项 `original_oracle` 均与原件对应字符串完全相等。另有状态历史化、schema 后继化及说明元数据变化，均已显式登记，没有伪装成原字段未变。

   依据：[ReadyButtons](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:217)、[ForeignInputs](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:429)、[字段变更政策](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json:630)。

4. **回归计划：PASS**

   计划要求修正后在同一新冻结代、独占槽窗下完整实跑全部 22 身份，不拼接旧 PASS；相关既有 app 白名单、T02、颜色及 Editor 回归均在范围内。app 全包明确继续 `DEFERRED`，禁止全包跑完再过滤。

   S374 **三个 app＋六个 GraphView 新身份**均以完整测试名列册；与现有排除清单逐项核对，九项集合相等，无缺项或多项，并要求实际 run、terminal 集合与该禁跑全集交集为空。

   重新冻结、四文件及 28 项输入复核、S374 后像 pin、唯一 Go 槽、漂移／重叠即停、原始 JSONL 独审门均齐备。本轮无运行授权、待 S382b 闭合后另派的表述正确，未将计划写成启动令。

   依据：[回归范围](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/REGRESSION-PLAN.md:9)、[冻结门、九项禁跑与独审门](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/REGRESSION-PLAN.md:33)。

5. **原件保护及“沿用”真实性：PASS**

   独立重算原三件的字节数和完整 SHA-256，均同时匹配 S315b 原 `package-pins.json` 与 S387 报告登记：

   | S315b 原件 | 字节数 | SHA-256 |
   |---|---:|---|
   | TARGET-SPEC.md | 7721 | `c6bf1cb906e0a75e6aaed3a6b35b254e431b4937cc348f15a2bd61bc4080555d` |
   | test-cases.json | 14826 | `202f2c77822137623558cb3790b5fcaa30de9b6ef6c7412539e123ca3a3b31fb` |
   | REGRESSION-PLAN.md | 4569 | `371b7234f3d851af47ccb245277377c7f7cbd11d79a81a09210e55810ecb2fb3` |

   后继位于独立新目录，目录内恰为指定三件普通文件，目录及文件均非软链接；原件保持上述封存字节。后继三件自身的当前 pin 也全部匹配 S387 报告，符合本次 create-only 交付的实物登记。

   对“沿原规格”至少抽核以下六条；移除新增沿用标签及排版空白后，正文一致：

   | 抽核条款 | 原规格行 → 后继行 |
   |---|---|
   | 最小接口与唯一消费者 | 7 → 13 |
   | 精确 Tab 修饰键准入 | 11 → 17 |
   | InputActionError 优先屏障 | 12 → 18 |
   | SourceTarget／当前 request 严格校验 | 26 → 32 |
   | 取消与 opener 不新增保证 | 47 → 72 |
   | Escape owner 边界 | 51 → 76 |

   依据：[原封存规格](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-20261127/TARGET-SPEC.md:7)、[后继沿用正文](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/TARGET-SPEC.md:13)、[S387 pin 登记](/home/hatch/workspace/projects/LevNote/tasks/s387-result.md:21)。

**最小修复清单：无。** 本次设计复审通过不授予运行资格；测试文件修正、实际后像冻结和新代完整实跑仍须按既定门执行。两项历史 FAIL 保留，`A15-K12-TAB-001` 继续 **OPEN**。