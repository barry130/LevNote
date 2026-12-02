# A17 验收债总账·第五批（R59 锁定定稿）

**原始起草：星驰 S449，2026-11-30（UTC）；本文件已依 R59-Q3 定稿。** 下文原 S449／S459 草稿截面按其当时状态保留；文末“R59-Q3 锁定定稿”是本批唯一现行裁定，并覆盖历史段落中的暂定数字、状态及“待 A9 关闭后定稿”字样。

本件只起草第四批之后 A9 片内已经发生的账目事件。A9 片正式关闭时，须用实际的 Root 接受、分段验证、身份登记和实时集成复验结果替换本件的暂定数字。本件不回写、也不改变 [第四批正式账](../s425-evidence/batch-04.md) 与 [第四批对账](../s425-evidence/reconciliation.md)。

## 期初、草稿增量与口径

第四批正式截面为：未清偿 **59** 项；累计测试身份增量 **179** 名（99 顶层、80 子例）；validation6 独立基线 **G1=73、G2=5,369**。历史债明细为 72 项，其中已清偿 13、未清偿 59。

本草稿截至 X148o 预检通过、S452 test 阶段派工但尚无结果的截面，暂记：

| 账栏 | 第四批正式数 | A9 片内草稿增量 | 草稿截面数 | 说明 |
|---|---:|---:|---:|---|
| 未清偿债 | 59 | 新增 0／解除 0 | **59** | 静态关闭、冻结、预检、修复和停跑均未等同 A9 片级接受 |
| 累计测试身份增量 | 179 | 新增 0／删除 0／改名 0 | **179** | A9 33 只进入冻结计划，未正式登记、未取得运行终态 |
| validation6 G1 | 73 | 0 | **73** | 独立历史基线，不消费 A9 计划或运行身份 |
| validation6 G2 | 5,369 | 0 | **5,369** | 同上，不推算最终 L5/G2 总数 |

上述数字是**草稿截面**，不是第五批最终入账。A9 关闭时可能解除现有 D10 项；在实际结果产生前不预填解除数，也不把预计 33 或 5,540 身份加进 179。

## 第四批之后的 A9 事件逐项记账

“债务影响”只按正式未清偿项计数；“身份影响”只按累计身份增量计数。静态证据、预检、工具修复和失败停跑可改变状态说明，但不自动新增或解除债。

| 事件 | 已发生事实与状态 | 债务影响 | 身份影响 |
|---|---|---:|---:|
| **S428b → X141e → S429 → X141f：批次③静态收尾** | X141e 的七项缺口（含身份违规）先保持批次④关闭；S429 在原五文件域内补齐组合场景、全轴 ABA、取消/截止/晚到回调、16 MiB 边界、实际记账和错误发布；X141f 逐项复审通过，批次③静态关闭。未运行。 | 0；D10-01 仍不在本草稿解除，D10-02/03/04 仍欠后续片级门 | 0；批次③ 16 个 A9 顶层身份仍 `NOT_REGISTERED / NOT_RUN` |
| **S430 → X141g → S431 → X141h：批次④静态收尾** | O27–O33 写入；X141g 找到 O32 的 CRLF 实现缺陷，S431 修复并由 X141h PASS；批次④静态关闭，四批合计 33 个顶层身份、12 件切片文件。 | 0；静态关闭不替代 A9 分段验证或 Root 接受 | 0；批次④ 7 个身份仍未登记、未运行 |
| **X148 首次整片复审** | 12/12 后像、跨批契约、A8 隔离和 33 顶层身份均通过；唯一 F1 是 S381 要求 nested=0，而批次③有 11 个 `t.Run`、扩成 33 个命名子例。整片复审 FAIL 是证据/测试结构缺陷，不是新增产品债。 | 0；D10-02 保持未完成 | 0；33 集合未改变 |
| **S432 → X148b：F1 转换及复审** | 11 个 A9 区域 `t.Run` 转为 0，33 个场景在函数内保留；断言站点、场景隔离和顶层身份集合恢复。X148b PASS，允许冻结和分段验证。 | 0；只消除复审阻塞，不作 Root 接受 | 0；没有新增、删除或改名；仍为 33 个未运行对象 |
| **S433 / Freeze-01** | 建立 A9 基础冻结：17,105 输入、1,838 目录；计划含 28 test、6 vet、6 build，A9 33 在列，A8 九项按名排除；无命令执行。 | 0；D10-03 仅有冻结准备进展 | 0；33 仅在计划中，状态 `NOT_REGISTERED / NOT_RUN` |
| **X148c → S434 → S434b → X148d** | X148c 发现冻结证据域 F1（helper 动态子例目录遗漏）和 F2（不完整流的 A8 完整性判断）工具缺陷；S434 断线未成报告；S434b 修复目录/审计器；X148d 独立重算通过（1,999 顶层 + 3,541 子身份 = 5,540，零未决）。产品树和 17,105 输入不变。 | 0；工具缺陷不产生 A17 新债 | 0；5,540 是冻结预期全集，不是累计增量；A9 仍 33 未运行 |
| **S435** | 通过开场守卫并宣告 test-01 后、任何命令执行前被连接中断；无命令、无运行目录/JSONL 结果。 | 0；没有可消费的测试结果 | 0；A9 33 无事件 |
| **S435b → X148e** | 运行器自身进程守卫把执行器的 Go 子进程误判为外部进程并终止；零 JSONL 事件，余下 27 命令、vet/build 未运行；X148e 认定为 harness tooling defect，保留 TEST_HOLD，未把 A8 记作完整 ZERO_EVENTS。 | 0；工具停跑不解除或新增债 | 0；A9 33 仍未观测 |
| **S436 → S436b：守卫修复第一轮** | 修复 `supervisor-source.py`；三代控制尝试保留，attempt-03 正控、负控和 fail-closed 自检通过；交付清单无哈希差异；未运行产品测试。 | 0；仅修复运行器证据链 | 0；没有身份登记或终态 |
| **X148f** | 对 S436 修复复审 FAIL：负控没有通过真实 dispatch path 证明“违规后不再启动”，发现 readback→Popen 窗口；TEST_HOLD 保持。 | 0；复审阻塞不改账 | 0 |
| **S437 → X148g：守卫修复第二轮** | 违规发布与 Popen 前最终检查共用同一锁并在锁内复检；真实 dispatch、AST/full-main、外部进程控制均证明 launch 1→0、28 命令全 `NOT_RUN`；X148g PASS，释放 test 重跑；vet/build 仍分阶段门控。 | 0；运行资格恢复但未产生 A9 结果 | 0；A9 33 仍未登记、未运行 |
| **S438 → X148h：第一次真实编译缺陷停跑** | test-01 真正进入 `app` 包编译，`formats/markdown/export.go` 两处 `int64` 调用绑定到包级 `min(int,int)`；编译失败，零测试身份事件，27 命令未运行，A9 33 未观测，A8 为 `FAIL_OR_INCOMPLETE`。X148h 确认为真实产品编译缺陷，非运行器故障。 | 0；真实缺陷停跑保留为历史失败，不提前解除任何 D10 项 | 0；没有终态、没有正式登记 |
| **S439 → X148i：第一次缺陷修复** | `export.go` 增加 `minInt64` 限额比较并修正两个 `ReserveChild` 调用；X148i 静态复审 PASS。报告数值笔误（前像应为 42,788 B、增量 +83 B）已更正为记录事实；`parser.go` 未改。 | 0；修复仅恢复下一代冻结资格 | 0 |
| **S440 / Freeze-02 → X148j** | 新代冻结仅相对 Freeze-01 改动 `export.go`；17,155 共同输入、5,540 预期全集、A9 33/A8 九项边界不变；X148j PREFLIGHT_PASS。无 test/vet/build 运行。 | 0 | 0；A9 33 仍 `NOT_REGISTERED / NOT_RUN` |
| **S441 → X148k：第二次真实编译缺陷停跑** | `markdown_image_reference_app_test.go` 两个未使用导入和 `*changes` 对 `int` 变量解引用导致 app 测试包编译失败；零身份终态、27 命令未运行，A9 33 未观测，A8 `FAIL_OR_INCOMPLETE`。X148k 判为真实测试源编译缺陷，冻结守卫无责。 | 0；停跑记录不等于债项解除或新增 | 0 |
| **S442 → X148l：第二次缺陷修复** | 删除两个未使用导入，将 `*changes != 1` 改为 `changes != 1`；对 `assets.go`、`reference.go` 做同类静态清扫且未发现其他缺陷；X148l PASS，清除 Freeze-03 前置阻塞。 | 0 | 0；无身份改名或扩展 |
| **S443 / Freeze-03 → X148m** | Freeze-03 输入和代间差异正确，但 S443 在首次读回后改了 manifest/plan/launcher，造成两次读回版本不一致、摘要/ pins 过期；X148m PREFLIGHT_FAIL，判为冻结记账缺陷，未运行。 | 0 | 0 |
| **S444 / Freeze-04 → X148n** | 按“先定稿、后两次读回、末建 pins”重建；17,476 次自检全过，但 launcher 仍绑定上一代 `x148m` 归档路径；X148n PREFLIGHT_FAIL，未运行。 | 0 | 0 |
| **S445 / Freeze-05 → X148o** | 新域完成单一 `REVIEW_ID` 派生、旧编号扫描、两次同版读回和 17,539 次 pin 自验；X148o 独立预检 PASS，仅释放 test 阶段。运行目录尚未创建；vet/build 仍分别等待绑定复审和授权。 | 0；预检 PASS 不是 A9 片级关闭 | 0；A9 33 仍为冻结计划对象，不是正式 registry 或运行结果 |
| **S447：vet/build 绑定设计准备** | 只读设计了 6 条 vet、6 条 build 的独立入口、pins、授权、运行目录和结果核验；没有执行或释放任何阶段。 | 0；D10-04 仍欠实际阶段 | 0 |
| **S451：实时集成复验欠账盘点** | 将六个已关闭切片的复验要求逐项映射到现有总账；59 项均已在账内，账外新发现 0。A9 仍由 D10-01…D10-06 承担，最终集成共同门为 D09-08。 | 0；不重复造债、不解除 D10 | 0 |
| **S452 派工（仅截至当前账本可见状态）** | X148o PASS 后派发 Freeze-05 test 阶段，复审者预先具名 X148p；本草稿截面没有 S452 test 结果、vet/build 结果或 Root 接受。 | 0；待实际结果 | 0；仍不能把 33 记为已运行 |

## A9 D10 六项在草稿截面的状态

S451 明确 59 项全部落在现有总账内，未发现账外债。为保持与第四批同一颗粒度，本草稿不把静态 PASS、预检 PASS、失败修复或停跑记录折算成正式解除：

| 账内项 | 草稿状态 | 本轮可记事实 | 尚欠的正式门 |
|---|---|---|---|
| D10-01 批次②③④完整实施 | OPEN（不解除） | 批次③、④已静态关闭，整片后像与 33 计划身份已具备 | 片级正式收口和 Root 对实际对象的接受，按原账条件结转 |
| D10-02 十件源码独审与 Root 后像接受 | OPEN_PARTIAL | X141f/X141h、X148b/X148o 的复审链有通过记录 | Root 片级接受尚未发生；复审 PASS 不代签 Root |
| D10-03 实际后像、旧新 union、工具/capture、33 身份登记 | OPEN_PARTIAL | Freeze-05 与 X148o 预检通过，计划全集和 A8 排除集已钉住 | 33 身份正式登记、实际运行 capture 和最终 accepted post-image 仍未交付 |
| D10-04 分阶段受控 Go 验证 | OPEN | S438/S441 真实编译失败已保留并修复；Freeze-05 test 仅获释放，尚无成功 test 结果；vet/build 未跑 | 从头完成 test→review→vet→review→build，并由各阶段独审 |
| D10-05 合格检查点与完整远端 SHA 回读 | OPEN | 本轮没有提交、推送或远端回读 | 精确 Git 资格、Root 授权、正常快进及完整 SHA 相等回读 |
| D10-06 A9 共享合同释放及下游独立消费验收 | OPEN | S451 已把实时集成复验列为既有账内门；A10 准备明确须等 A9 Root 接受和写权释放 | A9 Root 接受后显式释放 A9-SHARED-HOST，再由 A10/A13/A12 等独立重冻、复验和接受 |

## A9 片仍欠的三类验收

1. **分段验证未竟。** X148o 只放行 test；S452 test 尚无结果。即使 test 后通过，仍须独立 review、vet、review、build；S438/S441 旧失败不能被新代静默覆盖。A8 九项仍须按既定 `FAIL_OR_INCOMPLETE`/排除规则处理。
2. **Root 片级接受未竟。** X141/X148 的独立复审和 X148o 的冻结预检都不是 Root 接受。当前没有 A9 `X_REVIEW_PASS` 的 Root 片级裁定、Git 检查点或共享写权释放。
3. **实时集成复验未竟。** 按 S451 对映，最终集成树上须重新冻结真实后像、旧新身份 union、工具环境与 capture，并完成 D09-08/A17/L5 的共同门；A10/A13/A12 不能因 A9 字段或冻结文件存在而直接消费。

## 33 身份的准确状态变化

- 第四批截面仍只有 A9 已实施的 4 名计入 179；其余 29 名属于 A9 预测排除集，不能先加成 208。
- Freeze-01 至 Freeze-05 的计划把 A9 **33 名**完整列入白名单，同时按名排除 A8 九名；这是冻结计划范围变化，不是累计身份增量。
- X148/X148b 的 F1 转换只把嵌套命名场景改成同一函数内的无名场景，恢复 33 顶层／0 nested；没有新增、删除、改名。
- S438 和 S441 各自均为包级编译失败，零 A9 身份终态；两次修复和所有守卫修复也没有登记身份。
- 截至 X148o/S452 派工，A9 33 仍是 **`NOT_REGISTERED / NOT_RUN`**；不能把冻结计划的 33、目录预期的 5,540、或失败停跑中的 0 事件并入 179。

## validation6 独立栏

G1=73、G2=5,369 是历史 validation6 基线。本轮没有运行、重签、消费或扩展 validation6；A9 33 与 A8 九项均不改变 G1/G2。不得用 `5,369 + 179` 推算最终 G2，也不得把 A9 的 5,540 预期目录当成 validation6 结果。

## 封片时的定稿动作

A9 片关闭时，需以实际证据逐项重读 D10-01…D10-06，确认分段验证、Root 接受、Git 检查点、实时集成复验和共享 Host 释放，再填写“解除/新增/重开”三列；同时从最终实际后像重新登记 33 身份及终态，并单独保持 validation6 G1/G2。届时才把本草稿转为第五批正式账；在此之前本文件的 **59／179／73／5,369** 只具 DRAFT 效力。

### 只读来源

- [第四批账本](../s425-evidence/batch-04.md) 与 [第四批对账](../s425-evidence/reconciliation.md)
- S451 实时集成复验盘点：`/home/hatch/workspace/goals/levnote/hidden_files/tasks/s451-result.md`（goals 只读，仅作来源）
- `goals/levnote/hidden_files/session-ledger.md`（只读会话账本）
- A9 事件报告：[`s428-result.md`](../s428-result.md)、[`s429-result.md`](../s429-result.md)、[`s430-result.md`](../s430-result.md)、[`s431-result.md`](../s431-result.md)、[`s432-result.md`](../s432-result.md)、[`s433-result.md`](../s433-result.md)、[`s435-result.md`](../s435-result.md)、[`s437-result.md`](../s437-result.md)、[`s438-result.md`](../s438-result.md)、[`s439-result.md`](../s439-result.md)、[`s440-result.md`](../s440-result.md)、[`s441-result.md`](../s441-result.md)、[`s442-result.md`](../s442-result.md)、[`s443-result.md`](../s443-result.md)、[`s444-result.md`](../s444-result.md)、[`s445-result.md`](../s445-result.md)
- A9 独立复审：X141f（goals 只读：`/home/hatch/workspace/goals/levnote/hidden_files/tasks/x141f-result.md`）、[`x141h-result.md`](../x141h-result.md)、[`x148-result.md`](../x148-result.md)、[`x148b-result.md`](../x148b-result.md)、[`x148c-result.md`](../x148c-result.md)、[`x148d-result.md`](../x148d-result.md)、[`x148e-result.md`](../x148e-result.md)、[`x148f-result.md`](../x148f-result.md)、[`x148g-result.md`](../x148g-result.md)、[`x148h-result.md`](../x148h-result.md)、[`x148i-result.md`](../x148i-result.md)、[`x148j-result.md`](../x148j-result.md)、[`x148k-result.md`](../x148k-result.md)、[`x148l-result.md`](../x148l-result.md)、[`x148m-result.md`](../x148m-result.md)、[`x148n-result.md`](../x148n-result.md)。X148o 预检全文同样在 goals 只读任务日志中，项目未生成副本。

## S459 后继增补登记（2026-11-30）

上述为 S449 截至 X148o／S452 派工的历史草稿截面。后继 [S459 Freeze-06 五项增补](s459-freeze06-addendum.md) 已依据 R53-Q3 与 X148t §2 逐身份记入五项 OPEN_DRAFT 债，并附 D10-03／D10-04 的 R53 关闭判据状态注记；对账见 [reconciliation.md 的 S459 登记](reconciliation.md#s459-增补登记2026-11-30)。

增补后草稿：**未清偿 59＋5－0＝64；债明细 72＋5＝77（已清偿 13＋未清偿 64）；累计身份增量仍 179；validation6 G1=73／G2=5,369 不变。** 第四批正式账仍为 59／179，不回写。五项共同挂载阻断根因已由 S457 定位，最小修复候选为 `native/app/outline.go`；修复与回归证据仍欠，单次 PASS 不自动销账。Freeze-06 test 原 FAIL、A9 15 PASS／1 FAIL／17 NOT_RUN 和 vet／build NOT_RUN 原签保留。此增补不作 A9 片级接受，不扩展限定口径至 A17 最终集成、Windows 或发行验收。

## R59-Q3 锁定定稿（2026-12-01）

**本批正式债明细 77 项＝13 项已清偿＋64 项未清偿。累计测试身份增量为 179（99 顶层／80 子例），validation6 基线 G1=73、G2=5,369 均不变。** 本定稿以 R58 停放时点为锁定横截面，按 S459b 对账，并依 R59-Q3 不等待 A9 关闭。债务账从第四批 72＝13＋59 结转；本批净增五项、解除零项：72＋5＝77，59＋5－0＝64。Freeze-08 没有新增债务，也没有消费测试身份或 validation6 基线。

| 账栏 | batch 4 正式账 | batch 5 变动 | batch 5 定稿 |
|---|---:|---:|---:|
| 债明细累计 | 72 | +5 | **77** |
| 已清偿债 | 13 | 0 | **13** |
| 未清偿债 | 59 | +5－0 | **64** |
| 累计测试身份增量 | 179（99／80） | 0 | **179（99／80）** |
| validation6 G1 | 73 | 0 | **73** |
| validation6 G2 | 5,369 | 0 | **5,369** |

### Freeze-08 停点记账

Freeze-08 是既有 A9 分段验证债的停点，**不是第 65 项债，也不是产品失败**。按 R58/X148x 签署事实记为：`PREFLIGHT_FAIL / ENVIRONMENT_BLOCKED`；正式 `test 0/28`；`vet/build NOT_RUN`；A9 未关闭；A10 `HOLD`。容量证明未能核验 backing 配额的宿主；本代预检失败原签保留，不改写为产品失败，也不在原位重跑。

恢复条件严格按 R58：取得可核验 backing 配额的宿主，以新代、新 base 在首次制备前取得执行与归档两处容量证明；由 X148x 对新代签署 `PREFLIGHT_PASS` 后，再请 Root 具名授权 `stage=test`。R58 明确禁止原位重跑；满足条件后的新结果另代追加，不回写本锁定横截面。

### 五项潜伏信号与共同根因

S459-D01…S459-D05 是五项独立 A17 债，现行状态均为 **OPEN**；维持 S457 根因记录及 R53-Q3 的身份、失败签名、原始行号和证据绑定，逐项原样如下。共同根因是大纲工厂提前激活 format Host，标准挂载在 `Adapter.Create` 前返回。不得合并债项或以共同根因为由销账。

五项共同证据绑定沿用 S459 原表：F06 `.localtools/bodhi-continuation/a9-smallchain-20261130-06/`；E06 为其 `s456-evidence/`；R06 为其 `runs/test-s455-01/`；J06 为 R06 下 `commands/test-01/test.jsonl`。J06 行号为物理行号；各项断言与 FAIL 终态、证据域及 run 目录均与 S459 草稿相同。

| 债键／状态 | 测试身份 | R53-Q3 失败签名 | S459 原始位置 |
|---|---|---|---|
| S459-D01 · OPEN | `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable` | 最小尺寸只读画布补帧后仍未发出 exporter 请求 | J06 行 196–200；断言 198；FAIL 200 |
| S459-D02 · OPEN | `TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange` | 首帧有目标标题，无目标正文“草稿段落” | J06 行 2813–2817；断言 2815；FAIL 2817 |
| S459-D03 · OPEN | `TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset` | 分屏帧后既有 `tab.View` 为 `nil`，导航后才出现 | J06 行 2818–2830；断言输出 2820–2828；FAIL 2830 |
| S459-D04 · OPEN | `TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation` | 只读场景未发出 exporter 请求，未到达隐藏目标断言 | J06 行 2839–2843；断言 2841；FAIL 2843 |
| S459-D05 · OPEN | `TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo` | 大纲已有条目，分屏帧后 `tab.View` 仍为 `nil` | J06 行 2848–2852；断言 2850；FAIL 2852 |

R59-Q2 已准予 `outline.go` 源码修复作为 A17 独立立项（S465）。修复静审通过时只记“共同阻断已作源码修复，运行未验”；五项身份在 A17 集成轮逐项回归前继续保持 OPEN。静审、单次运行通过或共同根因修复本身均不构成销账。

### 定稿边界

本 batch 5 是 **R58 停放时点的锁定横截面**。后续修复、验证、接受或状态变化由后续代滚动追加；不得回改本截面数字或把后续结果并入本批。此前段落中的 S449/S459 草稿数值和待 A9 关闭措辞只作历史记录，以本节及配套 reconciliation 的 R59 定稿为准。

