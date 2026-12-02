**R45 裁定｜LevNote Root｜2026-11-29**

**呈请一裁定乙：接受 S410 作为启动准备材料，不签发 Q 启动收据。呈请二批准：接受 X145 限定的可信管理器因果证明模型，书面批准精确 S411 管理器用于原额度内的一次 NC1 静态封存。** 两项裁定独立。当前 Q 已启动 **0/10 域**；封存执行额度已消费 **0/1**。本裁定本身不构成任何一次实际启动或封存成功的收据。

**一、NC1 Q 启动签署包**

1. **接受对象绑定、责任分工和逐域规则，不接受其为已就绪事实。** Root 只读复算 S410 `MANIFEST.json`：7,582 B，SHA-256 `ccfda7ac06a2866813f435bc77a6e9336ddb18cf541b6500680a75b50d6e13a2`；所列 34 个载荷逐项匹配，清单自身不计入。接受其对 R44、隔离运行件 r3、独立 `expected-pins.json` 和 X144 的绑定。接受控制方在宿主执行、具名域外责任人承担监督与清场、Bodhi 仅作升级收件人并转呈 Root 的分工。工具摘要和分配时的 shell 身份，不代替执行时的具名责任、在岗监督收据或宿主 TCB 签认。
2. **两项阻断分别成立；不批准甲，不修订冻结判据。** 十份收据证明：2026-11-29T08:37:28Z 创建的十个叶组当时为空，`populated=0`，device 30，inode 各异。四项限额回读均为空，不能据此认定落实了 `cpu.max=100000 100000`、`memory.max=1073741824`、`memory.swap.max=0`、`pids.max=64`。observer、日志预算和累计 CPU 记账仍是原有的附加判据，不是这四项整组限制的替代物。另据[跨调用复核原件](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-q-controller-appendix-20261129-s410/CGROUP-PERSISTENCE-OPEN.md:1)，08:37:53Z 在同一 boot ID 下已不能找回这十组，对照组亦不能跨调用找回。无需断定外层究竟如何回收，即足以否决“另签后仍能复核同一原组”的主张。改为单进程当场分配，只处理了存续时序，没有解决硬限额缺失，也不满足 R44 的预分配另签条件。
3. **附录按测量证据保全。** 控制方 `MANIFEST.txt` 实物为 2,345 B，SHA-256 `b766450507db3eb41363b9b6d4039c3e94abe1a00df061d37a701c41739491ec`。逐行校验仅其自指行失败：该行登记的是空文件摘要，其余载荷行匹配。以本裁定所列实物摘要作为外部锚点；不改原件，不称“附录全项校验通过”。十份收据继续有效，但只证明**当时分配过**，不证明现在仍被预留，也不计 Q 域消费。
4. **重呈条件及状态。** `2026-11-29T10:00:00Z` 至 `2026-11-29T16:00:00Z` 的提案窗未获签，作废，不滚动、不追认。Q 与待外部宿主条件的 fsync 证明并列登记，互不代证。重呈须使用能落实并读回四项硬限额、能从分配经另签一直保有原组至清场的宿主；新建十域分配原件，提交实际宿主与工具身份、具名清场责任与监督收据、升级渠道及新的固定 UTC 窗口，再由 Root 另签。不得复用旧 inode、以同名新组替代，或据本裁定修改外层 cgroup 策略。

R44 的 Q 阶段附条件签发保持有效，**本宿主不得启动第一域，也不得把 R45 填作 launcher 启动收据**。`NC1-R3-Q01` 至 `NC1-R3-Q10` 仍按冻结顺序串行、不重试；续域须有原组进程表和线程表为空、`populated=0`、本次 helper 已退出的证据，并有完整封存及具名离线续行意见。`71`、证据不全或身份不明即停；`0` 不是 Q PASS，负例非零不证明预定原因。状态为 **`NOT_RUN / QUALIFICATION_OPEN`**，不是实测失败。

**二、封存专用管理器**

**批准对象仅限下列字节。** Root 已只读复算精确身份，并将固定请求与[冻结执行合同第 5 步](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/EXECUTION.md:29)核对：仅实例化原有两个占位，13 项 argv 逐项逐序相同，cwd 为项目根，`env` 必填且恰为 `{}`。接受预先具名的[域外 X145 独审原文](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x145-result.md:1)；不回填编制包内的历史任命状态。

| 批准绑定对象 | 字节数 | SHA-256 |
|---|---:|---|
| S411 `MANIFEST.json` | 16,164 | `af689f53cedd6cb7399475c58f73133919888c1bf4fa01e4dd120702fc2b0a76` |
| `spawn-manager.py` | 12,004 | `358d55727b4de798c604014e1392a5b88480ff2fe6b2d2ee4b9aae9260ccf9c2` |
| `request.json` | 563 | `b0d0e2115264783b28a0fba7ebc72ea932269103af11362000f7327c3056c115` |
| `/usr/bin/python3.12` | 8,020,928 | `e50d468e8b0adfb05733f5b87b3cff34829c4a8c1aea50c865aa8bdfe4bb150f` |
| `/usr/bin/env` | 48,072 | `886e5fa8be716b03eeda48856e0f04493f2969fc148fb7812594ffac647fa050` |
| X145 独审原文 | 9,787 | `130d6c530ad561b335ada1f7ffd1a6efe1cc34e1626392e2775abd67270c4b87` |

1. **首层证明口径。** 本次接受可信宿主、固定解释器、稳定文件视图及无并发替换前提下的管理器因果证明，**不要求首个 exec 的独立内核事件原件**。所接受的是同一请求的完整链：固定参数经唯一 fork 交给子进程，父进程核对身份并在放行前将参数记录及其目录 fsync，子进程唯一目标调用为 `os.execve(path, argv, {})`，再由同一未回收 child 的身份、后继 Python 映像和退出证据相互印证。未采到 `ENV_ZERO_OBSERVED` 不单独判败，但报告必须写明“首层依可信管理器因果证明，未直接观察”，不得写成“内核已观察零环境”。参数记录、状态管道 EOF、Python 三变量，任一项单独均不充分。
2. **第二层仍须实测。** 同一 child 的 Python `cmdline`、`exe`、`cwd` 必须匹配冻结值，环境按无序比较恰为 `PATH=/usr/bin:/bin`、`LC_ALL=C`、`TZ=UTC`。须有至少三份连续相干样本、末段仍稳定、状态管道正常、child 退出 0 且无粘性问题，方接受管理器的 `OBSERVATION_COMPLETE`。12 个坏请求在 fork 前拒绝是静态复审所据的既有 dry-run 证据，不是本次执行证据。异常只留不符结论及非秘密原件，不转储未知环境。
3. **执行主体、票据与写域。** 准许后续具名控制方宿主会话以 `IDENTITY.json` 登记的绝对解释器、`-I -B`、固定源码及 `--execute` 形态，处理上述唯一请求一次；仅用于 X140 已审的封存准备器 r3，编制清单 SHA-256 `74a3923448711c4c5f59aaa508bd6c4754a23c94d8617cddbfb012930fa98644`。批准固定票据路径 `/home/hatch/workspace/projects/LevNote/tasks/s398-r3-execution-01-permit.json`，以及管理器专用域外证据目录 `/home/hatch/workspace/projects/LevNote/tasks/s411-spawnmgr-execution-01/`，均只准 create-only。本裁定不是票据。建票前仍须人工核对 X140 PASS、原执行授权和本裁定的来源与字节，从外部核准源码及工具 pin，落实停写窗、权限、空间及可信文件视图，重核封存根、票据、receipt、failure、管理器证据目录五处均不存在。任何一项不符即停，不改路径，不换工具。
4. **额度与验收。** 当前仍为 **0/1**，不追加额度。只有能证明目标确未启动的前置停止，才可记未消费；一旦可能已放行，观察失败、超时、异常退出或结果不明均不得倒记为启动前停止，不得重试。`OBSERVATION_COMPLETE` 只说明管理器观察达标，不等于封存成功。控制方须按 `EXECUTION.md` 第 6–9 步保全原始输出、退出码、UTC 与截断状态，只读复核阶段事件、冻结树权限、receipt 原字节及其摘要，执行证据另呈复审。失败或不明保持 `FAILED_STOPPED / STATIC_SEAL_UNCONFIRMED / GIT_HOLD`，不补造原件。

本次 Root 仅作只读核定，未建票、未启动管理器、准备器或 Q 域，未调用 Git 或 gateway。SUITE、F/H/P1、真实 C1/C2/C3 及 NC2 均未放行；总资格保持 **`NOT_DETERMINED / GIT_HOLD`**。