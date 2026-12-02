X148x  
PREFLIGHT_FAIL  
S463-A9-Base-Freeze-08

本轮补充裁定：**维持 PREFLIGHT_FAIL；预算问题取乙，须新修订重新制备与预检，s463m 原件保留。**

目标报告路径：`tasks/x148x-supplement-result.md`。**当前文件系统权限为只读，报告未能落盘。** 以下为完整裁定正文；本轮未修改 goals、材料或宿主证据，未运行制备器、探针或 Go 命令。

审查日期：2026-12-01。下述时刻沿用原件标注的 CST。补件目录为 `.localtools/bodhi-continuation/a9-smallchain-20261201-08/x148x-supplement-s463m/`。

**(a) 容量证明：部分补强，未闭合 R56-Q1 的证明形式。**

确认补件中的 mount namespace `mnt:[4026532746]`、user namespace `user:[4026532320]` 与本代 `host-binding.json` 相符。原制备前记录的可用 **7,519,162,368 B** 大于 6.5 GiB，数值结论继续认可。

剩余缺口如下：

- 补充容量观测发生于 **09:00:50**，晚于预检结束 **08:51:11**，且明确声明不是制备前记录。它不能补成启动前已完成的容量、命名空间及配额联合核查。
- 补件记录了 inode 计数和“无配额机制”的说明，但没有提供手册要求的适用用户／组／project／overlay 配额核查原始结果。
- “工作区设备为 150 GiB 级、独立于 overlay”补充了归档落点信息，但没有给出归档位置至少 **512 MiB 可用配额**及 root 独占权限的核验记录。

依据：[R56-Q1](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/basis/root-ruling-r56-20261201.md:3)、[运行手册容量证明要求](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/BODHI-RUNBOOK.md:26)。同宿主代补充观测可作为旁证保留，尚不足以关闭该项。

**(c) 托管作业链：stderr 流绑定闭合；两作业独立执行与回收证明仍未闭合。**

本轮以流式解压方式独立复算，未将解压内容写盘：

| stderr 流 | gzip 字节数 | 解压字节数 | 解压 SHA-256 |
|---|---:|---:|---|
| prepare | 1,641,790 | 56,062,432 | `f8476f8a469a17def5a1409990a1ffc10f2f8c17cc9c13afde3cc6b00b6a8a4e` |
| preflight | 32,751,531 | 1,292,583,028 | `1802e41f56c77ab96a406193f9adf8d3a25cac138eada79f5cc1cfb8945321cb` |

两个 gzip 文件自身的 SHA-256 也与 `stream-bindings.txt` 相符。源侧长度、摘要声明与归档解压结果一致；既有全流序号连续裁定保持。因此，**两条 stderr 的源／归档内容绑定子项关闭**。

既有启动元数据与新增结束标记可以拼出阶段时间线：

| 阶段 | 启动记录 | 结束标记 | 标记退出码 |
|---|---|---|---:|
| prepare | 08:18:15 | 08:22:02 | 0 |
| preflight | 08:22:03 | 08:51:11 | 0 |

但实际交付的 `controller-exec-record-prepare-preflight.log` 为 **568 B、11 行**，内容是阶段 stdout 和结束标记；其中没有运行时执行结果封套中的 PID、总时长、wait 返回值或终止信号。**PID 6778、时长 1,976,796 ms、exit 0 只出现在 `stream-bindings.txt` 第 6 行的说明中。** 该说明没有独立绑定两阶段真实子进程 PID 及各自回收状态。

预检内部证据另确认主管 PID **7049**，但它不能替代缺失的制备作业与托管链回收记录。现有材料支持两个阶段报告退出 0，仍不足以按要求独立复核两作业的真实退出状态。

依据：[运行手册托管记录要求](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/BODHI-RUNBOOK.md:65)、[预检托管要求](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/BODHI-RUNBOOK.md:91)。

**(b) 预算：取乙，本代预检因预算越界失去签通过资格。**

补件已明确承认：预检观测流以未压缩形态落盘 **1,292,583,028 B**，且本轮没有低水位监控。仅这一条流就比 **1,073,741,824 B（1 GiB）** 上限多出 **218,841,204 B，约 20.38%**；阶段内其他证据和控制日志尚未计入。

[运行手册第 42 行](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/BODHI-RUNBOOK.md:42)规定各项超预算即停止，第 52–53 行进一步要求阶段证据／控制日志达到 1 GiB 立即停止并保留现场。同期 `/home` 可用空间据补件记载未低于约 5.7 GiB、完整观测流无缺失，均不足以解除这项独立停止条件。

因此不采用甲。将采集端流式压缩和主管字节计数停线绑定到未来正式授权，不能补成这一代已经遵守停止条件。此裁定亦与原 X148x 报告“若确曾越界，保留 s463m 原件并换新修订／新 base 重做”的处置一致。

后续重新提交时，应在新修订中落实采集端流式压缩、主管对全部阶段证据及控制日志的字节计数与停线，并在启动前完成容量和归档条件证明。不得原位补跑、复用已消费目录、刷新旧基线或截断观测流。

**补件钉存：**

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `ctrl-capacity-supplement-s463m.txt` | 608 | `0ec6eab83c6758ba0dfd99e1b017de61f7077de295b78a8cd40cf0c3e44a4423` |
| `controller-exec-record-prepare-preflight.log` | 568 | `d03bf4c5eb475ef697663c524b6e67a089f6bcc53cf7d500589aac7fab699a2b` |
| `stream-bindings.txt` | 1,296 | `8d95031507d1b3238befba951d83762ee7d84fb500841c5e1ade035b4b57fd32` |

**签署：X148x，PREFLIGHT_FAIL。** 剩余项为容量证明形式、托管作业真实回收记录，以及已确认须换代重做的预算越界。既有七项技术核验及两项处置裁可继续保留；宿主退出 0、`failure=null` 不改记为产品失败。正式 test 仍为 **0/28**，A9 未关闭，**本签署不授权正式运行**。

报告目标路径为 `tasks/x148x-supplement-result.md`；本轮因只读权限未写入。