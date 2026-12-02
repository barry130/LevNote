# S436b 运行器修复续接报告

时间：2026-11-30T07:31:22.106668+00:00  
结论：修复源码与最新控制证据通过本次接续复核；等待预先具名的 **X148** 正式修复复审。本报告不构成 test 阶段放行。

## 范围与边界

核对了任务域 `.localtools/bodhi-continuation/a9-smallchain-20261130-01` 内的冻结输入与控制材料、原消费目录 `runs/test-01/`、修复目录 `s436-runner-fix/`，并复读 `tasks/x148e-result.md`。独立 `s436-brief.txt` 在项目树、`.codex` 与 `/tmp` 下未找到；本次复核依据是当前续接指令、控制原件与 X148e 裁定，故不声称读过该文件。仓库内也没有 `goals/` 任务目录，因此报告按要求落在 `tasks/s436-result.md`。产品树、冻结输入、`s434-revision-01/` 与 `runs/test-01/` 均未修改；未运行 Go、产品测试、vet、build，也未重跑 test 阶段。

## 修复件及前后像

前像为原 `runs/test-01/supervisor-source.py`，后像为新建修复副本 `s436-runner-fix/supervisor-source.py`。两者不同：

| 文件 | 大小 | SHA-256 | 状态 |
|---|---:|---|---|
| `runs/test-01/supervisor-source.py` | 38294 | `d0bd68edf2abce788c99c79bd4789f3f2dba6b61d3afeba35ee1ee8a5e0b0223` | 保留的前像，未改 |
| `s436-runner-fix/supervisor-source.py` | 46553 | `3be3fa3f2803cf5b102f471e24794049308d61e093c7a908817974247de44734` | 修复后像，接续前已存在 |
| `s436-runner-fix/source-review.json` | 4026 | `cd51da786d31755d858ff9121e568271b9c6cabb3fbd6d09bc429dc7be49b9d3` | 本次新增源码复核收据 |
| `s436-control-evidence/attempt-03/independent-review.json` | 17213 | `dbe0ecd9e7b5ae08f72d1d37087982b56194acbc21924bfad0f3bbb35775da83` | 本次新增证据闭环复核收据 |
| `tasks/s436-result.md` | 本文件 | 见交付清单 | 本次报告 |
| `s436-runner-fix/s436-delivery-manifest.json` | 见清单本身 | 见清单本身 | 本次新增逐件清单；不递归收录自身哈希 |

本次新建文件只在修复目录、控制证据目录及被指定的报告目录。全部新增文件与正负控收据的 bytes/SHA-256 清单见 [交付清单](../.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/s436-delivery-manifest.json)。

## 运行器源码口径对照

源码静态复核结果见 `s436-runner-fix/source-review.json`（22 项断言通过）。核心变化及复核结论：

- 旧实现以 Popen 的 `p.pid` 与 `/proc/<pid>/stat` 的本地 `pgrp` 直接比较，并将 `p.pid` 用作 `killpg` 目标；该数值在当前启动 API 与 procfs 视图的 PID namespace 不同。
- 新实现读取 `status` 的 `NSpid` / `NSpgid` 与 namespace inode，并验证其首端分别对应 procfs 的 `stat.pid` / `stat.pgrp`，末端才作为启动 API 所见 PID/PGID。未发现硬编码偏移或特例 PID。
- Popen 子进程只有在 `/proc` 中唯一匹配、父进程映射回 controller、namespace 一致且子进程仍存活时才登记。fork/exec 与登记和进程扫描共用锁。
- owner 保存 `starttime_ticks`。组成员和 cleanup 仍以 procfs 组号筛选后再核验 namespace 与映射 PGID；leader PID 被复用时拒绝宣称组已清空或发送信号。
- `_signal_owned_group` 先重新读取并检查组成员映射，再以已验证的 API namespace PGID 调用 `killpg`。无法证明映射时，异常路径只使用 Popen 的直接子进程句柄，不推导组信号目标。

## attempt-03 正负控闭环

最新 attempt-03 的 receipt-index 列出的五份收据全部存在且状态自洽；控制程序、惰性替身和修复运行器的字节数与 SHA-256 均匹配实物。程序和环境收据记录了精确 Python argv、namespace 映射；`product_go_tests_run=false`。逐项独立复核见 `s436-control-evidence/attempt-03/independent-review.json`。

| 控制项 | 结果与收据事实 |
|---|---|
| 正控 | `positive-control.json` PASS。扫描线程在启动登记锁窗口等待，并在登记后看到同一 mapped owner；exec 转换维持 PID/PGID 映射，扫描观察到同组后代；wait exit 0、组清理为空、无 ownership failure。 |
| 负控 | `negative-control.json` PASS。与正控相同的惰性替身路径启动的外部进程被实际扫描并作为 ownership violation 拒绝；决定停止且没有启动后续命令。只对已映射 owned PGID 发送 SIGTERM，owned wait 为 -15；外部进程在该信号后仍存活且未被 runner 发信号，控制程序随后自行回收并 wait exit 0。 |
| Fail-closed | `fail-closed-selfcheck.json` 的九项全部 PASS：有效/缺失/矛盾映射、leader starttime 复用、映射缺失时停止、信号目标复核、cleanup 复核、映射派生标识及产品测试边界。 |

收据链逐文件索引包含在交付清单中。顶层 attempt-01、attempt-02 与 attempt-03 均保留原件、未修改或重新命名：三代正控/负控依次为 **FAIL/FAIL、PASS/FAIL、PASS/PASS**。旧代 FAIL 仍是开发迭代原件；receipt-index 的 PASS 仅表示该代索引文件标记，不能覆盖控制本身的 FAIL。

## 交接结论

本次源码口径复核、最新正负控制实验和 fail-closed 自检均通过，接续证据已闭环。正式修复复审仍由预先具名的 **X148** 承担。须待 X148 复审与控制方后续明确放行，才可安排唯一 test 槽；本次结果不代表产品测试 PASS、阶段成绩或重跑授权。
