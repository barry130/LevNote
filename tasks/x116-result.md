# X116 · X61 组外监督设计独立复审

复审人：星驰（X116）  
日期：2026-11-28  
范围：只读复审 Bodhi 设计件；未启动程序、未运行产品/PA 测试，未改设计件。仅创建本报告。

## 结论

**整体 FAIL：G1–G5 当前均不能作为已闭合件提交 Root 确认闭合。** 文档列出了意图和步骤，但把若干未证明的能力及延时写成了已存在、可执行的设施；并且在 PID namespace、监督提前量、信号范围和输出路径上与 S360/S357 约束冲突。设计件自身第 65 行也称其只是设计、须待 X116 与 Root 确认，未宣称现场验证通过。

本次核对对象：`.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-design-20261128.md`（65 行，实读 SHA-256 `1e7d93bdd5355f5dd1c516a34b69270a928fa3c2481767663290427d71e270fc`）。基准为 R30、S360 修正件、S357 执行包与工作区可读的 S359 结果。

**S359 指定文件限制：** `tasks/s359-result-full.md` 在当前工作区不存在；`find` 只找到 `tasks/s359-result.md`。本报告以该可读结果（特别是 §0、§8–§10）及其所引接受源码/PA 收据继续核对；不把缺失文件当成已经查阅。

## G1 · O 的身份、namespace、隔离及失效责任 — FAIL

- 设计件 §0、§1（第 11、18、22–27 行）提出 O 是新 PID namespace 的 PID 1，并用 `unshare --pid --mount --fork ...` 启动 `session_init.py`。但 S360 §2.2 第 128 行要求 O 与 H 在**同一既有** user/PID/mount namespace，并明确不新建 PID namespace；S357 §2 第 71 行也要求保留获准的 user/PID namespace 与映射。这里是直接冲突，不只是缺一项现场 ACK。
- Linux 上 PID namespace 的 PID 1 可以 fork 子进程并继续存活，技术上“不 exec 掉 PID 1”并非本身不可能；但此处命令没有证明可接受的 O/H 拓扑、启动身份或 process/session 关系。它还声称固定 `uid_map`（第 22 行），命令未创建 user namespace；该 map 是否已由获准外层环境提供没有证据。S360 要求启动日留存真实 namespace 链接、maps、mountinfo，不能用预设数值替代实测。
- O 与正式拓扑 session/group 隔离仅在第 11、18 行宣称成立。所列 `unshare` 参数没有 `setsid` 或其它隔离接线，O fork 的正式子进程默认继承其 session/process group；设计未说明由哪个既有入口分别建立并核验 O、H、supervisor、chain、watchdog 的 SID/PGID。S357 §8 启动清单第 270 行要求 supervisor 与 chain 各自独立 session/group；S360 §2.2 第 128、137 行要求 O 自身隔离并复核身份。
- “宿主侧 `waitpid` 监视 O”（第 16、26 行）没有成立依据。`unshare --pid --fork` 会在 unshare 调用内部派生 PID namespace 子进程；外部控制者直接的子对象是 unshare 进程，通常不能 `waitpid` 它的孙进程 O。设计没有指出现有哪一个直接父/已接受 subreaper 持有 O 的 wait 关系，也没有定义外层怎样在 O 丢失时有界封存。可监视 unshare 进程退出，不等于已经证明所称的直接 O waitpid 与接管责任；S360 §2.2 第 129、133 行要求 O 的 I/O/失效本身由独立且已有的有界外层控制。
- `session_init.py`、V6C74 的 14 次运行、相同 `unshare`/PID-1 模式仅由设计件第 18、22–23 行声称；未给出现存程序路径、pin、既有接口、运行证据或本调用 ACK。工作区指定复核源中未找到 `session_init.py`/V6C74 支撑记录。因此不能核定它是已接受能力，也不能接受“fork 后正式链启动器”的模式。S357 §2 第 82–83 行要求 fresh current-control 由同一存活 H 具名、签署后再由 H 同 PID exec 固定 `entry-controller`；第 23 行所称 O fork 正式链启动器没有交代 H 如何产生/签署/同 PID exec，若直接 fork launcher 则不符合该入口链。

namespace keeper 的 FD 设想本身可作为一种机制讨论，但没有消除上述 namespace 与父关系矛盾。O 身份/能力、keeper 归属、信号权及失效负责人均未按 S360 要求由本调用真实原件证明。

## G2 · Dp 计算、监视周期与时延上界 — FAIL（独立于 H/A 的循环：PASS）

- 设计件第 31 行把 Dp 写成 `min(D, t_wait_start+30s)`，并预期 `P_EXEC_WAIT` 内有 `t_wait_start`。R30 §12.1 第 6–8 行要求核 P 的实际事件/receipt 与原生截止；S360 §2.1 第 117–122 行明确 Dp 来源是 P 观察到同一 M 为 Z/X 后形成的原生截止，需以 `P_EXEC_WAIT.message.wait_deadline`、argv 与 `WAIT.receipt.tool_deadline` 交叉核对。设计件没有证明 `t_wait_start` 是接受事件字段，也没有列这三处核对。若字段缺失时取 O 首次读到事件的时刻作为“保守上界”（第 31 行），会把接收延迟叠加到截止上，不能作为安全的原始 Dp；应保留 Dp 未知并失败关闭，而不是推算一个更晚值。
- 100 ms 轮询、`/proc` <5 ms、事件 <10 ms、循环 <20 ms、1.5 核节流下调度最坏 1 s 均仅见于设计件第 32–33 行；未给可复验的原始测量路径、pin、负载/节流条件、样本范围或控制方已有定时接口。S360 §2.2 第 130–133 行要求事件发出→H 落盘→O 实读→ACK 的真实时延、已有有界定时/读取能力，以及读/信号/回收/持久化耗时上界；当前没有这些证据。S359 可读报告 §8 仅核三份 wait 与授权件关系，不能证明这些 O 的监视能力。
- 固定在 `Dp−5s` 行动（第 33 行）没有与所有实际开销闭合。即使声称调度延迟≤1 s，也未给事件传递、身份复核、逐组信号、TERM/KILL、wait、fsync/回读的总上界；“5 秒大于 1 秒”不能推出安全完成或覆盖 O 丢失检测。另按 S360 §2.1 第 120 行，P 看到 M 为 Z/X 后才形成 Dp；此后同一 S 仍显示运行即是状态/身份矛盾，不是可等待至固定阈值的正常分支。S360 §2.3 第 143 行要求矛盾一经发现立即失败关闭/接管；设计件未覆盖早于 `Dp−5s` 的矛盾触发。
- “不引用 H/A 的 D 循环充数”这一点在设计件第 34 行逻辑上成立：它写的是 O 自身的循环，H/A 的 D 循环不作为 Dp 监视依据。但因为 O 的独立循环、事件交付和上界未获证，此子项通过不挽救 G2。

## G3 · 停后继、TERM/KILL 与复核 — FAIL

- 设计件第 38–48 行给了分步顺序，包含 TERM、等待、KILL、逐 PID 残留记录，且要求 registry 与 `/proc` PGID 一致才 `killpg`；**PGID 一致性是必要门，原则合理**，失败时停下而非盲发信号也合理。
- 但 S360 §2.3 第 137、149–155 行要求先关闭后继放行，再对身份和组归属明确的 supervisor、chain、watchdog 及所有登记活动组逐组信号，记录系统调用结果/errno/时刻、信号前后成员、全部真实父 wait 与未知/残留。设计件只给 supervisor 的 `S_pgid` 发信号（第 42–45 行）；未给 chain/watchdog、registry 全根下 worker/receiver/publisher/raw/after 等独立受管组的逐组收束动作，也没有规定未知组的完整记录边界。第 46 行仅笼统通知外层控制方，不构成一个已 ACK 的后继关闭接口。
- 单凭 registry 与 `/proc` 的 PGID 数值相等不足以安全授权整组信号；还需复核同 boot、PID/starttime、SID、成员/后代、身份与该组归属，避免陈旧/复用 PGID 或组内出现非目标对象。S360 第 137、150 行给出这些身份和活动组门。设计件第 42 行没有把这些作为发信号前置条件；PGID 门不能取代全组身份门。
- 设计件采用固定 TERM 等待 5 秒、KILL 后另轮询最多 5 秒（第 43–45 行），未按 S360 §2.3 第 151 行裁到 `min(30s, min(D,Dclose)-now-已登记KILL/wait/落盘余量)`，也未将 D 与 Dclose、必要 wait/fsync 余量实际代入。S360 明确余量为零时不能开启负/新窗口。设计件第 48 行称不能修改 D/Dclose，但没有落实该时间预算。
- 逐 PID 终态/残留思想（第 45 行）符合如实失败方向；但它没有承诺 S360 要求的最终双次成员扫描、未登记后代、wait 的真实父归属和所有系统调用结果。故不可执行闭合。

## G4 · P 失效时 A 的责任与证据边界 — FAIL（保留 P 原件原则：PASS）

- 设计件第 52–53 行保留“P 是唯一产生原生 supervisor 父 wait 原件的原父；A/H 不能包装成 P 原件”，与 R30 §12.1、§12.3 第 6–8、17–19 行以及 S360 §2.3 第 152–154 行一致。缺 P 的 `WAIT` 应记 MISSING/UNKNOWN、照实签失败，不得以 A/H wait 替代 P，这是正确边界。
- 对 R01/R02 细胞结论的引用范围不准确。当前可读 `.../pa-host-cells-20261127/CONTROLLER-ATTESTATION-PA.md` 第 1 行记载：R01 的 `parallel-adoption-main-wait` 为 `EXPECTATIONS_NOT_MET/UNKNOWN`；R02 的 parallel 和 normal 两格才为 `EXPECTATIONS_MET/COMPLETE`。R02 设定见 `.../FIX20-FORMAL-PA-02/HOST-R02.md` 第 55–81 行：成功 parallel 格验证的是 C wait 窗口内 A 并行收养三个 O 角色，同时 M 仍由 P 负责，之后由 P wait M；normal 格验证正常 P wait。它们不等于验证“生产 P 死亡后 A 接管并 wait M”的 X61 本调用路径，也不证明现场 A 的存活、ACK、deadline 内可用性。R01 的 `p-death` 是预期失败格，不能据“细胞结论”笼统宣称 A 原件路径已在成功场景闭合。设计件第 53 行把 R01/R02 概括为已证 parallel/normal 收养，缺少上述适用边界。
- 设计件第 54 行把“A 也失效时，H janitor 路径与外层封存接管”并列引用 S357 §13/§14；但 S360 §2.1 第 122 行明言 H janitor 的 `当前时刻+2秒` 为 `JANITOR_ONLY / credited=false`，§2.3 第 154 行及 §2.5 第 180 行要求 janitor 单列且不得替代已具名、可执行的救援责任。设计件未在这里注明 `credited=false`，也未证明 H 仍活、可用及其既有救援职责/输出路径。后续第 55 行如实记 MISSING/UNKNOWN 是正确的失败记录口径，但不能反向补足第 54 行对 H 救援能力的无据陈述。

## G5 · CONTROL 路径、权限、create-only 与签署绑定 — FAIL

- S360 §2.4 第 161 行规定 O 的观察/动作/结果新原件走 `CONTROL/wait/takeover/`，并要求事前确认现有输出域与 raw 备用通道。设计件第 59 行改用 `EPI/control/supervision/`，接管文件也落在该目录；没有引用/批准此路径变更、其 writer 准入或 raw fallback。`CONTROL=EPI/control` 的根路径本身按 S360 §0 第 24–35 行正确，但子域不一致。
- 第 59 行将 `O-HEARTBEAT.json` 同时定义为每秒“追加”和全部文件 `O_CREAT|O_EXCL|O_NOFOLLOW`、完整写入/fsync/回读的 create-only 对象。若每次 heartbeat 写入都 create-only，则同一路径第二次必然碰撞；若打开旧文件追加，则不是该行所说的每次 create-only 新建，也缺少批准的原子追加、并发/中断语义和每条记录的独立 pin。需与 S357 §2 第 58 行的逐祖先 no-follow、叶排他创建及 S360 §2.4 的现有持久化接口对齐。
- 文件 mode/owner（root 0644、目录0755）仅为设计值，第 59 行没有证明实际 EPI 父链逐级无 symlink/不可被未授权 writer 替换、O 对准确目录的既有写准入、fsync/readback 有界性和输出域可用性。S360 §2.2 第 129、133 行要求这些均由 O 既有、独立有界接口确认；S357 §2 第 58 行要求逐祖先 no-follow/create-only，§12.2–12.3 第 452、458–462 行要求真实输出父域、writer 与签署绑定核验。
- 第 61 行只概述 Bodhi supervisor 独签引用 O 结论、launch-after 绑定 O 输出，没有明确落入 R30 §12.3 第 17–19 行要求的本调用 H 事件/PA 原件逐件 pin、current-control 与 launch pin、Call/身份/原 D/Dp/Dclose、PA工具与状态字段、缺项映射，以及三份独签和总签的原始路径绑定。S360 §2.4 第 167 行虽规定失败封存方向，设计件不能以概述替代逐字段签署门。

## 新程序、既有包及 S357/S360 冲突检查

**已接受八件、launcher、PA 协议的实际字节：未发现本设计件声明要修改。** 文件性质是文档设计，未见源码 diff/启动动作；S360 §0 第 22 行关于八件、launcher、PA 协议不变仍是基准。但“没有改字节”不足以证明“没有引入新程序或行为”：设计件把 `session_init.py`、O 的心跳/监视/信号循环和 fork 启动模式作为控制方既有实现；当前交付未给 `session_init.py` 的源码路径/pin，也无 V6C74 证据，故其是否为既有程序/新程序 **UNKNOWN**。在证明为已接受能力前，不能将它作为启动接口闭合。

可定位的冲突/偏离如下：

1. **新建 PID namespace**：设计件第 22 行与 S360 §2.2 第 128 行“不新建 PID namespace”及 S357 §2 第 71 行保持获准 namespace 直接冲突。
2. **监督者/正式入口拓扑未接线**：设计件第 23 行让 O fork 正式链启动器，但 S357 §2 第 83 行、§11 第 341、364–379 行要求同一活 H 控制进程签 current-control 后同 PID exec 固定 `entry-controller`/PA 控制链。未说明 O、H 及该 exec 的对应关系；若 O 直接 fork W21 launcher 则改变既有入口拓扑。
3. **固定提前量与清理窗口无预算闭合**：设计件第 33、43–45 行固定 Dp−5、TERM 5s、KILL轮询 5s；S360 §2.3 第 143、151、157 行要求对矛盾及时收束，并按更早 deadline 与实有 KILL/wait/fsync余量裁决，不延 D/Dclose、不虚构可用余量。现设计未证明五秒是可接受的最坏时延/清理预算，也可能把固定动作窗口带过实际可用共同余量。
4. **信号目标范围不足**：设计件第 42 行只指向 S 的 PGID；S360 §2.3 第 137、149–155 行覆盖所有注册活动组、全 registry 根、worker 和后继停止/真实父 wait责任。
5. **接管输出子路径不一致**：设计件第 59 行用 `EPI/control/supervision/`；S360 §2.4 第 161 行规定 `CONTROL/wait/takeover/` 并要求既有准入/raw备用。heartbeat 的 create-only 与追加语义也自相矛盾。
6. **R01/R02 证明范围被放大**：设计件第 53–54 行未区分 R01 parallel UNKNOWN、R02 parallel/normal 两格通过的具体覆盖范围，以及 H janitor 不计回收责任；详见 G4。

与 R30 的关键接口裁定方面，设计件正确遵守 P→PA 原生父 wait、不造 freeze `record.json`、不让 A/H 替 P 原件，且 chain/watchdog 三份独签未被明文删除；但这不能消解上述 G1–G5 阻断。

## 闭合前必须补齐

1. 以 S357/S360 现有 PID namespace 为准重写 O 身份与接线；给出已存在程序/控制接口路径、完整 pin、具名负责人、真实 O/H namespace、SID/PGID、权限与 keeper 生命周期证据。明确谁是 O 的直接 wait 父/独立失效监督者；若无法由已接受能力完成，则记缺项交 Root 裁定，不能临时新增程序/subreaper。
2. Dp 只依据 PA 原生事件字段及 argv/receipt 三方交叉核验；事件字段缺失则 `MISSING/UNKNOWN` 并失败关闭。提供实际单调轮询/事件交付/读取/调度/写入的可核上界，重算保护带，且不得无授权把 P 截止提前 5 秒。
3. 为 G3 列出完整 registry 根与所有目标组、身份/组成员核验步骤、既有 stop/后继关闭入口，以及严格裁到 D、Dclose、Dp与KILL/wait/fsync余量的 TERM/KILL 计算。保留真实父 wait、双次全组扫描和系统调用原始结果。
4. G4 限定 R02 测试所覆盖结论，按 R30 记录 P 原件缺失；将 H janitor 明确标为 `JANITOR_ONLY/credited=false`，单独具名确认任何真实 A/H/外层救援责任与期限。
5. G5 对齐 `CONTROL/wait/takeover/` 或先取得对路径变更的明确批准；明确既有写者/父链准入、O_CREAT/O_EXCL/no-follow 逐祖先实现、raw 备用、有界持久化，以及可执行且逐字段完整的三独签/launch-after 绑定。重新设计 heartbeat 文件/追加语义，保证 create-only 与心跳更新兼容且每条证据可 pin。
6. 补交/定位 `tasks/s359-result-full.md`（若它确为预期基准），并给 `session_init.py`/V6C74 与 O 所需接口提供可读的既有来源和原始 pin；否则相应事实维持 UNKNOWN。

完成以上前，G1–G5 **尚不可提交 Root 确认为闭合**；设计件也不能作为 S360 §2.5 所需的“具名、真实、可核能力确认”替代物。
