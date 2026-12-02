# X119 · X61 live-v1 独立复审

复审人：星驰（X119）。日期：2026-11-28。

**整体 FAIL：live-v1 目前不能作为“独立复审通过、设计与能力已成立”的版本报 Root（R33）确认。须先修实现及证明，再更新版本归档并独立复审。G1–G5 仍为 `MISSING/BLOCKED`，运行状态仍为 `BLOCKED_BEFORE_CURRENT_CONTROL_AND_CHILD`。** 可以把本报告作为缺陷材料交 Root，但不能据此申请能力通过或启动正式轮。

本次仅阅读文件、核 SHA/metadata、解析归档 JSON、在内存中重建旧源码并核 hash、复算已有测量。没有执行或导入候选程序，没有 self-test、启动、unshare、信号、wait 或正式轮。按用户最后明确指定的交付路径，唯一写入是本报告；被审包、S362、历史证据均未改动。

## 范围与引用约定

下文 `L/` = `.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/live-v1-20261128/`，`V/` 为其父目录，`E/` = `L/evidence/`。代码行号指本次盘上版本；单行 JSON 引用 `:1`。旧 outer 行号与当前版在新增段落后相差 30 行。

已读 R32、R31 Q2–Q4、v3 设计/能力清单/F01–F10、A/B 源码及 pins/argv、对象脚本、测量脚本、S362，以及证据索引、自测摘要、各代对象结果与关键原始流。`tasks/x118-result-full.md` 当前不存在；实际核读完整的 `tasks/x118-result.md`，12,776 bytes / SHA-256 `a1b7599ed3d606e37759b86d043f8e6bf6c0a5b75055ca5a850a6f557c52863b`，与治理副本一致。没有把不存在的 full 文件声明为已读。S362:15 所列该 SHA 少了末尾 `b`，属报告缺陷。

判据为 R32 Q1 的版本边界、正式轮前非正式对象能力证明及其第 3 条现场准入；R31 Q2–Q4 保持有效。v3 离线通过不能替新写 B 的在线实现背书。

证据目录中的 641 件 `.json` 均可解析。历史失败也有保留：`E/object-normal/` 的 registry/proc 缺件异常、`object-normal-run2/3` 的接管结果，以及 `object-normal-run4/outer/o.stderr` 的 `ORIGINAL_PIN_MISMATCH:event-00005.json`；它们不属于 S362 最终三轮正常成功样本，也不自动证明当前版重复发生相同错误。原 `nonformal-measurements.json` 引 normal 5–8/takeover 4–6，final/final2 引 normal 11–13/takeover 8–10，final3 引更新六轮，不能混作同一冻结版本的样本集合。

## 0. 优先事项：pin 漂移、两版差异和实测归属

### 0.1 当前字节复核

| 对象 | 实读 bytes / SHA-256 | 裁定 |
|---|---|---|
| A `x61_v3_session_live.py` | 50,800 / `4826c00025d16b220e12b2e5838b69c48e3c02fa4ecf671ffdf30c523f7ad056` | **PASS**，与 A pin/S362 相符 |
| B1 `x61_live_runtime.py` | 24,053 / `b5aa1aee2c9f3d4419776e62a214fe336ad4a54aee527114adcc2618e9d68c64` | **PASS**，与 B pin/S362 相符 |
| B2 `x61_independent_outer.py` | 12,953 / `e3e8bd2fdbd98cc863cc2b312dd6222f10c4ad9461d30e2cbd2a87869662de67` | **FAIL**，B pin/S362 仍登记旧版 |
| `measure_nonformal.py` | 6,115 / `a6680608739a77345e9fb494c9c572057508e2da56abcec54db42270e619e188` | **FAIL**，B pin 仍登记旧版 |
| `nonformal_object.py` | 12,873 / `70936cacfc941741af490d48741cf5a52600f8e2a8fd3ceba381dabc241a0518` | **PASS**，与 B pin/S362 相符 |

A/B1 的九字段 pin 也一致，解释器 `/usr/bin/python3.12` 的 bytes/SHA 与登记一致。核对 A pin、B pin、证据索引、final2/final3 及十二个对应对象结果中共 212 个九字段记录：204 项当前一致；8 项差异均是 B pin 的 outer/measurement 和六个旧 run 指向原路径的旧 outer bytes/SHA/mtime。旧 run 的历史源 pin 不应改成当前文件 pin；应保存其所指旧源件。

### 0.2 outer 两版差异：已准确定位

**PASS（差异可确定）；FAIL（冻结版本与证明归档不一致）。** 本次从当前文本仅移除 `L/x61_independent_outer.py:90` 起的 `_ns_pid()`、`descendants()`，以及 `read_registry()` 中 `:130` 的 `descendants` 字段，在内存中得到 **11,823 bytes / SHA-256 `5704fd031b46520e972f760639e177bf1d382cc8d2acac5fa063f9ae87d03bfe`**，与旧 pin 精确相等。因此差异不是猜测：新增 1,130 bytes，用 `/proc` 枚举后代并把列表放进扫描结果。

新增逻辑没有把这些后代纳入 `signal_registry()` 的信号目标，也没有新增全组完成判据、stop ACK、截止控制或父 wait。`signal_registry():201` 仍仅遍历 `root["members"]`。这是影响 F06 扫描面和扫描耗时的行为变更，不能当成注释/归档修正。

旧 pin 的 mtime 为 12:13:30.766613 UTC；B pins 写于 12:21:10；盘上 outer mtime 为 **12:25:34.318607 UTC**。旧 `__pycache__/x61_independent_outer.cpython-312.pyc` 的 header 仍记录 11,823 bytes/旧 mtime，代码对象也没有两个新增函数；只读解析此缓存作为旁证，没有执行缓存。

### 0.3 哪一轮跑哪一版：不再是无法归属

**PASS（现有证据足以作归档层面的版本归属）。** final2 本身确实没有 outer SHA；但 `nonformal_object.py:201,238` 在每轮 `object-result.json` 中另记了 `outer_program` 完整九字段 pin。不能只看聚合 JSON 后判 UNKNOWN。

| 实测 | 各轮 `object-result.json:1` 的 outer pin | 原始流旁证 |
|---|---|---|
| normal 11–13；takeover 8–10，S362/final2 所引 | 11,823 / `5704fd03…03bfe` | takeover 的 `outer-000008.json:1` 两扫没有 `descendants` 字段；对象结果时间 12:16:01–12:16:21 UTC，早于新增改动 |
| normal 14–16；takeover 11–13，现存 final3 所引 | 12,953 / `e3e8bd2f…de67` | takeover 的 `outer-000008.json:1` 两扫含 `descendants:[]`；对象结果时间 12:27:54–12:28:15 UTC，晚于新增改动 |

两组 O runtime pin 均为当前 `b5aa1aee…68c64`。stdout/stderr 多为空，只能辅助确认退出记录，不能单凭空流辨别版本。后置 source pin 不是执行开始时的不可变加载证明，但完整源 pin、mtime、实测时间和版本特有输出结构彼此一致，已足以消除此次“究竟用了哪一版”的疑问。

**性质裁定：**旧 run 的真实进程/信号事实不因漂移作废；S362 引用的旧测量不能直接证明新增后代扫描版的时延和能力。目录中已有新版三轮实测，说明并非“新版完全没测”；但 `B-live-pins.json`、README、`B-argv-owner.json`、S362、`evidence-index.json` 仍围绕旧版/final2，必须保留旧件、另冻结新版本并一致索引。即使把归档补齐，后文实质缺陷仍在。

### 0.4 measurement 漂移

**PASS（差异定位）；FAIL（当前来源 pin 过时）。** 当前文本作以下四处逆替换，在内存中恰得 **6,112 bytes / `bf2d85dca70f5b6cc61c2384adc5cae495a39d1a407006a240238f72d9acc9fe`**：

- normal 输入 run `(14,15,16)` → `(11,12,13)`，`:25`。
- takeover 输入 run `(11,12,13)` → `(8,9,10)`，`:36`。
- protection-band source 文案 `11-13` → `8-10`，`:77`。
- 输出名 `final3.json` → `final2.json`，`:84`。

统计公式未变；净增 3 bytes。盘上 mtime 12:27:30.455606 UTC，旧 pin mtime 12:17:23.035611 UTC；旧 pyc header 仍登记 6,112 bytes。final2 的 run 列表及 source 文案符合旧测量脚本，final3 符合新脚本。聚合文件没有记录测量程序的执行时 SHA，所以不把“恰由某个字节版本执行”说成加载级实证；但可独立从原始流复算两份结果。漂移本身主要是来源/索引缺陷，切换样本后不更新报告则会使当前版的性能结论失真。

## 1. A/B 分离与 R32 边界

**PASS（源码分离和版本边界识别）。** v3 原件仍是 50,910 bytes / `101a90221690a1318e3f8cdab2727b1ca9bdf6b551dbdfb4c5cfb2f5c48720ad`。实读 v3 与 A 的 unified diff，除文件头时间外，正文与 `A-entry-diff.patch` 完全相等，只有登记的两个 hunk：自测入口断言改名/预期，以及 `--live` 拒绝改为 `return 0`（A:795、825）。patch 本身 SHA `8aee15a720f36c5a9b4f83a5e03a20bc130c0ac0b5c06542056625a7f5fca9ae` 与 A pin 相等。两个 hunk 以外逐字节同源。

**PASS（B 是另报的新设计）；UNKNOWN（Root 尚未批准新 B）。** S362:5、40、53、125 对边界的说明正确。B 新增 Runtime、registry/信号和独立外层，显然超出 R32 的入口变化范围。A 的 `--live` 现在仅成功返回，没有接到 B，也不产生实时监督能力；B CLI/对象脚本另行调用。A 的 48/48（`E/self-test-48/stdout:49`、stderr 0 bytes）仅是离线证明，不能作为 B 的能力测试。

## 2. 两类能力与真实/模拟边界

### 2.1 B1 在线循环

**PASS（确有在线原语及正常对象实测）；FAIL（R31 所需能力组合尚不成立）。**

| 能力 | 结论与证据 |
|---|---|
| 序号事件、原件 pin | **PASS（已有部分）**：`:303–325` 实读连续文件，核 seq/nonce/九字段；normal run13 最终 last_event=6。**FAIL（失序/交付故障语义）**：遇缺序文件或缺 sidecar 直接 break，没有识别已有更后序件、交付上界或阶段截止；可一直等到总边界。没有在线负向对象证明。 |
| Dp 两步与身份 | **PASS（正常路径）**：`:342–375` 先取 P_EXEC_WAIT、核唯一 argv deadline，再核 WAIT.tool_deadline；正常 run13 的 Dp=3730.295576856。**FAIL（完整校验）**：P_EXEC_WAIT 的 target/caller_pid 未核；WAIT 发送者未核；多次同值 P_EXEC_WAIT 被接受，WAIT 也无唯一性门；P_READY/CREATED 可反复重设身份。 |
| 原生按时性 | **FAIL**：`:364–370` 只检查 WAITED/COMPLETE 字符串及 caller/target，没有核 raw_wait_status、requested_pid/waited_pid 一致性、真实 wait 时刻或 COMPLETE 时刻严格早于边界。`:488` 在采用新 Dp **之前**检查旧截止；`:503–513` 可在同轮采用已过期 Dp 后仍返回 0，且没有最终持久化后再校截止。 |
| min(D,Dclose,Dp) | **PASS（计算函数）**：`:377–381`；**FAIL（全路径约束）**：仅在轮询开头/部分信号前检查，没有阶段预算、扫描/文件 I/O 有界执行及最终完成时刻检查。到边界才触发接管的 `:488–490` 已无原窗口余量。 |
| registry 全根 | **PASS（遍历调用者给出的 roots）**：`:203–226`；normal 13 是 supervisor/worker 两根。**FAIL（全组）**：后代只写进观察，信号及完成判据仍只遍历登记成员；无在途登记、实际组员/外部成员一致性门或权威完整性 ACK。空 roots 也未拒绝。 |
| 停后继、信号与双扫 | **PASS（存在真实 kill 与两次读）**：`:398–414,436–464`。**FAIL**：`:440` 的“Successors are closed”只是排序注释，没有 stop 接口、请求或 ACK；逐 PID kill 没有覆盖枚举后代。TERM 跳 Z/X，但 KILL 分支 `:459–460` 对仍有 proc 的 Z/X 也发信号。没有本 Runtime takeover 的非正式对象实测；现存 `object-*/inner/` 无 `takeover-result.json`。 |
| 父 wait/janitor | **PASS（不伪造当前观察）**：`:416–434` 调真实 waitpid，非子明确 UNKNOWN_NOT_CHILD/false；normal 13 也如此，janitor false。**FAIL（完成门）**：`:469` 竟把 UNKNOWN_NOT_CHILD、CHILD_NOT_REAPED 都列为 takeover complete 可接受条件；并未要求真实父或已核转移责任完成。 |
| Q4 退出码 | **PASS（异常归 2）**：`:553–556`。**FAIL（0/1 的必要条件）**：正常仅凭 P_DONE 存在及 receipt 匹配就 0，不核 main_wait_complete/全组完成；接管完成不核截止内封存及真实父完成，身份/收据矛盾亦可能被“清理后 complete”抵成 1。与 S362:51 的完整承诺不符。 |

这些是静态可定位的控制流缺陷，不是本次执行反例。离线 A 的 48 用例没有调用新 B，不能继承为 B 的负向验证。

### 2.2 B2 独立外层

**PASS（独立进程/会话、目录和真实 O wait）；FAIL（有界全组接管及封存能力）。** `nonformal_object.py:154–168` 真启动 outer，outer `:187–188` 用 Popen/start_new_session 启动 O；两 writer 写不同目录。`:239,244` 真 wait 自己的 O。takeover run10 的 `outer-result.json:1` 为 O returncode=-15，不是伪造 2；normal run13 为 O_TERMINAL/0。NO_TERMINAL_FACT 有代码分支 `:247`，**UNKNOWN（未见命中该分支的实测）**。

必须修复的缺口：

1. **外层没有截止接口。** CLI `:289–297` 无 D/Dclose/Dp、guard 或动态采用接口；`:223–258` 固定 sleep 0.25s、wait 1s、kill 后再 wait 1s，扫描和 fsync 无时间预算。不能声称服从最早截止。
2. **无 stop ACK；无全组完成判据。** `:201–231` 只信号登记成员，当前新增 descendants 没有成为动作或完成门。双扫结果未用于判断成功，身份 UNKNOWN/EPERM/仍活/仍为 Z 也不改变最后 `return 1`。两扫发生在对象 driver 真正 wait worker **之前**；不能把它们写成回收完成。
3. **O 先退出并不接管。** `:266–276` 对任意 O returncode 直接封存并返回；O 被杀、异常 2、没有内层终件时均未先检查 registry、stop 或接管。因此“失联接管”不能覆盖 R32 所需整个 O 失败面。
4. **独立 writer 真实存在，但 writer 完整性不足。** 详见 F09：无稳定回读/祖先 no-follow/raw；outer 短写处理错误。本次仅证明“单独进程在 O 主动停止心跳后还能写文件”，没有证明 O 最终持久化真实阻塞时仍能在截止内完成。
5. **1s/3s 是配置，不是响应上界证明。** 默认参数和 MONITOR_START 有实测；正常监督、Runtime 接管、异常和最终持久化的完整负载覆盖仍缺。stall 分支不运行 LiveRuntime 的 registry/事件/接管循环。

### 2.3 nonformal 对象究竟真实做了什么

**PASS（真实 P/M/worker、真实信号和 wait）；FAIL（若据此主张完整 PA/H/收据协议）。**

- 正常：`nonformal_object.py:113` 真创建 M，`:136` 真 `os.waitpid(M,0)`，driver `:181,192` 真创建/回收 P；事件和 pin 都真写盘。不是只喂一份离线 fixture。
- **H-like 只是文件格式。** 六件 H 风格 PEER_EVENT 由 P 自己的 `p_role():122–146` 写出，没有单独 H 进程，没有 O→H 实际父子/exec 链。`:129` 的 `external_wait_record.py --wait-deadline ...` 是手工 argv 字符串；没有 exec 该 PA 工具。WAIT_EXEC_ENTERED 同样为手写事件，COMPLETE 是 wait 后直接填的状态，没有 PA 的首次后置采样过程，也没有独立真实 wait 时间字段。真实 wait 可以证明局部父子回收，不能证明完整原协议/原生采样按时性。
- 接管：`:211` 真创建三个 busy-loop worker，outer 真 TERM/KILL，driver `:227` 在 outer 返回后才真 wait worker。run8–13 的 victim returncode 全是 -15；说明 TERM 已足以终止这些对象，未证明“必须 KILL 才停”的场景。KILL syscall sent 也可能作用于 Z，不能等价为有效杀死活动对象。
- O 使用 `--heartbeat-stall`，Runtime `:517–528` 写两次 heartbeat 后 sleep；这是**真实存活进程的主动故障注入**，不是离线 timeout 返回值；但它没有卡在最终 fsync、没有跑实际 Runtime 接管，也未覆盖不可杀/无终态分支。
- `target_load` 自述三 worker、cpu_count=4、无 cgroup quota（对象 `:233–234`）；“1.5-core approximation”不是受控目标负载，更不是完整 registry/双流/发布链负载。

## 3. F03/F05/F06/F07/F09 三要素逐项裁定

S362:100–106 的表格形式确有“条款+位置+证据”三列，但下列实质内容不齐，五项均不能整体 PASS。

| 项 | 设计条款 | 实现和实测核对 | 裁定 |
|---|---|---|---|
| F03 更早截止/保护带 | V/design-v3.md:54,58,66 要求逐项累计预算、保留最终持久化/外层余量 | Runtime 有 min 函数但到截止才接管，完成门不核时间；outer 完全无截止接口。final2/final3 是窄对象的测量，且终点在最终写入前，不能证明最早截止内封存 | **FAIL** |
| F05 身份/实际接线/负责人 | R31 Q2、R32 要求实际外层→O→H、隔离、keeper/移交和失效责任 | Bodhi 名义负责人及 outer→O 真 Popen 有证据；没有 H 进程/实际 O→H；ns probe 失败，maps/mountinfo/keeper 未证。且 O identity 有实际错读，见下文 | **FAIL**，独立进程子能力 PASS；正式现场隔离 UNKNOWN |
| F06 registry/后继/信号/双扫 | V/design-v3.md:56–60 要求全根、成员/后代/在途、stop ACK、身份门、真实父责任 | 对象只两根或三独立根；无 stop ACK；后代未处置；没有 Runtime takeover 实测；outer 双扫仍为 Z且未等父回收。新版新增观察不能补这些门 | **FAIL** |
| F07 全过程心跳/I/O | V/design-v3.md:66 要求覆盖正常、接管、失败、最终持久化，时限服从更早截止 | 真心跳与失联接管有实测；数据只含两次主动心跳的间隔，非所有阶段/负载。没有最终写入阻塞实测或独立有界封存终点；正常异常退出也不触发接管 | **FAIL** |
| F09 排他/短写/fsync/回读/raw/pin | V/design-v3.md:64、R31 Q4 逐祖先 no-follow、短写循环、稳定回读及分别 pin | Runtime 短写循环正确；outer `:43–44` 每 4096 bytes 只 write 一次且忽略返回 n，会跳过短写剩余内容。两 writer 都用 `pin(path,raw)` 对内存预期字节算 SHA，没有输出稳定回读；mkdir/祖先可跟随 symlink；o.stdout/o.stderr 用 wb 可截断；没有 live 主件/raw 副本两套归档。历史离线 raw 不证明 live writer | **FAIL** |

**F05 的额外实质反证：**`E/object-normal-run13/outer/outer-stream/outer-000001.json:1` 把刚 Popen 的 O（pid=17）登记成 starttime=1269、ppid=1；该轮 P 是 14、O 的 heartbeat 单调时刻约 3721.55。新版 normal run16 又把新 O pid=17 记录为完全相同的 starttime=1269、ppid=1，而该轮单调时刻约 4434.64。两次新建对象不可能都对应这个旧 starttime。outer `proc_identity():58–68` 先信 `/proc/<局部 pid>` 存在，只在不存在时才按 NSpid 搜索；Runtime `:115–124` 与对象脚本 `:58–70` 有同类路径优先规则。现有证据足以拒绝“完整 O 身份已证明”，与 namespace 未证明并非同一个问题；应明确 proc 视图/PID 映射并核实际被读对象。

**namespace 诚实注记裁定：PASS（如实报告失败），UNKNOWN（隔离能力）。** final2/final3 `namespace_probe` 保存 unshare exit 1 和 uid_map 只读错误；本次没有重试该命令。独立 SID/PGID 可以单独成立，不能代替 namespace。R31 Q2 要求沿用已获准 user/PID namespace、不新建 PID namespace；此 probe 含 `--pid --fork`，即使成功也不等于正式调用所需接线。失败应保留为缺项；不能据此把 F05 整项标 PASS，也不能把所有 F05 缺陷都推迟为“正式现场再看”。

F09 中“稳定回读”也不能由测量脚本后来 `read_bytes()` 自动补齐：后读并核 pin 可以核归档内容，本次已核相应 pin；它没有实现 writer 在宣告成功前的稳定性门、写入时间界限和独立失败响应。`E/` 中现有 `.raw` 只有离线 self-test stdout/stderr raw，不能抵 live 主件/raw 要求。

## 4. 测量复算、终点、余量及样本量

### 4.1 算术可复算：PASS（S362 既定口径）

不执行 `measure_nonformal.py`，仅从各 run 的 outer stream 和 outer-result 复算：

`age + (TERM记录时刻 - DETECT记录时刻) + (KILL - TERM) + (DOUBLE_SCAN - KILL) + (completed_monotonic - DOUBLE_SCAN)`。

| 旧版 takeover run | age | 发现→TERM | TERM→KILL | KILL→双扫 | 双扫→completed | 合计 s |
|---|---:|---:|---:|---:|---:|---:|
| 8 | 3.975646309 | 0.021207331 | 0.269396252 | 0.023201532 | 0.037667070 | 4.327118494 |
| 9 | 3.925078588 | 0.025733820 | 0.270816202 | 0.024130516 | 0.036410636 | 4.282169762 |
| 10 | 3.003290933 | 0.070288222 | 0.270635051 | 0.024199469 | 0.034557726 | 3.402971401 |

原始依据每轮 `outer/outer-stream/outer-000005.json:1`（age）、000006/000007/000008（动作/扫描时刻），及 `outer/outer-result.json:1`（completed）。最大值 **4.327118494000388s**；`max(20%×max,0.5)=0.8654236988000776s`；相加 **5.192542192800465s**。与 final2、S362 四舍五入数相等。正常三轮 elapsed max=0.812204230000134s 也相符。

final2 原件 32,665 bytes / SHA `676f9231f46908a154e8968aed709b4599c430a487436505db6b7066b9068d38`、证据索引及对应原始 stream pin 本次核对一致。

### 4.2 “失联→封存上界”解释：FAIL

- **终点在最终写入之前。** outer `:255` 先把 `time.monotonic()` 填进 result，`:257` 才 create_json/fsync 该 result；没有最终回读，也没有写完后的单调时间。测量 `:44,50` 却把这个时刻叫 seal。因此这些数不含最后 result 的写入/file fsync/目录 fsync/读回，更不含 driver 后来的 worker wait 和最终对象结果封存，不能叫完整封存上界。
- **另有几微秒的口径偏差。** takeover 的 detected 在 record 前获取，age 用此值，DETECT stream 的 monotonic 稍后获取；逐段加法会漏掉这段。直接 `completed - 最后 heartbeat.payload.monotonic`，旧三轮为 **4.327122420、4.282173638、3.402974676s**。差很小，但应给出同一个明确定义的起点/终点。
- **heartbeat 统计量标错。** measurement `:45` 算的是两条 outer HEARTBEAT **观察记录**之间的间隔，不是 nested heartbeat 生成时刻之差。旧三轮生成间隔为 **1.019130878、1.058813191、1.021935656s**，max **1.058813191s**；S362 的 1.02190 是外层观察间隔 max。不能用它证明 O 心跳周期≤1s。
- **失联检测描述不准确。** 旧三轮 age 是 3.97565、3.92508、**3.00329**s，S362:76 的“3.84–4.00s”不覆盖 run10。3s 是配置阈值，1s 轮询意味着检测可晚近一轮，尚未计调度/IO 尾延迟。

### 4.3 当前新版的测量不能继续引用 4.32712s

`E/nonformal-measurements-final3.json` 已存在，32,700 bytes / SHA-256 `045fe56a505203e274e2417ff2f491894b3836b5dfd253015c1089d830aa9529`。同公式从新版 takeover 11/12/13 复算分别为 **4.472882238998864、4.471797811000215、4.4825570120010525s**；保护带算术为 **0.8965114024002105s**，建议余量 **5.379068414401263s**。新增扫描后的同口径 max 比旧值约高 0.15544s；终点仍有上述缺陷。

S362、README、evidence-index 尚未引用 final3，不能悄悄用它替换旧证明或把旧 max 当当前版 max。应冻结两代来源、解释差异，重新定义封存终点后另取实证。

### 4.4 规则与样本量

**PASS（可作为明确的探索性余量规则）；FAIL（足以保证上界的主张）。** `max(20%,0.5s)` 算法透明、没有复用 v2 的 15s，但本包没有理由证明 20% 足以覆盖目标负载的调度、全 registry、信号宽限、不可杀对象、文件系统/fsync/pin/raw 尾延迟或测量误差。三个 busy-loop worker/4 CPU、无 quota、无后代分叉、无发布/接收链及真实 I/O 堵塞，不能代表要求的完整负载。

每类 n=3 只能报**这三次观察最大值**；脚本的 nearest-rank p95 在 n=3 时正好等于 max，不能支撑 P99/最坏响应保证。即便假设独立同分布连续样本，三样本 max 覆盖总体 95% 分位的概率也仅 `1-0.95^3≈14.26%`，这里还没有独立同分布的证据。应增加覆盖故障面与负载的样本，报告误差和实测尾部，分别验证每阶段预算及完整终点；不要把“建议余量”升级成正式安全上界。

## 5. 责任变化、仍缺项及 G1–G5

**PASS（S362 未宣称正式闭合）。** S362:3、108、125 明确 B 是候选新设计、需另报 Root，未消费正式 B、未签 root-release/current-control；不能说它冒称 G1–G5 已闭合。新增 O 与外层职责方向也正确，但其实现完成程度被 :47–51、57、102–106 高估。

**FAIL（“仍须本调用实证”五项不是完整且准确的时间划分）。** 五类覆盖了身份、隔离、权限、期限、registry/stop、父责任、输出/签署/ACK 大方向，应保留；还须明确：

1. 实际外层→O→H 的创建/exec/wait 能力图、外层自身身份/argv/env/cwd、接口全来源 pin；H 不是本对象中已有的独立进程。O 不能 exec 成 H或绕过 H 启动 launcher。
2. 保持已获准 user/PID namespace 及映射、一次私有 mount namespace 的实际链接/maps/mountinfo；O keeper 持续到回收完成或具名移交；同一活 root H 保持 PID 进入正式入口，A 才降权。不能只列“namespace 隔离”四字。
3. 独立外层的最早截止接口、O 异常早退/最终写入阻塞/没有终件的失败路径、全组及真实父责任完成门、独立双流/fsync/回读/raw 完整性和目标负载上界。**这些设计与能力须在正式轮前用非正式对象补证，不能留给本调用正式 child 来补测。**
4. 本调用阶段的治理原文排他归档、source/copy 九字段 pin、wait-plan 对 R32 的引用；O 对事件交付上界、全 registry、stop ACK、父责任、双流、失败路径逐项 ACK，并由 Bodhi 实读核 pin。
5. 时间顺序须修正：S362:117–121 把未来 P/M 身份、Dp、P wait 也笼统放在 fresh current-control/正式 child **之前**。R32 明确未来 P/M 身份、Dp、wait/收据须按实际发生时取证，不预填；启动前要求的是来源/接口/责任/权限/余量及 ACK。S362:119 的未来 P/M 身份、:120 的真实 Dp、:121 的实际 wait 不可能在尚未创建对象时成为现场原件。

因此不能用“这五项现场再证”解释掉代码中的缺门或非正式对象能力证明不足。

## 6. 修复后才可送 R33 的最小事项

1. **冻结新版本并修归档。** 保留 v3、旧 A/B、旧 run/失败记录；另存两版源码与完整 diff/pin。统一 B pins、完整 argv/解释器/env/cwd/来源/owner、README/S362/证据索引与所引 run；当前 final3 也只是一代对象结果，不能替代修复后的证据。旧 pin 不改写成新源件的 pin。
2. **修 Runtime 的证据/截止/退出门。** 严格事件唯一性、全部发送者/目标/收据身份与 native wait/COMPLETE 时间；交付/阶段上界；采用 Dp 后立即重核更早截止；清理前留预算、封存后再判断按时；未知父责任/未回收/矛盾不得成为 0或1。
3. **修实际接管面。** 明确并实现 stop/ACK、权威全 registry/成员/后代/在途及冲突门；信号覆盖真实目标、Z/X 不信号、最终双扫与真实父 wait 逐项核清。修 `/proc` PID 视图错读。O 退出/被杀/异常/无终件均进入有证据的失败接管路径，而非只返回非零。
4. **修外层期限与输出。** 接入原 D/Dclose/已采用 Dp 和全动作预算；文件路径逐祖先 no-follow、排他准入、正确短写循环、原件/raw/双流分别 pin、稳定回读；最终写完/fsync/回读后另记可核时间。真实终态和 NO_TERMINAL_FACT 不伪造，亦不得单独计成功。
5. **补非正式对象端到端证明。** 覆盖 Runtime 自身 takeover、stop ACK、非平面后代/登记中成员、错身份/权限失败、TERM 无效须 KILL、O 早退/卡死/最终写入真实阻塞、真实父失效和转移责任、未知终态；完整目标负载下测心跳/交付/扫描/wait/双流封存及误差。原正常 P→M 真 wait 可继续作为局部证据，不能包装成完整 PA 执行。
6. 修复版再独立复审，**通过后**按 R32 以新设计、责任变化和新 pin 报 Root（R33）。随后仍按规定现场准入；本报告不签生产件、不解除任何 G 门。

**最终裁定：A 入口版的字节边界 PASS；B 的若干真实在线原语 PASS；完整 B 能力及 S362 的充分性 FAIL。pin 漂移可追溯，不等于全部实测无效，但也绝非只补报告即可通过。G1–G5 仍 `MISSING/BLOCKED`。**
