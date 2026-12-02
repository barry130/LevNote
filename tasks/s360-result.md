# S360 · 星驰 · X61 启动日执行包 R30 修正交付

日期：2026-11-28。状态：**DOCUMENT_ONLY / NOT_EXECUTED / NO_SIGNATURE_CREATED**。

修正件已按任务指定路径落盘：

[`a7-candidate/x61-launch-execpack-amendment-r30-20261128.md`](../a7-candidate/x61-launch-execpack-amendment-r30-20261128.md)

- 实际绝对路径：`/home/hatch/workspace/projects/LevNote/a7-candidate/x61-launch-execpack-amendment-r30-20261128.md`。
- bytes：**31,903**。
- raw SHA-256：`6e407d27b0e0f1138c0c3417def3b3f48ff758adf567d836ad94901eab95ce24`。

修正件明确取代 S357 §12.1–12.3 中冲突的 supervisor 部分：正式原件采用本调用 H 持久化的 CREATED(M)/P_EXEC_WAIT/WAIT_EXEC_ENTERED/WAIT/P_DONE，按 H 序号、原路径和逐件完整 pin 绑定；freeze 输出记“不适用（未调用）”。列明 R30 §12.3 的身份、责任、工具、三个截止及 status/terminal_status/wait_status/signal/wait_error 映射；工具退出和共享双流归属独立记账。chain/watchdog 仍各一次原 freeze CLI、各自 role/独立 output、不加 require-parent、各限 min(5秒,共同剩余时间)；三独签及 launch-after 总签按 S357 §12.3 不变。

源码时序已明确：P 观察 M 为 Z/X 后才计算 `Dp=min(D,当时单调时钟+30秒)`。未到该控制点不得伪造 Dp；Dp 与共同 Dclose 分账，P_EXEC_WAIT 的创建快照不能当 Z/X 原件。写清组外监督 O 在正式入口前接线、同 H 的 mnt/pid/user namespace 及独立组身份、有界观察/交付/定时、到期未终态即停止后继并逐组 TERM/KILL、P 失败后的原 A 实际收养/wait、证据与 Bodhi 失败签署/封存。没有新增生产程序或修改八件。

**启动前仍须具名确认 G1–G5，当前均为 MISSING/BLOCKED：** O 的具体已有接口/活身份及 namespace；Dp 的有界监视和时延/余量；后继关闭与信号能力；实际父/收养回收责任；输出持久化、独立 I/O 监督与签署封存接线。H/A 主循环只有原 D，H janitor 明确不计成功，不能据此宣称较早截止接管已落实。本文给出准确动作与缺项门，未将责任描述冒充已实现能力。运行状态仍为 `BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD`，不请求重新签发既有 X61 总体授权。

效力及 CONTROL 规程已列明：R30 原文优先，本文取代冲突/补充监督，S357 其余不变；R30 原文与本文分别逐字节排他纳入 `CONTROL/governance/`，源/副本九字段 pin 分列，纳入登记件及 wait-plan 绑定并在 fresh current-control 前实读。本次没有执行纳入。R30 文件正文仍称 R29，按用户指定的 R30 路径、Root 署名与 raw pin 识别并保留原字节；R29 草稿只作背景。

静态核验实际结果 **STATIC_PASS**（仅解析与只读核对）：

- 3 个代码围栏配对；1 个 Python 块通过 `ast.parse`；2 个 Bash 块通过 `bash -n`，未执行块内业务动作。
- C01–C24 共24项静态清单齐全；G1–G5 五项均明确保留 MISSING/BLOCKED；两份 freeze argv 的角色、独立 output/预算变量及无 require-parent 已核。
- 10 份引用输入的 raw SHA-256 与原件逐一一致（R30、R29草稿、S357、rev1、五件 PA 源码及冻结 wait 样本）；表中对应长度已核。
- S357 原件仍为 61,680 bytes / SHA-256 `38941665695604ba2c7c1c63c1df1c6866771f12656336063b733331a0d89454`，原18行启动清单保持完整。未改 R30、R29、S357、rev1、PA、launcher、产品源码或旧证据。

本次只新建修正件和本结果报告。没有创建 X61 EPI/CASE/固定别名，没有物化、mount、setpriv、探针、Go、正式链、wait 调用、实际接管、CONTROL 纳入、任何签署或推送；文档静态通过不表示现场启动门通过。
