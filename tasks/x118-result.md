# X118 · X61 组外监督 v3 独立复审

复审人：星驰（X118）  
日期：2026-11-28（UTC）

范围：只读检查 v3 候选包、R31 裁定副本、S360/S357/S359、可读的 X116/X117 结果及 self-test-07 归档。未执行候选脚本、self-test、启动程序、正式轮、信号或产品进程。除本报告外未改文件。

## 结论

**整体 FAIL：目前不能报 Root 确认“既有设计与能力已成立”。G1–G5 仍为 `MISSING/BLOCKED`。** v3 如实界定大部分离线证据，但 R31 Q1(a) 所要求的既有 O/外层完整接口没有定位；在线接管、独立有界双流和现场时延均未实现/证明。若要继续提交，应先补齐该既有接口的来源、完整 pin、责任人与接线，或按 R31/Q1(a) 和 S360 正式请求允许变更路线；不得把这份候选脚本或离线通过登记成 O。

R31 Q5 要求的“另行独立复审”由本次 X118 复审提供。包内三件 `independent-review-q5*.md` 是随 S361b 包递交的连续审查/更正记录，不构成独立派发的复审会话。

## Q5-1：既有能力

**FAIL（能力组合不成立；局部原语确实存在）。** R31 的“已有”是调用前可定位、可复核的控制接口，不只是调用前已存在某个通用系统 API；须与 O 卡死相独立，并承担完整 registry 接管及有界双流持久化（R31:5–9、27–30、32–36）。包内没有这样的一个接口及其完整接线 pin。

包确实列出真实底层能力：PA `pa_common.py` 有进程身份、`fork_held`、真实 `waitpid`、文件创建及 fsync；PA H/A/P 文件有其各自的进程与事件责任；固定入口 `entry_wiring.py` 有 pin/文件写入能力（`capability-inventory.md:20–29,54–63`）。但清单本身也区分这些是 PA/入口局部能力，而非已接入 O：没有 O 实时读 H 序号目录及 ACK/上界，没有完整 registry 根和 stop/ACK，没有 O 的外层直接 wait/heartbeat/独立封存，也没有控制会话完整身份链（`capability-inventory.md:85–95`）。因此它们不能合并推定为 R31 要求的 O。

核对了可能遗漏的候选接口：历史 `s354-controller.py` 被清单列为可 pin 的历史脚本，不是当前 O，且未证明具备所需全组/有界外层能力（`capability-inventory.md:29,93`；其文件头与主体见 `inputs/s354-controller.py:1–19,55–63,337–353`）。`entry_wiring.py` 的 `_record_diagnostic_unlocked` 确实称为 independent private O_EXCL stream（`inputs/entry_wiring.py:175–225`），但它是入口诊断局部 writer，没有完整 registry 接管，也没有证明 O 卡死时仍能工作。PA H 的 wait/kill/raw 流同样是 PA 自身责任而非外层 O（`inputs/e6-host-controller.py:33,76–77,222–271`）。这些是相关原语，不是遗漏的合格 O/外层接口。

脚本自身在模块说明中声明无生产启动路径，`Runtime` 仍抽象且未绑定既有接口（`x61_v3_session.py:1–6`）；`--live` 明确打印无 pinned live Runtime/independent outer supervisor 并退出 2（`:810–826`）。候选文件是 S361/S361b 新增，不满足“调用前既存”要求（`capability-inventory.md:31`）。S361b 的“没有定位、G1–G5 仍 MISSING/BLOCKED”结论成立；没有发现能改变该结论的遗漏接口。

## Q5-2：反例与非启动证据

| X117 项 | 结论 | 核对依据 |
|---|---|---|
| F01 原生序号事件、身份索引 | PASS（离线 reader） | `read_sequence` 读连续 `event-%05d.json`、核原件 pin/外层 seq/严格 JSON；`assess_stream` 核 P/M 身份与消息（`x61_v3_session.py:85–116,155–245`）。真实历史流 56/663 项及负向 fixture 有归档。实时目录/ACK/上界仍缺，故不等于在线消除。 |
| F02 Dp 三方核验/UNKNOWN | PASS（历史流与 fixture） | 从 P_EXEC_WAIT 的 message deadline 与同一 argv 立即采用 Dp，WAIT 只复核 receipt；校真实 wait、首次 COMPLETE 和 P_DONE（`:142–152,192–272`）。缺件/重复/冲突测试在矩阵中有列（`x117-f01-f10.md:8,22–24`）。没有实时 O 监督。 |
| F03 最早截止/保护带/预算 | FAIL（运行时证据） | `earliest_deadline`/`plan_takeover` 是纯模型，以输入的静态 `term_need/kill_need/persist_need` 运算（`:275–373`）；没有完整负载的实时成本测量、轮询/交付上界或外层响应上界（`design-v3.md:64–66`; `x117-f01-f10.md:9`）。 |
| F04 Dp 后仍活动立即收束 | PASS（模拟 planner） | 对 `DP_S_LIVE_CONTRADICTION` 建模并覆盖（`x117-f01-f10.md:10,25`）；script planner 仍消费 fixture 成员/状态，不观察实时 `/proc`。 |
| F05 O/H 身份、入口、责任人 | FAIL | 设计明确外层→O、O→H、keeper、真实父链和独立失效负责人未定位（`design-v3.md:12–29`）；`--live` 拒绝。 |
| F06 registry 全组、停止后继、信号和双扫 | FAIL（模型规则有覆盖） | planner 输出模拟信号/scan，且明标 `SIMULATED`（`x61_v3_session.py:306–373`）；没有读取 registry 或真实 stop ACK/kill/errno/双次 `/proc` 扫描，矩阵也承认全组接口缺失（`x117-f01-f10.md:12,26–27`）。 |
| F07 预算窗口/全过程心跳 | FAIL（逻辑 fixture 有覆盖） | `--heartbeat-input` 只比较四个预置 phase 名称（`x61_v3_session.py:876–883`）；timeout case 是注入异常，不会真的阻塞内核 I/O，外层响应未测（`x117-f01-f10.md:13,28`）。 |
| F08 父 wait/janitor/责任边界 | PASS（历史 PA 与模型门） | reader 核历史真实 P→M WAIT 与 P_DONE；planner 要求父及成员 wait 是原生 `true`，janitor 明确 `credited:false`（`:282–310,364–373`）。本调用 A/H 救援责任仍 UNKNOWN（矩阵 `:14,27`）。 |
| F09 排他写入、raw/pin、双流 | FAIL（生产独立性） | 离线 writer 有 no-follow/O_EXCL/短写循环/fsync/读回测试（`:386–475`），但 primary/raw 同进程写出；不能证明独立 writer 或 O 卡死时有界持久化。矩阵明示该限制（`x117-f01-f10.md:15,28`）。 |
| F10 0/1/2 与异常归类 | PASS（离线映射） | `exit_code` 与异常 fence 将模型异常归 2（`:376–383,890–923`）；没有真实 O 被杀/卡死时的外层终态证据。 |

因此 F01/F02/F04/F08/F10 的**离线逻辑缺陷**有相应脚本行为和实际离线记录支持；F03/F05/F06/F07/F09 的**在线能力/独立责任缺陷仍未消除**。矩阵没有把 simulated planner 宣称为真实 runtime，这是准确的；不能用“逐项覆盖”表述成十项生产反例均已消除。

**X117 §6 非启动测试记录：PASS（归档完整性范围内）。** 矩阵逐类索引真实 PA 流、输入缺项/错身份、Dp 与 WAIT 边界、Dclose/预算、组员残留/Z/X、registry/wait 布尔门、写入/timeout/heartbeat、退出状态（`x117-f01-f10.md:18–31`）。`self-test-07/self-test.stdout` 有 48 个 JSONL case 行，逐行含实际 stdout/stderr、child exit status、输入 pin 与 fixture 标记；汇总 48/48、streams 56/663 在归档行 49。manifest 记录 outer exit 0、48 case、`production_started:false`、183 fixtures/96,493 bytes、script/output/fixture pins（`evidence/self-test-07/self-test-manifest.json:11–81`）。fixture 输入副本在 `evidence/self-test-07/fixtures/`，两条历史输入流在 `inputs/pa-stream-01/` 和 `inputs/pa-stream-02/`，provenance 保留 source/copy 九字段记录。

该 PASS 仅表示非启动测试及归档原始记录可核，不表示生产 attempt。特别是 timeout 是注入异常而非真实挂起；模拟信号/心跳不是 syscall 或独立外层时延实证；历史 PA 的 wait 不是本调用的父 wait。

## Q5-3：证据边界

**PASS（包如实区分离线和调用期证据；现场项尚未闭合）。** 离线可证明候选代码对两条历史 PA 序号流的解析、指定缺陷 fixture 的拒绝、预算/状态模型、文件原语测试、Q4 映射，以及所归档内容与 manifest pin 相符。不能由此证明：

- 本调用 O/H/A/P/M 的身份、祖先/直接父 wait、boot/PID/starttime、namespace/maps、权限/能力、SID/PGID 隔离及 keeper 生命周期。
- 本调用原 D/Dclose、当前剩余时间、真实 O 实时读取和 ACK、真实 registry 全根/成员/后代、stop ACK、实际 signal/wait syscall 结果/errno。
- `CONTROL/wait/takeover/` 实际输出准入、真实独立 writer/raw 双流、O 卡死时仍可用的独立外层、真实心跳周期与失联响应、fsync/readback/尾延迟成本和是否赶在最早截止内。
- 启动前 O 对 D/Dclose、registry、父责任、输出/双流和失败路径的 ACK，以及 fresh current-control 和正式 child 的前置顺序。

这些边界分别由 R31:9,15,27–36 和 v3 设计明确列出（`design-v3.md:29,33–38,56,64–66,73–75`）。包没有把 self-test 48/48 宣称为调用闭合；结论保持 G1–G5 缺失。

## 独立复审资格与复跑 pin

**FAIL（包内三件不构成 R31 所称另行独立复审）。** `README.md:14` 将三件并列为“Q5 独立审查记录”，但 `independent-review-q5-followup.md:3,7` 明言它是同一包中对 original review 的 follow-up，resolution 又明确为连续保留（`independent-review-q5-resolution.md:13`）。它们随 S361b 交付，不能证明曾被单独派发给独立复审者或会话。X118 此次另行完成的复审才是包外独立审查记录。

**PASS（用户给出的复跑解释成立；manifest pin 对归档仍可信，但不 pin 复跑输出）。** 本复审没有运行 self-test。现有归档 stdout/raw 均为 382,350 bytes、SHA-256 `da64af97…e6ff5e`，stderr 为 0 bytes；manifest 实际 174,089 bytes、SHA-256 `d120cf3a…a43d4`。四者当前字节/hash 与 manifest 对应，候选脚本为 50,910 bytes、SHA-256 `101a9022…20ad`，与 manifest script pin 相符。归档 JSONL 含唯一 `/tmp/x61-v3-s361b-9lb4b5gv` 路径（如 stdout 行 49 summary），每次复跑产生新随机临时目录会改变输出字节/hash，即使总长度偶然同为 382,350；长度相同不证明哈希应相同。manifest pin 锁定的是归档那次的具体对象和字节，不是每次运行的可复现 stdout。自测重跑的差异若仅为临时路径，应比较去路径化后的语义/逐项结果，而不能要求原始 stdout hash 与归档相同。原始 source `/tmp` 对象若已不存在，当前不能重新验证其当时 inode/metadata；归档副本与原始内容 hash 仍可由 manifest 及现存文件核验。

## 文档及 pin 一致性

**PASS（当前主文档和 self-test-07 pin/计数一致）；FAIL（包内历史复审意见有过时主张）。** README self-test-07 标 48 项，self-test-06 标历史 47 项，且脚本 pin 为当前 50,910 bytes / `101a902…20ad`（`README.md:11–14`）。设计、能力清单、F01–F10 矩阵都指向 self-test-07 与当前脚本 pin（`design-v3.md:75`、`capability-inventory.md:31,33`、`x117-f01-f10.md:3,11–16`）；S361 结果也报告同一计数和 hash（`tasks/s361-result.md:19,21,31`）。manifest 实读值与之相符。

需保留的历史计数区别：47 是 self-test-06 的准确旧数，48 是 self-test-07 的当前数，不构成当前文档矛盾。包内 `independent-review-q5.md:11,26` 的 380,931 bytes / `173,?` bytes 及“README/design/matrix 仍报 47、旧脚本 pin”的判断已被后续文档更新所淘汰；follow-up 对 README 第 14 行仍报旧数的说法也不成立（该行写的是 latest 48-case）。resolution 对这些旧判断作了澄清（`independent-review-q5-resolution.md:5–13`）。因此不要把首份 review 的旧数字当作当前 manifest 值或当前文档状态。

另有基准文件名边界：工作区和 `inputs/` 中可核副本是 `tasks/x116-result.md`、`tasks/x117-result.md`，分别与 provenance 登记一致；用户消息所写 `tasks/x116-result-full.md`、`tasks/x117-result-full.md` 在当前工作区不存在。R31:38 明确以普通名结果为可读复审件，X117:37 也记录 X116 full 缺失；本复审按实际可读并 pinned 的普通名文件核对，没有把不存在的 `-full.md` 声称为已读。

**最终处置：**本包可作为“离线候选与缺项清单”继续留档，不能报 Root 确认为满足 R31 Q1(a) 的既有 O/外层设计与能力。最小未决项是定位调用前既有 O/外层接口及真实负责人，提供工具/解释器/脚本/argv/env/cwd 和父链等完整来源/pin，证明其完整 registry 接管、stop/ACK、真实父 wait 责任、独立有界双流/失败封存及时延；随后另在本调用准入时实证身份、隔离、余量、权限、输出准入及 ACK。以上任一缺项前，**G1–G5 均 MISSING/BLOCKED，正式轮不得启动**。
