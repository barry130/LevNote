# S425 · A17 验收债总账批次四：D05 后继

记账者：星驰 S425；日期：2026-11-29（UTC）。本件只追加新账，承接 [S416 batch-03](../s416-evidence/batch-03.md) 及其 [72 项明细](../s416-evidence/debt-ledger.json)，不回写旧账、旧签或正式身份登记。

**未清偿 62＋新增 0－解除 3＝59 项；测试身份增量总数 179＋新增 0－删除 0＝179 名（99 顶层／80 子例）。** 历史累计 72 项＝已清偿 13＋未清偿 59。D05 从未清偿 6 项降至 3 项；整条 D05 与 A15 整项均未完成。

## 裁定与消费范围

已先通读 [R50 全文](../../.localtools/bodhi-continuation/a7-candidate/root-ruling-r50-20261129.md)，本批仅按其 Q1/Q2 消费 A15 Tab 修复链：S417b 产品后像、S422 断言后像、X134g 设计／X134h 与 X134k 源码独审、X134l 前置核定、S423 Freeze-05、S424/S424b 同代运行、X134m 原始结果独审及 Root R50 片级接受。R50 Q3 的 A9 批次③派工不纳入本批总账或身份增量；其他片维持 batch-03 截面，不声称反映此后所有并发任务。

R50 已接受 A15 Tab 修复切片，自裁定起将 A15-K12-TAB-001 从 OPEN 转为 CLOSED，片级状态为 X_REVIEW_PASS / GIT_HOLD。三栏分记：

| 栏位 | 本片已发生事实 | 边界 |
|---|---|---|
| 源码独审 | X134h 核定 S417b 产品后像 PASS；X134k 核定 S422 断言后像 PASS | 精确后像见下表；设计 PASS 不充作源码或运行 PASS |
| 同代定向验证及结果独审 | Freeze-05 成功目录三阶段：714 PASS / 1 SKIP / 0 FAIL / 0 NOT_RUN；X134m RESULT_REVIEW_PASS | 715 为执行身份数；app 全包未跑，SKIP 不作截图接受 |
| Root 片级接受 | R50 Q1 接受本片并关闭 A15-K12-TAB-001 | A7 行为验收、A17/L5 最终集成及 Windows 等各门仍欠；不是发行接受 |

R50“本片关闭无待补项”仅指本次 Tab 缺陷关闭条件。Q2 明确保留的 D05-04、06、07 不因片级接受而消失。D05-07 旧条件中“Root 接受前缺陷继续 OPEN”保留为历史原文；当前缺陷状态以 R50 的 CLOSED 为准，实机义务独立保留。

## D05 七项逐项结转

按原债 ID 计数；子项满足不拆出新债，也不把整项提前解除。

| 原债／期初状态 | 本批证据与处理 | 期末状态／未清偿增减 | 责任人与剩余解除条件 |
|---|---|---|---|
| D05-01 新证据代／28 输入／独占窗；CLOSED_SCOPED | batch-03 已依 S409→X134e→S412 销账；本代新冻结与持锁证据只作后继关联 | CLOSED_SCOPED；0 | 原冻结责任 Bodhi、具名独审与唯一执行者；本项无新增欠账。不追认旧 NOT_NAMED_BY_CONTROL，不再扣 1 |
| D05-02 失败 helper 后像及剩余九项；OPEN_PARTIAL | Freeze-05 完整 22 项同代全 PASS，包含 ReadyButtonsAndListSequence 及原八个 NOT_RUN；X134m 独审、R50 接受 | CLOSED_SCOPED；－1 | S368 后继实际执行由 S424 唯一席位交付，X134 独审、Root R50 裁定；本项解除。Freeze-03/04 FAIL 原签不变 |
| D05-03 完整 22 身份同轮验证；OPEN | 同一 Freeze-05 从头跑完全部 22，含错误／owner／输入屏障／普通缩进／Escape 负控；各一次 run 和终态，不拼旧 PASS | CLOSED_SCOPED；－1 | 输入／测试执行者 S424、独审 X134；同冻结完整 22 及独审条件已满足，本项解除 |
| D05-04 白名单回归与 app 全包延期；OPEN | 仅销当前白名单回归子项：app/T02/颜色 55 根／168 全深度全 PASS，editor 166 根／525 全深度为 524 PASS＋1 获准 SKIP；S374 九禁跑零交集 | OPEN_PARTIAL；0；app 全包 DEFERRED | 测试／主题／输入 owner，Bodhi 另绑后续具名冻结／执行／独审者；A8 执行获准后另冻、补 app 全包足额身份与原 SKIP／capture 并独审。真实视觉状态未由 156 数学对照或本次 SKIP 代验 |
| D05-05 同源独立源码复审；OPEN | 按本片实际四后像核定；X134h 审 e3ad985e… 产品后像，X134k 审 0587e467… 断言后像，R50 接受；不是 X87 准备 PASS | CLOSED_SCOPED；－1 | Bodhi 已绑定 X134（h/k 为后继复审件）；导航／输入门所有权与实际后像独审已满足，本项解除 |
| D05-06 片级分阶段验证及检查点；OPEN | 仅登记已完成的源码复审、Freeze-05 三阶段 test、X134m 结果复审与 R50 接受；本次未执行独立 vet、build，不记通过 | OPEN_PARTIAL；0 | Bodhi 阶段执行／独审、Git 工具 owner；vet、build 仍为 NOT_RUN／待另行授权排程并逐阶段复审。Git 调用链资格 NOT_DETERMINED，commit/push HOLD；精确调用链获 Root 放行后才可逐片提交、快进推送，完整远端 SHA 与本地相同才销检查点／推送债 |
| D05-07 真实键盘／IME／UIA／读屏／DPI；OPEN | 本次未交 Windows 实机证据；缺陷 CLOSED 只更新缺陷状态，不销此项 | OPEN；0 | Windows B4/B6 操作者及记录人仍为 NOT_DETERMINED，由 Bodhi 具名排程；同包真实设备核键盘正反路线、IME、UIA／读屏、最低窗与 DPI，交原始证据并经对应独审／Root 接受 |

D05 本批解除集合严格为 {D05-02, D05-03, D05-05}；未清偿集合严格为 {D05-04, D05-06, D05-07}。D05-01 沿用已销，子项完成不另计解除数。

## 本片实际后像

| 对象 | bytes | SHA-256 | 消费依据 |
|---|---:|---|---|
| native/app/source_language_rename.go | 31,463 | e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323 | S417b、X134h、R50 Q1 |
| native/app/source_language_rename_tab_a15_test.go | 25,529 | 0587e46750f9e3698133c1d886c0c1b3698315fdb56b3a47f06388777514aa4a | S422、X134k、R50 Q1 |
| native/ui/editor/editor.go | 41,493 | 10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb | X134k 核对未变；本轮只读关联 |
| native/ui/editor/tab_navigation_a15_test.go | 11,908 | 18d0e607da2ac0f72e72426c3927239116c0d705efdf2dc81a2e08c1882a6c01 | X134k 核对未变；本轮只读关联 |

S417b 仅在当前重命名展示期间为原目标编辑器接入获准的 Tab／Shift+Tab 交还 MyGo，释放后恢复普通缩进；拒绝时保留 owner、披露原因、不移焦／编辑／重放。S422 只新增 name-group 五行、225 B，使预期匹配字段实际准入原因；其余四场景仍核对应用包装错误，状态／屏障／不重放断言保留。没有新增或改名测试身份。

## Freeze-05 成绩与历史层

本次成绩唯一来源为 [run-02/recovery-01](../s423-evidence/run-02/recovery-01/execution-result.json)；S425 只读解析原流，与冻结计划及收据交叉核对，不运行 Go，也不充作 X134 的新独审。

| 阶段 | 原始 JSONL 行数 | 根／全深度身份 | PASS | SKIP | FAIL | NOT_RUN |
|---|---:|---|---:|---:|---:|---:|
| A15 Tab | 481 | 22／22 | 22 | 0 | 0 | 0 |
| app 相关／T02／颜色 | 686 | 55／168 | 168 | 0 | 0 | 0 |
| editor 既有 | 2,141 | 166／525 | 524 | 1 | 0 | 0 |
| 合计 | 3,308 | 715 个不同全深度身份 | 714 | 1 | 0 | 0 |

715 个身份各恰有一次运行与一次终态，run 先于终态，与事前白名单双向相等；S374 三 App＋六 GraphView 身份零交集。四次包终态全部 PASS，另计不加身份；三阶段 exit 0、wait_complete、stdout 与 JSONL 字节相等、stderr 空。唯一 SKIP 为 levnote.local/native/ui/editor::TestRenderAcceptance，属事前允许的未设截图输出目录分支，未生成截图不记截图验收。测试命令中的包编译不充作另行 vet/build 阶段通过。

X134m 核定的锁与守卫：120 次独立同命名空间试抢均被拒，119 轮全量守卫零漂移，1,541 文件／137 目录及消费 pin 一致；两监视线程 join 完整、最终守卫完成、封存时仍持锁。辅助 /proc 有不可读项，250ms 目标未全部达到；维持其命名空间可见范围结论，不扩称全系统无重叠，也不写固定一秒守卫保证。

| 原件层 | 原签／停止状态 | 本批处置 |
|---|---|---|
| Freeze-03，S409/run-01，S412 执行 | A15 13 PASS / 1 FAIL / 8 NOT_RUN；两组回归分别 168、525 NOT_RUN；Go exit -15，supervisor exit 1 | X134f 将七站逆向首步 FAIL 定性为甲：产品集成缺口；保持原 FAIL，不以新代 PASS 改签 |
| Freeze-04，S419/run-01 | A15 17 PASS / 1 FAIL / 4 NOT_RUN；两组回归未启动 | X134j 将 name-group 披露包装断言定性为乙：测试预期缺陷；Find/GoTo 等未触达不倒填，原 FAIL 不改签 |
| Freeze-05，run-01 | 启动前 supervisor gate 计数缺陷停止；715 NOT_RUN | 原 prelaunch-stop 与脚本保留，不并入成功成绩 |
| Freeze-05，run-02 根目录 | 启动前过严 X134 文本门控停止；715 NOT_RUN | 原 execution-result 与 seal 保留，不覆盖、不并入 |
| Freeze-05，run-02/recovery-01 | 714 PASS / 1 SKIP / 0 FAIL / 0 NOT_RUN | 独立成功目录；旧代 PASS 导入 0，X134m 独审后经 R50 接受 |

batch-03 内更早的 RED／GREEN、S368b、Freeze-01/02、构建失败、NOT_RUN、停线与任命边界全部继续由原账和原索引保留；不将任何旧代成绩拼入本代。

## 总量与身份口径

| 片账 | batch-03 未清偿 | 本批新增 | 本批解除 | batch-04 未清偿 |
|---|---:|---:|---:|---:|
| D01 A13 | 5 | 0 | 0 | 5 |
| D02 A16 | 9 | 0 | 0 | 9 |
| D03 A14 | 6 | 0 | 0 | 6 |
| D04 A11-S1 | 3 | 0 | 0 | 3 |
| D05 A15-Tab | 6 | 0 | 3 | 3 |
| D06 A15-S1 | 2 | 0 | 0 | 2 |
| D07 A8-S1 | 5 | 0 | 0 | 5 |
| D08 A12 | 12 | 0 | 0 | 12 |
| D09 X61／A7／A17-L5 | 8 | 0 | 0 | 8 |
| D10 A9-S1 | 6 | 0 | 0 | 6 |
| 合计 | 62 | 0 | 3 | 59 |

其余 56 项未清偿逐 ID、责任人与解除条件在 [reconciliation.md](reconciliation.md) 原文继承；不消费其他片在 batch-03 截面之后的可能新结果。历史 10 个已清偿项原样保留，再加本批三项得 13；总明细仍为 72，未重编号、未删债。

测试身份延续 [S416 identity-delta.json](../s416-evidence/identity-delta.json) 的完整 179 名：151 个已实施身份＋28 个 A12 提案＝179，99 顶层＋80 子例＝179。其注册／执行／接受地位逐项沿原记录；本次修复新增 0、删除 0、改名 0。A9 其余 29 个预测、A10 的 52／可选 8 仍排除在该截面增量之外，本批未作新的身份准入决定。

715＝22＋168＋525 是 Freeze-05 本次执行身份集合大小；714＋1 是终态分布。二者均不加到累计身份增量 179，也不加到 validation6。validation6 保持独立 G1 73／G2 5,369，其历史期待与本次执行分开；本批未运行、未重签 validation6、X61、A7 或 L5，不推算最终 L5/G2 身份总数。

## 交付与剩余门

本批只新增 batch-04.md、reconciliation.md 和项目 tasks/s425-result.md 三份记账文档。证据路径、实际 bytes/SHA-256、逐名 22 身份、计数校验及旧原件保全见 reconciliation.md；两份交付文件的最终 bytes/SHA-256 由 s425-result.md 外钉，避免自哈希循环。

源码独审、同代定向验证、Root 片级接受已分别按实记账。A7 行为验收仍欠，最终 A17/L5 仍 NOT_FROZEN / NOT_RUN / NOT_ACCEPTED；Git 精确调用链资格 NOT_DETERMINED，commit 与 push 均 HOLD，未交合格检查点、远端回读或发行接受。D05-04/06/07 的责任与解除条件继续有效。

goals 任务目录 /home/hatch/workspace/goals/levnote/hidden_files/tasks 不在本轮可写根，approval=never，未尝试越权；依用户允许的回退，将报告保存为 [tasks/s425-result.md](../s425-result.md)，不称 goals 已落盘。此归档位置限制不新增产品债，不改变 59／179。S425 的机械对账不是本账新增的独立复审或总集成接受。

