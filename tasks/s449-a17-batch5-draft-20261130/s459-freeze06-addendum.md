# S459 · A17 第五批草稿增补：Freeze-06 五项存量失败

**DRAFT；记账者：星驰 S459；日期：2026-11-30（UTC）。仅追加草稿，不改变第四批正式账。**

承接 [S449 草稿](batch-05-draft.md) 和 [对账文件](reconciliation.md)。依据为 [Root R53-Q3](../../.localtools/bodhi-continuation/a7-candidate/root-ruling-r53-20261130.md) 与 [X148t 第 2 节](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x148t-result.md)。五项仍按测试身份分别记债；S457 后续静态定位已确认共同挂载阻断根因，但修复与回归证据仍欠，不能合并债项或销账。本件不修产品、不运行 Go，也不消费后续运行结果。

## 证据域与原始位置口径

下表每行的 F06／E06／R06／J06 均指本节的准确路径，属于 **S456 执行、X148t 复审的 Freeze-06**，不因旧目录名中有 `s455` 就改代：

| 代号 | 证据对象／准确项目相对路径 |
|---|---|
| F06 | 冻结证据域：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/` |
| E06 | 执行证据域：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/s456-evidence/` |
| R06 | 运行目录：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/runs/test-s455-01/` |
| J06 | 原始 JSONL：`.localtools/bodhi-continuation/a9-smallchain-20261130-06/runs/test-s455-01/commands/test-01/test.jsonl` |

全部身份属于 `levnote.local/native/app`。行号为 J06 从 1 起算的物理行号，与 X148t 第 2 节一致；范围含 RUN、断言输出和 FAIL 终态。原件留在原域，不复制重写。X148t §1 已提示 R06 的 `run.json`／`run-final.json` 遗留 S435b、Freeze-01、X148e 字段；不拿该旧字段作为本代身份依据，本件也不修写旧元数据。

## 五项逐身份草稿债

`S459-D01`…`S459-D05` 仅为本增补的草稿引用键，不改动 D01…D10 原债编号，也不是测试身份新增。失败现象列逐字采用 R53-Q3 表格。每项均适用下方 **K1** 处置口径。

| 草稿债键／状态 | `app` 测试身份 | 失败现象（R53-Q3 原文） | X148t 原始失败位置（J06） | 证据域与运行目录 | 处置口径 |
|---|---|---|---|---|---|
| S459-D01 · OPEN_DRAFT | `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable` | 最小尺寸只读画布补帧后仍未发出 exporter 请求 | 行 196–200；断言行 198；FAIL 行 200 | F06／E06；R06，test-01 | 根因已由 S457 定位；修复与回归证据仍欠；K1 |
| S459-D02 · OPEN_DRAFT | `TestBuiltinMarkdownPreviewFlushesDifferentDraftThenNavigatesWithoutModeChange` | 首帧有目标标题，无目标正文“草稿段落” | 行 2813–2817；断言行 2815；FAIL 行 2817 | F06／E06；R06，test-01 | 根因已由 S457 定位；修复与回归证据仍欠；K1 |
| S459-D03 · OPEN_DRAFT | `TestBuiltinMarkdownSplitNavigatesExistingViewAndRevealsUTF16Offset` | 分屏帧后既有 `tab.View` 为 `nil`，导航后才出现 | 行 2818–2830；断言输出行 2820–2828；FAIL 行 2830 | F06／E06；R06，test-01 | 根因已由 S457 定位；修复与回归证据仍欠；K1 |
| S459-D04 · OPEN_DRAFT | `TestBuiltinMindmapReadonlyHiddenTargetRefusesWithoutMutation` | 只读场景未发出 exporter 请求，未到达隐藏目标断言 | 行 2839–2843；断言行 2841；FAIL 行 2843 | F06／E06；R06，test-01 | 根因已由 S457 定位；修复与回归证据仍欠；K1 |
| S459-D05 · OPEN_DRAFT | `TestBuiltinMindmapSplitHiddenNavigationPreservesSourceSelectionAcrossUndoRedo` | 大纲已有条目，分屏帧后 `tab.View` 仍为 `nil` | 行 2848–2852；断言行 2850；FAIL 行 2852 | F06／E06；R06，test-01 | 根因已由 S457 定位；修复与回归证据仍欠；K1 |

**K1（逐项适用）：** 只记存量失败信号，五项仍按身份分别保留，不因共同根因合并债项。S457 已定位共同挂载阻断：大纲工厂提前激活 format Host，标准挂载在 `Adapter.Create` 前返回；修复与回归证据仍欠。即使后续某代单次通过，也只记该次 PASS，不自动销 A17 债；销账须另有根因处置与回归证据。本限定口径不延伸至 A17 最终集成、Windows 或发行验收。限定判断必须同时匹配身份与 R53 表列失败现象，同名异因不得引用本表豁免。

S457 定位报告已落盘于 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s457-result.md`，项目副本为 `tasks/s457-result.md`；两者 16,355 B、SHA-256 `5e3d322fb1e99a47e4f312a8fda94a49aeaf6adf7f947c5ec4e3f238ddcfb2e1`。其结论是五项共享同一挂载阻断根因，最小修复候选为 `native/app/outline.go`；本增补吸收“根因已定位、修复与回归证据仍欠”，不把它记为已销账，也不把候选文件写域当作已实施修复。

## A9 片条目状态注记（R53 关闭判据摘要）

本节附属于既有 **D10-03／D10-04** 状态，不另造 A9 债，也不解除 D10-01…D10-06。

- **Freeze-06 原签保留：** test 为 FAIL，test-01 退出 1，终态为 1,594 PASS／10 FAIL／26 SKIP；其余 27 条命令未启动。A9 为 15 PASS／1 FAIL／17 NOT_RUN，vet／build 均 NOT_RUN。原流不完整，A8 九项维持 FAIL_OR_INCOMPLETE，不记 ZERO_EVENTS。3,910 个预期身份 NOT_RUN 与 27 条未启动命令是不同口径。本件仅转记 R53 五项，不把全部 10 个 FAIL 都转为例外；Q1 的 IME 断言及 Q2 的四个 picker 身份由 R53 另行处置。
- **新代前提：** Q1、Q2 后像停写并独审后另建 Freeze-07、新证据域及各阶段独立 run，禁止续跑 R06。保留六产品根、28 条 test、全深度身份目录、原 SKIP 合同和 A8 九项预排除。先跑其余 27 包，最后完整 app 包一次；不拆跑、不滤五项、不改包内顺序。新顺序、五项失败特征与限定判定器须事前钉存并独立预检；每段另行具名授权、绑定本代 manifest／计划／预检回执及准确 run 目录，单槽串行，守卫、原始输出、退出码和清理回执完整。R53 裁定本身不等于运行授权。
- **test 限定关闭：** 28 条全部执行、JSONL 完整可审；A9 33/33 各一次 RUN 和一次 PASS；Q2 两父两子四身份均实跑 PASS。其余 27 包全部退出 0，包终态符合冻结合同；全深度身份无未解释的缺失、额外、重复或未终结；SKIP 及豁免子例仅按原合同，A8 九身份及后代在完整流中确无事件。app 全过按严格结果记 PASS；若 app 退出 1，仅当全部 FAIL 非空、逐一同时命中本表身份和现象且包失败只由这些断言解释，才记 **A9 限定通过；app 全套 FAIL**。严格审计与限定判定分开出账。同名异因、新 FAIL、异常退出、超时、证据或守卫不全均停，不进 vet。
- **vet 无例外：** test 结果经独立复审且另行放行后，同一冻结输入逐根 6 条 vet，6/6 退出 0、无诊断失败，守卫及回执完整；五项不作例外。
- **build 无例外：** vet 经独立复审且另行放行后，同一冻结输入逐根 6 条 build，6/6 退出 0，守卫及回执完整，再交独立复审；五项不作例外。
- **片级边界：** 三段复审齐备后，仅由 Root 关闭 A9 基础片分段验证；当前没有据本件关闭任何条目。本片限定口径不延伸至 A17 最终集成、Windows 或发行验收，也不自动解除五项草稿债、Git 检查点或共享合同释放义务。

## 增补后草稿截面

| 账栏 | 第四批正式数／S449 原草稿截面 | S459 草稿增补 | 增补后草稿截面 |
|---|---:|---:|---:|
| 未清偿债 | 59 | 新增 5／解除 0／重开 0 | **64** |
| 债明细累计 | 72 | 新增 5 | **77** |
| 已清偿债 | 13 | 0 | **13** |
| 累计测试身份增量 | 179（99 顶层／80 子例） | 新增 0／删除 0／改名 0 | **179（99 顶层／80 子例）** |
| validation6 G1 | 73 | 0 | **73** |
| validation6 G2 | 5,369 | 0 | **5,369** |

算术：59＋5－0＝64；72＋5＝77＝13＋64。新增的是五项债务记录，测试身份本身早已存在，不把它们再加到 179，也不加到 validation6。第四批正式数仍为 **59 未清偿／179 身份增量**，其正式明细仍为 72／13／59；S449 原草稿的 59 是原截面，最新草稿截面以本增补及对账登记为准。本次没有正式第五批入账、Root 片级接受或销账。

## 只读来源的文件身份

以下为 S459 实际读取时的 bytes／SHA-256；不改写来源。

| 来源 | bytes | SHA-256 |
|---|---:|---|
| `.localtools/bodhi-continuation/a7-candidate/root-ruling-r53-20261130.md` | 6,432 | `b856cf02f848f9d2cd5d701f49fbcfb972503708f53202e558785a768f10e474` |
| goals `tasks/x148t-result.md`（上方绝对路径） | 9,665 | `277f6e608b94832d3785c3040a8e162f8fbd2653d12c2cbe2d4dc88b1c03a125` |
| 项目 `tasks/x148t-result.md`（与 goals 原件逐字节相同） | 9,665 | `277f6e608b94832d3785c3040a8e162f8fbd2653d12c2cbe2d4dc88b1c03a125` |
| J06 原始 JSONL | 1,718,517 | `5b5ae815297ea8794a5451e571222015d6dde67e94ca870ed258efe593153464` |
| 第四批 `tasks/s425-evidence/batch-04.md` | 11,668 | `497a9790ef3777345f8c9322fc8618057e94b5b8a92fb8f725fa6dc999ea2d1f` |
| 第四批 `tasks/s425-evidence/reconciliation.md` | 42,486 | `11198b068bfb8ffb6bb3b8f4f2ae7e501f6e37e315b9f6af6a93708a65620cfe` |

S449 草稿追加前身份：`batch-05-draft.md` 为 14,770 B／`4846089215bf747a581e7298b4212f72c5c27f8c6b888546ee28a20dfbcb5173`；`reconciliation.md` 为 2,882 B／`60aaa1ee4467a2017b93e9389dbfd0c5144e2861a21ac8dcb7a8080f9c9d068d`。本次只在两件末尾追加后继登记，原 S449 内容作为历史截面保留。
