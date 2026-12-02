**四项未齐，尚未完成、不能送 X120。** 第 1 项“真实最终 fsync 阻塞/慢存储及原边界内独立封存”仍缺，当前沙箱没有可用的故障文件系统/设备。第 2 项取得新代 O/outer 自身连续心跳，以及 H 存活期间逐件持久绑定三张转移原件的新证；第 3 项取得完整声明负载下冻结 Runtime、冻结 outer 的真实接管测量；第 4 项取得真实 write 到较早 I/O 截止及到原始总边界的负向、实际退出 2 和封存。原始总边界负向采用独立测试外层，封存实际晚于原边界，明确不记按时接管，也不冒充冻结 outer.run 的成功样本。新候选尚未经独立复审及 Root 确认，以上均为非正式对象证据。

构建者：星驰，S366；日期：2026-11-28 UTC。交付路径为项目 `tasks/s366-result.md`。新增目录为 [T：S366 证据目录][T]，下文路径以 T 为基准。先读 S365 全文、S363b §6/§7、S364、X119 §6、R33、R32、R31 Q2–Q4，并核对 live-v2 源码、final3 与 S365 attempt-v5/runs。没有启动正式轮、消费正式 B、预填未来身份或签生产件；没有改已接受八件、launcher、PA 协议、PA 六件、v3、live-v1、冻结 live-v2、final3 或 S365 attempt-v5。

**四项的条款、实现和新证据登记。**

| 项目 | 设计条款 | 实现位置 | 新证据编号与判断 |
|---|---|---|---|
| 1 最终真实存储阻塞 | R31 Q4 持久化/独立外层；R32 Q1.2；X119 §6.4/5：最终持久化实际阻塞，外层仍按原 min(D,Dclose,Dp) 封存或记录无终件事实 | 冻结 `safeio.create_bytes()` 中 write/file fsync/link/dir fsync/readback；冻结 `LiveRuntime._seal()` 与 `IndependentOuter._takeover()`；新候选仍调用这些同步方法 | **S366-FSYNC-01：BLOCKED / NOT RUN。** [S366-ENV-01.json][env] 保存设备 open 的真实 ENOENT、能力/maps/mountinfo。没有最终 fsync 卡死对象，没有该对象各阶段时长和按原边界封存终点；不把其他三项折算为通过 |
| 2 本体连续心跳、H 活态逐件绑定 | R31 Q4 心跳覆盖正常监督、接管和最后持久化；R33 Q2 按 CALL/nonce/H 序号/发送者及分别九字段绑定 | [source-v3/s366_live.py:Pulse/PulseRuntime/PulseOuter][pulse]；PA 活态样本实际用 [source-v2/s366_live.py:capture_pa/pa_o][capture]；未改 S365 validator | **S366-HB-02：取得所列新代候选子能力证据。** [heartbeat-and-live-binding.json][hb]；当前 Runtime/outer 样本在 attempt-v3/candidate-runtime-01，真实 H 活态绑定在 attempt-v2/pa-live-binding-01。不是 S364 driver 心跳，不把旧版 loop 心跳当连续证据 |
| 3 完整声明负载下真实接管 | R32 Q1.2；X119 §6.5：真实 registry/stop ACK/父 wait/双扫/双流，明示负载与误差 | [source-v3/experiments.py:spawn_load/execute_load][loadsource]；profile_runtime/profile_outer 只提供入口、参数和真实 O 双流前缀，接管方法调用未改的冻结 Runtime/outer | **S366-LOAD-03：取得本负载模型下的测量。** [load-measurements.json][load]；attempt-v3/frozen-runtime-01 与 frozen-outer-01 分开，各 n=1。没有总体最坏上界或其他规模/硬配额负载的结论 |
| 4 到界 I/O 负向 | R31 Q4：未完成/超时是错误或未知，归 2，保存真实退出/双流，不能用迟封存兑换成功 | `source-v3/s366_live.py:io_o/pipe-worker`；冻结 outer 的 stage-cap 处理；[boundary-negative-v1.py][global-source] 是另冻的测试外层 | **S366-IO-04：取得两个有边界区别的负向。** [io-negative.json][io]；attempt-v3/io-write-01 是较早 I/O cap 后原边界内封存；io-original-boundary-01 是原 B 到界、迟封存、O/测试 outer 均 2。管道 write 不冒充最终文件 fsync |

**版本边界及迭代。**

T 内新增 source-v1、source-v2、source-v3；各代执行前分别写入 `source-vN-freeze.json`，含完整九字段来源、继承的 live-v2/S365 pins 和全量 additions diff。另有 source-v2/source-v3 相对 v1 的完整 diff，以及 `builder-audit-v2/source-v2-to-v3.patch` 相邻差异。没有就地改已经冻结的源码。全部新源件均经过 AST 解析及冻结后九字段复核；完整登记见 [integrity.json][integrity]。

source-v1 首轮完整负载暴露默认 stop ACK 0.35s、父收据等待 0.20/0.25s 不够，Runtime/outer 均保存 INCOMPLETE/exit 2；没有删失败。该代优先原件读取还在真实 H 正写 event-00018 时遇到 `EvidenceIOError('INVALID_JSON:event-00018.json')`，新绑定线程拒绝给信用，O/outer exit 2；S365 原主读链虽完整，不能替失败的新绑定线程报成功。

source-v2 将半件/不稳定读取设为有期限的 pending（0.5s，观察保留在 live-binding/pending-observations.json，超时仍拒绝），并另冻负载参数：Runtime stop ACK=2s、TERM=0.5s、KILL=0.5s、scan=1s、父收据核验=2s、seal=1s，累计 reserve=7s；outer 再加 O stop=0.5s，reserve=7.5s。这是新参数剖面，**不声称原默认预算已通过**。该代真实 H 活态绑定成功，作为 S366-HB-02 对应的源代保留。v2 的冻结 Runtime 实际先因 sidecar 交付超时接管，不能改称重复事件触发。

source-v3 保留同一参数剖面，在实际 O 内输出 stdout 14,848B、stderr 7,424B 的明确测试前缀，再进入冻结 Runtime/main 或冻结 stall 夹具，因而最终双流封存含真实非空数据。source-v3 是当前负载、候选心跳和 stage-cap I/O 的测量代，不能拿它的 pin 代替 v2 PA 样本来源。

| 当前新代关键文件 | bytes | SHA-256 |
|---|---:|---|
| source-v2 与 source-v3/s366_live.py，各自另有九字段 pin | 13,698 | `53fe70cbbec069225fcf29c002f388af75f27c7c4eab3953d3e84dfa1cf2e6e5` |
| source-v3/experiments.py | 15,683 | `8ded9810ae0fdbcae2747f387118b8ce2320145bc1b06b408c19243c8165e8cd` |
| source-v3/profile_runtime.py | 307 | `ff54326f860bf8fcf378a5307823686f41010e04bd2022ff828a9632e8fcc3ff` |
| source-v3/profile_outer.py | 335 | `307da8dfc5fc9e05195a789686cf4f23f15101b7906c5b85ba45d76f18892b6d` |

这是新行为候选，未继承 R32 的生产批准。候选 PulseRuntime/PulseOuter 增加线程和阶段设置，不能描述成原 live-v2 已经具备这些行为；冻结 Runtime/outer 的两项负载测量与新候选的心跳测量分别记账。

**S366-FSYNC-01：具体阻断及宿主接续。**

本次实际 `open('/dev/fuse', O_RDWR|O_CLOEXEC)` 与 `open('/dev/mapper/control', ...)` 均为 `FileNotFoundError(2, 'No such file or directory')`，errno=2；`/sys/fs/cgroup/cpu.max` 读取也为 ENOENT。`CapEff/CapPrm/CapBnd=0`，NoNewPrivs=1，uid/gid map 为单一 0→0 映射。工作区为 btrfs，/tmp 为 tmpfs；没有已提供的可挂起 write/fsync 的专用存储对象。设备不存在的报错证明当前注入路径不可用，不等于已经运行过 fsync 试验。

没有重试 mount namespace。沿用 [S363b 环境原件][prior-env] 的 `/usr/bin/unshare --mount -- /usr/bin/true` exit 1、stderr=`unshare: unshare failed: Operation not permitted`；没有另建 PID namespace。当前工具的 scratch PID namespace 不算 R31 Q2 已批准现场接线。

宿主需要提供预先挂载、可恢复的专用故障文件系统（例如受控 FUSE 或隔离块设备故障层），及**独立健康的外层持久化域**。须能只对 O 的最终 writer 实际 file fsync/dir fsync 或 write 施加延迟/不返回，并从内核/文件系统服务端记录真实进入和返回；不能以 Python sleep、FIFO open、ENOSPC 或管道 write 代替。保持获准 user/PID namespace 与映射，不新建 PID 1，不碰工作区实际底层块设备。

至少分别跑“真实慢 fsync 后返回”与“实际 syscall 至原边界仍不返回”，保存故障控制命令/对象、O/outer 身份、原 D/Dclose/已形成 Dp、阶段进入/返回、真实 wait 或 NO_TERMINAL_FACT、双流 write 完成/file fsync/dir fsync/readback 终点及原边界比较。解除故障后的清理另记，不重开窗口。**目前没有可直接重跑就自动补齐此项的已验收 faultfs 用例；宿主仍须提供故障对象并另冻准确接线和新 pin。** 本构建者未捏造这部分输出。

**S366-HB-02：实际生成时刻及逐件活态绑定。**

`Pulse` 在实际 O/outer 各自进程内创建线程，生成记录包含实际 pid、native thread id、seq、nonce、phase、generated_monotonic；文件经排他写/fsync/稳定回读。配置为上次写完后等待 0.04s，**不是已保证的 40ms 周期**。Runtime 的 takeover 和 `_seal`、outer 的 takeover/raw seal/result 写入期间线程继续运行，最后终态/父进程接手阶段才停止。此处实际线程属于 O/outer，driver 不生成这些记录。写失败会使候选拒绝，不吞掉 heartbeat 错误。

| 实测对象/源代 | 生成样本数 | 相邻生成间隔观察 max s | 实际阶段 |
|---|---:|---:|---|
| candidate-runtime-01 的 O，v3 | 43 | 0.096986449 | NORMAL 3、SUPERVISE 16、TAKEOVER 1、TAKEOVER_START 16、FINAL_PERSIST 2、POST_FINAL_PERSIST 2、TAKEOVER_SEALED 1、终态交父 2 |
| 同轮 independent outer，v3 | 45 | 0.102473179 | NORMAL 2、SUPERVISION 30、TAKEOVER 3、FINAL_PERSIST 9、终态交父 1 |
| pa-live-binding-01 的实际 O，v2 | 61 | 0.125129093 | NORMAL 1、真实 H 监督 55、FINAL_PERSIST 4、终态交父 1 |
| 同轮实际 independent outer，v2 | 79 | 0.122027971 | NORMAL 2、真实 H 监督 70、FINAL_PERSIST 5、终态交父 2 |

不混用生成时刻与外层观察时刻。候选 Runtime 的阶段 heartbeat 覆盖了原 heartbeat 方法，未保留原方法的 event_count 扩展元数据，因此该候选的精确事件交付统计不由这些 heartbeat 推出；交付测量使用下一段的冻结 Runtime 样本。当前实测也没有证明被真正故障文件系统阻塞时的心跳尾部，仍受第 1 项缺失限制。

转移机制的完成证明仅引用 [S365 报告][S365] 及其 attempt-v5 原件，不重写 A/subreaper、转移语义或 PA 校验器。为消除 S365“末次排空才读到”的时序缺口，本次 `capture_pa()` 是同一实际 O 的优先绑定线程：按 H 原序读取，识别原 A WAIT P/原转移/原 A WAIT M，读取原字节、分别稳定登记原件/raw 九字段、CALL/nonce/H 序号/发送者，并在原件读取、raw 持久化、绑定记录持久化后读取原 H 的真实 stat/starttime/pidns。旧 S365 的主链读取/validator 继续工作，不能以该优先线程取代完整链核验。

本次 CALL=`S366-NONFORMAL-LIVE-BINDING-c93899f55269`。实际 O pid=5，starttime=1487510；实际 H pid=8，映射的 proc_host_pid=30584、starttime=1487527。H 原生 wait 完成于 **14878.042093069**；原 D=Dclose=**14880.350036725**。下列均为原 CLOCK_MONOTONIC 秒；完整身份、nonce、raw 原件和 pin 在各 read/commit 记录中，不从另一运行补身份。

| 本次真实 H 原件 | O 读取完成 | raw fsync/回读完成 | 绑定记录 fsync/回读完成 | 此后 H 实态 |
|---|---:|---:|---:|---|
| event-00030，A WAIT P | 14876.843987700 | 14876.879573709 | 14876.969848741 | 同 starttime/pidns，非 Z/X，alive=true |
| event-00031，M_RESPONSIBILITY_TRANSFER | 14877.004433548 | 14877.036012927 | 14877.068490162 | 同上 |
| event-00034，A WAIT M | 14877.106502631 | 14877.137882700 | 14877.169415910 | 同上 |

原件在 `attempt-v2/pa-live-binding-01/pa/topology/`；新增绑定在同轮 `live-binding/raw/`、`records/`、`commit/`。记录明确是 O 观察，不是新 H 事件、ACK 或授权。三件与 S365 的旧序号/CALL 不混用。该 PA 仍是原六件的 local 非正式模式；`topology_status=UNKNOWN` 不升格，绑定完成不改原 P 失败。O 只 wait 自己创建的 H，outer 只 wait 自己创建的 O。

**S366-LOAD-03：完整负载模型、测量终点与实际结果。**

每轮模型为 6 个 worker：两根各带一个真实后代、一个 TERM-resistant 根、一个 in-flight 成员；另有 publisher、receiver、raw-writer 三个真实进程。6 个声明 registry 根、9 个真实成员（含 in-flight 1 个；读取器把 in-flight 另显示为第 7 个扫描源）。这 9 个进程均放进实际被接管的 registry/父 wait 责任表，不是旁边跑一个未登记负载。再加 driver、O、outer，共 12 个模型进程；接管原始 proc_count 实测为 14，包含工具/壳，不把模型数当 proc 扫描数。

worker 采用合作式 10ms 窗内约 30% 忙等；helper 每轮忙等 1ms，publisher 再等 19ms。CPU affinity 允许 0–3；没有可核的硬 cgroup CPU quota，也不将合作式忙等称为强制配额。publisher 发布带生成时刻的约 1KiB 载荷，receiver 独立稳定读取；负载通道 `load-events/` 与显式故障的 Runtime 输入 `events/` 分开。后者是明示的非 PA 负向消息，不包装成真实 H。

raw-writer 对实际 stdout/stderr 管道每次写 65,536B；driver 各流每读取 4,096B 等待 8ms，形成实际 pipe backpressure。冻结 Runtime/outer 当前测量轮分别取得 raw-writer stdout/stderr **671,744/720,896B**、**606,208/655,360B**；实际 O 自己的 stdout/stderr 为 **14,848/7,424B**，由 outer 独立 file fsync、复制、稳定回读、分别 pin，非空且相等。raw helper 流与 O 流归属分别登记，不把 helper 输出冒充 O 输出。

本代原 D=start+16s、Dclose=start+13s，故 B=Dclose；故障在形成 Dp 前发生，Dp=null。未因接管重开截止。两轮分别真实调用冻结 `LiveRuntime.run_takeover()` 和 `IndependentOuter._takeover()`；后者以真实存活 O 的 heartbeat stall 触发。TERM-resistant 对象实际保留到 KILL，原始 actions/native wait 可核。两个 registry group 均 `TAKEOVER_COMPLETE`、STOP=`ACK_NONQUIESCENT`、9 个目标的真实父 wait 齐全、两次全扫描 COMPLETE、残留为空；ACK 本身不代替回收。

| 当前 v3 样本，各 n=1 | 冻结 Runtime 真实接管 | 冻结 outer 真实接管 |
|---|---:|---:|
| 触发 | 重复 P_READY，监督错误 | HEARTBEAT_LOST |
| 最终 O/outer exit | 2 / 2 | -9 / 1 |
| publisher→receiver 已读样本数 | 32 | 33 |
| 交付观察 max s | 0.267218255 | 0.315680158 |
| Runtime 首件读取的可观测交付上界 s | 0.115051687 | N/A，O 是 stall 夹具 |
| 保存的扫描次数 / 单次扫描观察 max s | 4 / 0.003195994 | 4 / 0.004219349 |
| 真父 wait 完成时间范围 | 14957.603186036–14958.339919551 | 14962.101486262–14962.832093037 |
| 父收据核验阶段 s | 0.026359539 | 0.022187481 |
| 两次最终扫描合计 s | 0.003565949 | 0.005749625 |
| group 接管开始→外部封存回读 s | 1.489564595 | 1.811554347 |
| 最终双扫完成→外部封存回读 s | 0.473408389 | 0.802480003 |
| 外部回读后原 B 剩余 s | 9.928584180 | 9.676950261 |

完整阶段绝对时刻、stop/TERM/KILL、9 张 wait 的 raw status/完成时刻、两次扫描、O wait、result readback 和外部回读均在 [load-measurements.json][load] 及对应原件中。wait 阶段上表测的是**等待/核验父收据的阶段耗时**；冻结父工具只记了 wait 完成时刻，未记录逐次 wait syscall entered 时间，不能从表中推断每个阻塞 wait 的调用时长。Runtime event-1 上界由发布前时刻到第一条报告 event_count≥1 的生成 heartbeat 求得，包含发布、sidecar、调度、读取；不是纯传输时延。

封存终点沿用可核的 post-exit observer：outer 已退出，driver 已稳定回读 outer result、completion、O 双流 raw/copy 和最后 outer-stream 后采样 `verified_monotonic`。不把 result 内写前时间当终点；observer 文件自己及后来报告/索引的落盘不在此终点内。文件 fsync 本身的逐调用进入/返回未在这两轮单列，双扫→回读包含整个相关封存区间，不冒称各个 fsync 的独立时长。

计时使用 CLOCK_MONOTONIC，分辨率 1ns，两个读数的量化项 2ns；这不覆盖调度、proc 扫描竞争、读写/fsync 尾部或探针扰动。生成/观察与阶段起止分别保留，交付采用包含发布前窗口的上界，不能扣掉没有测出的误差。每一源代/参数剖面仅报告观察最大值：当前两轮各 n=1，不合并成 IID，不报 P99/总体最坏上界，不把 9.67s 剩余量签成正式安全保证。新候选心跳轮的对应接管→回读为 1.924828197s，属于另一来源，不混入冻结 Runtime 的统计。

**S366-IO-04：原始输入、实际输出、边界及退出。**

两个用例的输入都是原存的 `io-input.bin`，**1,441,792B**。实际 reader 在 O 内打开并一直保持、不读取；writer 是 O 真实创建的子进程，通过继承的已打开匿名管道 fd 调 `os.write(fd, 全部输入)`。stdout 原件有 `WRITE_ENTER`、无 `WRITE_RETURN`；deadline 观察的真实 writer stat 仍活着，`wchan=anon_pipe_write`。不是 FIFO open 阻塞，也没有 monkeypatch write/timeout。O 到预先声明的 cap 后 SIGKILL/wait 自己的 writer，raw wait=9、exit=-9；reader 随后取到实际部分输出 **65,536B**，SHA-256=`7f35853e03d8a140b372500d6f6d871b69ddbc0b8688ca71bca0f21b4671fa97`。输入和部分输出分别有原始二进制和九字段 pin。

| 负向样本 | 预声明边界 | timeout 实际观察 | O/outer 实际结果及封存 |
|---|---|---:|---|
| attempt-v3/io-write-01 | 原 B=14979.831284478；较早 I/O cap=14970.331284478 | 14970.331669223 | O exit 2；冻结 outer 以 `O_EXITED_NONZERO:2` 接管，保留 supervisory_error=true、exit 2；在原 B 内封存，原父 wait/双扫/双流原件保留 |
| attempt-v3/io-original-boundary-01 | **原 D=Dclose=I/O cap=B=15047.760482830**，启动前已写 original-plan | 15047.760914065 | writer 在原 B 仍阻塞；O 真 exit 2，独立测试 outer 真 wait O 得 raw=512/exit=2；测试 outer 自己 exit 2，**迟封存、零按时信用** |

第二轮 O wait 实际完成 15047.981799902。stdout write 完成的外层观察 15047.999931449、fsync 进入/完成 15047.999931690 / 15048.008246462、raw 回读完成 15048.008597488、copy fsync/回读完成 15048.033615295；stderr 对应为 15048.033773833、15048.033774113 / 15048.049074574、15048.049307192、15048.065451168。outer result fsync/回读完成 **15048.082344939**，比原 B 晚约 **0.321862109s**；completion 原文 `strictly_before_boundary=false`。这些是健康外层封存的真实时刻，不能冒充被阻塞的最终文件 fsync 时刻。

这张原 B 负向由另行冻结的 `boundary-negative-v1.py` 测试外层有意让 write 到界，随后保存失败；不是冻结 outer 正常策略（它会提前使用 cleanup reserve），也不是新的生产外层。该负向证明未完成/超时保持 2、失败事实和双流可保存，**不证明按原 B 完成封存**。两个管道负向均不补第 1 项最终文件存储故障。

**完整性、审计和交接状态。**

[builder-audit-v2/audit-result.json][audit] 为 `PASS_WITH_EXPLICIT_MISSING_FINAL_STORAGE_PROOF`，含 14,747 个受保护文件完整九字段无变化，PA 接受六件与 publication-manifest 一致，已接受八件的 source/local-material pins 一致，各新代源码 pin/AST/diff、当前真实目标 wait/双扫/双流、H 活态逐件绑定、心跳序号/生成时刻、两种 I/O 截止/实际输出/退出分类均已复核。它是构建者复核，不能充独立 X120。

第一次构建者审计 v1 的语义检查通过，但目录索引错误地包含了仍在写的 `audit-v1.stdout.raw`；打印最终摘要后该条 pin 过时。旧源码、索引和输出均保留。另冻 audit-s366-v2.py，保存差异与 `historical-index-correction.json`，v2 索引排除自己的活动捕获文件；最终交付清单再 pin 已关闭的双流和本报告。该修正没有重跑 H 或修改任何旧对象证据。

当前 [完整索引][index] bytes=849,244，SHA-256=`8d1ece48ed56b894e11a860797a1a4f061f8462b287976fcb3181e8c45279485`；索引自身、后出的审计结果、已关闭审计双流、宿主交接文档及报告由 T/delivery-s366-v1.json 另行登记。第 1 项宿主接续见 [HOST-HANDOFF.md][host]；不把设备/权限失败扩张为其它验证全不能跑。

转移机制三件继续引用 S365，既有 R33 不变。仍须补真实最终存储故障及原边界内独立封存，并对新代设计/源码/证据独立复审，通过后先报 Root 确认；获准 namespace/keeper/权限和本调用准入也未由本报告闭合。G1–G5 继续 MISSING/BLOCKED，状态继续 BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD。

[T]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128
[env]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/S366-ENV-01.json
[pulse]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/source-v3/s366_live.py:28
[capture]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/source-v2/s366_live.py:141
[loadsource]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/source-v3/experiments.py:125
[global-source]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/boundary-negative-v1.py:24
[hb]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/heartbeat-and-live-binding.json
[load]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/load-measurements.json
[io]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/io-negative.json
[integrity]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/integrity.json
[audit]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/audit-result.json
[index]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/builder-audit-v2/evidence-index.json
[host]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s366-20261128/HOST-HANDOFF.md
[S365]: /home/hatch/workspace/projects/LevNote/tasks/s365-result.md
[prior-env]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s363b-20261128/environment-and-blockers.json
