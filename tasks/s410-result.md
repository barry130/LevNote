本轮已 create-only 编制 NC1 r3 Q 启动签署包：对象与 X144/R44 逐条对照、宿主/工具身份、host-run 清场责任及监督升级格式、固定 UTC 窗口、十域分配计划与实际分配附录空栏、逐域判定停止规则、R45 不可启动待签提案和原文输入副本。窗口提案为 **2026-11-29T10:00:00Z–2026-11-29T16:00:00Z（6小时）**，预计 R45 于09:30Z完成后起算，待 Root 明签。仍缺 **控制方在呈 Root 前创建十个空独占 cgroup 并逐项回读 hierarchy/device/inode 的真实附录、具名宿主执行/清场责任人与实时进程身份及真实监督/升级就绪收据、宿主 TCB 签认，以及 R45 呈 Root 核对另签**。本轮未启动任何域。

编制者：星驰 S410。本轮只按 R44 裁定一及用户签署包编制指令办件；已先读 HANDOFF、R44全文、r3 15/00、R40/R42/R43、域外 X144 原件及相关冻结合同。项目任务报告落于 `/home/hatch/workspace/projects/LevNote/tasks/s410-result.md`；本轮任务输出目录即用户指定 `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-q-launch-signing-20261129`，未向其它 goals 路径写入。

[签署包入口](../.localtools/bodhi-continuation/git-nc1-q-launch-signing-20261129/00-SUBMISSION.md)；[R44逐条对照](../.localtools/bodhi-continuation/git-nc1-q-launch-signing-20261129/01-OBJECT-BINDING.md)；[十域分配计划](../.localtools/bodhi-continuation/git-nc1-q-launch-signing-20261129/05-DOMAIN-ALLOCATION-PLAN.md)；[实际分配空栏](../.localtools/bodhi-continuation/git-nc1-q-launch-signing-20261129/templates/DOMAIN-ALLOCATION.pending.json)。新包 **MANIFEST.json：7,582 B，SHA-256 `ccfda7ac06a2866813f435bc77a6e9336ddb18cf541b6500680a75b50d6e13a2`，登记34个普通文件（不含manifest本身）**，发布后逐文件字节/摘要回读 MATCH，文件集合无缺失或额外项。该核对是本席位静态自查，不是新增独审或启动签发。

r3 MANIFEST pin **189,804 B / `49e503d2a1320ed9ff73c5ede8da64754206124396d6a058b8d2bdc52555c4c6`**；expected-pins **14,271 B / `d016e3de276cd4c35292c490c9f0f1e11ead0a117bb744a25cdf278b481ea393`**。编制前后 r3 全部 **880成员**路径全集、类型/mode/字节/摘要/链接文本 MATCH，未改冻结代。X144 域外原件 **4,487 B / `6265db55e6d3ee94306a8ecc16cdf75c4d3b5d87370136d1b7f8456127d4745e`** 与 R44 接受值和逐字副本 MATCH；包内旧预任命和S404历史状态原样保留，未回填。launcher三件启动链源码 launch.py、enter-domain.py、bootstrap.py 均引 r3 MANIFEST pin，observer.py和package-image.py也同时绑定。

宿主采集候选：hostname `htch-runtime`，boot_id `4b6fa1cd-f5d5-4fe9-b834-0c2d7df2afce`，kernel `7.0.0-44-generic`；Python3.12.3 `/usr/bin/python3`→`/usr/bin/python3.12`（`e50d468e8b0adfb05733f5b87b3cff34829c4a8c1aea50c865aa8bdfe4bb150f`），bubblewrap0.9.0 `/usr/bin/bwrap`（`e318903862396f96de3df57264e0158682b952fd3fb53ac23d876413e7b30f71`）。本席位只读身份采集与**控制方宿主只读核查，2026-11-29**分源记录：后者确认rw,nsdelegate、0::/及一次空组创建/删除探针dev=30，仅证明分配动作可达；本席位挂载视图为ro，未声称可写或已分配。控制ELF 10项/Python输入573项当前散列静态匹配，不冒作TCB资格。

controller host-run 形态明确为控制方宿主 shell→pin定Python→pin定r3 launcher；清场主体为r3分支一已审路径＋实际宿主执行人。Bodhi仅是升级收件人；责任人/活进程/真实监督收据仍留空待控制方具名，未冒认S410/X144或伪造送达。异常→停止→原件→域外宿主责任人→Bodhi→Root的路线与拟定≤60秒监督告警、≤5分钟送Bodhi、≤15分钟呈Root均已列出，明确后者是待签SLA提案，非R44原有数值时限。

冻结顺序 **POSITIVE、LATE_LOAD、MISSING_ALIAS、DENY_EXEC、UNEXPECTED_HELPER、ARGV_LIMIT、BAD_NET、THREAD、OVERLOG、OBSERVER_ABORT**，run_id原样NC1-R3-Q01..10；逐行唯一新输出路径和cgroup/hierarchy计划齐全，实际device/inode全部null，new_empty_exclusive=false。控制方实际附录预定 `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-q-controller-appendix-20261129-s410`，运行原件另在 `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-q-execution-20261129-s410`，本轮均未创建。创建方法/真实回读格式、每域新tmpfs≤512MiB与独立serial有界目录、1GiB memory.max等冻结限额均明确。包、旧证据和报告不回填，后续真实附录另建封存再呈R45。

R44条件3逐项保持：前域原组清空（含helper退出）＋完整封存＋具名离线续行才可下一域；71/证据不全/身份不明即停，0不等于Q PASS，负例非零不等于预定拒绝原因。27负例形态仍全部NOT_EXECUTED_STATIC_REVIEW_SHAPE/observed_result=null；PID1 namespace清退与EXITKILL单独归因继续OPEN，不阻断Q也不支持SUITE。最多10域、串行不重试，不跳项/换目录补额、不追加第11域；窗口外不得启动。

R45-APPROVAL.proposal.json故意不可启动：authority=UNSIGNED_PROPOSAL_NOT_ROOT、human_verified_signature=false、签名与宿主TCB/实际分配/责任身份等未签。R44不是启动收据，本包不是启动收据，Root核对另签前第一域禁止。

本轮仅静态读取/摘要/文档数据创建及Python/bwrap无隔离参数的版本查询；`bwrap --version`不创建namespace。没有运行launcher、observer、Git（含status/diff）、gateway、kit解析器或故障注入；没有创建/写cgroup、挂载tmpfs、发信号、联网或接触真实仓库/索引/PAT/业务远端。**Q阶段已附条件签发，实测NOT_RUN/QUALIFICATION_OPEN、0域；NOT_DETERMINED/GIT_HOLD不变。SUITE、F/H/P1、真实C1/C2/C3及NC2均未放行。**
