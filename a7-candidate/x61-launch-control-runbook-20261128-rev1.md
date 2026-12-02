# X61 · 启动日控制运行手册增补（2026-11-28 修订稿 rev1）

日期：2026-11-28  
性质：控制方待执行规程；不是 RELEASE、启动授权、current-control、准入实测收据、implementation reseal 或正式链启动许可。原 2026-11-26 手册保留不变；本修订稿只在下列标明来源的条款范围内替代原文。

## 修订条目与来源

| S334 待改项 | 本稿落实条文 | 来源 |
| --- | --- | --- |
| 区分治理 RELEASE 与 X61 启动授权；更新当前效力 | §0、§1「Root RELEASE 与 X61 启动授权」：当前 NOT RELEASE；未来 RELEASE 后仍须另有明确、具名、限定对象/namespace/版本/范围的 X61 启动授权，才可签 fresh current-control 并启动。 | [S334 待改点 §更新效力与授权依据](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:13)；[S334 最短序列](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:37)；[Root 第二十审 §三](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview20.md:25) |
| 写明 `st_dev` 的受限例外与来源限制 | §1「映射与支持树」「st_dev 漂移处理」、§2 步骤 2：本轮不执行现场操作；未来仅在同调用从授权明确列出的物理源实测并记录。漂移即停，不自动重绑；任何受限重绑须另获明确授权，不改选源、程序、内容、policy 或桥选件。 | [S334 待改点 §st_dev 例外](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:14)；[Root 第十九审 §三](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview19.md:7)；[Root 第二十审 §一、§三](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview20.md:3) |
| 分开源与新副本身份记录 | §1 映射条款及 §2 bind 步骤：源侧现场值、目的侧新副本 `dev/ino` 分列；目标侧按获准映射完整核验并重封，不用源侧结果替代。 | [S334 待改点 §源与新副本身份](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:15)；[S334 启动日条件](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:30)；[Root 第二十审 §三](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview20.md:25) |
| 将启动日目标树重建、现场授权列为必需门 | §1、§2 步骤 1–4：新 namespace 重建目标树、目标侧全量核验、写者关闭、唯一槽、同调用 bind/mountinfo、fresh current-control 全部完成后才可启动。 | [S334 待改点 §启动门与现场字段](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:16)；[S334 最短序列](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:37)；[Root 第二十审 §三](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview20.md:25) |
| 保留原执行纪律、预算及失败封存 | §1–§6 的原串行槽、身份、阶段预算、三份外部 wait、失败封存与交验要求继续有效；本文不修改任何预算数字。 | [S334 待改点 §执行纪律](/home/hatch/workspace/goals/levnote/hidden_files/tasks/s334-result.md:17)；[原手册 §1–§6](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-launch-control-runbook-20261126.md:42)；[原手册 §2](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/x61-launch-control-runbook-20261126.md:70) |

## 0. 效力、依据与路径

**当前治理状态为 NOT RELEASE；X61 未启动。** Root 第二十审明确：不得启动 X61、不得签 fresh current-control、不得消费正式输出；现场自动重绑定维持不授予。手册与预算只保留为未来规程，不授权改变 policy 内容或桥选件。未来即使 Root 发布 RELEASE，也只表示治理放行；X61 仍须另行取得明确启动授权，授权应列明适用 namespace、最终版本及范围。任何授权未明确覆盖的对象或动作均不得执行。[来源：Root 第二十审 §三；S334「RELEASE 后至正式轮启动的最短序列」]

只有在上述两道门均已满足后，本规程才进入现场执行阶段：先按获准版本建立新的正式轮 namespace/证据 namespace并重建目标树，完成目标侧核验与重封，再进入 §1 的启动日核验。S327 的源侧核验只证明源侧；不得将它记作目标侧通过或启动授权。[来源：S334「启动日条件及当前状态」「最短序列」]

第十七至十九审的限定结论按后继裁定承接，不回退为第十一审全部阻断尚未关闭。第十七审的 D2、最终 F 的 E5 与候选六门限定结论，第十八审的 P/A 已接受格及静态选择边界均保留；第十九审明确不得借设备号口径替换程序、内容或选源。第二十审已关闭正式 `/pa` 选择与主机证明阻断、launcher 双摘要矛盾；当前唯一剩余缺口是正式 policy→seal 尚未绑定实际物化的正式桥。S334 所列第十九审“两项入口问题”是历史待办，不再作为两个未关闭问题重复提出。该桥缺口不是 `st_dev` 漂移，须按第二十审的正式桥绑定非启动证明出口另行办理；本稿不授权补件或更换选件，不要求重开已接受的候选 F/C/A、D2、E5、E1/E56、103 行、P/A 格或见证批次。[来源：[第十七审](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview17.md:1)、[第十八审](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview18.md:1)、[第十九审](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview19.md:1)、[第二十审](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/fix6-validation6-attempt2-rereview20.md:1)]

本修订稿仅依据文件编制，未运行 Go、正式 chain、探针、mount、setpriv 或任何受审工具 CLI。以下命令和流程均未执行。

修订依据：

| 依据 | raw SHA-256 |
| --- | --- |
| 原手册 `.localtools/bodhi-continuation/a7-candidate/x61-launch-control-runbook-20261126.md` | `9db43cc287334b2b329c804b26a2fca712b924f8312799e4b56ec4bce3c0363d` |
| `goals/levnote/hidden_files/tasks/s334-result.md` | `3ee991381b716a4e416bbfc68dc7e0047937736f3612e5b3bb19bea85aa821b4` |
| `a7-candidate/fix6-validation6-attempt2-rereview20.md` | `bd9e9422949808b1d06cef7afbcb27987cd223062e5f9f0043392115c1ba3076` |

原手册以下内容继续适用，除非本修订稿在上表所列条款明确收紧或替代：启动日独占槽与写者关闭、同一控制调用内 bind 与 mountinfo 复核、UID/GID 65534 的独立 SID/PGID、fresh current-control、300 秒 preflight 门、严格串行 preflight→G1→G2→独立 vet→build、失败封存、三份外部 wait 记录及签署。预算数字保持原值。

### 0.1 原手册的历史依据与路径约定

下列摘要为原手册所载历史依据，本轮未重新复算这三份历史文件，不将原手册当时的读取声明写成本轮实测：

| 依据 | raw SHA-256 |
| --- | --- |
| a7-candidate/fix6-validation6-attempt2-rereview11.md，尤其 §6–§7 | 726bfa15d4f96dc6901c09be14d87f99efe89c13ea162d709b5b1a79ced3fb43 |
| a7-validation6-fix6-20261125-02/receipts/controller-65534-admission-probe-fix11.md | 4d284a98a64c1057f1ddd98dfb158ffd1d3660c78f859461960e6863ad84c769 |
| a7-candidate/x44-fix11-landing-runbook-20261126.md | 03d62731462ceedcbc553737bb5001b7896c98b4641b5591b66b42e550bf33ae |

原手册另记载回读原裁定 §6、冻结 external_wait_record.py、FIX10 control-call 及 wait11 三份原件；本轮继承其协议条款，不声称重新读取这些原件。X44 是落地核验至提交静审的准备规程，本稿负责“未来另获 RELEASE 及单独启动授权后至封存交验”，不把历史路径观察当启动日现状。

路径约定：

- BASE = /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation。
- 历史 B = BASE/a7-validation6-fix6-20261125-02，受保护的 attempt-2 namespace；保留不消费。下文执行用 B 必须是后续 Root 为正式轮批准的全新 namespace 绝对路径，不能照抄历史 B。新 namespace、映射、seal、pins 与授权必须一致，不自行选根。[来源：S334「最短序列」；原手册 §5–§6]
- ALIAS = /valwork8-ns，由控制宿主在本次正式控制调用内 bind B。
- PRODUCT = /valwork8；实际 wrapper Go cwd = /valwork8/native。
- CONTROL = `<获准的全新控制证据父目录绝对路径>`；与正式 runs、stage、captures、监督器 output_root 分开。
- SUP_OUTPUT = `<最终获准 control-call 的准确监督器输出根>`；继承名称为 /valwork8-ns/supervisor-output-fix8，仅最终授权可改变，不随 fix 编号自行改名。
- 所有 `<...>` 均为必须由获准版本选择单填入的占位符，不是现有文件、CLI 或授权的声明。

新增证据逐级 no-follow 核父链，文件 O_CREAT|O_EXCL|O_NOFOLLOW，完整写入、fsync、回读后登记 bytes/raw SHA-256/mode/mtime_ns；目录排他创建。碰撞即停，不截断、不删除旧件。协议首次创建的输出根不得由控制方提前 mkdir。控制方自建证据父目录与协议输出根须分别列明。

## 1. 放行后、正式启动前：current-control 核验清单

每行须填写结果、原件路径及 pin、执行者和现场时间；FAIL、UNKNOWN、缺项均阻断启动。历史探针有接受效力的范围保留，但不自动满足本表。

| 项目 | 核验方法与须绑定的内容 |
| --- | --- |
| Root RELEASE 与 X61 启动授权 | 当前为 NOT RELEASE，停止且不得启动。未来先回读 Root 具名 RELEASE 原件并记录路径/raw pin；随后还须取得另一项明确适用于 X61 的启动授权，绑定 namespace、最终版本、对象与范围。只在两项授权均可核且无冲突时继续；RELEASE、准备方 release、旧探针 PASS、静态 PASS 均不单独授予启动权。缺任一项即 BLOCKED，不签 fresh current-control。 [来源：S334「更新效力与授权依据」；Root 第二十审 §三] |
| 最终 seal 与 release | 从 Root 选定版本解析，不按 mtime 或文件名后缀猜测。重算 seal 的 raw bytes/SHA-256，以及 UTF-8、ensure_ascii=False、sort_keys=True、紧凑分隔符、无尾 LF 的 canonical bytes/SHA-256；递归核全部引用、组件 pins/release、全局 release。全局 release 绑定所选 seal，收据绑定双方准确路径和 pin；旧版保留，不能容忍任一已声明 canonical 矛盾。 |
| 实际消费的 input/freeze/tool/env pins | 沿最终 launcher→finalizer→chain→validator/recorder/wrapper 的真实 argv、配置读取点和路径解析根，形成“消费者/读取表达式/实际文件/内部成员/预期与实测”矩阵。核文件自身及内部 bytes/hash/mode/mtime 等声明，不只核 pins 文件自身。专查第十一审 C21 旧 recorder-guard-static-pins-fix2.json 选择问题：最终 chain 必须真实使用已准入新 pins；禁止临时 overlay 或覆盖旧 inputs 通行。新增选择和 chain 字节须已后继重封。 |
| 最新探针 | 绑定最终工具、清单、driver、fixture、原件和收据：真实 65534 标准读取/写准入、监督器 output-root 协议、external-wait smoke，以及 Root 要求的完整 X16 修正验证。核同 boot、同路径、同权限和版本；工具或权限变化须评估影响并重测。缺权限时如实登记，不冒称独立读过 EACCES 内容。 |
| 清单 scope 与计数 | 启动日按实际消费闭包重建获准清单，逐项核 scope。第十一审历史基线为 14 tool＋89 input＝103 required，另24 controller-only＋6 preparation，共133；X44 的134是建议方案，不是新事实。后继新增 pins/seal 必须列差异和实际计数。required 读取/哈希/权限零失败，controller-only 的既定拒绝分账。 |
| 准确有效路径 | 对 B、ALIAS、PRODUCT、SUP_OUTPUT、CONTROL、全部工具/输入/支持目录核绝对路径、祖先类型、symlink、dev/ino、权限及可达性；记录每个逻辑路径→实际对象。禁止在缺文件时改根“找到一份能读的”。区分 ENOENT/EACCES。 |
| 映射与支持树 | 在 RELEASE 及单独启动授权之后，以获准冻结映射在新 namespace 重建目标树。对 17,494 项逐项核源侧固定字段及映射声明的 `destination_metadata`；源与目标各自出具结果、路径、bytes、mode、mtime_ns、SHA-256、`dev/ino` 和目录 manifest，目标侧缺项、额外项或任何固定字段不符均阻断。仅源侧 `st_dev` 按下列专门条款处理；目标 `st_dev` 必须独立记录并与同调用核准源实测值比较，不能用目标值反推期望源值。源侧 S327 结果不替代目标侧本轮全量核验。1836/17058/1400/17494 集合关系不改。linux-cache、XDG 和允许排除域单列来源、计数、权限；历史108项不得照抄为本轮成功。 [来源：S334「写清 st_dev 的唯一例外」「分开源和新副本的身份记录」「更新启动门」；Root 第二十审 §三] |
| `st_dev` 漂移处理 | 本轮不执行现场测量、自动重绑或其它启动动作。未来在 RELEASE 与单独 X61 启动授权之后，如授权明确列出获准物理源，才在同一控制调用读取该源实际 `st_dev` 并保留原始证据；本稿本身不指定/批准物理源。没有明确重绑授权时，漂移只记录差异并停止，不更新 policy/seal、不改变桥选件、不替换选源。源 inode、路径、类型、权限、owner、mtime、长度、raw/canonical 内容均为固定字段。只有 Root 后续明确批准 X61 的受限重绑程序、来源及可变字段，才可另按该授权建立后继选择并重封；实测值不得由待验 alias 反推。新物化目标副本的 `dev/ino` 必须独立测量、记录并重封。 [来源：Root 第十九审 §三；Root 第二十审 §三；S334「st_dev 漂移处理」] |
| UTC/CST 与单调时间 | 保存现场 UTC ISO8601 与中国标准时间 CST=UTC+08:00，均含日期和时区；CST不得解释为美国中部时间。同时记录 monotonic 值与单位、控制调用 ID，禁止只写“今天”或01:2x。后续预算只用同 boot 的单调时钟。 |
| VM/boot 与控制宿主 | 保存 VM/运行实例标识、hostname/可用实例依据、/proc/sys/kernel/random/boot_id，标明不可取得字段。历史 boot 7dcdbe39-fd75-47d6-b469-9585e71233d1 仅作历史，不默认为当前。 |
| 身份/补充组 | 在真实执行身份下保存 id、/proc/self/status 和 groups；正式 supervisor 与 chain child 的 UID/GID 均必须为 65534/65534，且各自具有独立 SID/PGID（通常 PID=SID=PGID），与控制父及其它受管组隔离。启动前核获准的身份与 session 创建配置；每个 child 创建后、进入 preflight 或其它受管操作前，立即从真实 `/proc` 读取并核验 PID/PPID/PGID/SID/starttime/boot/UID/GID/groups/cwd。实际补充组须与批准 argv 一致。历史 fix11 groups=[]。`--clear-groups` 不得登记成 `[65534]`；若获准协议要求 `[65534]`，须明确采用 `--groups=65534` 并重新核验。 |
| 写者/formatter/排队关闭 | 收齐所有源、工具、pins、seal、映射的写域所有者关闭 ACK，登记 formatter、自动保存/生成、异步排队任务已停；结合任务/进程清单、锁及启动前后 pin 比对验证，不能只靠一次 ps 推定无人写。后继变化立即使本收据失效。 |
| Go 与 validator 独占串行槽 | 保存槽/锁 ID、实际 owner PID/starttime/boot、获取 UTC/monotonic、排队清空记录、所有者 ACK 和范围；覆盖正式 Go、validator 及会扰动输入/输出的任务。不并行跑诊断、补测或其它 namespace 的竞争验证；锁持有至全组收尾、wait 和封存完成。 |
| bind 归属 | 记录本次有 mount 能力的宿主控制者、调用 ID、mount namespace ID（/proc/self/ns/mnt）、B 与 ALIAS 的 `dev/ino`、源物理对象 `st_dev` 实测来源、mountinfo 前后、挂载/卸载职责和无竞争使用者 ACK。必须在同一正式控制调用中完成 bind→复核→fresh current-control 签署→启动；准备期 bind 收据不能替代。目标侧对象身份另列，不得用源侧 `dev/ino` 代签。 [来源：S334「分开源和新副本的身份记录」「最短序列」；原手册 §1、§2] |
| 空间/inode | 对 PRODUCT、cache/tmp/telemetry、XDG、CONTROL、SUP_OUTPUT 所在文件系统保存 df -h、df -i、可用 bytes/inodes；按获准容量计划说明阈值与余量。不臆造固定容量；计划未给出可判断的余量要求则先补齐控制依据，不启动。 |
| 权限/准入 | 用真实65534逐项核祖先可遍历、required可读、被执行工具可执行、输出父可写/可读回、rw/noexec 与策略限制。核8个既有外部输出父域及后继新增域。同目标 recorder/manifest、根碰撞与symlink拒绝、output-root协议按最新探针交验；不为controller-only普遍chmod。 |
| 首次排他创建 | 启动前 lstat 正式 B/runs、各stage/captures及 SUP_OUTPUT；明确必须不存在的对象，连dangling symlink也不允许。正式目录由真实链/入口首次排他创建，不能为了“测试可写”预建。已存在先核来源，绝不删除来恢复“未消费”。 |
| 监督/接管/持久化边界 | 逐 worker 角色核真实 owner、registry发布与扫描根、登记ACK、组外存活接管者、父wait或非子UNKNOWN责任、信号与deadline；含 receiver/publisher/raw/after 等跨输出域。外部 wait 和收据写入也有独立控制边界，不能只有工具内部timeout。 |

签署顺序：先固定获准对象与证据闭包，再核现场和实际 bind，最后在正式 child 启动前创建全新、具名、不可覆盖的 current-control。该收据必须绑定有效 Root RELEASE、单独 X61 启动授权、最终 seal raw/canonical、实际消费 pins、源侧和目标侧分账的映射结果、最新探针、身份/boot/时间/槽/bind/容量记录及签署者。若同调用内无法完成有效核验与签署则停止，不倒签；准备期或旧调用收据不得充当 fresh current-control。不填未来 PID 或尚未发生的 PASS。 [来源：S334「更新效力与授权依据」「分开源和新副本的身份记录」；Root 第二十审 §三]  

授权边界：本手册不批准重绑、policy 内容变更、桥选件变更或新来源选择。现场 `st_dev` 差异只生成观察记录并触发停止；没有针对 X61 的后继 Root 明确授权，不执行生成器、重绑程序或任何会改写选择/seal 的动作。 [来源：Root 第二十审 §一、§三]

启动后 PID/t0、准入和收尾事实分别追加为新建后继收据，引用 current-control pin；不得回写启动前签名对象。保持 seal→current-control→launch/after/wait→交验索引的单向依赖，不将未来结果反填进旧 seal。

## 2. 同一宿主控制调用内的启动序列

1. 控制宿主持有独占槽并核写者关闭。确认 Root RELEASE 与另行 X61 启动授权均适用于选定 seal、工具、namespace 和 B；任一缺失即停止。为本调用建立全新 CONTROL；记录宿主身份、boot、mount namespace、UTC/CST、monotonic。
2. 核 ALIAS 无他人使用、无来源不明挂载，不盲目 mount 叠盖。仅在未来单独 X61 启动授权明确列出获准物理源后，才可在本次正式控制调用中从该源实测并记录 `st_dev`；若与冻结值漂移，仅记差异并停止，不自动重绑定或改变 policy/桥选件。没有该项授权时不得自行选源或现场操作。由获准宿主在同一调用内执行 mount --bind B /valwork8-ns；保存本调用自身 `/proc/self/mountinfo` 前后原件、findmnt 结果和 B/ALIAS stat，核可达的准确挂载、目标、FS root、rw/noexec 及路径。源侧与目标侧 `dev/ino` 分栏记录；目标副本按获准映射单独全量核验并重封。任何源/目标字段不符均停。
3. 同调用中以获准 65534:65534 身份核 ALIAS cwd、required 读取和写准入；读取控制者真实凭据、namespace 与 `/proc` 身份，并核对获准 supervisor/chain 的 UID/GID、补充组及独立 session/group 创建配置。此时不声称已读取尚未创建的 child 身份。核正式 runs、stage、captures、SUP_OUTPUT 未消费；签署 §1 全新 current-control。任何变动或跨调用丢失归属保证均停。
4. 由已固定 pin 的真实父控制器启动获准 supervisor；控制父/监督器/接管者均在 chain PGID 外。supervisor 创建后立即读取真实身份，确认 UID/GID 为 65534/65534、补充组符合批准 argv，且 SID/PGID 与控制父隔离；任一不符即在受管操作前失败关闭。supervisor 按最终获准接口以 start_new_session=True（setsid）创建 chain；不得绕过 supervisor 直接执行 chain。启动前再次核 current-control 对应授权、对象 pin、bind 与 mountinfo 仍为本调用记录。
5. 在创建 chain 的原控制点记录 t0（UTC/CST/monotonic）；提前紧邻创建取时可保守扣账，禁止延后到首次观察或准入时重置。chain 创建后、进入 preflight 前，读取真实 PID/PPID/PGID/SID/starttime/boot/UID/GID/groups/cwd，确认 UID/GID 为 65534/65534，chain 是独立 session/group，SID/PGID 不与控制父或 supervisor 共享；通常其 PID=PGID=SID，须现场核值。任一身份或隔离条件不符即失败关闭，不进入 preflight。chain cwd=/valwork8-ns，wrapper 最终 Go cwd=/valwork8/native 分开记录，不能只记 ROOT=/valwork8 代替实际 Go cwd。
6. supervisor/watchdog/worker 的每项真实身份与输出归属登记，实际存活组外 owner ACK 后才准许其进入可能挂起的操作。registry存在不等于已接管；须回连 owner 身份、接收时刻、完整集合和ACK原件。登记本身若也由worker执行，该worker同样须先进入受管集合，不能形成未受管启动窗口。
7. 按 §3 观察，preflight 完整材料及最终绑定的完成后准入持久化、复核、消费 ACK 均在原 Dpre 内。此处 `RELEASE/ACK` 专指 preflight 的完成后准入发布/消费信号，不是 Root 治理 RELEASE，也不产生 X61 启动授权。禁止把无发送者/nonce/身份/hash 绑定的 USR1 或迟到布尔值作为许可。 [来源：S334「更新启动门和现场字段清单」]
8. 严格串行 preflight→G1→G2→独立vet→build；每阶段PASS门及收尾完整才开下一阶段。任一失败立即停后继，进入 §5。
9. 无论正常、异常、监督器死亡、登记中或after中中断，已确认存活的组外控制者扫描全部注册根、接管全部组，逐组确认终态与wait责任。正常主进程exit0也不能跳过残留扫描。
10. 完成三条外部wait、身份/组/输出核验、封存和签署；最后释放槽。bind解除仅在没有活动消费者并保存终态后由登记所有者执行；记录解除动作，不销毁namespace或证据。

### 2.1 命令骨架（仅模板，不可直接执行）

先由获准宿主执行以下结构；尖括号均须核准替换，带尖括号的动作不是已存在工具。所有输出经已审的有界、no-follow、排他证据接口保存，不能用普通 `>` 覆盖旧件。

```text
B=<Root获准的B绝对路径>
CONTROL=<本调用独占新证据父目录>
核本调用boot/挂载命名空间/写者关闭/串行槽/目标未消费
保存 /proc/self/mountinfo 为本调用before原件
mount --bind "$B" /valwork8-ns
保存 /proc/self/mountinfo 为本调用after原件
findmnt -T /valwork8-ns
stat "$B" /valwork8-ns
以65534核可达性、required与输出父准入
签署本调用current-control
setpriv --reuid=65534 --regid=65534 --clear-groups \
  sh -c 'cd /valwork8-ns && exec python3 -B "<获准父控制launcher绝对路径>" <获准实参>'
```

若补充组计划不是空组，不照抄 --clear-groups。上面的 launcher 名及其参数是占位，必须取已审真实接口；未具备接口时标 BLOCKED，不现场编写控制器后当作已验收。

以下展示 launcher/监督器的责任边界，不是现成可运行程序，也不授权更改冻结代码：

```python
# 结构示意；<...>均必须绑定最终获准实现。
# 当前进程已是65534/65534，cwd=/valwork8-ns。
supervisor_argv = [
    "<获准python3绝对路径>", "-B", "<获准finalizer绝对路径>",
    "--namespace", "/valwork8-ns",
    "--chain", "<获准chain绝对路径>",
    "--output-root", "<入口首次创建的SUP_OUTPUT>",
    "--destination-root", "/valwork8",
    "--preflight-timeout", "300",
    "--first-anomaly-timeout", "60",
    "--finalize-timeout", "300",
    "--term-grace", "30",
    "--poll-interval", "1",
]
# 仅当最终获准CLI仍具上述参数时可据此形成真实argv。
supervisor = subprocess.Popen(
    supervisor_argv, cwd="/valwork8-ns",
    start_new_session=True,
    stdout=<排他stdout文件描述符>, stderr=<排他stderr文件描述符>,
)
# 此父控制器保留supervisor的真实子关系；不得poll()/wait()/communicate()抢先回收。
# 获准supervisor内部：Popen([chain], cwd=namespace, start_new_session=True)。
# 其创建点固定t0并登记chain真实身份，故chain PGID/SID与supervisor不同。
# 三角色外部wait按§4；实际父控制器最终用os.execve替换自身。
```

本骨架不证明当前 FIX11 finalizer 已满足行为门。若最终获准CLI或启动模型变化，更新选择单、协议和封印后另签，不以模板覆盖真实接口。

### 2.2 登记与全组收尾确认点

每个受管进程建立一行：role、输出域、PID/PPID/PGID/SID、starttime、boot、实际owner及其身份、registry路径/pin、ACK时间/pin、共同deadline、TERM/KILL、父wait或UNKNOWN依据、最终成员/残留。身份从真实/proc读取，/proc/`<pid>`/stat从最后一个右括号之后解析；PID存在、kill -0或推算starttime都不算身份核验。

确认点：启动前控制接线已验证；每worker危险操作前登记ACK；每阶段结束核该阶段所有组；supervisor异常由已登记存活组外owner接管；最终跨输出域全量扫描，列所有worker和owner，不只chain/supervisor/watchdog三个角色。未知身份失败关闭，不能把空列表或新boot的空进程表当旧组零残留。

## 3. 时间预算与阶段门

所有预算在同boot单调时钟上扣账；阻塞I/O、身份读取、信号核验、poll/sleep、fsync、raw保存、接管和收据都计入对应原截止。每次传入的timeout不超过剩余时间；到期禁止再开新固定小预算。秒/纳秒/毫秒显式标单位。

### 3.1 t0起300秒preflight

Dpre=t0_mono+300s。以下是最坏串行分段的预算安排，不要求提前完成后故意等到分段边界：

| 分段 | 上限/累计约束 | 完成条件与控制动作 |
| --- | --- | --- |
| 创建chain、身份/guard-start/有效env采样 | 从t0即开始扣账 | 起步及I/O耗时占用同300秒，不能记在表外。 |
| env命令 | 本命令≤120s，且不超过Dpre剩余 | 获准wrapper与实际cwd，完整stdout/stderr、真实exit。 |
| version命令 | 本命令≤120s，且不超过Dpre剩余 | env失败即走失败收尾；不为跑完version延长总时限。 |
| 校验/telemetry/guard-end/ended/联合输入准入/发布与消费ACK | 若env与version各用满120s，理论余量至多60s；起步及其它耗时还须扣除 | 报告PASS、所有持久化和实际消费者在Dpre前完整通过，才进G1；没有另加60秒的权利。 |
| 控制观察 | 从t0至完成/失败，间隔≤30s，最后一次不晚于Dpre | 保存观察时刻、进程/组、raw进度、heartbeat、阶段和异常；不能连续做两个120秒命令而无人观察。 |

完整门必须同时具备：env/version各自完整raw和真实exit0；新校验PASS；有效env/根路径/UID/GID/telemetry符合获准计划；guard-start、guard-end、ended；合法存活成员与预检子进程收束；联合输入和已落盘的完成后准入全部通过。准入绑定run/nonce/boot/chain PID/starttime/材料hash/原D，生产消费者核完整状态及deadline，不能只看“文件能读”或COMMITTED false仍继续。

到Dpre仍缺项、任一非零/漂移/监督异常，立即失败关闭后继；不得迟到进入G1，也不得在预检结束后再等一个300秒。

### 3.2 产品阶段（严格串行）

| 阶段 | 原inner | 本阶段outer | 进入下一阶段前的门 |
| --- | --- | --- | --- |
| G1 | Go test -timeout=300s | 900s | 73身份全PASS，逐名/包及本阶段guard/after齐全。 |
| G2 | Go test -timeout=300s | 900s | 5369身份=5365 PASS＋原4 SKIP，27包；JSON/printed双轨、逐名RUN/terminal与包分账、40键/151 required及guard均通过。 |
| 独立vet | 不凭空增加Go test inner | 900s | 独立真实exit0，raw和阶段收尾齐全。 |
| build | 不凭空增加Go test inner | 900s | 真实exit0，raw、guard/after和最终全组终态齐全。 |

“四阶段outer900”指每阶段各900秒，不是四阶段共享900，也不是每个worker各900。阶段路径、argv、环境、40键别名及实际消费pins须与获准计划相符。不跑go test ./...，不扩大到历史handoff源码；六产品根按冻结计划。outer timeout、工具错误与产品失败分账，不调整原inner/outer或SKIP换PASS。

### 3.3 首错、收尾、TERM与外部I/O

ta=同一异常首次发现的monotonic，Dfirst=ta+60s，Dclose=ta+300s。原则上60秒内落首错，300秒内完成可取得收尾；失败写入、接管、后续异常不得把ta移后。

| 操作 | 预算规则 |
| --- | --- |
| 首错与raw保全 | 立即开始，原则≤60s；单流stdout/stderr、零路径、二次timeout和UNKNOWN身份所得字节均保全。落盘失败保留实际错误/已有字节，不报CAPTURED。 |
| capture/151、manifest、telemetry、JSON/printed与包分账、组终态 | 在同Dclose内各自作有限独立尝试。某项异常不提前return跳过其余；remaining<60s也不能整组跳过，登记每项尝试/耗时/未取得原因。 |
| TERM→必要KILL | 信号前核boot/starttime/组归属；TERM宽限≤min(30s, 剩余可用时间)，为KILL、wait、终态留余量。绝不在原D过后另开固定TERM或零残留窗口。 |
| wait/poll/输出/fsync | 继承对应绝对截止；sleep≤min(轮询间隔,剩余)。外部写入/发布也受组外控制者有界监督，工具内部wait-timeout不覆盖文件系统挂死风险。 |
| 接管与最后收据 | 沿同Dclose，不在supervisor死后、worker转移后或最后签名时重开300秒。D到期后记录超时/缺项；以后补记只能是具名事后观察，不能追记为按时完成。 |

## 4. 三条正式外部wait记录执行协议与签署

### 4.1 准备与共同约束

采用最终获准external-wait真实字节和control-call，固定工具pin、解释器、完整argv/env/cwd、输出父域、角色和实际身份来源。历史FIX10协议supervisor wait上限30s，chain/watchdog各5s；本次均再裁剪到共同剩余预算，不因等待开始较晚而延长Dclose。

三角色输出各为全新排他文件，另存stdout/stderr、工具真实exit、开始/结束UTC/CST/monotonic、输出写入结果和回读pin。工具status、terminal_status、wait_status、signal、wait_error分别登记；工具exit0不能改写为WAITED或目标exit0。程序输出写入也可能阻塞，须预先接通存活组外控制者的deadline与清理职责。

原件中wait11-parent/timeout/nonchild是历史smoke，角色名即便写supervisor/chain，也不得用作本次三角色正式收据。

### 4.2 supervisor：真实父进程execve

真实父控制器启动supervisor后保留未回收子关系，保持SIGCHLD可wait，不设置自动回收，不调用wait/Popen.poll/communicate，不另开CLI冒充原父。可依据/proc状态、heartbeat和独立监督判断时机；外层控制者须保证父控制器挂死/退出后的接管与实际wait责任。

在supervisor身份仍可核、终态或即将有界终止的约定点，由该同一父进程执行：

```python
# 在获准launcher内部，S_*取本轮真实记录。
# budget=min(30, max(0, Dclose-time.monotonic()))；必须已安排剩余善后责任。
argv = [
    "<获准python3绝对路径>", "-B", "<获准external_wait_record.py绝对路径>",
    "--pid", str(S_PID),
    "--starttime", str(S_STARTTIME),
    "--boot-id", BOOT_ID,
    "--role", "supervisor",
    "--wait-timeout", str(budget),
    "--require-parent",
    "--output", "<全新supervisor-wait.json绝对路径>",
]
os.execve(argv[0], argv, <获准有效环境字典>)
```

不得使用“fork一个wait CLI再让它wait supervisor”；execve替换原父保留PID/亲子关系。外部控制记录须核identity_before.ppid=caller_pid=原父PID、boot/starttime一致。只有真实waitpid成功取得状态才记status=WAITED及EXITED/SIGNAL。

UNKNOWN_NOT_PARENT、WAIT_TIMEOUT、WAIT_FAILED、身份不可读等照原件保留，不升级成功；有界工具退出不代表supervisor已回收。execve前已存活的组外接管所有者须持有明确ACK及真实父/获准subreaper接线，负责未完成的终止与wait；没有该责任链即启动前BLOCKED。

### 4.3 chain/watchdog：非子进程不伪造wait

在登记身份后、共同预算内的获准观察点，由chain组外的独立CLI调用，分别使用真实PID/starttime/boot；不加--require-parent：

```text
<python3> -B <external_wait_record.py> \
  --pid <本轮chain_pid> --starttime <本轮chain_starttime> \
  --boot-id <本轮boot> --role chain --wait-timeout <min(5,剩余秒)> \
  --output <全新chain-wait.json>

<python3> -B <external_wait_record.py> \
  --pid <本轮watchdog_pid> --starttime <本轮watchdog_starttime> \
  --boot-id <本轮boot> --role watchdog --wait-timeout <min(5,剩余秒)> \
  --output <全新watchdog-wait.json>
```

实际非子结果通常UNKNOWN_NOT_CHILD/wait_status=UNKNOWN；已消失或不可读则保留实际UNKNOWN_PROCESS_GONE_OR_UNREADABLE等状态，不重跑拼WAITED。若某角色从未启动，列NOT_STARTED及原因，不拿其它PID填表。

三条外部观察不替代实际父的chain/watchdog wait、所有worker逐组TERM/KILL和终态。非子UNKNOWN可忠实履约，但不能据此宣称已wait或零残留；实际回收与残留结论须由具名真实owner原件另证。

### 4.4 最后签署

1. 收齐本轮三角色原件及所有worker收尾、父wait/UNKNOWN、信号和残留，不筛掉失败。
2. 回读JSON/原始输出，核身份、亲子关系、工具exit与目标wait结果；记录缺项、超时、外部I/O失败、接管和不可证明边界。
3. 原件需归档时create-only复制，逐字节回核，保存原路径；计算归档对象元数据和raw pin。
4. 对controller-evidence索引先保留旧精确快照；仅在另有授权时扩展活动索引并保留旧键/值。本任务create-only默认使用具名后继索引，明确活动pins.json未切换；不将索引自身内嵌造成自引用。
5. 最后签署具名launch-after/wait控制收据，绑定current-control、launch、原件索引、新旧版本关系、执行者、UTC/CST/boot和完整状态。签署不能把MISSING/UNKNOWN改成通过；交Root只读验收。

## 5. 失败即封存及Root交验

### 5.1 封存判据与收尾

一旦尝试消费B，包括已开始正式入口执行，即使在runs创建前因静态工具拒绝而失败，也按保守口径登记CONSUMED/FAILED并停用本尝试，不以“runs还没有”获得重试许可。失败、中断、timeout、准入不全、持久化失败、监督器失联或身份UNKNOWN均立即停止后继，执行同预算独立收尾。

- 不在同B补跑preflight、单例、某阶段或wait来挑成功；不重启、不覆盖raw、不拼旧PASS、不倒填guard/ended/exit。
- 保全首错与全部raw，包括单流、已读但保存失败字节和中断原件；记录输出声明路径与实际文件、长度、hash、错误。
- captures做完整after inventory：40键别名/151 required的已有、missing、extra、重复、损坏均列；未进入阶段写NOT_STARTED，不冒称151已齐。
- manifest-after保留实际可读元数据和差异，即使输入漂移；telemetry、env、guard、JSON/printed逐名RUN/terminal和27包分账独立尝试。
- 对全部注册组按身份核验后TERM/KILL、实际父wait/非子UNKNOWN、残留逐组登记。harness救援与被测接管分开，不把善后成功追认被测控制成功。
- 工具/控制/环境失败与产品FAIL分账；环境分类不能抹掉已发生产品FAIL。所有缺项留MISSING/IRRECOVERABLE/UNKNOWN及原因。
- VM替换、重启或SIGKILL令原时限内收尾不可取时，首次可核盘另建中断收据，列最后可见时刻、旧/新boot、幸存证据及hash。它是事后观察，不是旧boot完整AFTER或按时收尾。

封存采用具名新收据及证据清单，不通过递归chmod、删除、移动旧件或改mtime实现。输入/期待/断言/SKIP/原超时/mapping及旧证据保持原状。需下一次尝试只能由Root另行裁定全新namespace及完整重封，不在本手册授予自动重试。

### 5.2 提交Root的材料清单

| 材料组 | 必交内容 |
| --- | --- |
| 入口与治理 | 总状态、准确请求、Root RELEASE 原件及pin、单独 X61 启动授权及pin、第十一审继承边界、所有FAIL/BLOCKED/NOT_EXECUTED/UNKNOWN清单；两类授权分别核验，不合并记账。 |
| 最终版本闭包 | 选择单、实现/original/完整diff、最终seal及raw/canonical全引用报告、组件与全局release、实际消费input/freeze/tool/env pins矩阵，真实入口pins选择证据。 |
| 启动前控制 | current-control及pin，最新探针/X16/权限补记、清单scope，17,494项源和目标分别核验与目录manifest、支持树、源 `st_dev` 获准来源及实测（如适用）、目标 `dev/ino` 与重封、UTC/CST、VM/boot、写者关闭、串行槽、容量/权限准入。 |
| 同调用启动 | 完整控制调用清单及pin，mount namespace与mountinfo前后、bind归属、源/目标分账的dev/ino/路径可达，实际argv/env/cwd，真实65534/65534、补充组及独立SID/PGID，supervisor/chain/watchdog身份、t0与Dpre、全部worker registry与owner ACK。 |
| 运行门证据 | preflight完整raw/exit/validation/env/telemetry/guard/ended、完成后准入发布/消费ACK；G1/G2逐名与包、JSON/printed双轨、40键/151、vet/build独立exit和各阶段after；未执行明确登记。 |
| 时限与收尾 | 观察时间线、首异常ta/Dfirst/Dclose、各操作耗时与剩余、raw失败、capture/manifest/telemetry/分账独立尝试、TERM/KILL、全组成员终态/残留、父wait与接管证据。 |
| 三角色外部wait | supervisor/chain/watchdog本轮JSON、调用/身份/工具stdout-stderr-exit、亲子关系核验、输出pin；UNKNOWN不删。它们与worker全组收尾材料同时提交。 |
| 封存与签署 | 新建索引/旧索引快照、真实增项差异、最后签署控制收据、失败/中断封存和事后观察、槽释放/bind解除记录及未完成边界。 |

Root最终只读验收；控制方签署不等于产品或正式发行接受。材料不完整也须交真实失败集合，不能等待补跑再换成总PASS。

## 6. 重启、版本变化与槽移交：重核另签

| 触发 | 处置 |
| --- | --- |
| 启动前重启/VM或boot变化 | 作废旧现场current-control有效性；重核实例、时间、所有路径/挂载、全量映射/支持树、身份权限、空间/准入和最新探针，重新获取槽，另签新current-control。历史收据只作历史。 |
| 工具/输入/env/pins/seal/release、控制接口或权限变化 | 停止启动；记录前后pin和影响范围，受影响探针/smoke重测、后继重封，交Root判断原授权是否仍适用；没有明确适用授权不启动。R11入口选择不得靠临时覆盖修复。 |
| 槽/控制者或bind所有权移交 | 移交双方登记boot、PID/starttime、锁/队列、写者关闭、mount namespace/bind、活动进程/registry/ACK、预算与责任；重核本表并另签。新控制调用仍须满足同调用bind核验和启动，不沿用他人旧挂载截图。 |
| 已消费后发生上述变化或控制断联 | 原尝试立即失败/中断封存；存活组外owner仅按原D接管收尾，不因移交或重启重开预算。不用新boot重新启动旧B；后续尝试另请Root明确裁定。 |
| 仅后来具名补充说明 | 不改旧原件；标明事后观察时间、范围和未知项，不将说明追认为旧准入、WAITED、PASS或按时完成。 |

## 7. 本轮修订结论与仍待裁定事项

本次 S334 五组待改项均已写成带来源的执行条文；原启动日门、阶段顺序、失败封存、三份外部 wait 签署要求及全部预算数字保留。本稿没有尚待 Root 决定的文案解释项。

仍待 Root 决定的是运行授权而非本稿内容：第二十审所述正式发布桥绑定缺口关闭后是否发布 RELEASE；此后是否另行给 X61 明确启动授权；若将来要求处理 `st_dev` 漂移，还须明确授权的物理源、受限重绑程序和可变字段。在这些决定作出前，X61 保持未启动状态，不签 fresh current-control，不消费正式输出，不执行自动重绑定。 [来源：Root 第二十审 §一、§三；S334「最短序列」]

未执行状态声明：

```text
DOCUMENT_ONLY_READ_ONLY_PREPARATION
CURRENT_CONTROL_NOT_SIGNED
FORMAL_CHAIN_NOT_STARTED_BY_THIS_TASK
GO_NOT_EXECUTED_BY_THIS_TASK
ROOT_LAUNCH_AUTHORIZATION_NOT_GRANTED_BY_THIS_DOCUMENT
```
