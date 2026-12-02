# S360 · X61 启动日执行包 R30 修正件

编写：星驰（S360）；日期：2026-11-28。性质：**DOCUMENT_ONLY / NOT_EXECUTED / NO_SIGNATURE_CREATED**。本文仅交付规程；没有启动、创建正式 child、消费 B、调用 wait、接管或签署任何件。

## 0. 依据、取代范围与 CONTROL 纳入

本修正依据用户指定的 **LevNote Root 于 2026-11-28 签发的 R30 原件**。原件文件名为 R30，正文标题和末段仍写“R29”；保持全部原字节，以指定路径、署名及 raw pin 标识，不改标题、不把草稿当签发件。项目根记为 `REPO=/home/hatch/workspace/projects/LevNote`。

| 对象及相对 REPO 的实际源路径 | bytes | raw SHA-256 |
| --- | ---: | --- |
| R30：`.localtools/bodhi-continuation/a7-candidate/x61-wait-interface-ruling-r30-20261128.md` | 5146 | `b5b704948e287ecab17830f7048a49020af64082975c43aec81ebb0943b4526d` |
| S357：`.localtools/bodhi-continuation/a7-candidate/x61-launch-execpack-20261128.md` | 61680 | `38941665695604ba2c7c1c63c1df1c6866771f12656336063b733331a0d89454` |
| rev1：`a7-candidate/x61-launch-control-runbook-20261128-rev1.md` | 42196 | `700a99b5b97e1e1a3745efc8f3b5f412f202fc8a42f9e652b2675a7953b20c20` |
| R29 草稿：`.localtools/bodhi-continuation/a7-candidate/x61-wait-interface-ruling-draft-r29-20261128.md` | 5353 | `d99ab38c63200b787ef6ffb6d83b74b10bb3f6e41134553b92e3b37a4aa7b914` |

本文实际路径为 **`REPO/a7-candidate/x61-launch-execpack-amendment-r30-20261128.md`**，不是证据根下的同名推定路径。R29 仅为比对背景，不授予效力。本文不重新签发或扩大 R30。

效力逐项如下：

1. **取代** S357 §12.1–12.3 中与 R30 冲突的 supervisor 规定：不再有 A/B 待选接口、不再要求 P exec freeze CLI、不产生 supervisor freeze `record.json`、不按 freeze schema 解释 PA 原件。S357 开篇、§2、§8 第18行、§15 中对 `WAIT-PARENT-INTERFACE`“待具名裁定”的引用，相应改为“按 R30 原文及本修正件核纳入和接管门”。接口选择已有 R30 依据，不能再要求重申 X61 总体授权。
2. **补充** 更早工具截止的启动前组外监督、接管、证据和失败封存规程（本文 §2）。R30 不自动证明这些现场能力已存在；缺项仍阻断 fresh current-control 和正式 child。
3. **不变**：chain/watchdog 按 rev1 §4.3；三份独签及 launch-after 总签按 S357 §12.3；原 D、共同 Dclose、合同校验、八件、launcher、身份/亲子关系、18行启动门、单 attempt、预算、全组收尾、B 全状态归档及四分差异均不变。R30 与本文冲突时依 R30；未修订部分继续依 S357/rev1 及既有授权。

`CONTROL=EPI/control`，沿 S357 §0/§2 的本调用路径，不是 `/run/.../control` 别名，CONTROL 本身不挂载。**纳入是未来控制方动作，本次未执行**：

| CONTROL 内拟排他新建的对象 | 内容/登记要求 |
| --- | --- |
| `governance/wait-interface-ruling-r30-20261128.md` | R30 原文逐字节 `copy_new`；记录原件绝对路径、完整原 pin 和副本完整 pin，核 bytes/hash 相等。 |
| `governance/x61-launch-execpack-amendment-r30-20261128.md` | 本文最终原字节 `copy_new`，同样分列源与副本 pin；本文自身 pin 由外部结果/登记件计算，不在本文自嵌。 |
| `governance/x61-r30-inputs.json` | 绑定上述两件源/副本、S357/rev1 原件 pin、R30 取代范围、本调用 CALL、登记者、UTC/CST/monotonic/boot、§2 各门确认件 pin；不得自含自身 pin。 |
| `wait-plan.json` | 明列 supervisor=`PA_NATIVE_PARENT_WAIT`、freeze 输出=`不适用（未调用）`；chain/watchdog 原 CLI/输出域/调用者；三个截止与监督接管计划及其确认件。 |

目录/叶采用 S357 §1 的逐祖先 no-follow、排他新建、fsync/回读规则；碰撞即停，不覆盖。pin 必须登记 `path,bytes,sha256,mode,uid,gid,mtime_ns,dev,ino` 九字段；源/副本不混用 inode，额外 canonical 摘要不能代替 raw pin。运行时 PA 工具仍另核“接受源→本调用物化→固定发布”的完整 pin 链，不用本文 hash 表代替。

在 fresh current-control 前，Bodhi 实读 R30 与本文原件/纳入副本及登记件，核 pin 和 §2 确认件；current-control 的治理/接管依据绑定这些已存在对象。运行后 supervisor 签件再次引用修订依据 pin。原合同/八件/seal/授权不回写、不添字段重封。未纳入 R30，或 §2 任一必需门未落实，仍为 **`BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD`**；本规程不是纳入完成证明。

## 1. supervisor 原件、验收和签署字段（取代冲突部分）

### 1.1 唯一正式原件与因果索引

正式原件为**本调用 `pa-topology` 中 H 持久化的 PA 事件原文**。运行视图路径 `/evidence/CALL/pa-topology/event-NNNNN.json`，物理路径 `EPI/pa-evidence/CALL/pa-topology/event-NNNNN.json`；两者按本调用 bind 记录核同一对象，不拿旧调用文件替换。`NNNNN` 来自 H 的真实事件序号，不预填编号。

| 按 H 序号递增绑定的事件 | 应核内容 |
| --- | --- |
| `CREATED(M)` | `event=PEER_EVENT` 中 `message.event=CREATED, message.role=M`；sender 是创建者 P，真实 M 身份、intent、原 D 和来源。 |
| `P_EXEC_WAIT` | P 的原 argv、`caller_pid`、`wait_deadline`、创建时 `target`；这是创建快照，不能当作 Z/X 观察。 |
| `WAIT_EXEC_ENTERED` | 同 PID exec 后 P 的 identity，以及此刻同一 M 的 `/proc` 原文和 `state=Z/X`。 |
| `WAIT` | 唯一匹配的 `message.receipt`；这是目标回收结果。 |
| `P_DONE` | P 的 `message.main_wait_complete=true`；单独存在不能证明目标已回收。 |

逐件登记原始绝对路径、H 外层 `seq`、`message.seq`、nonce、sender/目标身份、完整九字段 pin、落盘时刻和读回结果；保留外层 schema/字节。H 外层序号须递增，允许夹有其它事件；P exec 后新 Client 的内层 seq 可重新起算，不能把它误作 H 序号或据此改原件。只在索引/签件写角色映射，不另造 freeze JSON，不把提取的 receipt 冒充完整 H 原件。

同 boot、同 PID namespace 内核对：创建者 P、exec 前/后 P、`receipt.caller` 的 PID/starttime 一致；M→launcher→实际 supervisor 是同 PID/starttime；M、`requested_pid`、`waited_pid` 指向同一目标；`receipt.identity_before.ppid = receipt.caller.pid = P.pid`。记录各自 PPID/PGID/SID/UID/GID/groups 和 namespace；只同 PID 数字不足。终态 `/proc` 证据用 `WAIT_EXEC_ENTERED.target` 或 `receipt.identity_before`，不能用 `P_EXEC_WAIT.target` 的旧 state。

回收验收全部同时满足：`responsibility=P_ORIGINAL_CREATING_PARENT`、唯一匹配 WAIT、`type(raw_wait_status) is int`（拒绝 bool）、原生 `wait_good(receipt)=true`、`P_DONE.main_wait_complete=true`。`wait_good` 的四条件是 `status=WAITED`、`within_original_D=true`、`first_sample_within_original_D=true`、`first_after_wait.status=COMPLETE`。源码字段名中的 original_D 在 `exact_wait` 内指入参截止；PA CLI 随后将 receipt 的 `original_D` 写回 conf.D，并另列 `tool_deadline`。因此必须用工具截止复算 wait 和首次后置采样均严格早于该截止，另核原 D/共同 Dclose，不能只读字段名或布尔值。

### 1.2 接受工具定位

下表路径前缀 `PA_SRC=REPO/.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/corrections/FIX20-FORMAL-PA-02`。这是本次只读源码依据，运行时另登记 `/pa/` 实读 pin。

| PA_SRC 下文件 | bytes | raw SHA-256 | 本文使用的源码职责 |
| --- | ---: | --- | --- |
| `e6-external-parent.py` | 2810 | `eea684272fc7058f8cf86dbd8fa12d6f56c5d1d4e3f4c46160901654b876ec06` | `main:32–50` 观察 Z/X 后计算截止并同 PID exec PA wait。 |
| `external_wait_record.py` | 1949 | `514d8a6a21944cdc071f45a740591f84059dbadd0ef1521fbebabec98c67a22c` | `main:25–44` 校身份、发事件、exact_wait、P_DONE。 |
| `pa_common.py` | 24891 | `dc07a1b17769b5960b1b55e8e21a7f2b2e8d51068253b9d07d1bf63780bed537` | `exact_wait:503`、`wait_good:545` 和首次采样；原生 pin/持久化接口。 |
| `e6-external-adopter.py` | 30011 | `81084bf1472ffed71acd28eb0caea82701fa8f6bba44447ae98a823006d5874c` | P 死亡被 A 实际 wait 后确认 M 转移；不按 P 的 wait_deadline 自动超时接管。 |
| `e6-host-controller.py` | 20145 | `533c30067642f9f83cfb91acd307016a2ba29c09fc1177874f4ddde1bc078f8f` | H 排他持久化 `event-%05d.json`；自身主循环用原 D；janitor 明确不计成功。 |

PA CLI 只有 `--config --pid --starttime --wait-deadline --require-parent`；supervisor **不执行** freeze CLI，不为它追加 `--role/--output/--boot-id/--wait-timeout`。不改八件或借新程序插入 P。

### 1.3 `CONTROL/wait/supervisor-signed.json` 映射

仅由 Bodhi 在运行后按 S357 §12.3 排他新建；本节是字段规程，不是签件。

| 字段/字段组 | 取值规则 |
| --- | --- |
| `role` | `supervisor`。 |
| 原件类型 | `PA_NATIVE_PARENT_WAIT`，明确字段名（如 `original_type`）由控制方登记；不谎称 PA 原件自带该字段。 |
| 修订依据 pin | R30 原文、本修正件及 CONTROL 纳入登记件；源/副本分列。 |
| H 原件路径及逐件 pin | §1.1 五类事件各自 H seq、原路径、完整 pin，缺少哪件逐项说明。 |
| PA 工具 pin | 本调用 P、PA wait、pa_common、H/A、解释器及配置的实读 pin，与接受/物化/发布链核对。 |
| 身份 | P、M/实际 supervisor、caller、requested/waited PID 的 boot/starttime/namespace、PPID/PGID/SID、有效权限及核验。 |
| 时间 | 原 D 与来源 pin、P 工具截止 Dp 及 P_EXEC_WAIT 原件、共同 Dclose 及形成依据、wait/首次采样、观察/接管/签署 UTC/CST/mono。 |
| freeze 输出 | **`不适用（未调用）`**，不是 MISSING；不登记一个虚构的 supervisor freeze 输出路径。 |
| `status` | 原样取 PA `receipt.status`；receipt 真缺失则 MISSING/UNKNOWN 并说明，不能填 WAITED。 |
| `terminal_status` | 只从整数 `raw_wait_status` 经 WIFEXITED/WIFSIGNALED 判 `EXITED`/`SIGNAL`；无合法终态原始值则 UNKNOWN。 |
| `wait_status` | 取经原始状态复核的 `receipt.exit`，正常退出为退出码，信号终止为负信号号；冲突保留原值并记核验失败，不修原件。 |
| `signal` | 原样取 `receipt.signal`，并与 WTERMSIG 核对；正常退出应为 null。 |
| `wait_error` | 对应原生 `receipt.error`（如有），无字段明确“原件未提供”，不能凭 P_DONE 编造错误或清除原错。 |
| 工具退出/双流及归属 | 独立记录。P 同 PID exec PA 工具的实际退出可引用 A 对 P 的 `A_EXACT_WAIT`（`A_ORIGINAL_PARENT_OF_P`）；不从 P_DONE 推定 exit0。`roles.stdout.raw/roles.stderr.raw` 为共享流，登记完整 pin、可证的区段归属；不能证明某段属于 P 就标归属 UNKNOWN，不造独立工具流。H 的外层双流另列。 |
| 状态/限制/签署绑定 | 本调用实读的 current-control pin、launch pin、CALL、签署人 Bodhi、boot/UTC/CST/mono、身份、限制、全部缺项/接管/失败。 |

以下代码块只表达签署时的原始 wait 状态复核规则，不是新增接管工具，也不在本次执行；`receipt` 是已经读取的原件：

```python
import os

raw = receipt.get('raw_wait_status')
terminal_status = 'UNKNOWN'
if type(raw) is int and os.WIFEXITED(raw):
    terminal_status = 'EXITED'
elif type(raw) is int and os.WIFSIGNALED(raw):
    terminal_status = 'SIGNAL'
if terminal_status != 'UNKNOWN':
    assert receipt['exit'] == os.waitstatus_to_exitcode(raw)
    assert receipt['signal'] == (os.WTERMSIG(raw) if os.WIFSIGNALED(raw) else None)
# 冲突进入失败签署；status/wait_status/signal 仍须保留 PA 原值及冲突说明。
```

真实非零退出或信号可以证明回收，**不能证明 supervisor 成功**。工具 exit0 不等于目标 exit0。P 原父结果、A 接管结果和 harness 救援必须分别记账，不能互换责任类型。

## 2. 更早截止的组外监督与接管（补充启动前硬门）

### 2.1 三个截止、源码实际时序

- **D**：本调用原始绝对单调截止，继承 origin/deadline/合同；不续期。
- **Dp**：P 观察到同一 M 为 Z/X 的那个控制点计算的 `min(D, time.monotonic()+30秒)`，以 H 持久化的 `P_EXEC_WAIT.message.wait_deadline`、argv 和 WAIT.receipt.tool_deadline 互核。不是 M 创建时间加30秒，不是启动即有的固定30秒杀进程预算。
- **Dclose**：S357 原共同截止；异常时 `min(D, ta+300秒)`，ta 为首次异常原点；正常结束沿原已登记有界收尾截止。不能在 P exec、supervisor 死亡、移交或签署时重新开窗。工具/接管按各自更早边界执行。

P 在看到 Z/X **之后**才发 P_EXEC_WAIT，因此正常因果上到 Dp 时 M 应早已终态。若持有 Dp 却发现“同一 supervisor 仍在运行”，这是终态/身份/观测矛盾，立即失败关闭并接管，不能据此重新给 P 30秒。未出现 P_EXEC_WAIT 时 **Dp=尚未形成**，不得伪造它；此时仍从正式入口前持续监督原 D、阶段/共同截止、P 心跳和 M 终态。

P 原码只将 Dp 传给 exact_wait；它之前/之后的协议 ACK、持久化和部分 I/O 仍可能沿 D 或阻塞。因此不能以 wait_good 或 P 自带 timeout 代替组外监督。H/A 源码也没有把 Dp 自动设为自身超时的生产接口；H `janitor` 的“当前时刻+2秒”明确为 **JANITOR_ONLY / credited=false**，不是满足 Dp/Dclose 的控制能力。

### 2.2 谁、何处、何时接线

以下 **O** 是 S357 §8 第18行要求的**控制方已有、具名的存活组外监督者/namespace keeper 能力**，不是新写的 daemon、脚本或第九件。O 不得是正在 exec 的 H、A、P、M、chain 或其受清理组成员。本修正不声称当前已有满足条件的 O；其真实接口和身份须按 §2.5 具名确认。

1. **在 fresh current-control 与任何正式 A/P/M child 前**，登记 O 的具名负责人、已存在控制会话/接口、工具/解释器 pin、完整 argv/env/cwd、root 有效 UID/GID/groups/capabilities、boot、PID/starttime/PPID/PGID/SID。O 留在该调用 **与 H 相同的 private mount namespace、同 user/PID namespace 和映射**，读同一 `/proc`、相同 CLOCK_MONOTONIC；不新建 PID namespace、不靠宿主 PID 数字猜内层 PID。保存 `/proc/O/ns/{mnt,pid,user}` 和 H 对应链接、maps、mountinfo 及 procfs 映射。O 的 session/group 必须与 H/A/P/M/chain/全部清理目标隔离；root 名称本身不证明信号权限。
2. O 在 H 唯一 exec 之前 ACK：已接收 CALL、原 D/来源 pin、R30/本文 pin、pa-topology 双路径、SUP/registry 全扫描根、共同 Dclose 形成规则、namespace 与输出权限、每项真实父/接管责任、信号/写入有界能力。预先保存 O 的 ACK 及控制方复核 pin；不能事后补一个“已接管=true”。O 自身的持久化/I/O 也须有独立的已有外层有界控制，不能由一个可能挂死的写者监督自己。
3. 正式入口开始即监视 H 的新事件和 M/P `/proc`。先按 H `CREATED(P)`、`CREATED(M)` 绑定真实对象，再持续更新 P/M 状态、registry 全集合、已知共同截止和余量。看到 P_EXEC_WAIT 立即按原序号/pin 接收 Dp，记录“事件发出→H落盘→O实读→ACK”的实测延迟。读取半件、序号缺失、事件不可读/迟到或心跳异常均失败关闭；不得等到 Dclose 才查 Dp。
4. O 使用其**已有**单调时钟定时/有界读取机制，观测下一时点不得晚于当前最早截止 `min(D,Dclose,Dp若已形成)`。在启动前登记实际最大调度延迟、读/信号/回收/持久化耗时上界及其依据，留足 KILL/wait/落盘余量；每次阻塞/休眠均裁到剩余。rev1 的“间隔≤30秒”不能证明可监管一个至多30秒的 Dp；没有更细且可核的实际接口/时延保证即阻断。事件交付或可用余量不足已登记安全余量时提前进入失败收束，不等时间耗尽。

O 只能用控制方**已具备且已确认的** `/proc` 身份读取、单调定时、身份核验后信号、既有排他证据持久化/双流控制接口，以及接受 PA 的 A subreaper/真实父回收能力。本文不引入 shell 后台轮询器、新 monitor、ptrace、注入、LD_PRELOAD、新 subreaper、改变八件/launcher 或新的控制通道。若已有控制接口不能完成某一步，按 §2.5 记录缺项，不以本段描述冒充实现。

### 2.3 截止分支与准确接管动作

O 每次观察先取同 boot 的单调时刻，再用 `/proc/stat` 原文（最后右括号后解析）、status、namespace 复核 boot/PID/starttime/PPID/PGID/SID；保全该次原始观察。全组集合覆盖 registry 全根及实际成员/后代，含登记中、raw/after/receiver/publisher/watchdog/独立 owner，不只三个主角色。

| 可核条件 | 当场处置 |
| --- | --- |
| Dp 尚未形成，M 尚活 | 持续原 D/阶段/共同截止监督；到其更早边界仍未终态则失败接管，不虚构 Dp。 |
| Dp 已形成，M 是同一身份 Z/X | 核原 P 的唯一 WAIT 所记 wait 和首次 COMPLETE 采样严格早于 `min(Dp,Dclose,D)`；继续有界监督 P 的事件/落盘，收齐 P_DONE。原生 Dp 的及时性依据是 wait/首次采样时刻，不能用 H 落盘时刻替换；事件/P_DONE 持久化仍受已登记外层截止监督。Z/X 只是终态，不能当已回收；P_DONE 也不能单独顶替 WAIT。 |
| 到 Dp 而 supervisor 未终态，或更早已有身份/终态矛盾 | **立即停止后继、固定首错 ta 和已有更早边界、保存 `NATIVE_DEADLINE_MISSED`/矛盾原件，进入下述接管步骤**；不得等共同 Dclose 才处理。目标身份不符则不能向复用 PID/组盲发信号。 |
| M 已终态，但到 Dp 缺 WAIT/首次采样、或 P 卡死/失联 | 原 P 责任失败/UNKNOWN，立即接管；即使随后在 Dclose 前补得原 WAIT，也保留其实际时间并核是否真的早于 Dp，不能把迟到结果改成按时。 |
| Dclose 或 D 比 Dp 更早到达 | 外层按更早截止失败收束；不改传给 PA 的 Dp，不等待它用完30秒。 |

**接管步骤（未来执行，按顺序逐项记录，不是新 CLI）：**

1. O 用已 ACK 的控制接口关闭后继放行；若没有可用的原控制停止入口，按下列信号收束仍活的受管执行进程，不能只写一个未被消费的文件声称停止。登记接管触发、目标和全集合快照、D/Dp/Dclose、余量、O身份、原件 pin；沿 S357 的首错/封存规则，后继阶段全部 NOT_STARTED。
2. 对身份/组归属均明确的**活动** supervisor、chain、watchdog 及其它注册活动组逐组发送 TERM，记录信号号、调用者、目标身份、系统调用实际结果/errno/时刻。O/H/A/P 的独立控制组不混在目标组内。Z/X 不发 TERM；未知或冲突身份记 UNKNOWN 并停止对该身份的破坏动作，不把它从残留表删除。
3. 信号前后复核成员；TERM 宽限不超过 `min(30秒, min(D,Dclose)-now-已登记KILL/wait/落盘余量)`，无宽限余量则对已核仍活目标直接 KILL（不可用负宽限开新窗）。宽限后再核身份，对仍活目标逐组 KILL，保存系统调用结果与组成员终态/残留。即使 Dclose 尚有时间，Dp 已错过这一事实不撤销。到 D/Dclose 后只能登记逾期及救援，不能再开按时 TERM/wait 窗口。
4. **P 保有真实父权且仍可完成时**，O 不抢先 wait M，不对 M 调另一个 `--require-parent` CLI。P 的实际 WAIT 原件照收，早于/晚于 Dp 分账。**P 本身卡死/失联导致无法完成时**，在本 attempt 已失败、先保存可得原件后，O 身份复核 P 并以相同 TERM→必要KILL 规则终止该 P；只终止精确 P/其已核组，不误杀 A/H。记录 P 原父责任 `FAILED_NOT_REWRITTEN`。
5. P 终止后的 wait 只能走**原接受 A**：收 H 持久化的 `A_EXACT_WAIT(target_role=P, responsibility=A_ORIGINAL_PARENT_OF_P)`；M 未被 P 回收时，核真实 PPID 转为 A，并收 `M_RESPONSIBILITY_TRANSFER` 与 `A_EXACT_WAIT(target_role=M, responsibility=A_ACTUAL_ADOPTED_PARENT)`。A 只有 P 实际死亡且已被 wait 后才接管 M；O 不能自行“认领”子关系。A 可能因已发送 WAIT、实际已回收但落盘缺失等情况无法产出转移事件，届时保留缺项，不制造可满足路径。A 的接管不补齐 R30 要求的原 P 证据，三份独签/总签仍记本轮失败。
6. A 也失效时，O 只能按已具名确认的现有 H 真实收养/救援责任安排保全和清理；H 源码 janitor 的所有材料单列 `JANITOR_ONLY/credited=false`。O 是非父就只记 UNKNOWN_NOT_CHILD，不能用 root 权限伪造 wait。没有存活真实父/已接受收养者或本截止内能力不足，直接记接管未完成/回收 UNKNOWN，并执行 §2.4 封存，不能现场补新 subreaper 或替代程序。
7. 对每组收原始信号、真实父 wait、首次后置采样、最终双次成员扫描（含 Z/X、错误、冲突和未登记后代）、全部 worker 输出索引。单独登记接管开始/动作完成/证据持久化时间与各原截止比较；“signal 调用成功”“主 PID 消失”“空列表”都不等于全组回收成功。

这里 `min(D,Dclose)` 是**失败后尚可用的共同善后上限**，不是延长 Dp。Dp 到期触发的救援无论结果如何，都不能追认为 P 原父责任按时成功。O 计划若要求到 Dp 才动作但当时 D/Dclose 已无回收余量，启动前就不合格，须在更早安全边界失败收束；不能把无时间的步骤写成必然可完成。

### 2.4 接管证据、签署与失败封存

O 通过既有排他证据接口新建 `CONTROL/wait/takeover/` 下的观察/动作/结果原件，沿 S357 不覆盖规则；控制方须事前确认该输出域与 raw 备用通道可用。O 只记录事实，不冒签 Bodhi。材料至少包括：

- O ACK/能力确认 pin、每次观察原文及 UTC/CST/mono、namespace/boot/身份、D/Dp/Dclose 和事件交付延迟。
- 首错/触发、实际控制停止结果、逐组 TERM/KILL 的调用身份/errno/时刻、前后成员、P→A 实际转移及真实 wait 原件；原 P、A、H 救援分账。
- 每项输出/原件原路径、写入结果/缺项/副本 pin、实际双流与归属、信号后仍存活/未知对象、每项截止是否满足、无法证明边界。

Bodhi 在 §1.3 的 supervisor 独签中绑定接管原件 pin 并记真实失败/UNKNOWN；另外两份各签各的实际观察，最后 `CONTROL/launch-after.json` 绑定三签、全组收尾和归档索引。接管失败、逾期、必需真实父原件缺失或身份冲突时照实签失败，写 S357 §14 的 `CONTROL/attempt-sealed.json`，保全全 B after 和四分差异；未启动则 BLOCKED/NOT_STARTED，不冒称产品运行失败。

不得补跑 wait、重启 supervisor、替换 PID、延原 D/Dp/Dclose、拼旧 PASS、反填 current-control。主控/namespace/boot 丢失后首次可核盘，只另立具名事后观察，记旧新 boot、最后可见时刻与未收回项；H 救援或新 boot 的空表不能消除原失败。仍活/未知消费者存在时保留 namespace/相关挂载和槽责任，只有按 S357 确认完成或明确记录未完成并具名移交后才处理资源，不因“封存”销毁证据或丢弃活组。

### 2.5 启动前仍须具名确认的缺项（当前均未闭合）

本次只能从源码确认 PA 的原父/收养链，**不能从 S357 的责任描述或 R30 签发推出 O 已具备以下能力**。下表每项须由控制方具名确认、Bodhi 复核并绑定原件 pin；涉及超出原已接受能力的实现或责任变更交 Root 裁定，不能在本任务现场实现。没有确认则保持阻断。

| 门 | 必须补齐的具名确认/可核材料 | 当前状态 |
| --- | --- | --- |
| G1 · 存活身份与 namespace | O 的具体既有接口/进程和负责人；与 H 同 mnt/pid/user、不同受管组的实测；root 信号权限、namespace keeper 生命周期及 O 失效后的已有控制责任。 | **MISSING / BLOCKED**，没有本调用身份/ACK。 |
| G2 · 更早截止监视 | 已有控制能力如何有界读事件/proc、单调定时、在 P_EXEC_WAIT 后接收 Dp 并监视终态；最坏调度/交付/读写时延、实际安全余量和证据。不能引用 H/A 仅按 D 的循环充数。 | **MISSING / BLOCKED**，未见可核的 Dp 监督接口/时延保证。 |
| G3 · 组外信号及后继关闭 | 既有停止接口和逐组 TERM/KILL 操作的真实调用入口、身份核验/全 registry 扫描范围、信号能力与有界执行确认；不得新写控制程序。 | **MISSING / BLOCKED**，规则不等于现场接线。 |
| G4 · 实际父回收责任 | P失效时原 A 的存活/ACK、收养与 wait 责任；A失效时已有 H/外层救援边界；Dp较早、D/Dclose逼近或证据已丢时的可执行失败路径。承认 A/H 不能替代 P 原件。 | **MISSING / BLOCKED**，只有已读 PA 源码，无本调用责任确认。 |
| G5 · 输出有界与签署 | O/工具/raw/接管输出父准入、排他持久化和独立 I/O 监督现有能力；各自截止/余量；Bodhi 对缺项/接管失败签署封存与 CONTROL 纳入的确认。 | **MISSING / BLOCKED**，未执行任何现场能力核验或签署。 |

“启动前必须落实”在本文中的判据为 **G1–G5 全部有真实、具名、可核依据且本调用仍有效**，不是只读完本规程即通过。当前交付仅闭合修正文案；不宣称运行启动门已闭合，也不请求重发既有 X61 总体授权。

## 3. chain/watchdog 与三份独签加总签（逐项确认不变）

准确来源为 **rev1 §4.3** 和 **S357 §12.3**（签署不是 §12.2）。逐项确认：

| 项 | 保持原规程 |
| --- | --- |
| chain 工具/角色 | `/valwork8-ns/freeze/external_wait_record.py`，`--role chain`。 |
| watchdog 工具/角色 | 同一冻结工具，`--role watchdog`。 |
| 工具字节 | 本次读到冻结样本为 5643 bytes / SHA-256 `097cb8dd0ebb45a1a28ed369a2c2620a90975063e6d657cdfe26b506b0a4c4d5`；执行仍核本调用 freeze 完整 pin 和解释器。 |
| 调用者/身份 | 登记的组外调用者，各用本轮真实 PID/starttime/boot；逐件完整 argv/env/cwd、caller/target 身份、时刻、工具 exit/双流/写入/回读 pin。 |
| 输出 | 各自独立、全新、排他 `--output`；两个路径不得相同，不给低权 writer CONTROL 全树权限。 |
| parent 参数 | 两者都**不加 `--require-parent`**；不以 PA 的其它 wait 替代。 |
| 次数和预算 | 各调用一次，各次紧邻调用计算 `min(5秒, 共同剩余时间)`，共同剩余不越原 D/Dclose；argv 是数值，不是 min 表达式。不因第二次较晚而重开预算，输出 I/O 同样受外层有界监督。 |
| 真实非子结果 | UNKNOWN_NOT_CHILD / UNKNOWN_PROCESS_GONE_OR_UNREADABLE 等照实签，不拼 WAITED；不证明实际回收或零残留。 |
| 未创建的角色 | `NOT_STARTED` 加原因，不拿其它 PID 填；已有角色但输出缺失记 MISSING/UNKNOWN 和真实错误。无剩余时间则记未调用/逾期，不能超时后硬跑。 |
| 实际父/全组收尾 | chain/watchdog 实际父 wait、全部 worker TERM/KILL/终态/残留另证，三份外部观察不替代。 |

以下是 rev1 §4.3 的两次原 CLI 形态，用本轮已登记变量代替占位；仅为规程，不在本次调用。调用前由已有控制接口核变量、数值预算、输出准入；每块独立执行并记录，前一步失败仍按失败封存保留事实，不连跑掩盖错误。

```bash
"$X61_PY" -B /valwork8-ns/freeze/external_wait_record.py \
  --pid "$CHAIN_PID" --starttime "$CHAIN_STARTTIME" \
  --boot-id "$BOOT_ID" --role chain --wait-timeout "$CHAIN_WAIT_SECONDS" \
  --output "$CHAIN_WAIT_NEW_PATH"
```

```bash
"$X61_PY" -B /valwork8-ns/freeze/external_wait_record.py \
  --pid "$WATCHDOG_PID" --starttime "$WATCHDOG_STARTTIME" \
  --boot-id "$BOOT_ID" --role watchdog --wait-timeout "$WATCHDOG_WAIT_SECONDS" \
  --output "$WATCHDOG_WAIT_NEW_PATH"
```

独立签署和归档逐项不变：

1. Bodhi 排他新建 `CONTROL/wait/supervisor-signed.json`，依 R30 §12.3/本文 §1.3 引本调用 PA 原件及工具 pin。
2. Bodhi 排他新建 `CONTROL/wait/chain-signed.json`，只引本角色自己的 freeze 原输出及工具 pin。
3. Bodhi 排他新建 `CONTROL/wait/watchdog-signed.json`，只引本角色自己的 freeze 原输出及工具 pin。
4. 三份均绑定**本调用实读** current-control 与 launch pin、CALL、身份、时间、原 D/Dclose、状态、限制、签署人及缺项，之后才排他签 `CONTROL/launch-after.json`，绑定三份签件 pin、全组收尾和归档索引。仍是三份独签加一份总签，不合成一张、不反填启动前件、不代替 Root 最终验收。

## 4. 静态交验清单与本轮边界

以下核验只针对文档是否写全、围栏及语法是否正确；不是启动门 PASS、运行测试或签署结果。

| 编号 | 静态核验项 |
| --- | --- |
| C01 | R30 实际路径/raw pin、Root/日期、正文仍称 R29 的原文保留及草稿无效力。 |
| C02 | S357/rev1 实际路径与 raw pin、本文根路径例外。 |
| C03 | §12.1–12.3 supervisor 冲突取代、相关旧待裁定引用更正、未修订部分不变。 |
| C04 | H 五事件按 seq/逐件 pin、完整原 schema/双路径、无虚构 freeze JSON。 |
| C05 | P exec 前后/caller、M/supervisor/requested/waited 同一身份和 PPID。 |
| C06 | Z/X 取 WAIT_EXEC_ENTERED/identity_before，禁用创建快照。 |
| C07 | P_ORIGINAL_CREATING_PARENT、唯一 WAIT、整数 raw、wait_good、P_DONE。 |
| C08 | 原 D/工具 Dp/共同 Dclose 独立核验，严格时间比较和首次 COMPLETE 采样。 |
| C09 | role/type、修订依据、五事件/PA pin、身份/时间、freeze 不适用映射。 |
| C10 | status/terminal_status/wait_status/signal/wait_error 的原值/解码规则。 |
| C11 | 工具 exit/共享双流归属独立，不从 P_DONE 推定；非零回收不算成功。 |
| C12 | P 在 Z/X 后才生成 Dp；无事件时 Dp 尚未形成，矛盾即失败。 |
| C13 | O 启动前接线、准确 namespace/身份/隔离、已有接口与 ACK。 |
| C14 | Dp 交付/定时/余量、阻塞 I/O 的独立有界监督，非30秒粗轮询。 |
| C15 | 截止未终态立即接管、停后继、逐组 TERM/KILL/身份/errno/时间。 |
| C16 | P 失败→A 实际 wait/收养、H janitor 单列，禁止伪造父权。 |
| C17 | 接管原件/签署/失败封存、旧 D、不补跑、不反填、事后观察分账。 |
| C18 | G1–G5 均明确未闭合，不用规程充实现，不新增程序/改八件。 |
| C19 | chain/watchdog 原 freeze CLI、role、独立 output、无 require-parent。 |
| C20 | 两次各一次、各 min(5秒,共同剩余)、UNKNOWN/NOT_STARTED/父wait另证。 |
| C21 | 三独签准确路径及 launch-after 次序和 pin/全组/索引绑定不变。 |
| C22 | CONTROL 两件副本、源/副本完整 pin、纳入登记与启动前实读门。 |
| C23 | 无运行/签署/启动动作，S357 18行及其余预算/封印/归档不改。 |
| C24 | 全部 fenced Python 仅 AST 语法解析、Bash 仅 bash -n；围栏配对，引用源摘要复核。 |

交付状态：**规程修正完成；G1–G5 为启动前仍须具名确认的缺项，运行状态仍 BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD。** 静态核验实测及本文 bytes/raw SHA-256 由 `REPO/tasks/s360-result.md` 独立登记；本文不自含自身 pin，也不以任何模板冒充已签件。
