# S361b · X61 组外监督 v3 候选包

日期：2026-11-28。结果：**候选设计与离线证据包已整理；不提交 G1–G5 已闭合，不授权正式启动。** Root R31 Q1(a) 的 O 身份采用有效，但本次能定位的材料没有证明一个调用前已存在、与 O 卡死相独立、具备完整 registry 接管及有界双流持久化的 O/外层接口。该差异保持 `MISSING/BLOCKED`，没有通过新命名或离线脚本掩盖。

完整目录：`.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/`，其中 README 指向本报告。

## 盘点与沿用

先读了在制 `survey.py` 与 1.5 MB `provenance.json`。S361 记录的 19 个输入均有 source/copy pin 且 `equal=true`；历史 PA 序号流为 56 件与 663 件；`historical_originals_only=true`、`production_started=false`。survey 搜索了 formal-selection-proof、pa-host-cells、witness-batches 三个历史证据根，分别记录 168/112、656/57、14,560/13,829 件序号文件/可读件，并保留 1、0、478 个 walk errors；不可读部分不当作无内容。它没有在这些搜索里找到 `ctrl-inner20.py`，也未登记可直接接入本调用 O 的控制接口。原盘明确记缺 `tasks/x117-result-full.md` 与 `tasks/x116-result-full.md`，本件只依赖已 pin 的 `x117-result.md` / `x116-result.md`。没有复跑调查、复制或修改 PA/launcher，也未碰已接受材料。

沿用两条真实历史 PA 序号流做离线原格式回放：stream-01 的 D 在 config 标记为 proof-only，不是 X61 正式 D；stream-02 是历史 witness 正向件。两者不作本次 O/H 进程、调用授权或正式 B 证据。

## 交付件

- [`README.md`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/README.md)：目录入口与复跑方式。
- [`design-v3.md`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/design-v3.md)：R31 Q1–Q4 对应的 O/H/PA 父子与 exec 图；把外层→O、O→H 未证边标作缺项；列启动前 ACK 顺序、Dp 采用/WAIT 收据复核、全组预算、Z/X 与真实父 wait、持久化、心跳和退出码规则。
- [`capability-inventory.md`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/capability-inventory.md)：19 件已 pin 来源、PA/入口/控制脚本功能、Python/setpriv 与系统接口 pins；逐项区分“源里存在”与“已接到 O”。registry 全根/停止接口、外层失效负责人、独立 writer/heartbeat、O 当前父链仍为缺项。
- [`x117-f01-f10.md`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/x117-f01-f10.md)：X117 F01–F10 处置、候选代码与测试 case ID 对照，并索引 §6 全情形。
- [`x61_v3_session.py`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/x61_v3_session.py)：50,910 bytes，raw SHA-256 `101a90221690a1318e3f8cdab2727b1ca9bdf6b551dbdfb4c5cfb2f5c48720ad`。stdlib-only 离线候选会话体，包含原格式序号读取、身份/nonce/argv/receipt/pin 校验、Dp 两步分类、截止/预算 planner、Z/X 和 wait 分类、create-only 文件原语、Q4 异常出口。`parent_wait_complete` 缺失现在 fail-closed；`--live` 固定拒绝并退出 2；没有伪造的真实 Runtime。该新写候选不能充作调用前已有 O。
- [`provenance.json`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/provenance.json)、`inputs/`、`survey.py`：S361 已核在制盘点及原件复制凭证。
- `evidence/self-test-07/`：最新 48 项 create-only 非启动测试归档。外层 self-test exit status 为 0；manifest SHA-256 `d120cf3af5b32bd513e543c3c5c8b92a4761da50803f8d7bc7e1b228b17a43d4`，stdout 382,350 bytes / SHA-256 `da64af9742e4fdce75b00d09b69eb81eb44cc27e5a883f9cc4f0d96867e6ff5e`，stderr 0 bytes / SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`；183 个 fixture、96,493 bytes，逐件 source/copy 九字段 pins。新增 `PARENT_WAIT_MISSING` 负向回归。附加说明更正 manifest 中仅作描述的 `capture_root` 字段，真实 stdout/stderr 捕获文件分别独立列 pin。`self-test-06/` 及此前归档均保留不动。

## 非启动自测

执行命令：

```text
python3 -B .localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/x61_v3_session.py --self-test
```

独立复审发现重复 WAIT 可被后件覆盖、成员级 wait 未进入全组完成门，以及 `NO_DP` 文案过度解释了离线结果。随后候选拒绝重复 WAIT；全组 exit 1 还要求每个登记成员 `waited=true`；文档把 `NO_DP` 收窄为回放状态。复审再发现 planner 对 JSON 字符串 `"false"` 的真值转换；现已要求 parent wait、identity gate 与 member wait 均为原生布尔类型，并增加 3 个 fail-closed 回归。续审又发现 `parent_wait_complete` 的乐观默认值；现已改为缺省即未知并拒绝，新增 `PARENT_WAIT_MISSING`。最终候选在 CLI 子进程运行 **48/48** 预期匹配，外层 self-test 退出码 **0**，该退出码写入 `self-test-07/self-test-manifest.json`。`self-test-07` stdout 为 382,350 bytes，SHA-256 `da64af9742e4fdce75b00d09b69eb81eb44cc27e5a883f9cc4f0d96867e6ff5e`；stderr 为 0 bytes，SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。manifest 为 174,089 bytes，SHA-256 `d120cf3af5b32bd513e543c3c5c8b92a4761da50803f8d7bc7e1b228b17a43d4`。fixture 源共 183 个文件、96,493 bytes，逐件与本目录 create-only 副本比对 bytes/SHA 和九字段 pin。所有归档叶文件以 O_EXCL 写入并 fsync；`self-test-06` 及更早归档原样保留。

测试包括两个真实流的完整外层 seq/配置 pin 回读；各缺失 nonce、peer auth、sender/caller、protected P/M、目标身份、Dp deadline/argv/WAIT receipt，错身份与 PID 复用，重复/冲突/非有限/晚于 D 的 Dp，Dp 未形成、WAIT 延迟/缺失/重复、P_DONE 缺失、序号断裂；Dclose 先到、保护带不足、多成员预算累计、Dp 后 S 仍活动、S 终态但组员幸存、Z/X、身份冲突、汇总 wait 为真但成员 wait 未知、父 wait 缺失/未知/非布尔、字符串布尔门错误、短写循环/写失败/注入 timeout、接管心跳、Q4 0/1/2 与异常归 2。每个 case 的实际 CLI 子进程双流、退出状态、输入 pin 均见 JSONL stdout 与 manifest。

`WRITE_HANG_BOUNDED_FIXTURE` 是注入的 TimeoutError 分类 fixture，未把该测试描述成真的卡住内核写调用或独立外层成功打断。接管/registry、信号和心跳 planner 用模拟成员输入；测试成功不证明真实 `/proc` 扫描、syscall、外层响应上界或生产权限。`LIVE_MODE_REFUSED` 子测试确认 `--live` 明确退出 2，没有启动监督进程或生产 child。

第 5 项的在线载体要求没有伪装成已完成：候选脚本只把 PA 原格式读取、Dp/WAIT 分类、预算 planner、文件原语和 Q4 退出逻辑跑在离线 CLI 自测中；没有接入控制方会话进程或真正实时监督循环。S361 调查没有定位 Q1(a) 所要求的本调用前既有 O 接口、完整 registry/停止接口、外层故障负责人和独立有界 writer。依 R31 Q1(a)，缺这些能力时不能把候选 CLI 重命名为 O，也不能新建独立 daemon 或把未知 hook 当已存在能力。因此“真实 O 会话脚本的在线循环与接管”仍为 MISSING/BLOCKED；补齐只能使用已定位的既有会话接口并先完成 ACK/能力准入，不得以本次离线通过替代。

## 能力结论与未闭合项

已有 PA 源码能定位 `Proc`/`/proc` helper、单调时钟、真实父 `waitpid`、核身份后信号、PA H 序号事件与 `pa_common.create` 的 O_EXCL/短写/文件+父目录 fsync/回读。固定入口能定位同 PID exec 与 PA H→降权 A；P/M 与 P→A 的真实父责任也有历史原件。它们各属于 PA/入口本身，**不能自然推导**控制方 O 的直接父 wait、全 registry 根、独立持续心跳、阻塞 I/O 外层、全组停止/信号权限或独立备用输出。候选 `.raw` 与 primary 是同写者，因此不满足独立外层备用要求。

当前状态：

- **G1 MISSING/BLOCKED**：没有本调用真实 O 脚本/解释器/argv/env/cwd/父链 pin、启动前 ACK、O/H keeper/隔离实测或独立失败负责人。
- **G2 MISSING/BLOCKED**：离线 PA reader 和 Dp 三方校验实现、两条历史流通过；但当前 O 的事件目录读取、原 D/Dclose 源、事件/调度/持久化/最坏成本和端到端时延未接线或测量。
- **G3 MISSING/BLOCKED**：预算 planner 与组内 fixture 通过；真实 registry 全根、stop ACK、实际成员/后代 identity gate、有限 TERM/KILL syscall、真实双次全扫都缺既有 runtime 接口。
- **G4 MISSING/BLOCKED**：真实 PA 正向父 WAIT 原件可读，缺本调用 A/H/外层失败接管 owner、期限、ACK；janitor 仍不计功。
- **G5 MISSING/BLOCKED**：文件原语与 pin 测试通过；CONTROL writer 准入、raw 独立 writer、O 卡死时的外层心跳/双流、端到端响应上界没有定位或实测。

候选设计给出心跳目标上限（1s 周期、3s 失联阈值、1s 外层响应），但并未伪称它们已测得。PA A/P/H 历史心跳不是 O 的延迟证据；48 项离线测试也没有可替代的压力/尾延迟测量，因此不可用于启动门。`NO_DP` 只表示所读离线序号流未出现 P_EXEC_WAIT，不证明实时期限尚未到或监督仍活跃。

退出码文本遵循 R31 Q4。静态模拟 Q4 通过不构成进程回收证明。R31 Q5 的独立复审记录见 v3 目录 [`independent-review-q5.md`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/independent-review-q5.md)、[`follow-up`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/independent-review-q5-followup.md) 和 [`resolution`](../.localtools/bodhi-continuation/a7-candidate/x61-outside-supervision-v3-20261128/independent-review-q5-resolution.md)；最终文件核对未改变结论：离线通过不转换成 G1–G5 闭合，亦未签任何生产件。

本次所有新增输出都在 v3 子目录（本报告按指定路径单独写入 `tasks/`）；既有 inputs、PA 流和被接受材料未覆盖或改写。没有启动正式轮。
