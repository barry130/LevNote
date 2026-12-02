# S362 · X61 live-v1-20261128 交付报告

日期：2026-11-28。构建者：星驰（S362）。状态：**候选交付，需另报 Root（R33）确认 B 设计；未进入正式轮**。

本报告严格把两部分分开：**A 是只启用 live 入口的版本，继承 R32 的载体例外边界；B 是新写的 live Runtime 与独立外层，属于 R32 明确要求另报 Root 的新增设计，不能用 A 的例外覆盖。**

## 读取范围与边界

已读取并按原字节登记：

- R32：3,650 bytes，SHA-256 `0fda29d93db388b3660b9c727a5ec14ab66dc621e26c78db0b69c196285b9d35`。
- R31：8,119 bytes，SHA-256 `6fbb258155e978ea182e84a4d41f5160c16ff6696e90b7f1421fe4ee1898ef63`。
- S360 R30 修正执行包：31,903 bytes，SHA-256 `6e407d27b0e0f1138c0c3417def3b3f48ff758adf567d836ad94901eab95ce24`；其中包含组外监督的 §2.2–§2.5 约束。
- S357 执行包：61,680 bytes，SHA-256 `38941665695604ba2c7c1c63c1df1c6866771f12656336063b733331a0d89454`。
- 可用的 X118 报告 `tasks/x118-result.md`：12,776 bytes，SHA-256 `a1b7599ed3d606e37759b86d043f8e6bf6c0a5b75055ca5a850a6f557c52863`。
- X118 `x118-result-full.md` 在工作区不存在；没有把缺失路径当作已读或已通过。
- v3 的 `design-v3.md`、`capability-inventory.md`、`x117-f01-f10.md`、`x61_v3_session.py` 与 `evidence/self-test-07/` 均按 v3 原件读取。v3 脚本基线为 50,910 bytes，SHA-256 `101a90221690a1318e3f8cdab2727b1ca9bdf6b551dbdfb4c5cfb2f5c48720ad`。

上述输入副本和九字段 pins 见 `live-v1-20261128/inputs/governance/pins.json`。v3 输入目录用硬链接只读复用，未改动 v3 原字节或原归档。

## A：仅启用 live 入口的版本

文件：`live-v1-20261128/x61_v3_session_live.py`。

A 由 v3 脚本复制得到，唯一行为变化是移除 `--live` 的固定拒绝；自测中的对应断言从 `LIVE_MODE_REFUSED` 改为 `LIVE_MODE_ENABLED`，这只是入口行为的配套断言。没有把 Runtime、registry、writer 或外层逻辑塞进 A。

`A-entry-diff.patch` 只有两个相邻 hunk，且 `A-entry-pin.json` 明列原件、A、解释器的 bytes/SHA-256/`path,bytes,sha256,mode,uid,gid,mtime_ns,dev,ino` 九字段。A 当前 pin：50,800 bytes，SHA-256 `4826c00025d16b220e12b2e5838b69c48e3c02fa4ecf671ffdf30c523f7ad056`。解释器 `/usr/bin/python3.12` 为 8,020,928 bytes，SHA-256 `e50d468e8b0adfb05733f5b87b3cff34829c4a8c1aea50c865aa8bdfe4bb150f`。

用复制后的原始事件输入运行：

```text
python3 -B live-v1-20261128/x61_v3_session_live.py --self-test
exit 0
SUMMARY: cases=48, passed=48, failed=[]
source_streams: pa-stream-01=56, pa-stream-02=663
```

原始 stdout 为 `evidence/self-test-48/stdout`（395,898 bytes），stderr 为 0 bytes；逐项 child stdout/stderr、退出状态、输入 pins 和最终摘要在同目录保存。这个 48/48 只证明 A 的离线回放与 fixture 行为一致，不证明 B 的在线接管或正式准入。

## B1：live Runtime 接线（新设计，需 R33）

文件：`x61_live_runtime.py`。新文件 pin 见 `B-live-pins.json`：当前 24,053 bytes，SHA-256 `b5aa1aee2c9f3d4419776e62a214fe336ad4a54aee527114adcc2618e9d68c64`。

实现条款与位置：

1. `read_events()`（约 303 行）只读取连续的 `event-%05d.json`，稳定读回、核外层序号、nonce、原始 bytes/SHA 和 sidecar 原件九字段 pin；事件 pin 尚未交付时等待，不跳过或拼造事件。
2. `adopt_and_verify()`（约 327 行）在 `P_EXEC_WAIT` 出现时立即采用 `message.wait_deadline`，并与同一 `message.argv` 中唯一的 `--wait-deadline` 数值逐字相等核验；WAIT receipt 只做第二步复核，检查 caller/target 身份、`WAITED`、首次 `COMPLETE` 与原始 wait 状态。收据冲突返回 `DP_ADOPTED_RECEIPT_CONFLICT`，不延长已采用 Dp。
3. `deadline()`（约 377 行）统一计算 `min(D,Dclose,Dp)`。收到 `S_STATE=ACTIVE` 的矛盾或 receipt 冲突即进入 takeover，不等待固定 guard。
4. `read_registry()`（约 203 行）读取 fixture registry 的全部 roots、登记成员、当前 `/proc` identity 与后代枚举；每个成员经过 boot/PID/starttime/PPID/PGID/SID 门。`takeover()`（约 436 行）先关闭后继，按剩余 `min(D,Dclose,Dp)` 余量裁剪 TERM/KILL，至少做两次完整扫描，并逐 syscall 记录结果/errno 类别。
5. `observe_parent_wait()`（约 416 行）只对本进程真实子关系调用 `waitpid(..., WNOHANG)`；非子进程明确写 `UNKNOWN_NOT_CHILD/credited=false`，不伪造父 wait。Z/X 只作终态观察、不发信号；janitor 固定写 `JANITOR_ONLY/credited=false`。
6. 正常完成返回 0；正式失败且接管和证据在边界内完成返回 1；矛盾、未知、异常、余量或证据不完整返回 2。顶层捕获异常统一归 2。

## B2：独立外层（新设计，需 R33）

文件：`x61_independent_outer.py`。当前 11,823 bytes，SHA-256 `5704fd031b46520e972f760639e177bf1d382cc8d2acac5fa063f9ae87d03bfe`；解释器 pin 同上。

外层是宿主侧独立进程，由 `Popen(..., start_new_session=True)` 启动 O；它不是 O 的同进程第二 writer。`x61_independent_outer.py` 自己写 `outer/outer-stream/outer-*.json`、`outer-result.json`、O stdout/stderr，独立做文件 fsync 和稳定回读；O 写 `inner/`，两个目录、进程、会话均分离。外层每 1 秒取一次 heartbeat，失联阈值 3 秒；失联后独立读取 registry、逐身份门发 TERM/KILL、双扫描，再对自己创建的 O 做真实父 wait。O 终止或没有终件时分别保存真实 returncode 或 `NO_TERMINAL_FACT`，不凭空生成 2。

本候选的外层责任人是 **Bodhi 宿主侧会话控制方**；失效责任是外层自身的 heartbeat 读取、registry 接管、O wait 和独立证据封存。正式调用尚未绑定实际 CALL、O/H 父链、权限、namespace、输出准入和 keeper，因此这里的责任人是新设计登记，不是生产授权。

最终正常对象与接管对象的完整 argv、解释器、owner/failure-owner 和 `formal_launch=false` 记录在 `B-argv-owner.json`，并由 `B-live-pins.json` 固定。

## B3：非正式对象端到端实测

脚本：`nonformal_object.py`（12,873 bytes，SHA-256 `70936cacfc941741af490d48741cf5a52600f8e2a8fd3ceba381dabc241a0518`）。它启动真实 H-like 事件写入、P 父进程、M 子进程和独立 O/外层；未读取或消费正式 B，未启动正式 launcher/PA 链。

正常对象 `object-normal-run11` 至 `run13`：

- P 写入 6 件事件（P_READY、CREATED(M)、P_EXEC_WAIT、WAIT_EXEC_ENTERED、WAIT、P_DONE），每件有独立 create-only pin sidecar。
- O 实际读到完整 registry roots（supervisor、worker）和 `/proc` 成员/后代，最终 `NORMAL_COMPLETE`，O exit 0；run13 的 `inner/normal-result.json` 保留最后一次完整 registry 读数。
- WAIT 的真实 wait 由 P 对 M 完成；O 自身尝试 `waitpid(M)` 得到 `UNKNOWN_NOT_CHILD/credited=false`，没有把观察冒充父责任。
- 外层 `outer-result.json` 为 `O_TERMINAL`, returncode 0；O stdout/stderr、P stdout/stderr 与 inner/outer 双流均稳定回读并单独 pin。

接管对象 `object-takeover-run8` 至 `run10`：

- 3 个真实 busy-loop worker，registry 三根 worker root；O 每秒写两次 heartbeat 后停止，外层在 heartbeat age 3.84–4.00 秒发现失联。
- 外层对三个真实成员发 TERM，再按结果发 KILL；保存每根的身份门、syscall 结果、双次全扫描、O 的真实 wait（returncode `-15`），外层 exit 1，独立 outer stream 共 8 件以上原始记录。
- `evidence/nonformal-measurements-final2.json` 汇总每个 run 的原始 registry/command 输入 pin、outer stream 每件 pin、inner/outer stdout/stderr、退出状态和分段时间；该 JSON 当前 32,665 bytes，SHA-256 `676f9231f46908a154e8968aed709b4599c430a487436505db6b7066b9068d38`。
- 证据编号到原始文件九字段 pin 的索引见 `live-v1-20261128/evidence/evidence-index.json`。

新测量得到的最大值（秒）如下：

| 段 | n | max |
|---|---:|---:|
| heartbeat 间隔 | 3 | 1.02190 |
| 失联龄→外层发现 | 3 | 3.97565 |
| 发现→TERM | 3 | 0.07029 |
| TERM→KILL | 3 | 0.27082 |
| KILL→双扫描完成 | 3 | 0.02420 |
| 双扫描→独立封存写完 | 3 | 0.03767 |
| 失联→封存合计 | 3 | **4.32712** |
| 正常 inner O 完成 | 3 | 0.81220 |

按这些新实测重算保护带：`observed_upper=4.32712s`；余量规则为 `max(20%, 0.5s)=0.86542s`；建议在实际最早截止前至少保留 **5.19254s**。这是对象实测保护带，不能兑换正式轮余量，也没有沿用 v2 的 15 秒断言。

环境尝试 `unshare --user --map-root-user --mount --pid --fork true` 返回 1，stderr 为 `cannot open /proc/self/uid_map: Read-only file system`。因此对象实际使用 scratch 目录、独立 session 和真实 `/proc`，**namespace 隔离未证明，不能在正式准入中冒充已闭合**。

## F03/F05/F06/F07/F09 逐项回答

| 项 | 设计条款 | 实现位置 | 非正式对象实测证据 |
|---|---|---|---|
| F03 更早截止/保护带 | 所有轮询、接管、TERM/KILL、扫描、wait、封存都重新取 `min(D,Dclose,Dp)` 余量；无足够余量不另开窗口。 | `x61_live_runtime.py:377,436–476` | `NF-MEASURE-02`：run8–10 失联→封存 max 4.32712s，按新测量重算 5.19254s 建议余量；`NF-NORMAL-13`：正常 Dp/最早截止和完整 registry 原件。 |
| F05 O/H 身份与独立责任 | O 由新 Runtime 实现，外层独立启动并保留 O 的真实终态；正式 CALL、父链、权限和 namespace 仍须现场 ACK。 | `x61_live_runtime.py:203–223`; `x61_independent_outer.py:148–158,218–240` | `NF-NORMAL-13`：O/H-like/P/M argv、PID/starttime/PPID/PGID/SID 与双流；`NF-OUTER-10`：外层独立 session、O wait；namespace probe 明确失败，不宣称通过。 |
| F06 registry/后继/信号/双扫 | 读取全部 registry roots 与 `/proc` 后代，逐组身份门，先后继再 supervisor，TERM/KILL 按余量裁剪，双次全扫描，Z/X 不信号。 | `x61_live_runtime.py:203,436–466`; `x61_independent_outer.py:90,160–190` | `NF-TAKEOVER-10`：三个真实 worker root 的 TERM/KILL/身份门/双扫原件；`NF-NORMAL-13`：完整 registry roots 与成员/后代读取。 |
| F07 heartbeat/全过程 I/O | O 在正常、监督、接管和最终持久化各阶段写 create-only heartbeat；外层 1 秒采样、3 秒阈值，独立保存 O stdout/stderr 和 takeover 流。 | `x61_live_runtime.py:291–295,438–476`; `x61_independent_outer.py:132–139,218–240` | `NF-MEASURE-02`：heartbeat max 1.02190s，失联检测 max 3.97565s，失联→封存 max 4.32712s；`NF-OUTER-10`：outer stream 与 O 双流稳定回读。 |
| F09 排他写入/双流/pin | O 与外层各自 create-only、短写循环、file/dir fsync、稳定回读；两方目录与 writer 分离，主件/raw/流各自九字段 pin。 | `x61_live_runtime.py:52–83`; `x61_independent_outer.py:37–54` | `NF-NORMAL-13`、`NF-TAKEOVER-10`：raw input、inner/outer result、O stdout/stderr、outer stream 每件 pin；`B-live-pins.json` 固定新 writer 来源。 |

这些 F 项证明的是非正式对象，不是正式 G1–G5 闭合。特别是 namespace、生产权限、正式输出准入、正式 ACK、正式身份和正式 D/Dclose 仍未取证。

## 责任变化与仍须本调用实证的事项

相对离线候选，A 只改变入口；B 新增两类实际责任：

- Runtime O 新增事件序号/原件 pin 核验、Dp 两步采用、registry 全根读取、逐组信号接管、真实父 wait 观察、双扫和内层持久化。O 异常、证据矛盾、身份冲突或余量不足走 2；O 被杀或无终件由外层记真实事实。
- 独立外层新增心跳失联检测、O 卡死/写入阻塞时的接管、O 真实终态或无终件事实、独立双流和截止内封存。外层本身的失败责任归宿是 Bodhi 宿主侧控制方；外层没有把 janitor 计入成功。

仍必须在本调用、fresh `current-control` 和正式 child 之前实际证明：

1. O/H/A/P/M 的 boot/PID/starttime/PPID/PGID/SID、argv/env/cwd、权限、SID/PGID 与 namespace 隔离。
2. 原 D、Dclose、Dp、事件交付上界、真实 registry 全根、后继 stop ACK、信号权限和 TERM/KILL 余量。
3. P 的真实父 wait、P 失效后 A 的实际收养/wait；O 和 H janitor 不能替代这些原件。
4. `CONTROL/wait/takeover/` 的实际输出准入、祖先 no-follow、独立 writer、三份签署和失败封存接线。
5. 真实调用的 ACK 顺序、现场身份、隔离、余量、权限和输出准入；任何一项未知都保持阻断。

因此 B 是一份可复核的新设计与非正式对象证明，**不是 R32 例外的自动延伸，也不是生产 root-release/current-control**。请按 R32 版本边界以新 pin、实际责任变化和本报告的缺项另报 Root（R33）。
