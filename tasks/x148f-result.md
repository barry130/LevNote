**X148f（星驰）结论：FAIL，维持 TEST_HOLD。** 命名空间误判修复通过；负控尚未证明“停跑后不启动后续命令”，且源码存在可复现的启动窗口。S435b 继续保持 void，不产生产品成绩。

1. **统一身份口径：PASS。**  
   [修复源码](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/supervisor-source.py:81)通过 NSpid/NSpgid 首端核对 procfs PID/PGRP、末端派生 API PID/PGID，并核对 namespace、父进程及唯一匹配。未发现硬编码 7、3885 或固定偏移。启动登记与扫描共锁；清理和组信号统一经过映射核验，保留 leader starttime 防复用。  
   本次以原函数 AST、内存快照和惰性信号桩复核：缺失映射、矛盾组号、错误 namespace、错误 API PGID、leader starttime 变化均抛出 StopRun，不发送组信号。

2. **正控：PASS。**  
   [attempt-03 原件](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-control-evidence/attempt-03/positive-control.json)记录 API PID/PGID **5/5** 对应 procfs **11775/11775**。并发扫描等待登记锁 **36,315,483 ns**，随后看到已登记 owner；25 次运行采样无失败，其中24次观察到 exec 后 argv，18次观察到存活子进程。wait exit **0**，末次清理无存活组成员。收据与原始记录吻合。

3. **负控：FAIL，阻断 X148f-F1。**  
   扫描拒绝外部进程及不误杀两项通过：[原件](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-control-evidence/attempt-03/negative-control.json)显示同可执行文件、同脚本、同名 `go` 的外部进程 **11778** 及其子进程被拒绝；SIGTERM 仅发给自有 API PGID **8**，自有 wait **-15**，外部进程随后自然退出 **0**。

   **“不续跑”未闭合。** [控制程序](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-control-evidence/s436-control.py:112)直接赋值 `STOP_NO_FURTHER_COMMANDS` 和 `subsequent_command_started=False`，没有经过运行器调度验证。

   [运行器](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/supervisor-source.py:378)在循环开头检查违规事件，但随后执行输入回读，到 Popen 前不再检查。本次执行该段原始 AST，将所有文件和进程操作替换为内存桩：在输入回读期间置位违规事件，结果仍调用 Popen 桩，`launch_count=1`。因此 independent-review 对“不续跑”的 PASS 超出了原件证明范围。

4. **迭代诚实性及保护面：PASS。**  
   三代正/负控原件分别保留 **FAIL/FAIL、PASS/FAIL、PASS/PASS**；没有把旧 FAIL 改为 PASS。[交付清单](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/s436-delivery-manifest.json) **24件** bytes/SHA-256 全部匹配。旧控制源码路径虽已指向最终版，但可从 [S436 原始日志](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s436-run.log:6827)在内存重建三代源码，均匹配各代收据哈希。

   独立回读通过：**17,105项冻结文件、267,809,094字节、1,838个目录、34件原证据、604件 revision 产物、42件旧运行产物**均无差异；11项 delivery pins、6项 contract pins、3项工具 pins及旧运行封存指针全部匹配。项目报告与 goals 副本逐字节相同。另：报告声称 source-review 有22项，实际为12项；22项属于 independent-review。

5. **重跑放行：FAIL。最小修正清单：**
   
   - 将扫描发现违规后的事件发布，与启动许可检查/Popen 纳入同一锁协议；输入回读后、Popen 紧前在锁内重新检查，确保已发现违规后不再启动命令。
   - 新建控制代，经过实际启动调度路径验证上述窗口；记录真实启动次数和后续命令未启动证据，替代常量赋值。保留前三代原件，更新复核与交付 pins。
   - 修复复审通过后，由控制方重新具名安排唯一槽，使用全新运行目录。当前源码仍固定旧 `runs/test-01`，须准备新入口；重新回读冻结输入和 pins，从命令 test-01 开始执行完整28条计划，沿用原停跑规则。vet/build 仍须分阶段放行。

**报告未落盘：**goals 任务目录与项目 `tasks/` 均实测 `ST_RDONLY=true、W_OK=false`，无法创建 `x148f-result.md`；以上为完整可归档报告。本次未修改文件、未运行 Go、未启动或发送信号给控制进程。