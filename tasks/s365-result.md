**R33 要求的三件原件已齐全，拟议 O/outer 的实际读取与绑定已在新冻结候选 `source-v5` 完成；整体仍“尚未完成、不能送 X120”。** 新候选尚未经独立复审和 Root 确认，完整 live-v2 接管、最终存储阻塞、全阶段心跳、目标负载及获准 namespace/keeper 的缺项仍在。O 确实在本次会话中读取真实 H 原件并封存 raw 副本；三件转移原件是在同一 O 回收 H 后的末次排空中读取，不能宣称三件均在 H 存活期间读取。本报告是星驰 S365 的非正式构建结果，不是 X120 结论。

构建日期：2026-11-28。报告路径：`/home/hatch/workspace/projects/LevNote/tasks/s365-result.md`。新源码、运行、失败迭代、审计和索引全部位于 [S365 新目录][task]，下称 `T`；最终实测位于 `T/attempt-v5/runs/`。没有修改 v3、live-v1、冻结 live-v2、final3、已接受 PA 六件、launcher 或已接受八件；没有签生产件、消费正式 B、启动正式轮或预填未来进程身份。

已按 [R33 全文][r33]、S360 §2.3 第 5 项、[S357 接受清单][s357]、[原 A 的 subreaper/转移分支][accepted-a]、[原生 wait][accepted-common]、S364-PARENT-01 及冻结 live-v2 Runtime/outer 核对。本次纠正 S364 对机制的推断：接受的原 A 已有 subreaper；S364 的 PID 1/ECHILD 只证明其无 subreaper 夹具未完成转移。

**原 PA、运行模式与版本边界。** 每次启动前把原 PA 六件与 `publication-manifest-final.json.runtime_six` 比较完整九字段；六件的 bytes/SHA 也与 S357 一致。最终启动记录 `O/H-launch.json.implementation` 再登记实际执行的同六件 pin，最终构建者审计全部相等。PA 原件的 0660 权限及 inode 等字段均未改变，未复制替换成另一份 PA。

| 原 PA 文件 | bytes | SHA-256 |
|---|---:|---|
| e6-host-controller.py | 20145 | `533c30067642f9f83cfb91acd307016a2ba29c09fc1177874f4ddde1bc078f8f` |
| e6-external-adopter.py | 30011 | `81084bf1472ffed71acd28eb0caea82701fa8f6bba44447ae98a823006d5874c` |
| e6-external-parent.py | 2810 | `eea684272fc7058f8cf86dbd8fa12d6f56c5d1d4e3f4c46160901654b876ec06` |
| external_wait_record.py | 1949 | `514d8a6a21944cdc071f45a740591f84059dbadd0ef1521fbebabec98c67a22c` |
| pa_common.py | 24891 | `dc07a1b17769b5960b1b55e8e21a7f2b2e8d51068253b9d07d1bf63780bed537` |
| pa_harness.py | 20402 | `727a7f198547e3f2fdc7be28729b10be57daa62ff0c2a559aa0762bd083c1aa9` |

实际命令为 `/usr/bin/python3 -B <原 PA>/pa_harness.py --case <case> --mode local --output <新 run>/pa`。原 harness 在同一 H PID 导入并运行原 H，原 H 创建原 A，A 创建原 P，P 创建 M；没有 H-like 事件生成器。各层 argv/env/cwd、真实身份、双流及 native wait 均在每个 run 中。实际使用工具提供的可丢弃 scratch PID namespace，UID/GID 0、能力清零；这不是获准正式 namespace 接线，也不是 `host-65534` 验收。原 PA 在 local 模式下的 `topology_status=UNKNOWN` 原样保留，不能把 `EXPECTATIONS_MET`、局部 A 的 `COMPLETE` 或 O 的 exit 0 当成正式 H 接受。

冻结 live-v2 原 Runtime 只消费 P 子流，不能直接接上述完整 H 流。本次只在 `T/source-v1` 至 `T/source-v5` 增加候选：`R33Runtime` 继承冻结 `read_events()` 的九字段核验，另加完整 PA 流解析、身份及收据校验；新 O 启动真实 PA，登记并读取原件/raw；新 outer 复用冻结 `IndependentOuter.launch/wait_child/_check_heartbeat/_close_raw_streams`，另写绑定会话循环。未调用冻结完整 takeover 来冒充本次验证，也未声称新候选继承 R32 的生产批准。

最终三件新源码的 bytes/SHA 如下；各代完整九字段、全量 additions diff、相邻代 diff 和继承源 pin 见 [源码代际登记][generations]。后续不得就地改这些冻结源件。

| source-v5 文件 | bytes | SHA-256 |
|---|---:|---|
| r33_binding.py | 13892 | `cadd6dffa02d8fd42df0de0da40d2e76c67646577299117dc86b9bbffdd05dea` |
| s365_session.py | 18488 | `07914a5549aa31e829916745c08f165bf594393579f438b5489d948e5276bbd5` |
| run_s365.py | 6071 | `cb20b7c7942b293f694cf864a37e5e3f11eba1ce18f2619f2c1c7d680ed9e3fc` |

**正常对照与身份链。** 以下均为实际 namespace PID；括号为 `proc_pid/starttime`。共同 boot 为 `969fb9c6-943b-44e4-9d0b-8bd716e4817c`，本批 pidns 为 `pid:[4026532928]`；不能将 namespace inode 数字当作跨运行永久身份。每个 run 另绑定 CALL、nonce、boot 和 starttime。

| run | outer→O→H | A→P→M（PID；proc_pid/starttime） | 结果 |
|---|---|---|---|
| normal-01 | 3→4→5 | A6(27991/1364358)→P7(27992/1364378)→M8(27993/1364408) | P wait M，A wait P；无转移；A COMPLETE；O/outer BINDING_COMPLETE |
| p-death-01 | 10→11→12 | A13(28003/1364811)→P14(28004/1364830)→M15(28005/1364859) | 原 H 杀 P；三件齐全；A FAILED；O/outer BINDING_COMPLETE |
| formed-dp-death-01 | 36→37→38 | A40(28048/1366348)→P41(28049/1366368)→M42(28050/1366395) | 已形成 Dp，外部测试故障杀 P；三件齐全；A FAILED；O/outer BINDING_COMPLETE |

正常链的真实 H 原件是 [A_READY #1][n1]（`subreaper_readback=1`）、[CREATED(P) #3][n3]、[P 的 PEER_EVENT/CREATED(M) #8][n8]、[P WAIT M #42][n42]、[A WAIT P #46][n46]。原 A 在 :247 调用 subreaper，:255 发 A_READY；其 `emit()` 在 :229–242 同步等 H 的 seq/nonce ACK，ACK 不符就抛 `H_ACK_UNAVAILABLE_NO_SUCCESSOR`，然后才执行创建 P。原 H 在落盘事件后才于 :169–172 发 ACK。事件 #1→#2 CREATE_INTENT→#3 CREATED(P) 与未修改代码共同证明该顺序；没有另造一张 ACK 原件，也没有声称单独抓到了 socket ACK 报文。

**P 失效的三件。** 每个原件都由原 H 在各自 `pa/topology/` 下按序持久化；没有重写为另一种 H 格式。`p-death-01` 的 CALL 为 `S365-NONFORMAL-p-death-01-70ab4057c629`，nonce 为 `57761e2d1d61d53143f6ffd68f16d9e9e5863f625ebe8f07`。该 run 中 Dp 尚未形成，明确登记 null。

| 必需原件 | H 原件 | bytes / SHA-256 |
|---|---|---|
| A 原父回收 P | [event-00031.json][pd31] | 14622 / `1cc64f4ab2b055791c90fbbdf37a796c829645843180e132d942e446d0b72b92` |
| M_RESPONSIBILITY_TRANSFER | [event-00032.json][pd32] | 7358 / `6934ddc506d5ed90f9244bc864b3d5d0b4196c03bc22c2fd75171f4c83d68869` |
| A 实际收养父回收 M | [event-00035.json][pd35] | 9945 / `eddb50b2452a1ba69de173b7b9321d01f72ceff292b69c2aa55ab9144a869ddb` |

#31 的责任为 `A_ORIGINAL_PARENT_OF_P`，caller=A13、requested=waited=P14；#32 的同一 M15 从 before.ppid=14 到 after.ppid=13，pid/from/to/original_D 相符；reason 为 `P_DIED_WITH_ORIGINAL_MAIN_WAIT_UNFULFILLED`，原 P 结果为 `FAILED_NOT_REWRITTEN`；#35 的责任为 `A_ACTUAL_ADOPTED_PARENT`，caller=A13、identity_before.ppid=13、requested=waited=M15。两张收据的 target、identity_before、转移前后行都核 PID/starttime/proc_pid/boot；首次后置采样均为同一 pidns 的 COMPLETE，无扫描错误或身份冲突。

补测 `formed-dp-death-01` 的 CALL 为 `S365-NONFORMAL-formed-dp-death-01-aa0f76cad245`，nonce 为 `fe6cc5152dd3cd48f73ed3d9ae39834672a96b3af6ca1bc3`。独立测试故障线程先从真实 H CREATED 取得 P/M，再读到 P_EXEC_WAIT #37、停住原 P，核 M 仍是 Z 且原父为 P41，才 SIGKILL P；完整原始 stat 与 syscall 时刻在 [edge-fault.json][dp-fault]。这是明确标记的外部测试故障，不是 H 事件，也不获取 wait 责任。

| 补测必需原件 | H 原件 | bytes / SHA-256 |
|---|---|---|
| A WAIT P | [event-00039.json][dp39] | 13660 / `d04968810e6dd478cdc305e734f8d9bd96f7e5511e025ac29b4fb50c60f53cec` |
| M 转移 | [event-00040.json][dp40] | 6807 / `3d0c77acc28c0fb92b79faee57a26ff3fff2fc7759f9d7213359755f3df2614a` |
| A WAIT M | [event-00041.json][dp41] | 10085 / `990d6a5e915395f970e5587626535ebe7a182d1aad9e7f632cd1af6d30efa57a` |

补测同样核 A40/P41/M42、原父与收养责任、转移 reason、原 D 和两张原生 wait；没有原 P WAIT M。各三件原件及 raw 副本的完整九字段分别位于各 run 的 `O/read-records/event-NNNNN.json`、`O/original-pins/event-NNNNN.pin.json`，汇总于 [case-summary][summary] 和 [完整证据索引][index]；raw 的 path/ino 与原件分别登记，不拿 hash 相等代替九字段相等。

**原父责任与善后时间分别判定。** 以下均为原 CLOCK_MONOTONIC 秒。raw=9 解码 exit=-9、signal=9；raw=0 解码 exit=0、signal=null。全部收据 status=WAITED；实际完成后首先执行原 PA 采样，再持久化事件。完整 entered/completed/采样/事件顺序已由审计逐项核对。

| run / wait | raw / exit / signal | wait 实际完成 | 首次后置 COMPLETE | 原 D / Dclose / 已形成 Dp |
|---|---|---:|---:|---|
| normal P→M #42 | 0 / 0 / null | 13645.337394854 | 13645.340341514 | 13648.458355810 / 同 D / 同 D |
| normal A→P #46 | 0 / 0 / null | 13645.464396486 | 13645.466968814 | 同上 |
| p-death A→P #31 | 9 / -9 / 9 | 13649.381466661 | 13649.384121713 | 13652.999767332 / 同 D / null |
| p-death A→M #35 | 0 / 0 / null | 13649.591481762 | 13649.594090515 | 同上 |
| formed-Dp A→P #39 | 9 / -9 / 9 | 13665.026822704 | 13665.029695363 | 13668.376238000 / 同 D / 同 D |
| formed-Dp A→M #41 | 0 / 0 / null | 13665.088473430 | 13665.090898958 | 同上 |

正常原父 wait 均按时；两个失效 run 的 A 善后 wait 及首次 COMPLETE 都在各自原 D/Dclose 内，补测也在原 Dp 内。但两次原 P wait M 均缺失，责任仍失败，A final=FAILED；收养不能补原父按时，也不能将信号退出改成执行成功。Dclose 在异常前由新调用绑定明确设为原 D，P 的 `--wait-deadline` 取原事件；收养不重新计时。本批短 D 为 5 秒，因此已形成 Dp 恰与 D 相等，没有证明“独立更早 Dclose/Dp”情形。外层另有 12 秒的测试保底 envelope，不替代这些原边界。三个正向 run 的 outer 封存完成时刻分别为 13647.625633374、13651.389477942、13667.068057771，均早于各自原边界；不据此声称一般存储封存有界。

**O 的实际读取和 outer 绑定。** O 的 `call-binding.json` 绑定真实 H 启动身份、原 run-config/H-started pin、CALL、nonce、原 D/Dclose 及 pidns。每个 `read-records` 包含 H 序号、peer 序号、原 A 身份、发送者身份、O PID、H/读取时刻、原件 pin、raw pin、sidecar pin。九字段为 `path/bytes/sha256/mode/uid/gid/mtime_ns/dev/ino`。sidecar 是 O 首读观察登记，明确标为 `O_OBSERVED_NOT_H_GENERATED`，不是伪称由 H 签发的 ACK 或独立预授权。继承的原件读取器实际重读并核 pin，随后新解析器核完整链和收据；outer 原生 wait O 后，再核各原件/raw/sidecar pin，并封存 O result raw 与双流。O 仅 wait 自己创建的 H，outer 仅 wait 自己创建的 O，均未代 A/P wait M。

| run | O 首次成功读链 | O 回收 H 时刻 | 三件逐件 O 读取时刻（A WAIT P / 转移 / A WAIT M） |
|---|---:|---:|---|
| p-death-01 | 13648.345434891 | 13650.353918030 | 13650.859866910 / 13650.922160480 / 13651.090679907 |
| formed-dp-death-01 | 13663.735986690 | 13665.723888518 | 13666.613472387 / 13666.670330033 / 13666.771162000 |

最终 O 共绑定 normal 47、p-death 36、formed-Dp 42 个真实 H 事件。原 PA 有 ACK 依赖且事件密集，新 O 的逐件 fsync/raw 登记存在延迟；末次排空是正在运行的同一 O 会话的代码路径，发生在 O result 和 outer wait O 之前，没有另启离线重放。`read_while_H_alive=true` 只表示开始读链时 H 尚活，不能扩大到表中的三件。这里证明实际读取绑定，不证明完整 Runtime 在负载下的交付延迟、持续心跳或接管上界。

故意错误 pin 的运行仅把 O 的 event #1 期望 inode 加 1，未改 H 原件或 raw；继承读取器实际报 `RuntimeRefusal('ORIGINAL_PIN_MISMATCH:event-00001.json')`，保存 `O/binding-refusal.json`，O/outer 均 BINDING_INCOMPLETE、退出 2，不给 transfer/attempt 成功。其处理为 fail closed、继续让原 H 完成自身回收取证；原件、错误期望、raw 和拒绝记录都保留。

**负向控制与已回收边缘情形。** [负向控制审计][negative] 区分实际进程 run 和内存验证视图；视图不落成 H 事件。

| 控制 | 实际输入/观测 | 输出与责任判断 |
|---|---|---|
| missing-m-wait-01 | 实际 p-death 原件完整；只在 O validator 视图略去 A WAIT M，原件/raw 不动；保存 fault-withheld-m-wait.json | O/outer BINDING_INCOMPLETE，three=false，transfer=false |
| bad-pin-01 | 真实原件，错误 O 期望 inode | ORIGINAL_PIN_MISMATCH，拒绝完成 |
| S364-PARENT-01 | 复用原 parent-transfer.json；无 subreaper 时 M 观察 ppid=1，A wait M 得 ECHILD/non-child | 把原错误字典送最终候选 wait 校验，拒绝 NATIVE_WAIT_NOT_WAITED；不将旧夹具混成新 CALL/namespace |
| A_READY_ONLY | 只投真实 #1 的内存视图 | 不满足三件，transfer=false |
| 身份初链加单张 PPID | 只投真实初链，另保留未获转移信用的 after.ppid 快照 | 快照不是转移事件/收据，transfer=false |
| 缺转移 | 真实流内存视图略去转移，保留 A WAIT M | M_WAIT_WITHOUT_TRANSFER |
| 缺 A WAIT P | 真实流内存视图略去 A WAIT P，保留转移 | TRANSFER_BEFORE_P_WAIT |
| reaped-not-persisted-01 | 实际 M34 原先 Z、ppid=P33，随后 M 的 proc 消失而原 P33 仍活；外部测试线程立即停/杀 P | 仅有原 A WAIT P #42；无原 P WAIT M、无 M_TRANSFER、无 A WAIT M；O/outer BINDING_INCOMPLETE |

最后一项的原始 stat/身份/信号时刻在 [真实边缘故障记录][edge-fault]。M 在 13659.114018504 消失，P 的 stat 仍显示原 starttime 1365773、活态 R；随后 SIGSTOP/SIGKILL，未修改 PA 或截获其 wait。结合原 P 是唯一可回收该 M 的父进程及原实现，符合“P 已回收、WAIT 未落盘”的实际边缘窗口；但没有保存 M 的原生 wait raw，不能从消失推算 raw/exit 或给原 P wait 信用，记 MISSING/UNKNOWN。A 不能再 wait 已回收 M，本次没有制造转移事件或要求补 wait。原 D=Dclose=Dp=13662.429480750，A 未形成 final；原 H 后续 janitor 仅做清理，`credited=false`，O/outer 晚于原 D 完成也没有获得成功判定。

**保留的迭代和审计。** 没有从证据目录删除失败或 UNKNOWN：source-v1 首轮因 pin 目录初始化缺失，真实 PA 原件存在但 O 拒绝；v2 修复初始化，正常/失效和缺件/错 pin 正确，并取得一次真实已回收窗口；v3 的已形成 Dp 故障触发太迟，实际跑成正常链，不能计入该补测；v4 虽增加线程仍启动太迟，边缘故障未命中，另有原 PA proc 扫描 PermissionError(13) 导致首次后置 UNKNOWN，候选拒绝。v4 的边缘 run 即使显示正常 BINDING_COMPLETE，也不算边缘故障通过。v5 将故障线程提前到实际 H 启动后，独立读取真实 CREATED/P_EXEC_WAIT；运行期间停止并发诊断 exec，最终六项均命中预期。上述调整只改变新测试候选，没有过滤或放宽原 PA UNKNOWN 判定。

各 `attempt-vN/source-v1-freeze.json` 的历史文件名沿用 v1，但 JSON 的 `generation`、实际路径、源 pin 和相邻 diff 指向各自代际；不是把 v1 冒充 v5。全部五代冻结均通过最终 pin/AST/diff 回读。额外只读审计源 `T/audit-s365-v1.py` 在执行前另行冻结，审计未再次启动 H 或执行进程信号/wait。

[builder-audit-v1/audit-result.json][audit] 为 `PASS_WITH_EXPLICIT_SCOPE_LIMITS`：9,182 个受保护文件九字段无变化，六件接受 PA 及已接受八件的来源/本地材料 pin 相符；6 个最终 live run、5 个额外负向视图通过上述口径。它是本构建者的复核，不是独立审查。完整索引含 5,560 个文件，索引自身和稍后报告/交付文件由另建 `T/delivery-s365-v1.json` 登记；索引 bytes=2,707,656，SHA-256=`083ac76e76c46d0186af7c9227575cdf3898f4f7fa22fb67a18bdede9d3b2072`。没有把负向控制故意写错的 expected inode 当成真实原件 pin 漂移。

**仍缺的工作。** 本次补上原接受 A 的收养原语、正常/失效同链原件，以及新 O/outer→真实 H/PA 的非正式实际绑定，不能继续沿用 S364“只有 H-substitute、没有接受机制”的表述。仍需对新代设计/源码/全部原件做独立复审，再报 Root 确认；不能由本构建者自批。

完整 X120 缺项仍包括：最终真实 fsync 阻塞/慢存储及原边界封存；live-v2 自身贯穿 takeover/final seal 的连续心跳；完整 publisher/receiver/raw/registry 负载下 Runtime/outer 实际接管测量；到界 I/O 故障；获准 PID namespace/keeper、权限、mount 的现场接线。宿主 mount 与信号 EPERM 只能按各自探针范围记证，不替代正式 namespace 接线。本次未另验这些项目，未证明更早且独立的 Dclose/Dp，也未从六个小样本推导总体最坏上界。新 12 秒测试 envelope、绑定结果及局部正常 COMPLETE 均不改变正式原边界或准入条件。G1–G5 继续 MISSING/BLOCKED，状态保持 BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD；没有签 root-release/current-control，没有写生产 CONTROL。

[task]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128
[r33]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-g1g5-ruling-r33-20261128.md
[s357]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-launch-execpack-20261128.md:125
[accepted-a]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX20-FORMAL-PA-02/e6-external-adopter.py:247
[accepted-common]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX20-FORMAL-PA-02/pa_common.py:503
[generations]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/builder-audit-v1/source-generations.json
[summary]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/builder-audit-v1/case-summary.json
[index]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/builder-audit-v1/evidence-index.json
[negative]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/builder-audit-v1/negative-controls.json
[audit]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/builder-audit-v1/audit-result.json
[n1]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/normal-01/pa/topology/event-00001.json
[n3]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/normal-01/pa/topology/event-00003.json
[n8]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/normal-01/pa/topology/event-00008.json
[n42]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/normal-01/pa/topology/event-00042.json
[n46]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/normal-01/pa/topology/event-00046.json
[pd31]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/p-death-01/pa/topology/event-00031.json
[pd32]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/p-death-01/pa/topology/event-00032.json
[pd35]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/p-death-01/pa/topology/event-00035.json
[dp39]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/formed-dp-death-01/pa/topology/event-00039.json
[dp40]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/formed-dp-death-01/pa/topology/event-00040.json
[dp41]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/formed-dp-death-01/pa/topology/event-00041.json
[dp-fault]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/formed-dp-death-01/O/edge-fault.json
[edge-fault]: /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/live-v2-20261128/evidence-v2/s365-20261128/attempt-v5/runs/reaped-not-persisted-01/O/edge-fault.json
