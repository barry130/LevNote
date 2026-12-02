**尚未完成、不能送 X120。** S364 在 `evidence-v2/s364-20261128/` 新增了真实父 wait/失效、`/dev/full` 最终写入失败、阶段心跳夹具、扩展进程负载、协议负向探针及 outer→O→H 替代进程链的非正式证据；仍缺获准的 A 收养 M 并真实 wait、实际最终 fsync 阻塞/慢存储截止、live-v2 自身贯穿接管与封存的心跳、完整负载下真实 outer/Runtime 接管测量、信号 syscall 的真实 EPERM、到界 I/O 故障及 outer→O→真实 H/PA 接线。私有 mount namespace 探测仍是 `Operation not permitted`，S364 未重试。不能将这些夹具级或局部证据扩张为全能力通过。

# S364 · X61 live-v2 缺项补证

构建者：星驰，S364。日期：2026-11-28 UTC。范围：仅新增非正式夹具和证据；不签生产件、不启动正式轮、不解除 G1–G5。所有结论只报实际观测，不构成 X120 独立复审。

## 范围、版本边界与本代证据

先读了 S363b 全文、X119、R32、R31 Q2–Q4、live-v2 指定源码及 `evidence-v2/s363b-20261128/final3/`。新增夹具为 `evidence-v2/s364-20261128/s364_fixture.py`；它只导入冻结 live-v2，不改动 `x61_live_runtime.py`、`x61_independent_outer.py`、`procview.py`、`safeio.py`、`takeover.py`、`nonformal_object.py`、`measure_nonformal.py` 或 `test_live_v2.py`。不改 v3、live-v1、PA 协议、launcher、已接受八件及 final3。

`S364-INTEGRITY-01` 的复核显示：source-freeze manifest 中 9 个 live-v2 源件均与冻结副本的 bytes/SHA 相符；live-v1 原有源件也匹配；v3 原件仍是 50,910 bytes / SHA-256 `101a90221690a1318e3f8cdab2727b1ca9bdf6b551dbdfb4c5cfb2f5c48720ad`。S363b 保存的 final3 独立审计仍记录 478 个 JSON、372 个唯一 pin、0 冲突、0 不匹配；S364 的写入只落在新目录，没有写入 final3。新夹具自身 pin 为 45,167 bytes / SHA-256 `1ecfceac76029ed09fe6ad5dd9b7cd52b73b9d9d1d898aec792499d5c90f7853`，完整九字段及 S364 结果 pin 见 `evidence-v2/s364-20261128/s364-evidence-index.json` 与 `attempt-11/s364-manifest.json`。此前 attempt-01 至 attempt-10 是夹具开发迭代，各自留在 S364 新目录、不并入结论；本报告只引用 attempt-11。

冻结 live-v2 单测以 `/usr/bin/python3 -B -m unittest -v test_live_v2` 实跑，12/12 PASS、exit 0；原始 stderr（unittest verbose 输出）和运行 pin 在 `attempt-11/unit/`。非正式夹具的解释器、argv、cwd、env、来源 pin 在 `attempt-11/invocation.json`；190 个 attempt-11 文件有逐件 pin。所有样本只报告观察最大值，不推断 P99 或总体最坏上界。

## 六项补证：条款、实现位置、证据与裁定

| 项目 | 设计条款 | 实现位置 | 新实测证据 | 裁定 |
|---|---|---|---|---|
| 1. 父失效与责任转移 | R31 Q4：分别保留 A 对 P 的真实 wait、M 转给 A 的授权原件、A 对 M 的真实 wait；不能以 O wait 或 janitor 代替 | 冻结局部正常链见 `nonformal_object.py` 的 `p_main()` / `_wait_receipt_thread()`；S364 对照夹具在 `s364_fixture.py` 的 `case_parent()` | `S364-PARENT-01`：正常轮实测 A wait P（waited PID 相等、raw status 0）和 P wait M（waited PID 相等、raw status 0）。失效轮中 A wait P 成功，P 不 wait M；P 退出后 M 的 PPID 变为 PID 1，A 对 M 的 `waitpid` 得 `ChildProcessError(10, 'No child processes')`。无收养或移交收据 | **缺项仍在。** 真实证明了正常双层 wait 和失败路径；没有获准协议下的 M→A 移交及 A wait M，且没有引入 subreaper/daemon |
| 2. 最终存储故障与外层封存 | R31 Q4 / X119 §6：O 在最终持久化失败时，独立外层在原边界前保存双流，或记录无终件事实；FIFO open 阻塞不算此项 | 冻结 `x61_independent_outer.py` 的 `wait_child()`、`_takeover()`、`_close_raw_streams()`；故障 writer 和 fixture 记录在 `s364_fixture.py` 的 `role_writer()` / `case_final_storage()` | `S364-FSYNC-01`：O 在 FINAL_PERSIST 阶段对 `/dev/full` 的真实 write 收到 `OSError(28, 'No space left on device')`，O exit 17；outer 实际 wait 到 O（raw wait status 4352），以 `O_EXITED_NONZERO:17` 接管。outer result 状态 `TAKEOVER_COMPLETE`，外层 exit 1；双流 raw/copy 匹配，最终结果 readback 严格早于 boundary。外层运行约 0.736 秒 | **部分证明。** 证明最终写入 ENOSPC 失败后 outer 可封存失败结果；该 syscall 快速返回。没有真实 fsync 卡死、慢存储或 I/O 一直阻塞至 deadline 的实测，不能把 ENOSPC 说成 fsync 阻塞 |
| 3. 全阶段心跳 | R31 Q4 / X119 §6：正常监督、接管和最终持久化各阶段须有实际生成时刻；无 interval 样本不能证明阻塞阶段连续心跳 | S364 `case_heartbeat()`；冻结 Runtime 的 `run_takeover()` 只在接管起止写 heartbeat，outer 对 O 终止后的封存没有存活 O 心跳源 | `S364-HEARTBEAT-01`：独立 fixture heartbeat thread 4 阶段共 15 个生成样本，NORMAL 4、SUPERVISION 4、TAKEOVER 4、FINAL_PERSIST 3；生成间隔观察 max 0.045505 秒。另 `S364-FSYNC-01` 的真实 O 在退出前仅有 NORMAL / SUPERVISION / FINAL_PERSIST 样本 | **部分证明。** 四阶段分布属于独立夹具 heartbeat thread；它不是 live-v2 O 的连续心跳。真实 O 退出后到 outer takeover/最终封存期间没有 O 心跳，阻塞阶段也未被测；live-v2 全阶段心跳仍缺 |
| 4. 明确目标负载 | R32 Q1.2 / X119 §6：明示进程/registry 规模、CPU 限制、I/O、publisher/receiver/raw 拓扑，并在该负载下测交付、heartbeat、扫描、wait、双流封存；小样本只报最大值 | S364 `case_load()`、`role_load_worker()`、`role_publisher()`、`role_receiver()`、`role_raw_writer()`；复用冻结 `procview.snapshot()` 与 `safeio.create_bytes()` | `S364-LOAD-01`：一个实测负载：4 根各 1 个真实子进程 + 1 个 in-flight worker；另有 publisher、receiver、raw writer，共 12 个 helper 子进程。fixture modeled registry 为 4 根/9 个 worker 成员；CPU 为每进程 10ms 窗口内协作约 25% duty cycle，无 cgroup quota。publisher 24 个事件全部送达，publisher/receiver/raw writer exit 均为 0；delivery n=24 max 0.101876s，heartbeat n=45 max interval 0.090803s，process snapshot n=6 max 0.004814s，wait n=9（5 个 driver wait、4 个真实 root→descendant wait），raw stdout 65,536 bytes、stderr 32,768 bytes；raw pipe 完成约 0.098838s，双流写入及稳定回读约 0.096535s | **部分证明。** 拓扑、I/O、交付、扫描、wait、双流和误差口径均有新实测；该负载没有启动冻结 IndependentOuter/Runtime，也没有把 modeled registry 交给它执行接管。不能视为完整目标负载下的心跳失联、双扫、O wait 与双流 takeover/seal 上界 |
| 5. 权限、身份、时间、事件及 I/O 负向 | R31 Q3/Q4 / X119 §6：错 sender/receipt、迟到 Dp、静默无事件、缺 sidecar、真实权限失败、I/O 到界均须保留输入/输出/status | S364 `case_negative()` 调冻结 `LiveRuntime._verify_sender()`、`_verify_wait()`、`_adopt_dp()`、`read_events()`、`run()` 及 `verify_parent_waits()` | `S364-NEG-01`：错 sender 输出 `EVENT_SENDER_IDENTITY_MISMATCH:CREATED`；错 receipt target 输出 `WAIT_RECEIPT_TARGET_IDENTITY_MISMATCH`；Dp>D 输出 `P_EXEC_WAIT_DEADLINE_CONFLICT_OR_LATE`，三项 probe status 1。缺 sidecar 的运行得到 `EVENT_DELIVERY_TIMEOUT:ORIGINAL_SIDECAR_PENDING:event-00001.json`，run 返回 2；无事件运行到 `SUPERVISION_STAGE_BOUNDARY`，返回 2，但 takeover cleanup 用 capturing stub 代替。错父收据得到 `PARENT_WAIT_RECEIPT_IDENTITY_CONFLICT`。`/dev/full` 负向 write 返回 ENOSPC，probe status 1。权限尝试目标 UID 0、目标 PID 在原件中记录；`setuid(65534)` 实际先得 errno 22 / EINVAL、probe status 125，`kill` 未执行 | **部分证明。** 身份/时间/静默/sidecar/收据/I/O 负向有输入与输出；没有真实 `kill()`→EPERM，也没有 I/O 阻塞到边界的负向实测。不得把 setuid 的 EINVAL 冒充 EPERM |
| 6. outer→O→H 能力图 | R31 Q2、R32 Q1.2：列实际创建/exec/wait 关系，替代物必须标明边界，不把 H-like 文件格式包装成真实 H | 冻结 outer 的 `launch()` / `wait_child()` 及 S364 `case_graph()` / `role_graph_o()`：测试 O 经 `execve()` 同 PID 转成 H-substitute | `S364-GRAPH-01`：fixture outer PID 2 用记录的 argv `Popen` 创建 O PID 29；O 对 H-substitute 使用 `execve`，exec 前后 PID 29 不变，H-substitute PPID 指向 outer PID 2；outer 对 PID 29 真 wait，raw status 0。S363b final3 另有冻结 IndependentOuter 创建并 wait O 的原件 | **部分证明。** 两段非正式对象材料共同证明能力原语及 O→H-substitute 线路；不是一次实际 live-v2 IndependentOuter→O→真实 H/PA 的同一链。真实 H、PA wait 工具 exec、同一正式调用 namespace/keeper 均不存在，不能宣称已接线 |

## 真实权限与 namespace 环境限制

`S364-NEG-01` 的权限尝试没有产生 signal EPERM：当前 UID/GID map 仅映射 `0 → 0` 长度 1，`CapEff=0`、`NoNewPrivs=1`；对子进程调用 `setuid(65534)` 实际返回 `EINVAL (22)`，所以未执行 `kill(target, SIGTERM)`。这是运行环境身份映射限制，不是目标进程的信号权限拒绝。宿主侧需提供一名在当前 user namespace 中有效映射、且不持有 `CAP_KILL` 的 sender，并对其无权操作的真实目标运行信号系统调用，保存 errno、双流和退出状态；不能重标现有 EINVAL。

私有 mount namespace 沿用 S363b `environment-and-blockers.json` 原件：argv=`[/usr/bin/unshare,--mount,--,/usr/bin/true]`，exit 1，stdout 为空，stderr=`unshare: unshare failed: Operation not permitted`。S364 没有再次尝试。需要宿主在获准的 user/PID namespace 与映射约束内提供一次 private mount namespace 创建能力，再实测 O/H 真实链接、mountinfo、keeper 存续及隔离；不得另建 PID namespace 替代。

另有以下未执行项需明确区分：真实 fsync 阻塞/慢盘、信号 EPERM、完整负载中的真实 outer/Runtime 接管和 deadline-bound I/O 均没有对应对象；这几项是“尚无 fixture/实测”，不是沙箱命令失败。A 对 P 的 wait 与 A wait M 的失败已实际记录，但获准移交协议及对应原件不存在，不能交宿主简单重跑来补齐协议本身。

## 结论与送审门槛

S364 增加了六类局部、非正式能力证据及冻结源件核对，未把 H-substitute、setuid EINVAL、ENOSPC 快速返回或未加载的负载拓扑包装成目标能力。继续送 X120 前至少要补：真实授权 M→A 移交及 A wait M；真实最终持久化阻塞并由独立外层在原 boundary 内封存；live-v2 自身覆盖整个 takeover/final seal 的心跳；真实 outer/Runtime 在完整 publisher/receiver/raw/registry 负载下的交付、扫描、wait、双扫和双流封存；信号 syscall 的 EPERM 与 deadline-bound I/O 故障；一次真实 outer→O→H/PA 接线；以及已批准 namespace/keeper 的现场能力证据。样本仍仅可报各自观察最大值，不能宣称总体上界。G1–G5 继续 `MISSING/BLOCKED`。

S364 索引：`evidence-v2/s364-20261128/s364-evidence-index.json`。本报告交付于项目 `tasks/s364-result.md`。请求的 goals 归档路径 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s364-result.md` 不在本次工作区可写范围；未对该路径做写入尝试，也未声称 goals 副本已交付。
