# S416 · 批次三逐项对账汇总

**期初未清偿58＋新增6－解除2＝期末62。身份增量175＋4－0＝179。** validation6 G1=73/G2=5369，零变更。只增后继，非接受/冻结/注册/运行授权。

| 片账 | 期初未清偿 | 新增 | 解除 | 期末未清偿 |
|---|---:|---:|---:|---:|
| D01 A13 | 5 | 0 | 0 | 5 |
| D02 A16 | 9 | 0 | 0 | 9 |
| D03 A14 | 6 | 0 | 0 | 6 |
| D04 A11-S1 | 4 | 0 | 1 | 3 |
| D05 A15-Tab | 7 | 0 | 1 | 6 |
| D06 A15-S1 | 2 | 0 | 0 | 2 |
| D07 A8-S1 | 5 | 0 | 0 | 5 |
| D08 A12 | 12 | 0 | 0 | 12 |
| D09 X61/A7整链及A17/L5后置门 | 8 | 0 | 0 | 8 |
| D10 A9-S1 | 0 | 6 | 0 | 6 |
| **合计** | **58** | **6** | **2** | **62** |

解除逐项：

- D04-04：X136 test→X138 vet→X139 build链闭合，限获审formats/modules，D04-03四全包union仍欠。
- D05-01：S409/X134e/S412建立新代/28输入/具名席位/实际独占冻结窗；不追认旧任命，不代替结果独审或行为接受。

新增逐项（S397明确停点，X141批①静审与S413派工核范围）：

- D10-01：A9 批次②③④完整实施。
- D10-02：A9 十件整片源码独立复审与Root后像接受。
- D10-03：A9 实际后像/旧新union/工具环境/capture冻结及33身份正式登记。
- D10-04：A9 分阶段受控Go验证。
- D10-05：A9 合格检查点与完整远端SHA回读。
- D10-06：A9共享合同租约释放及下游独立消费验收。

D06-04仅Go链子步骤经X137完成，Git检查点尚欠，**未整项解除**；D03-01/02只收静态/字节环与额度状态推进，**未整项解除或重复增项**。旧已清偿8项原样保留；历史累计66＋6＝72＝已清偿10＋未清偿62。

身份逐项新增（全部源码已交、X141静审、NOT_REGISTERED/NOT_RUN）：

- `levnote.local/native/formats/markdown::TestA9ImageReferenceRoundTripExactBytesAndRanges`
- `levnote.local/native/formats/markdown::TestA9ImageReferencePathRepresentationRefusesAmbiguity`
- `levnote.local/native/formats/markdown::TestA9ImageAdmissionFormatAndBudgetBoundaries`
- `levnote.local/native/formats/markdown::TestA9ImageAdmissionAggregateReservations`

原175名不删不改名：147实施集合＋28 A12提案。增加A9已实施4名后为151＋28＝179＝99顶层＋80子例。A9其余29预测仍排除，33＝4＋29；A10 52/可选8继续排除。与validation6 G1/G2均零同名，不据此决定最终L5/G2总数。

Tab：S412独立本代13PASS/1FAIL/8NOT_RUN，两组回归168/525全部NOT_RUN；S407的12PASS不合并。A15-K12-TAB-001 OPEN，ReadyButtons FAIL待X134结果独审定性，app全包DEFERRED。

Git：S390d仅3/41绑定；R46原封存额度消费1/1余额0，r3 FAILED_STOPPED/STATIC_SEAL_UNCONFIRMED/GIT_HOLD；S414/X146只派后继编制。R45 Q乙未启动0/10，签署包/附录不是启动会签；与真实fsync0/2并列等外部宿主。PAT DRAFT_UNSIGNED。

详账见[batch-03.md](batch-03.md)，72项全条件见[debt-ledger.json](debt-ledger.json)，179逐名和排除预测见[identity-delta.json](identity-delta.json)，来源摘要及核验见[evidence-index.json](evidence-index.json)。S416仅机械读回非独审。完整项目报告为[../s416-result.md](../s416-result.md)；goals指定归档尚未完成（目录不在可写根，approval=never）。
