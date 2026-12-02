**尚未完成、不能送 X120。** S363b 已续接验证并冻结 live-v2；最终源码单元测试 **12/12 PASS**、现有非正式进程套件 **11/11 检查 PASS**。但 X119 要求的完整能力证明仍缺：真实父失效及授权责任转移、实际最终 fsync/存储阻塞、全过程心跳与完整目标负载、部分权限/身份/时限负向覆盖、真实 outer→O→H 能力图。私有 mount namespace 探测实际被沙箱拒绝，不能记为通过。G1–G5 仍 `MISSING/BLOCKED`。报告已写项目 `tasks/s363b-result.md`；指定 goals 目标 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s363b-result.md` 在当前沙箱可写域之外，尚须宿主控制器复制归档，不能声称目标已写入。

# S363b · X61 live-v2 续接验证与冻结

构建者：星驰，S363b。日期：2026-11-28 UTC。性质：候选修复及非正式对象证据，**不是独立复审、生产签署或上线授权**。未送 R33，未启动正式轮。

## 1. 路径与 S363 停点

- `V/`：`.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/`。
- `L/`：`V/live-v1-20261128/`；`N/`：`L/live-v2-20261128/`，本次代码和归档写域。
- `E/`：`N/evidence-v2/s363b-20261128/`。
- **唯一当前冻结实测 `F/`**：`E/final3/`，11 轮在 `F/suite/`。不是 S362 的 `L/evidence/nonformal-measurements-final3.json`。
- `G/`：`/home/hatch/workspace/goals/levnote/hidden_files/tasks/`，交接材料来源及待宿主归档目标。

已读 `G/s363-result.md`、`G/s363-run.log`，以及项目 `tasks/x119-result.md` 全文、X118、R32、v3 设计、新旧源码。goals 的 x119-result 是摘要；实际完整 X119 位于项目 tasks，未将摘要冒充全文。

S363 实际已准备新代码及局部 debug 真实进程结果，尚无完整套件、最终 pins/diff/README/测量。日志中 `test_event_gap_with_later_file_is_immediate_failure` 先因缺 pins 目录 ERROR；补目录后又因未抛缺号异常 FAIL。最后已在 read_events 加全文件缺号前置检查，未再重跑；其余七项当时通过。最终报告所称“当前执行环境无法继续运行验证”没有给出具体沙箱错误，本次没有据此把所有验证列为不可运行。

本次先重跑 S363 修正后的原 8 项：**8/8 PASS**。没有重做 A 的既有 48 项离线自测。`N/legacy-source/` 的 7 个文件与 `L/` 对应原件逐字节一致，包括旧 B pins/argv。**字节一致不表示旧 pin 已消除 X119 记载的漂移**；旧记录保留旧意，不改写成新 pin。初始保护清单覆盖 N 子树之外 v3/live-v1 的 3484 件文件。证据 SB00/01/02。

## 2. 本次有限修正与保留的失败

| 修正 | 触发事实及实现 | 新证据 |
|---|---|---|
| 完整文件原子发布 | 首套件 FIFO 场景 exit 2，ACK 存在但 JSON 未写完：STOP_ACK_READ_FAILED / INVALID_JSON。safeio.create_bytes 改为同目录私有 O_EXCL 文件、短写循环、file fsync、无替换 hard-link 原子发布、目录 fsync、稳定回读；不覆盖已存在目标 | SB03 保留首套件；SB04 并发发布回归先红后绿 |
| 等待真实父收据发布 | 下一代多个场景中进程已 reap，父收据仍在 fsync/发布；立即读一次误判 UNKNOWN。takeover._wait_for_parent_receipts 使用原 wait_budget，只重试不存在的收据；错身份/坏收据/权限失败不重试；随后再做两次 final scan | SB05 保留 E/final 的失败；SB06 的 final2 通过代尚无后述 Q4 修正，不混用 |
| 协议错误不被成功清理降级 | Runtime.run_takeover 的 supervisory_error 保留协议/身份/证据首错，返回 2；outer 对 Runtime 原生 exit 2 保持 2，即使全组清理完成 | SB07 新回归及 runtime-duplicate-01：inner/outer 标明错误，真实 wait=2，清理完成不记成功 attempt |
| 套件不只看 driver exit 0 | nonformal_object.run_suite 添加逐场景 assertions 和 all_checks_passed；有检查失败 CLI 非零，未知 wait 与协议错误明确预期 2 | SB07 11 条 checks 全 true |
| 测量明确来源及覆盖 | measure_nonformal.py --evidence 指定单代；全部 heartbeat 的生成间隔与观察间隔分开；8 故障 run 全保留，4 失联 run 全统计，端点排除项明确 | SB08/SB10 逐轮独立复算一致 |

未修改 A 源码或 S363 的 procview 实现。所有首轮/中间失败保留原目录，没有用后来结果覆盖。v3、live-v1、已冻结旧 run、已接受八件、launcher、PA 协议均不改。最终保护性复核见 SB11。

## 3. 源码冻结、A/B 边界与来源

`N/live-v1-to-v2.patch` 为相对 live-v1 的完整源码 unified diff，覆盖全部 9 个 .py：4 新增、4 变更、A 原样。`source-freeze/live-v1/` 与 `source-freeze/live-v2/` 保存两代源码；`source-freeze-manifest.json` 分别列原件和副本完整九字段 pin。新来源、解释器、argv/env/cwd/owner、README 和实测由 B-live-pins.json、B-argv-owner.json、evidence-index-v2.json 统一索引。

九字段为 path,bytes,sha256,mode,uid,gid,mtime_ns,dev,ino。最终 unit/suite/measurement 调用前后及当前源码逐字段一致。SB10 核对 F 下 **478 份 JSON、372 个唯一九字段 pin：0 冲突、0 不匹配**。这是构建者归档复核，不是独立 X120。

| 最终源件 | bytes | SHA-256 |
|---|---:|---|
| x61_v3_session_live.py（A 原样） | 50800 | `4826c00025d16b220e12b2e5838b69c48e3c02fa4ecf671ffdf30c523f7ad056` |
| x61_live_runtime.py | 26304 | `649cd3e820fa27c32db35ab0092c05df7ffe2e935094211fc4a6da0954071531` |
| x61_independent_outer.py | 31561 | `fc42e74d88bf2cd78e3ed6fe79a67166886fa5cd8eb298a9c219501e606627c9` |
| procview.py | 10247 | `bf375c4585bcd73f19401c95e98a507a119c426b0c95f352192124c0528f8d9a` |
| safeio.py | 6032 | `eaa8ef4fe32cb926b63c33f92055de6f945f46c27d9779b59082ff3f7e71dfe0` |
| takeover.py | 19088 | `80a8422af9fac8c9ef1635592c889bee2b9dae3465b62911f4e3aa1183965a90` |
| nonformal_object.py | 35754 | `2c485b3fdf8107e906d54ffc7bd9bc819a4fe8ae8d62270ced9b5b1b708f6c62` |
| measure_nonformal.py | 15551 | `cad9344c74b6c19fdb2f2b80074b8a63c2c5a5f48d3bc3933d65047383c35c30` |
| test_live_v2.py | 9353 | `37dc3f0d7cc1be00a73e069f0f490f8db7602ec270cd04b1e421832020e5bcb3` |

A 仍只有 R32 识别的入口/自测预期差异，其 --live 成功返回不接线 B，48/48 不能给 B 背书。B 是新增 Runtime、registry 接管及独立 outer，**不自动继承 A 的载体例外**。非正式对象中的 owner/failure_owner 为 Bodhi host-side non-formal controller；正式 owner/keeper/移交/本调用能力图尚未绑定。

实际解释器命令路径 /usr/bin/python3，解析为 /usr/bin/python3.12 后另 pin。有效完整环境：PATH=/usr/bin:/bin、PYTHONDONTWRITEBYTECODE=1、PYTHONUNBUFFERED=1、LC_ALL=C.UTF-8、TZ=UTC；cwd=N 的绝对路径。三个主调用见 F/*-invocation.json；11 轮 outer/O 的完整实测参数和环境见各轮 outer/launch-record.json 及 B-argv-owner.json，没有预填未来 PID/Dp。局限：S363 harness 未另采 P/M/worker 的实时 /proc/cmdline，也未采 outer 自身完整身份；冻结源码中的 argv 不能冒充缺少的现场原件。

**X118 SHA 更正：**项目 tasks/x118-result.md 与治理副本均为 12776 bytes / **`a1b7599ed3d606e37759b86d043f8e6bf6c0a5b75055ca5a850a6f557c52863b`**。新报告/元数据用完整值；S362 少末尾 b 的历史字节不改写。

## 4. 当前实测及真实/模拟界限

唯一当前代 F 的 unit/suite/measurement 三个实际调用 exit 均为 0，all_checks_passed=true。源码在调用前后未变。

| 当前证据 ID / 场景 | outer exit | 已核事实 |
|---|---:|---|
| NF-V2-NORMAL-01/02/03 | 0/0/0 | 原生 P→M、driver→P wait，Dp 采用/收据、空 registry、持久化回读 |
| NF-V2-OUTER-STALL-01/02/03 | 1/1/1 | 失联，O stop ACK，6 目标含非平面后代及在途项、真实父收据、最终双扫、双流回读 |
| NF-V2-RUNTIME-DUPLICATE-01 | **2** | Runtime 自身完成组接管；重复事件仍是协议错误；outer 原生 wait 到 2 后保持 2，不记成功 attempt |
| NF-V2-OUTER-FIFO-BLOCK-01 | 1 | O 卡在无 reader FIFO 的 blocking open；独立外层仍处理 ACK/接管/wait；不是最终 fsync 阻塞 |
| NF-V2-OUTER-EARLY-ZERO-01 | 1 | O exit 0 但无正常终件，进入失败接管 |
| NF-V2-OUTER-EARLY-SEVEN-01 | 1 | 原样保存 O exit 7，先全组接管再封存 |
| NF-V2-OUTER-LOST-WAIT-01 | **2** | 竞争 wait 线程消耗真实 wait；outer 记 NO_TERMINAL_FACT/credited=false；不能靠组清理把未知终态抵成成功 |

TERM-resistant 真实父收据含 raw_wait_status=9/returncode=-9，不以向 Z 发 KILL 充数。当前单元回归覆盖短写、祖先 symlink、PID 视图、错 starttime、空 roots、重复 deadline、缺号、未知父责任、原子发布、收据 pending/conflict 和协议首错。

正常对象是 **driver→P→M**，没有真实 H、O→H exec 或 PA wait 工具 exec；H-like 只是文件格式。P 的真 wait 与相邻单调采样只证明局部父子回收，不能包装为完整 PA 首次后置采样。lost-wait 是竞争线程，不是实际父死亡及合法责任转移。

负载：4 个 driver 子根，其中两根各 1 后代，共 6 目标；3 个 roots 加 1 个 in_flight 来源；1 个忽略 TERM 的 worker。每 worker 10ms 窗口协作约 30% duty cycle；4 CPU，无 cgroup CPU quota 保证。outer poll=0.02s，失联阈值=0.45s。FIFO 没有 reader，卡在 open(O_WRONLY)，未写出其后计划的 1MiB。publisher/receiver/raw-after 全拓扑和受控资源尾部未覆盖，这是探索负载，不是完整正式负载。

## 5. 测量口径、全部 run、样本量和误差

当前聚合仅为 F/suite/nonformal-measurements-v2.json，另见 N/MEASUREMENTS.md。不混用 S362、S363 debug、E/suite 或 final/final2。

**终点定义：**outer 已写完、fsync、稳定回读结果/receipt、O stdout/stderr raw/copy、最后 OUTER_SEALED stream 并退出；driver 再逐项稳定回读，之后采样 post-exit-observer.verified_monotonic。起点是检测事件记录的最后 heartbeat **生成时刻**。observer 文件本身、driver/object-result 和测量报告的后续持久化不在这个终点内；不称作“所有归档最后一字节”的封存终点。

| 当前 run | 最后生成心跳→检测 s | 最后生成心跳→外部回读 s |
|---|---:|---:|
| outer-stall-01 | 0.485084052 | 1.481001130 |
| outer-stall-02 | 0.472091093 | 1.572701189 |
| outer-stall-03 | 0.499468609 | 1.519297635 |
| outer-fifo-block-01 | 0.476999896 | 1.531812838 |

全部 4 个 HEARTBEAT_LOST run 均纳入；检测范围 **0.472091093–0.499468609s**。其余 4 个故障 run 全在聚合保留，触发分别为 Runtime exit 2、early exit 0/7、父 wait 未知。无心跳者为 null/N/A，不填 0、不混入失联分布。旧 run10 的约 3.00329s 保持历史，不删改，也不沿用旧“3.84–4.00s”表述。

全 11 轮共有 21 个相邻生成间隔，max **0.611683791s**；outer 观察间隔 18 个，max **0.586516941s**，两者分开。没有生成心跳的阻塞阶段不能靠“没有 interval 样本”证明连续心跳，仍是缺项。正常 n=3，第一 heartbeat→外部回读 max 0.646757361s。

正常 n=3、stall n=3，其余各类 n=1；失联合计 n=4 混合故障模型，未证明 IID。只报观察最大值，**无 P99/总体最坏保证**。

失联→回读观察 max **1.5727011889994174s**。探索规则 max + max(20%×max,0.5s) + 2×clock_resolution，guard=0.5s，CLOCK_MONOTONIC resolution=1ns，量化项=2ns，建议剩余量 **2.0727011909994175s**。不是正式截止预算或最坏上界；调度、内核、proc 扫描、fsync、存储尾延迟、权限变化未被 2ns 覆盖，20%/0.5s 也未证明足够。

## 6. 对照 X119 §6 原六项

下表沿用 X119 全文原编号；S363 brief 的“第 6 项测量”已在 §5 回答，不能因此漏掉原第 6 项独立复审。

| 项 | 设计条款 | 当前实现位置 | 新证据编号 | 裁定及缺项 |
|---|---|---|---|---|
| 1 冻结新版本/归档 | R32 Q1.1，旧件不变、新来源与新 run 一致 | source-freeze 两代、live-v1-to-v2.patch、A/B pins、argv-owner、README、索引 | SB00/01/07/10/11 | 本地归档完成；goals 副本待宿主。outer 完整身份与 P/M 实时 argv 缺现场原件，未冒充已有 |
| 2 Runtime 证据/截止/退出门 | v3 Dp 两步、B=min(D,Dclose,Dp)、R31 Q4 首错和真 wait | LiveRuntime.read_events/process_records/_adopt_dp/_verify_wait/_seal/run_takeover/run | SB07 的 12 单元、NORMAL 三轮、RUNTIME-DUPLICATE；SB08 | **部分证明**：重复/缺号/native wait/未知父/错误保持 2 有证。错 sender/receipt、迟到 Dp、静默无事件、缺 sidecar、I/O 到界未完整负向实测；无完整 PA 身份认证 |
| 3 实际接管面 | v3 全 registry、stop/ACK、真父责任；R32 Q1.2 | procview.current_view/snapshot/read_registry/registry_targets；takeover.request_stop/_signal_targets/_wait_for_parent_receipts/takeover；outer.run/_takeover | SB07 的 6 目标、后代/在途、KILL、父收据、双扫、早退/未知 wait | **部分证明**：NSpid caller-level 映射记录实际 /proc host object，不再先读同号局部 PID；当前轮通过。registry 仍为调用者声明+后代扫描，无权威生产全根/动态新增一致性及父失效/合法移交、全权限失败证明 |
| 4 外层期限与输出 | v3 输出/心跳、min 截止；R31 Q4；R32 独立外层 | outer._adopt_dp/reserve/wait_child/_takeover；safeio.open_directory/write_all/create_bytes/read_stable | SB04/07/08：原生 O wait、独立 writer、双流 raw/copy pin、写后回读 | **部分证明**：同步 read/write/fsync/proc scan 无可中断期限；校时不等于 syscall 有界；OUTER_SEALED 自身写后的终限门不完整；阶段 heartbeat 非持续，最终 fsync 阻塞无实证 |
| 5 完整非正式对象能力证明 | R32 Q1.2；F03/F05/F06/F07/F09 | nonformal_object 的 11 场景和 assertions；all_fault_run_measurements | SB07 11/11；SB08/09/10 | **未完成**：缺真实 H/PA 链、父失效/授权移交、真实最终 fsync 堵塞、外部杀死 O、真实 EPERM、多种身份/时间负向和完整负载，不能把现有套件 PASS 扩成能力全 PASS |
| 6 独立复审→R33 | R32 Q1.2：独立于实现者，通过后先报 Root | 本报告保持阻断，不启动 X120/R33 | 本报告/SB11 | **未完成/不得开始**：先补缺项；构建者复算不代替独立复审，不签生产件、不解除 G 门 |

F03/F05/F06/F07/F09 均不整体标 PASS；只认上表有新证的子能力。reserve 配置与 2.07270s 探索余量不证明完整负载有界。

## 7. 环境失败与未覆盖，分别记账

| 类别 | 实际结果/错误 | 后续要求 |
|---|---|---|
| 单元、现有完整非正式套件、测量与回读 | 均实际运行，最终 exit 0；不存在笼统“当前环境无法继续” | 复跑选新绝对目录，不复用已冻结目录 |
| 私有 mount namespace 探测 | argv=[/usr/bin/unshare,--mount,--,/usr/bin/true]；exit **1**；stdout 空；stderr **unshare: unshare failed: Operation not permitted**。只探测临时 mount namespace，没有新建 PID namespace或启动正式入口 | 宿主在已批准 user/PID namespace 和映射约束内补 mount/keeper/权限实际接线；不能另建 PID namespace冒充 |
| goals 指定输出路径 | 位于当前可写域（项目、/tmp）外；未越权尝试写入，**未捏造文件系统报错** | 宿主复制项目报告至 G/s363b-result.md，另记副本九字段 pin；本地暂存不等于 goals 交付成功 |
| 最终 fsync/存储阻塞、真父死亡/移交、真实 EPERM、完整负载等 | **尚无对应 fixture/实测，未执行**；不是沙箱命令失败，也不是通过 | 补受控故障对象、责任转移原件；可恢复的存储故障环境与独立持久化域；父转移沿获准协议，不自造 subreaper/daemon；新来源重新冻结取数 |
| 独立复审与正式现场准入 | 尚未进行，不属于环境测试失败 | 补齐后独立 X120→通过后 R33→按实际时序取得 CALL/H/namespace/keeper/权限/ACK；未来 P/M/Dp/wait 不预填 |

SB09 留有具体探测、maps/mountinfo/caps/cgroup/namespace 与输出限制。没有将 mount 失败扩张为全部 F05 环境问题，也不声称未设计的场景交给宿主简单重跑即可证明。

## 8. 索引及续接

编号以 N/evidence-index-v2.json 为准：SB00 初始保护；SB01 legacy；SB02 原 8 项；SB03 首套件失败；SB04 发布红绿；SB05 真父收据时序失败；SB06 Q4 修正前中间通过代；SB07 **当前 final3**；SB08 当前测量；SB09 环境；SB10 pins/时间复算；SB11 最终保护性复核。旧材料仅追溯，不计当前测量。

宿主先复制本报告到指定 goals 路径；其余缺项需要补能力/fixture 与新实测，不能直接交 X120。改源码、解释器、argv/env/cwd、负载或故障模型均须另冻结和取数，final3 数值不可沿用到新字节。未签 root-release/current-control 或其他生产件，未启动正式轮。
