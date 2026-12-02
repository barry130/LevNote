# S425 · A17 验收债总账批次四交付（星驰）

已按 R50 Q2 追加 [batch-04.md](s425-evidence/batch-04.md) 与 [reconciliation.md](s425-evidence/reconciliation.md)，未回写 batch-03 或旧账／旧签。**未清偿 62＋0－3＝59 项；累计测试身份增量 179＋0＝179 名（99 顶层／80 子例）。** 历史 72 项＝已清偿 13＋未清偿 59。

本批只消费 D05 后继。D05 未清偿从 6 降至 3；其他片 56 项未清偿逐 ID、责任角色及解除条件原文继承于 reconciliation.md，没有追入其他片在 batch-03 后的并发结果。

## 逐项结转

| 原债 | 本批处理 | 期末状态 | 未清偿增减 |
|---|---|---|---:|
| D05-01 | batch-03 已销；本批沿用，不重复销 | CLOSED_SCOPED | 0 |
| D05-02 | 同代完整 22 PASS，涵盖 ReadyButtons 与原八项 NOT_RUN；X134m、R50 | CLOSED_SCOPED | －1 |
| D05-03 | Freeze-05 全 22 各一次运行／终态，不拼历史成绩；X134m、R50 | CLOSED_SCOPED | －1 |
| D05-04 | 仅销白名单子项：app/T02/颜色 168 PASS、editor 524 PASS＋1 获准 SKIP；app 全包 DEFERRED | OPEN_PARTIAL | 0 |
| D05-05 | 按 e3ad985e… 产品与 0587e467… 断言实际后像及 X134h/k 源码独审、R50 记已满足 | CLOSED_SCOPED | －1 |
| D05-06 | 仅记实际 test 与源码／结果复审；vet、build 本次 NOT_RUN，Git 检查点未交 | OPEN_PARTIAL | 0 |
| D05-07 | Windows 实机键盘、IME、UIA／读屏、DPI 无新证据，仍欠 | OPEN | 0 |

D05 剩余责任：04 由测试／主题／输入 owner、Bodhi 后续具名冻结／执行／独审者在 A8 执行获准后补 app 全包及足额旧新 union、原 SKIP/capture；06 由 Bodhi 阶段执行／独审及 Git 工具 owner 另行获准补 vet/build 与阶段复审，精确 Git 调用链获 Root 放行后交检查点／正常快进推送及完整远端 SHA 相等回读；07 由 Bodhi 绑定 Windows B4/B6 操作者和记录人，交同包实机各项原始证据并获对应接受。详细条件见两份账本；整条 D05 与 A15 整项均未标为完成。

## 证据与边界

本片接受的实际后像：

- native/app/source_language_rename.go：31,463 bytes；SHA-256 e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323。
- native/app/source_language_rename_tab_a15_test.go：25,529 bytes；SHA-256 0587e46750f9e3698133c1d886c0c1b3698315fdb56b3a47f06388777514aa4a。

S425 只读复算成功目录三份原始 JSONL 共 3,308 行：715 个不同身份各 run=1／terminal=1，714 PASS／1 SKIP／0 FAIL／0 NOT_RUN；与事前计划和收据一致，S374 九禁跑零交集。22 个 A15 名字全在原 179 名中，本次修复新增身份为 0。715 是执行集合大小，不是身份增量；validation6 G1 73／G2 5,369 不动，两份原清单摘要与旧索引一致。

Freeze-03 的 13 PASS／1 FAIL／8 NOT_RUN、Freeze-04 的 17 PASS／1 FAIL／4 NOT_RUN 原签及失败原件保留；两次 Freeze-05 启动前停止各记 715 NOT_RUN，不拼成绩。原始证据与旧账等 45 件只读摘要及 22 身份逐名表均在 reconciliation.md，交付复读核其未变。

源码独审（X134h/k）、同代定向验证及结果独审（Freeze-05／X134m）、Root 片级接受（R50）分栏记实。A15-K12-TAB-001 自 R50 起 CLOSED；该事实不抵消 D05-04/06/07。Git 调用链资格 NOT_DETERMINED，commit/push 均 HOLD；A7 行为与最终 A17/L5、Windows／CI／D1 等后置门保持原债。本批没有运行 Go、gofmt、test、vet、build 或 Git，没有修改产品／测试／旧证据，没有自签新独审或发行接受。

## 交付文件实际 bytes／SHA-256

| 文件 | bytes | SHA-256 |
|---|---:|---|
| [batch-04.md](s425-evidence/batch-04.md) | 11,668 | 497a9790ef3777345f8c9322fc8618057e94b5b8a92fb8f725fa6dc999ea2d1f |
| [reconciliation.md](s425-evidence/reconciliation.md) | 42,486 | 11198b068bfb8ffb6bb3b8f4f2ae7e501f6e37e315b9f6af6a93708a65620cfe |

仅新增上述两份账本与本报告三份记账文档。报告不自哈希，避免摘要循环。

**goals 未落盘，已按用户回退授权存项目 tasks/s425-result.md。** 指定 /home/hatch/workspace/goals/levnote/hidden_files/tasks 不在本轮可写根，approval=never；未尝试越权、未申请权限。此归档位置限制不新增产品债，不改变 59 项／179 身份。

