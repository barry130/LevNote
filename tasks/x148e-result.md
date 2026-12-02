**X148e（星驰）裁定：S435b 属于“运行器工具缺陷导致的无效尝试（void）”。停跑正确，不构成 A9 切片 FAIL，不产生阶段成绩；目前不放行重跑。**

1. **停跑归因及事实核验：PASS。**

   [启动记录]( /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/commands/test-01/process-start.json)中的 Popen PID/PGID 为 **7/7**；同次 `/proc` 快照显示新启动的 bash 为 **PID 3885、PPID 3845、PGRP 3885、starttime 138954**。随后[守卫日志第 55 行（scan_id=53）](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/process-scans.jsonl:55)记录该进程以相同 PID、父进程、组号及启动时间成为本地 Go 进程，身份读取无错误，但 `allowed_pgids=[7]`，因此触发 ownership 违规。

   [运行器源码](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/supervisor-source.py:294)直接用 `p.pid` 登记许可组，再与 `/proc/stat` 的 PGRP 比较；违规后走 `killpg(p.pid, SIGTERM)` 路径。[wait 收据](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/commands/test-01/wait.json)确认返回 **-15**、完成 wait、未超时。这形成自有子进程被误判并终止的证据链。原件未保存命名空间映射字段，具体映射机制仍须补证。

   全部 201 行扫描中，唯一 Go 违规记录就是上述自有进程，不支持将本次终止归因为外部闯入或产品测试失败。另有 9 项 `/proc/*/exe` 权限错误，故不作“全系统绝无其他 Go 进程”的扩大声明。

   执行范围核验通过：[运行终单](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/run-final.json)及目录均显示仅启动 test-01，一条完成记录，无重试；stdout、stderr、JSONL 实测均为 **0 字节**。其余 27 条及 vet/build 未运行。空流不能证明测试主体是否已经开始。

   冻结核验通过：五份运行前、中、后守卫收据均 `match=true`、差异为空。我本次在内存中重新核验 **34 件原证据、17,105 项冻结文件、1,838 个目录、267,809,094 字节**，仍无差异；20 项输入/工具 pin、42 项运行产物及最终封存指针亦全部匹配。项目报告与 goals 完整副本逐字节一致。

2. **void 定性：PASS，确认。**

   本代记为 **运行器基础设施故障／INVALID（void）**。原件中的命令级 `FAIL`、阶段 `AUDIT_FAILED` 和 exit -15 必须保留，不改写原收据；它们不等于产品断言 FAIL。

   [机械审计](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-01/audit/mechanical-check.json)为 `FAIL_OR_INCOMPLETE`，完整流条件为 false，5,540 个预期身份均无观测事件；PASS/FAIL/SKIP 终态均为 0。A9 的 33 行是 `FAIL_OR_MISSING`，A8 九行是 `FAIL_OR_INCOMPLETE`，**均不能转化为成绩，也不能宣称 A8 `ZERO_EVENTS`**。本代执行登记记录保留；新代须重新具名安排。

3. **当前重跑放行：FAIL，修复证据尚未提交。**

   修复后须由 **X148 具名续审**以下证据，全部通过才可交控制方重新分配 test 席位及唯一槽：

   - **统一身份口径：**记录执行器、子进程的命名空间标识及 `NSpid/NSpgid` 等映射证据，证明启动接口与扫描接口的 PID/PGRP 如何对应。禁止硬编码 7、3885 或固定偏移。所有权判定、存活检查、清理验证和信号目标均须使用明确且一致的口径。
   - **正控：**在相同 Harness/沙箱环境验证自有启动、exec 转换、子孙进程及退出回收全过程，证明不会误报或误杀；覆盖启动登记与扫描并发窗口，并保留防 PID 复用的启动身份。
   - **负控：**独立外部控制进程须被实际扫描并拒绝，即使使用相同可执行路径或名称也不能获准；验证停跑后不会误杀外部进程、不会继续启动后续命令。可使用符合现有分类规则的惰性替身完成控制实验。
   - **闭环证据：**保存控制程序、精确命令、原始进程记录、判定、信号、wait、清理及退出收据；缺失或矛盾的映射须停止运行。当前 `cleanup_group_empty` 同样受错误组号比较影响，修复必须覆盖该路径。

   修复写域建议限定为**新建的运行器修复目录及独立控制证据目录**。产品源码、测试、冻结输入、revision-01 计划/审计器及本代 `runs/test-01` 全部保持原样。X148 审核修复与控制证据通过后，重新回读冻结输入及 pins，以全新运行目录从 test-01 开始完整执行 28 条；vet/build 继续按原阶段边界单独放行。

**报告未落盘：**goals 任务目录和项目 `tasks/` 均实测 `ST_RDONLY=true`、`W_OK=false`，因此无法创建 `x148e-result.md`。以上为完整报告；本次未改文件、未运行 Go。