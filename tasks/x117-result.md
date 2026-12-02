# X117 · X61 组外监督设计 v2 第二次独立复审

复审人：星驰（X117）。日期：2026-11-28（UTC）。

范围：只读审查设计 v2、session_supervisor.py 全部 351 行，以及下列裁定/执行/签署材料。只创建本报告；不修改被审文件、已接受八件、launcher、PA 或旧证据，不启动监督程序、正式入口、fixture、产品、探针、Go、挂载或信号动作。Python 仅用于读取、摘要及 AST 语法检查，未 import/exec 被审程序。

## 1. 总体裁定

**整体 FAIL。G1–G5 均尚不可作为“已闭合件”提交 Root 确认闭合。** 可以将本报告与修订建议提交 Root 审阅，但不能据 v2 标题或 §6 的“设计闭合”通过启动门。继续保持 BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD。

主要阻断是可从代码直接确定的错误，并非仅缺少启动日 PID：

1. **不兼容原生 PA 事件接口**：H 写 event-NNNNN.json；程序读取 P_EXEC_WAIT、P_ARGV、WAIT 等同名文件，且 PA 没有 P_ARGV 事件。
2. **所谓三方核验允许缺项通过**：只要 cand 存在，另外两项均缺失也会采用 Dp。
3. **监督拓扑未实现且仍冲突**：新 PID namespace/PID-1 新程序与 S360 的既有控制能力约束未获取代；代码没有 setsid、keeper FD、H 创建/接线、外层监督，也无法从“必须预填 S PID 的配置”形成设计宣称的启动前拓扑。
4. **接管只有单 PGID/单 PID**：未读取 registry，未停后继，无全组身份门和成员扫描，未落实 P→原 A 真实父责任。S 消失即可报告接管完成，组内幸存者不影响结果。
5. **时间与持久化保证不成立**：Dclose 不参与控制，TERM/KILL 各自重新 now+配置值开窗；收束期间无心跳。无完整短写处理、父目录 fsync、逐件 pin、raw 副本或独立有界 I/O 监督。
6. **退出码会误报**：终态不等于真实父 wait/按时/全组完成；未捕获异常通常以 1 退出，混同“已成功接管”的 1。

### 1.1 证据路径缩写

下文“缩写:行”均解析为本表实际文件；所有行号为源文件的 1 基行号，不是页码。

| 缩写 | 项目根下实际路径 |
| --- | --- |
| V2 | .localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-design-v2-20261128.md |
| O | .localtools/bodhi-continuation/a7-candidate/x61-launch-tools-20261128/session_supervisor.py |
| R30 | .localtools/bodhi-continuation/a7-candidate/x61-wait-interface-ruling-r30-20261128.md |
| S357 | .localtools/bodhi-continuation/a7-candidate/x61-launch-execpack-20261128.md |
| S360 | a7-candidate/x61-launch-execpack-amendment-r30-20261128.md |
| S359 | tasks/s359-result-full.md |
| X116 | tasks/x116-result.md |
| PA | .localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX20-FORMAL-PA-02/ |
| W20 | .localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX21-ENTRY-WIRING-20/ |
| W21 | .localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX21-ENTRY-WIRING-21/ |

**路径核验 PASS / 缺件说明 UNKNOWN：** S359 的指定 full 文件现已存在，45748 bytes，与 tasks/s359-result.md 逐字节相同，已通读全部 407 行。S360 根目录原件与证据根下同名副本逐字节相同，仍按 S360:16 的根目录原件引用。tasks/x116-result-full.md 在本次工作区仍不存在；本报告通读可读的 tasks/x116-result.md 全部 77 行，并逐项回应其中全部异议。V2:5 所称 goals 规范目录没有给出可解析的绝对路径/pin，不能认定该缺失 full 件已读到，也不能证明其与现有 X116 副本是否另有差异。

### 1.2 本次实读对象摘要

| 对象 | bytes | raw SHA-256 |
| --- | ---: | --- |
| V2 | 16602 | 6fe2c272734092f081544ad0f85b935693bc7fd43073e7482e31cd506e4a5ef4 |
| O | 15055 | 25742696947dc97b9db2deeec47740469dfc90baed1c876abaf0c59a5fa85926 |
| R30 | 5146 | b5b704948e287ecab17830f7048a49020af64082975c43aec81ebb0943b4526d |
| S357 | 61680 | 38941665695604ba2c7c1c63c1df1c6866771f12656336063b733331a0d89454 |
| S360 | 31903 | 6e407d27b0e0f1138c0c3417def3b3f48ff758adf567d836ad94901eab95ce24 |
| S359 | 45748 | 42aba8a1059e081e58371b2c47705b25abce6f7bafad1fea6c9662ba6486431c |
| X116 可读件 | 16616 | 23948dae415fdb1f541b2d92d9beddcc420ef2812710f9c0135eed1e7fb6c223 |

R30 正文标题仍称 R29，保留原字节，以指定 R30 路径/Root 署名/raw pin 识别，符合 S360:7–16。S359:382 的旧 supervisor CLI 口径依 R30:3–19、S360:20 取代；本复审没有用旧口径否决正确的 PA_NATIVE_PARENT_WAIT 映射。

## 2. 程序逐函数核对

| 函数/入口 | 判定 | 已实现及具体问题（证据） |
| --- | --- | --- |
| now_mono，O:61–62 | PASS | 使用 time.monotonic；但调用者没有因此自动取得有界调度/读取保证。 |
| utc_iso，O:65–66 | PASS | 生成 UTC 秒级字符串。CST、完整原始观察等审计字段并未由此生成，见 G5。 |
| write_excl，O:69–82 | FAIL | 叶 O_CREAT/O_EXCL/O_NOFOLLOW、文件 fsync、字节回读存在；仅单次 os.write 且不查返回值，无短写续写/已写字节错误账；无祖先 dirfd/no-follow、父目录 fsync、同 inode 稳定回读、权限复核、pin、raw 副本。回读另用普通 open，可跟随替换后的链接。 |
| terminated，O:85–92 | FAIL（Z/X 子项 PASS） | Z/X 按已终态是正确的；但将所有 None 当消失，与 read_proc_state 把解析错误也变 None 组合，会把无法读取/解析误当成功终态。它也没有证明真实父已回收。 |
| read_proc_state，O:95–109 | FAIL | 最后右括号后解析 state/PPID/PGID/SID 的办法正确；未取 starttime、boot、namespace、status/raw 原文，无法证明同一 S；ValueError/IndexError 被吞成 None。PermissionError 等又会未经统一失败记录直接外抛。 |
| read_event，O:112–119 | FAIL | 读 event 名字对应的路径，未扫描 H 序号文件；不验证外层 event/message.event、seq、nonce、sender/target、原 D、完整 pin。文件缺失、半件、坏 JSON、OSError 全混为 None，无严格 JSON/稳定读取/有界读取。详见 F01。 |
| main 配置/身份，O:122–169 | FAIL | 参数错误显式 2 正确；其余配置无 schema/有限值/正 PID/隔离组/路径约束。os.makedirs(exist_ok=True) 吞碰撞并可跟随祖先链接；identity 只是部分自报，无 PID1/root/caps/NNP/boot/starttime/maps/H 对照、keeper/ACK/独立监督。 |
| heartbeat（main 内），O:146–157 | FAIL（正常循环节流子项 PASS） | 正常循环按 elapsed>=1 秒且文件名递增，修复了“每 100ms 一件”；但只在被调用时检查，无独立节拍、无 catch-up/上界，force 可在同秒多件，阻塞 I/O 和整个 handover 均不发心跳。没有 pin。 |
| main Dp 阶段，O:171–248 | FAIL | 事件接口错、缺项核验错；没有 P/M 身份绑定及原 D 来源核验。Dp 未形成只看 D，不看 Dclose/P 心跳；S 终态与父 wait 持久化之间的正常间隔会直接失败退出。可行性门只有局部比较，见 F02–F04。 |
| main 监督阶段，O:250–284 | FAIL | 有 WAIT_EXEC_ENTERED/S 运行时转 handover 的代码分支；但受错误事件读取和前置可行性 return 阻断。终态分支先于时限/证据核验，直接 0；没有继续收 WAIT/P_DONE/全组收尾；从不按 Dclose 控制。 |
| handover，O:287–347 | FAIL | 只有 S 的 PGID 比较、TERM、等待、必要 KILL、S 一项复核。registry_path 从未读取；cfg 未在本函数消费；无后继关闭、全组成员/身份门、按截止裁剪、真实父 wait/转移、双次扫描。Z 情况仍可能发 KILL。详见 F05–F08。 |
| __main__，O:350–351 | FAIL | sys.exit(main(...)) 没有异常归一/证据封存；未处理异常可能退出 1，与文档的“接管成功=1”相撞，并可没有 O-FINAL。 |

AST 语法检查 **PASS**；顶层五个 import 均为 Python 标准库 json/os/signal/sys/time（O:52–56），无第三方 Python 包依赖。语法/stdlib 通过不构成行为通过。

## 3. 关键逻辑缺陷及 G1–G5 裁定

### F01 · 原生事件接口及身份索引 — FAIL（G1/G2/G4）

1. H 实际按外层 seq 写 output/event-%05d.json（PA/e6-host-controller.py:117–133）；A 将 P 事件包在 event=PEER_EVENT、message.event 内（PA/e6-external-adopter.py:323–375）。O:112–119、175、181、184、206–207、265 却依次打开 events_dir/P_EXEC_WAIT、P_ARGV、WAIT、P_DONE、WAIT_EXEC_ENTERED，既不枚举序号文件，也不建立原路径/seq/pin 索引。与 S360:41–55 直接不兼容。
2. P 的真实 argv 已在 P_EXEC_WAIT.message.argv 内，--wait-deadline 是其中数值参数（PA/e6-external-parent.py:41–50）；没有独立 P_ARGV 事件/文件。V2:33 自己就引入了这个不存在的事件，不能把为它新造 PA 输出当作“协议不变”。
3. 从这些原生文件出发，现实现得不到 Dp。若 S 活着，会一直等待到 D；若 S 已终态，则走 O:202–220 的缺件分支。该路径不可能凭原生事件正常完成宣称的三方核验。不能靠偷偷加同名别名/提取件来闭合：那需要另一个未说明的产生者/读取契约，且不能代替原 H 件的完整 pin。
4. 所有分支都没有按 CREATED(P)/CREATED(M)、同 boot/PID namespace/starttime、P caller、M/requested/waited 身份筛选。即使手放同名 JSON，旧调用或其他角色的 WAIT/P_DONE 也能被接受；WAIT 对象里甚至不核 receipt 内容（O:177–208）。基准：R30:6–8，S360:45–55、128–131。

### F02 · Dp 三方核验与 UNKNOWN — FAIL（G2）

| 子项 | 判定 | 证据及静态路径 |
| --- | --- | --- |
| 废除 t_wait_start/首次收到时间 fallback | PASS | V2:33、O:175–201 没再以首次读时刻推更晚 Dp。 |
| 三方 present 才采用 | FAIL | O:188 先过滤 None；189 只检查 cand 缺失或已有值不相等。cand=有效数值、argv_dl=None、receipt_dl=None 时 present 只有 cand，len(set)=1，因此 O:200 采用 Dp。缺一项也同样可通过，直接反于 V2:33/82。 |
| 已有数值不一致时记 UNKNOWN/exit2 | PASS（局部） | 对可 hash 的非空普通数值，O:189–199 确实写 DP-UNKNOWN、O-FINAL 并返回 2。不能将该窄分支称为完整失败关闭。 |
| 原生 argv 的交叉核对 | FAIL | O:181–183 取不存在的 P_ARGV.wait_deadline；完全未解析实际 P_EXEC_WAIT.message.argv 的 --wait-deadline。 |
| 有限数/类型/合法截止/同调用 | FAIL | O:126–139、188–200 不拒绝重复键、NaN/Infinity、bool、负/错误类型，也不核 Dp<=D/原 D 来源；某些非数值会异常退出 1。V2 所称“全等”也没有先做数值类型验证。S357:53–64；PA/external_wait_record.py:20–21。 |
| “三方全有才知道 Dp”的设计时序 | FAIL | WAIT 在 exact_wait 及首次采样后才发（PA/external_wait_record.py:30–37）。若 P 卡在 WAIT_EXEC_ENTERED 之后、WAIT 之前，严格照 V2:33 等 WAIT 才采用 Dp，就无法监督这个更早截止。S360:120、130、142–144 要求 P_EXEC_WAIT 一出现即接收原生 Dp，后续 receipt 再交叉核原值/真实时刻；应先把时序写成可执行方案，不能依赖本次“忽略缺项”漏洞解决。 |

**UNKNOWN 的安全含义也未落实。** O:195–199 仅写几件并退出，没有已 ACK 的停止后继、逐组收束/具名移交。DP 永不出现到 D 的 O:221–227 也只退出，不按 V2:41 的 D 到期接管。在 O 是唯一 PID1/keeper 的设计下，这不是 S360:169 所要求的保留 namespace/挂载/活组责任。

### F03 · 保护带、最早截止与可行性门 — FAIL（G2/G3）

1. **局部门存在，完整门不存在。** O:240–248 实际检查 dp-guard-(term_wait+kill_wait+1) < now，故能拒绝明显不可行的输入；与 V2:36 严格要求左式>now 相比，还放过相等边界。更主要的是它只用 dp，完全不代入 min(D,Dclose,Dp)、事件交付、身份扫描/逐组数量、信号、真实父 wait、raw 双写、归档/封存和 O 失效检测成本。Dclose 从 O:135 读入后只用于记录和透传，没有任何控制比较。
2. **15 秒不是已证明的最坏预算。** V2:35 明言只测空闲值、满载 2 秒未实测；未给原始测量路径/pin/负载/调度约束。V2:36 的 2+5+5+1 未计上述开销。若全注册组顺序处理，多组成本更不等于单组 5+5。实际时延上界和 /tmp 自测原始收据均为 UNKNOWN（V2:35、71，交付工具目录只见两个 .py，无所引 fixture/测量材料）。
3. **前置门会压过正常终态和立即矛盾。** O:241 在首次读取/核验 S 当前状态前就可返回 2；P 原生 Dp 距观察终态最多 30 秒，默认 guard15+reserve11 等于要求余量>26 秒，稍晚收齐 WAIT 的正常完成也会被拒。若此时 S 真在运行且已有矛盾，则同样直接退出，跳过 O:265 的所谓立即接管。
4. **截止判断及 sleep 未裁剪。** Dp 前只检查 now>D（O:221），忽略 Dclose；Dp 后先判 terminated 再判时间（O:255–282），不存在 Dclose 分支；time.sleep(poll)/0.05 从不按最早剩余裁剪（O:229、284、316、329）。poll/guard/term_wait/kill_wait 可任意配置，未强制 100ms/15s 或拒绝负/非有限值。
5. **提前 15 秒收束的授权仍缺。** V2:36/41 把 Dp−15 当动作边界；S360:120/143 的规则是持有 Dp 但同一 S 仍运行，本身已是矛盾，立即失败收束，不能给这个矛盾再等到阈值。安全余量不足可提前进入失败分支，但须保存首错/原截止且不得替代原 P 按时 wait 判据；本件没有相应准确接线或具名取代依据。

### F04 · 矛盾立即触发与成功分支 — FAIL（G2/G4）

| 子项 | 判定 | 证据 |
| --- | --- | --- |
| WAIT_EXEC_ENTERED 已读到且 S 活时转 handover 的局部分支 | PASS | O:265–272 有立即调用，没有 sleep 到 guard；但仅证明这一段 if 存在。 |
| 对同一真实对象的即时矛盾识别 | FAIL | 无身份/seq/pin 校验（F01）；事件读取不匹配原件；Dp 前完全不检查该事件，Dp 后又先过保护带门。S360:120 已要求持有 Dp 而 S 活即矛盾，不只等 WAIT_EXEC_ENTERED。 |
| 终态后继续有界监督 P 的 WAIT/P_DONE | FAIL | O:255–261 一见 S 终态即 TERMINATED_ON_TIME/return0；不收 WAIT/P_DONE，不核 wait_good、raw 状态、首次 COMPLETE 时间/真实父身份、工具 exit/全组残留。即便已有的 WAIT 表示失败也不影响 0。反于 R30:8、S360:142–145。 |
| Dp 未形成时正常终态→父落盘的间隔 | FAIL | O:202–220 只查 WAIT/P_DONE 是否此刻同时存在；没有则立即退出，没给真实 P 在原有界期限内执行/落盘的机会。有则只凭文件存在返回0，甚至 P_EXEC_WAIT 仍缺失。 |
| 按时判定 | FAIL | 两个 return0 分支都没有在返回前验证观察/wait/首次采样严格早于 min(D,Dclose,Dp若已形成)。进入下一轮前 sleep 越界后才见 Z/X，也会被写为 ON_TIME（O:250–261）。 |

不能将 O 的 0 直接当 supervisor 产品成功；但即使将它限定为“监督按时结束”，上述缺少真实 wait 和继续监督仍违背该角色的设计责任。

### F05 · 身份、namespace、入口与存活责任 — FAIL（G1）

1. **新 PID namespace 争议仍在。** V2:24 仍明确 unshare --pid --mount --fork，将“只建一次”作为修复；S360:126–133 要求既有控制会话/能力、保持同 user/PID namespace、不新建 PID namespace，S357:71 保持获准映射。没有新的具名取代裁定，不能靠把新建动作挪到“会话开始”就消除冲突。
2. **代码不实现设计声称的 O 拓扑。** V2:25–29 声称 PID1、setsid、fork 正式启动器、保留 keeper FD、与 H 等隔离；O 全部函数中无 setsid/fork/exec/waitpid，也无 namespace FD 打开，只有读取 namespace 链接（O:160–169）。启动前就强制 cfg.supervisor_pid/pgid（O:129–131），既没从 CREATED(M) 动态绑定，也没说明 PID1 在 S 诞生前如何运行并保持同进程。缺少真实接线程序/argv/ACK，不是填几个现场值即可补齐。
3. **文档内部入口冲突。** V2:25 写“fork 后子进程 exec launcher”；V2:29 又禁止绕过 H。原入口必须同一活 root H 签 current 后 exec 固定 entry-controller→PA H→A/P/M，M 同 PID exec launcher→F（S357:341、364–403；W20/entry-controller.py:37–43；W20/entry_wiring.py:1351–1368）。不能用 O 直接 fork launcher 实现第25行。
4. **H 身份写错，setsid 来源也写错。** V2:17/27 将 H 写为 65534、由入口 setpriv 降权；S357:377–379 及 PA/e6-host-controller.py:68–85 明确 H 留 root、setpriv 的是 A。V2:27 所称 launcher 的 start_new_session=True 不存在于 W21/launch-runtime.py 全部 121 行；M 的独立会话由 PA/pa_common.py:429–459 的 fork_held/setsid 建立，chain 则是 F 建立（S357:403）。不能按错误身份/入口签准入。
5. **只记录 PID/PGID 不能代替身份/信号权门。** O:160–169 既不要求自身 PID1/root，也不核 boot/starttime/maps/groups/caps/目标 namespace；没有 O/H/A/P/目标组隔离检查。root 这个名称不能证明信号准入（S360:128）。
6. **外层 wait/心跳丢失的设计口径有改进，接线仍 UNKNOWN。** V2:18/28 不再声称直接 wait O，改 wait unshare，这是正确的父关系修正；但没有外层实际程序、工具 pin、wait 与心跳并行机制、3秒缺口的调度/封存 ACK、独立 I/O 超时。O 也没实现外层。V2:26 的“O 退出即 namespace 开始拆除”不符合 S360:169 活/未知消费者存在时保留责任的要求，不能以退出代替全组收尾/具名移交。

### F06 · 全组范围、后继关闭、TERM→KILL→复核 — FAIL（G3）

1. **registry 没实现。** registry_path 只出现于 O:24 配置注释，main 不取此字段，handover 不使用 cfg（O:287–347）。V2:43/85 的 supervisor/chain/watchdog/workers/receivers/publishers/raw/after、未登记后代逐组收束，全不存在；“逐 PID”输出仅一条 supervisor_proc（O:330–333）。
2. **后继关闭没实现，接口仍未指明。** V2:47 所称 launcher/chain 的 registry 停止接口没有准确源文件/函数/字段/argv/pin/ACK；代码在 PGID 比较后直接 killpg（O:295–306），无 stop 请求、消费确认、首错 ta 或后继 NOT_STARTED 记录。S360:149 允许没有原 stop 入口时如实采用已核信号收束活执行进程，不能将一个未证实的 registry 接口当既有能力。
3. **身份门仅比较 PGID 数字。** O:295–304 不核 boot/starttime/SID/成员/后代/归属/当前目标与登记目标；registry_pgid 其实只是配置值。S 的 /proc 已消失/解析失败返回 None 时，条件直接跳过，仍向 s_pgid 发 TERM（O:296–306）。PGID 复用/外来成员或自身控制组无法排除；配置也不拒绝 0/自身 PGID。反于 V2:46、S360:137、150。
4. **KILL 前无再次身份/组门。** O:317 只问 S 的 /proc 是否存在，不核它是否同一个对象、成员是否仍属本调用，然后直接用旧 s_pgid 发 KILL（O:319）。只有最初 PGID 相等不足以授权后续破坏动作。
5. **zombie 修复不完整。** terminated(Z/X)=true（O:92）能结束轮询，这是 PASS；但 TERM 后 S 变 Z/X 时，O:317 的 is not None 仍成立，继续对全组发 KILL。handover 初入时 S 已 Z/X 也照发 TERM。违背 V2:50 和 S360:150 的 Z/X 不发 TERM/只向已核仍活目标 KILL。终态不等于已 wait，真实父回收另算。
6. **S 结束不等于全组完成。** TERM 后若 S 消失，O:317 跳过 KILL，即使同 PGID 其他进程仍活；若 S 变 Z 而别的组员忽略 TERM，发 KILL 后仍只采样 S。O:334–339 只凭 S None/Z/X 写 HANDOVER_COMPLETE 并返回1，从未枚举其余成员、未登记后代/冲突/错误。无最终双次扫描、真实父 wait 或 worker 输出索引（S360:155）。
7. **动作原件不是逐条持久化。** 所有 signal/steps 仅放内存，直到 O:342 一次写 HANDOVER；中途异常/O 丢失时已发信号可能全无动作原件。成功 syscall 未记调用者完整身份/目标全身份/errno=0，失败仅 repr，未形成要求的逐项原始账；PGID mismatch 分支写 HANDOVER 后直接返回2，没有 O-FINAL（O:303–304）。

### F07 · TERM/KILL 窗口与心跳 — FAIL（G2/G3/G5）

1. V2:49 宣称废除固定 5+5、改 min(30,min(D,Dclose)-now-余量)，但 O:312/325 实际分别以 now+term_wait / now+kill_wait 开新窗口；传入的 D、Dclose、dp 只写记录，没有参与任何 clamp。即使配置在启动前按公式填过值，也不能代替触发时重算；延迟、其他组用时、fsync/父 wait 会改变余量。
2. 无 TERM 余量应对已核活目标直接 KILL、记逾期/救援，不得开新按时窗口（S360:151）。O 的配置无上限/非负校验，负/超大窗口没有正确语义；到 Dclose 后仍照样 sleep/kill/写“完成”。
3. 正常 main 循环的1秒节流确已实现，但 handover 没有 heartbeat 调用（O:287–347），TERM/KILL 默认累计可达10秒，已经超过 V2:28/64 的3秒 O_LOST 阈值；触发前 force 心跳不能覆盖整个等待。read_event、write_excl 的 open/read/fsync 也无独立超时，任一阻塞即停心跳。不能同时声称“1秒全程节律”和目前实现成立。

### F08 · P→A 回收与证据边界 — FAIL（G4；文案修正子项 PASS）

| 子项 | 判定 | 证据 |
| --- | --- | --- |
| 保留原 P 原件，不以 A/H 冒充 | PASS | V2:55/57，O 无 waitpid/补写 PA 事件；符合 R30:6–8/17–19。 |
| R01/R02 适用范围限定 | PASS | V2:56 已准确逐项采用 X116:43 的限制，不再将 R02 parallel/normal 当生产 P 死亡接管验证。此 PASS 是“改正结论范围”，不是本次重跑 PA 格。 |
| H janitor 明确不计功 | PASS | V2:58 标 JANITOR_ONLY/credited=false，且不再宣称救援已确认；与 S360:122/154 一致。 |
| 监视 A/P/H、P 失效后正确终止/转移/原 A wait | FAIL | V2:57 声称监视 A 的 /proc/事件；代码无 A/P/H PID 绑定/存活监视，也不读 A_EXACT_WAIT/M_RESPONSIBILITY_TRANSFER，不收 P 卡死时的准确处理。S360:152–154；PA/e6-external-adopter.py:398–438 表明必须 P 死亡且被 A wait 后才接 M。 |
| 真实具名救援/期限/ACK | UNKNOWN | V2:58 自己明确须另行确认、未确认；无原 A 本调用存活/ACK、外层救援和截止原件。不能把这份诚实保留的缺项算 G4 闭合。S360:180。 |

O 不应擅自实现另一个父 wait 程序；这里缺的是对已接受 P/A/H 责任的准确接线、观察与失败移交，并非要求 O 伪造亲子关系。

### F09 · create-only、fsync/回读、raw/pin 与签署 — FAIL（G5）

| 子项 | 判定 | 证据 |
| --- | --- | --- |
| 规程路径对齐 | PASS | V2:63–65 改 CONTROL/wait/takeover；修复 X116:48 的子域冲突。程序仍任意取 cfg.evidence_dir，无与准确 CONTROL/本调用的绑定（O:129–141），实际准入 UNKNOWN。 |
| 叶排他创建/文件 fsync/字节比对 | PASS（有限子项） | O:73、76、79–81 存在所需操作；不能扩展为完整 S357 持久化接口已实现。 |
| 完整短写处理/父目录落盘 | FAIL | O:75 不处理返回字节数，短写只能在稍后 mismatch 被发现且无部分账；未循环完整写，也没有父目录 fsync。对照 S357:53 和 PA/pa_common.py:154–176。 |
| 逐祖先 no-follow/独占目录/稳定对象 | FAIL | O:141 makedirs(exist_ok=True)，O:73 只保护叶；普通 open 回读不验证 dev/ino/fstat 前后、非普通叶或未授权可替换父链。配置/事件读取也无这些门；不满足 S357:53–57。文件/目录 mode 受 umask，未实测 owner/mode。 |
| raw 备用与 pin | FAIL | V2:63 说程序立即写字节相同 .raw 并登记 pin；O 全码没有 .raw 写入、hash/stat/pin 登记。write_excl 只返回 len，调用者没有使用。mtime_ns/九字段未生成。 |
| 独立输出备用及有界 I/O | FAIL / 能力 UNKNOWN | 同目录 .raw 即使未来实现，也不能覆盖主件首次 open/write/fsync 卡死或父域故障；无外层独立原始流/超时接线。S357:53–55、S360:129/133/161/181 要求已有独立有界接口，不能由同一可能挂死的写者自证。 |
| 逐秒 create-only 命名修复 | PASS（语义子项） | O:151–156 一件一名，避免重复追加同一文件；全程节律/逐件 pin 仍 FAIL，见 F07。 |
| 审计输出完整性 | FAIL | O identity 缺 boot/starttime/maps/caps，观察缺 /proc 原文/seq/pin/延迟/ACK/CST；没有首错 ta/后继关闭/全组扫描/真实父 wait 责任/attempt-sealed/归档移交原件。V2:45/50/63、S360:163–169。 |
| R30 签署字段文案 | PASS（规程子项） | V2:66 已列 PA 类型/五事件/原始状态映射/三独签+总签，不造 supervisor freeze 输出；符合 R30:17–19 的主要映射。 |
| 签署实际接线/资料完整 | UNKNOWN | 不要求 O 冒签 Bodhi；但无具名下游读取者/确认件，且程序提供不了其承诺的逐件 pin/全组/父 wait/接管输出。S360:79–91 的修正件及纳入 pin、解释器/配置/H/A pin、工具退出及共享双流归属仍须明确保存，不得从 P_DONE 倒推；v2 概述没有替代这些继续生效的要求。 |

### F10 · 退出码 0/1/2 — FAIL

| 码 | 声明/实际路径 | 判定 |
| --- | --- | --- |
| 0 | 声明按时终态、不需接管（O:46）。O:208–214 只核 WAIT/P_DONE 两文件存在；O:255–261 只核 S 的 None/Z/X，既不查 WAIT/P_DONE，也不核时间/身份/全组。 | FAIL：会在证据失败、观测错误或实际逾期时声称按时。 |
| 1 | 声明 O 已接管且 supervisor 被终止（O:47）。O:334–336 只见 S 终态即1，可能信号失败、目标已自行退出或组内有残留；矛盾分支也可走到1，而 O:48 又把 contradiction 列为2。 | FAIL：成功/失败、因果及矛盾分类不一致。 |
| 2 | 显式参数错、部分 Dp/保护带/PGID/残留分支返回2；但缺交叉项会通过，其他未知可能0；未捕获 config/IO/JSON/负 sleep/类型异常经 O:350–351 外抛通常以1退出。PGID mismatch 无 O-FINAL。 | FAIL：O error 并不保证2/终态记录/收束或移交；与 O:48/49 不一致。 |

以上为代码分支的静态推演，未运行 supervisor/fixture/信号验证。V2:71 的三个自测“通过”为 **UNKNOWN（未提供可复核原始 fixture、argv、pin、双流/退出/输出）**；即使这些窄格确实运行过，也未覆盖上述缺项/真 PA schema/超时/幸存组员/持久化错误分支，不能证明 G1–G5。

## 4. v2 §7 对 X116 的逐项回应核验

“文案已改”与“异议已闭合”分别判定；下表逐行对应 V2:78–88，没有用总评代替逐项。

| v2 行 / X116 项 | 判定 | 回应真实性及尚缺证据 |
| --- | --- | --- |
| V2:78 / X116:17–18 新 PID namespace | FAIL | 仍使用 --pid（V2:24），只改叙述时点；未获得 S360:128 禁止项的取代依据。uid_map 改实测是正确的小修，但不能救整体。 |
| V2:79 / X116:20 外层 wait | FAIL（文字纠错 PASS） | 确实改成 wait unshare；外层并行 wait/3秒检测/独立有界封存仍无接口/pin/ACK，不在 O 实现，见 F05.6。 |
| V2:80 / X116:19 session/group | FAIL | O 没有 setsid，launcher 没有该 start_new_session，H 被错写降权。未来登记不能代替现有准确机制，见 F05.2–5。 |
| V2:81 / X116:21、55 新程序来源 | FAIL（披露新程序 PASS） | 不再冒充 session_init.py/V6C74 是正确披露；但新控制脚本仍直接违背 S360:126/133/173/179 的已有能力/不得现场新写控制程序约束，待 Root 明确裁定。类比 S358 不产生授权；来源 pin 也尚无 CONTROL 现场登记。 |
| V2:82 / X116:27 Dp/fallback | FAIL（取消 fallback PASS） | fallback 确已删除；P_ARGV 不存在、缺项不拒、三方出现时序有误，见 F01/F02。声称“缺失即 UNKNOWN”与实现不符。 |
| V2:83 / X116:28–29 时延/保护带 | FAIL | 只给空闲统计和未满载实测的假定上界，无原件/pin；门仅局部公式，未含最早共同截止/全部成本；保护带可先于矛盾检查返回。不能称已可核保证，见 F03。 |
| V2:84 / X116:29 矛盾立即接管 | FAIL（局部 if 存在 PASS） | O:265 的分支存在，但事件格式错、Dp 前不查、保护带失败先返回；已知 Dp 而 S 活也未立即触发。见 F04。 |
| V2:85 / X116:35–38 范围/身份/后继/窗口/双扫 | FAIL | V2 已逐项写了承诺；程序没有 registry/停止接口/全身份/全组/双扫描，仍 now+term/kill 配置窗口。声称按公式/逐组落实不实，见 F06/F07。 |
| V2:86 / X116:42–44 原 P/R02/janitor | PASS（仅文字回应） | V2:55–58 的范围及不计功标记已真实改正；本调用 A/P/H 活责任/期限/ACK 仍 UNKNOWN、程序不监视，G4 不因此闭合。 |
| V2:87 / X116:48–51 路径/心跳/签署 | FAIL（路径/命名/映射文字 PASS） | 三处文案均有具体改正；但每秒全程/pin/raw/祖先准入/有界落盘未实现，签署接线未证。S360:79–91/163–169 继续适用，见 F09。 |
| V2:88 / X116:13、75 S359 缺件 | PASS | 项目 tasks/s359-result-full.md 已实际补齐，与现有普通名文件字节相同且全文读到；不代表 V2:5 所称 x116-result-full 也补齐。 |

X116 中没有因 §7 简写而自动消失的要求，另逐项核对如下：

| X116 原条目 | 判定 | v2/代码现状 |
| --- | --- | --- |
| X116:21、60 同活 H 签后 exec 入口；70 O 真实接口/keeper/权限/失效父 | FAIL | V2:29 保留正确原则，但 V2:25 自相矛盾，O 无启动前接线/keeper/真实身份门，H 身份错；F05。 |
| X116:28、50、70–71 O 本身独立有界 I/O、ACK、事件交付/读取/持久化上界 | FAIL | V2 仍无独立可执行外层接口/原始测量；O 同步 open/read/fsync 可能阻塞自己；F03/F09。 |
| X116:30 不以 H/A 的 D 循环充数 | PASS（有限） | O 确有自己的 monotonic 循环（O:174、252），未拿 H/A 循环冒充；但 Dclose/原生 Dp/有界读取仍 FAIL。 |
| X116:34/36 PGID 仅必要门、不能代替身份/全组；72 真实父 wait/双次扫描/全部 syscall | FAIL | V2:46/50 文字承认，O 仍原级别单 PGID 门；F06。 |
| X116:42 P 原件缺失不得 A/H 冒充；73 责任/期限另行确认 | PASS（原件边界）/UNKNOWN（具名责任） | V2 正确保留前者并明确后者未确认；O 却会不收 P 原件直接0，F04/F08。 |
| X116:49–51、74 raw/祖先/输出准入/完整签署字段 | FAIL | 同目录 raw 仅文案，程序没写；无 pin/完整落盘/外层；字段映射文字改正不等于签署接线完成，F09。 |
| X116:55/70/75 不得冒充既有程序、缺来源维持 UNKNOWN | PASS（披露）/FAIL（授权约束）/UNKNOWN（现场 pin/ACK） | 已披露新程序；未获 S360 例外；无可核现场依据；不能将承认“新”本身当作旧异议闭合。 |

## 5. 与 S357/S360 冲突、八件/launcher/PA 及依赖检查

| 检查项 | 判定 | 依据 |
| --- | --- | --- |
| 八件/launcher 的直接修改代码 | PASS（限静态范围） | O 的写操作目标是 cfg.evidence_dir 下的新 JSON，没有直接写八件/launcher/PA 源码，没有 import 接受程序；V2:7/72 也明确不改。不能据此保证任意错误配置的 evidence_dir 都安全，O 未绑定准确输出域。 |
| stdlib only | PASS | AST 全部 import 仅 O:52–56 五个标准库；无第三方库或新 Python 包依赖。 |
| 不产生新程序/控制机制依赖 | FAIL | V2:7 明确是新控制程序，新增 PID1/心跳外层消费/配置/所谓 registry stop；S360:126/133/173/179 明确禁止把现场新 monitor/控制脚本当既有能力。需 Root 对准确变更具名裁定及必要验证，而不是以“stdlib”替代该裁定。 |
| PA 原 schema/协议保持可直接消费 | FAIL | F01 的同名事件文件/P_ARGV 不存在；不改读取器就依赖未交付的 PA 提取/别名生产通道。不能通过修改 PA 或其原事件字节来配合。 |
| namespace/入口/身份 | FAIL | V2:17、24–29 与 S357:71、341、364–403、S360:126–133 冲突，且内部 fork launcher/保留 H 两说并存；F05。 |
| 更早截止/矛盾/全组接管/原父责任 | FAIL | F02–F08 对照 S360:117–157，各存在确定性实现缺口。 |
| 输出目录、原 P 签署载体 | PASS（规程） | V2:63/66 已改到 S360 目录与 R30 的 PA 原件映射；不造 supervisor freeze JSON。输出实现和接线仍 FAIL/UNKNOWN。 |
| chain/watchdog 各一次原 freeze/三独签+总签 | PASS（未明文更改） | V2:66 引回 S357 §12.3，R30:12/19、S360:185–223 继续有效；O 没有调用或改写这些工具。实际本调用输出/具名调用者/预算为 UNKNOWN，不能宣称已执行。 |
| S359 生产 root/current 规则 | PASS（无改写声明）/FAIL（前置门不足） | V2:3 仍保留待 Root 确认/启动阻断，O 不代签；但其预填未来 S PID/缺 startup ACK 的设计不能满足 S359:225–259 及 S360:128–131 的 child 前接线条件。 |
| 已接受源身份 | PASS（本次只读摘要范围） | 实读 PA 五件摘要与 S360:63–67 全同；W20/entry_wiring.py 与 W21/launch-runtime.py 摘要分别与 S359:37–38 全同。另对 PA 六件+W20两件及 launcher 建立只读摘要快照，未对它们作写操作。该检查不冒称完成正式发布/挂载 pin 链。 |

## 6. 交 Root 前仍须补齐的最小事项

| 门 | 本轮判定 | 必须补齐，不能用“启动日再测”代替设计/实现缺口 |
| --- | --- | --- |
| G1 | FAIL | 先解决既有能力/新程序/PID namespace 的准确治理冲突；修正 H 身份与会话来源，给出同活 H 入口、O 启动前存活/keeper/隔离/外层父监督的完整可执行接线和具名 pin/ACK。 |
| G2 | FAIL | 按 H 原 schema/seq/身份/pin 读事件，从实际 argv 核 Dp，区分尚未形成/已形成待后续核验/缺件错误；消除缺项放行；实现原 D/Dp/Dclose 最早边界、矛盾即动作、真实 wait/P_DONE 持续监督；以可核最坏成本/原始测量闭合预算，不虚构延时保证。 |
| G3 | FAIL | 真正接入全 registry 根及组成员/后代、全身份/隔离门、后继关闭或既有信号失败路径；触发时裁 TERM/KILL/余量，Z/X 与待回收分账；保留全组双扫/逐 PID/真实父原件及 syscall 事实。 |
| G4 | FAIL | 落实原 P 失效→精确终止→原 A 实际 wait/收养的观察/责任链及截止；A/H/外层失败救援需本调用具名依据，janitor 不计功；原 P 缺失仍失败，不能 O 返回0覆盖。 |
| G5 | FAIL | 实现祖先 no-follow/排他目录、完整写入/文件与父 fsync/稳定回读/完整 pin；按明确故障模型确认 raw/独立双流/有界 I/O 外层；全程心跳含接管、错误退出2及部分证据留存；下游 Bodhi 三独签/总签/attempt 封存/归档引用真实材料。 |

修订后应先补可独立复核的非启动测试原件，至少覆盖真 PA 序号文件、缺任一核验项、不同身份/复用 PID、Dp 未形成/WAIT 延迟或缺失、Dclose 先到、保护带不足、矛盾、S 已终态但组员幸存、Z/X、写入短写/失败/卡死、接管期间心跳和异常退出码。测试须遵守既有授权边界；本报告没有运行或授权正式调用，也没有要求重发既有 X61 总体授权。

**最终结论：v2 的部分文字纠错可保留，但“G1–G5 设计已闭合”证据不足且有确定性反例；本版程序不能据此用于启动，G1–G5 继续 MISSING/BLOCKED，不可提交为已闭合待确认件。**
