静态编制的八类材料已齐备，可呈 Root 审阅另签（建议先签隔离/观察资格阶段），尚不是已合格、可直接开跑 F/H/P1 的运行件。逐项清单：精确镜像与文件摘要、fixture/种子/回环假远端/dummy、gateway 与出口控制、单一 observer 全文及摘要、静态检查证据、F/H/P1 矩阵、资源预算与停止条件、一次性手册与保全/登记表。仍缺 Root 对本代的真实签署、获权控制方的空白受限 cgroup/专用 tmpfs、实际 namespace/ptrace/无外网出口检查及 observer 正反完整性自检；本代对 shared-VM 线程立即停止，HTTPS/pack 场景兼容性未证，不能跳过资格阶段。本轮全部动态取证 NOT_RUN。

编制者：星驰，S389。日期：2026-11-29 UTC。授权仅 R40(c) 的“批准准备，暂不批准动态执行”。已阅读并封存 R40(c)、S385 隔离方案与行238起的运行件要求、X135 第4项。链 ID 为 `LEVNOTE-CHECKPOINT-GIT-S385-NC1`；资格仍为 `NOT_DETERMINED / GIT_HOLD / QUALIFICATION_OPEN`，R38 四缺口未关闭。

新证据代：[git-nc1-isokit-20261129](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/00-SUBMISSION.md)。只在此新代及本报告创建文件，没有改写既有材料。

|要求|交付与实际状态|
|---|---|
|精确镜像|[01-IMAGE.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/01-IMAGE.md)、rootfs/、image-inputs.json、image-manifest.json、contract.json。656个普通文件、51个链接、共773个图像条目，普通文件90,990,025 B。私有user/mount/pid/net/ipc/uts/cgroup视图、宿主边界及逐文件pin明确；不挂真实仓库/HOME/PAT。|
|fixture|[02-FIXTURE.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/02-FIXTURE.md)、fixture.py/common.py/suite.py。固定公开种子，小/大正文256B/1MiB，A→B及A→D分歧；尚未运行生成任何Git仓库。dummy为公开 `S385_DUMMY_NOT_A_TOKEN`，不是PAT、不可用于真实服务。|
|gateway|[03-GATEWAY.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/03-GATEWAY.md)、gateway.py/bootstrap.py/launch.py。127.0.0.1上的TLS/401/smart-CGI及8999代理陷阱；仅lo、无外路由/宿主socket；检查方法、errno与预期原件已定义，均待另签动态检查。|
|单一observer|[04-OBSERVER.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/04-OBSERVER.md)、observer.py全文359行/20,542B，SHA256 `1ada1407ac1698419b09476aaf11e9d02b2ca42807d017527a40165e849b5edd`。同步exec停点采exe/maps/auxv/loader，记录argv/env/解释器/文件与网络调用、晚加载、父子/退出及守恒；无第二ptrace tracer。源码与12份完整脚本摘要在source-digests.json。|
|静态能力/出口证据|[05-STATIC-EVIDENCE.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/05-STATIC-EVIDENCE.md)、static/。系统状态/LSM/sysctl/cgroup读取、文件/链接/ELF闭包、12脚本AST、5项离线证书正反检查已完成；不是namespace或TLS握手/无出口实测。|
|F/H/P1|[06-CASES.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/06-CASES.md)与JSON共34行，含C1小/大、file FF/NFF/精确回读/缺ref、HTTPS/helper、TLS正反、持续401/erase、错误credential匹配、redirect/drop、无代理环境两消费者。每行预期退出、逐例判据与不能外推范围明确。|
|预算/停止|[07-BUDGET-STOP.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/07-BUDGET-STOP.md)。每域1CPU带宽/300CPU秒、1GiB内存/无swap、64PID、600s、512MiB磁盘、256MiB日志、stdio各16MiB；最多11个单独域，不重试复用。漏进程/截断/未登记执行项/未知映射/超额/意外网络即停、保全、不判通过。|
|手册/保全/登记|[08-RUNBOOK.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/08-RUNBOOK.md)、09-RESULT-TEMPLATE.json、ROOT-APPROVAL.template.json、10-COVERAGE.md。先另签Q/独审，再另签SUITE；每例独立PID/时间窗/argv/env/cwd/原始stdout/stderr/元数据before-after，原始trace→ledger有byte offset/长度/hash；失败原件不覆盖。空签署模板不能授予权限。|

本机静态读数显示：unprivileged_userns_clone=1、AppArmor restrict_unprivileged_userns=1、Yama ptrace_scope=1、当前进程NoNewPrivs=1/seccomp=2/CapEff=0，cgroup.controllers为空。它们不能证明namespace、ptrace、NET_ADMIN或cgroup委派可用。没有启动隔离域来“试一下”。bwrap本地手册表明 --unshare-all含try回退，最终launcher改用逐项强制namespace，并要求实际inode逐项与宿主不同。

观察器资格尚未接受。预检与短命进程、晚加载、logFD不可重开、漏行/截断/错pin、额外helper、空E、外联、线程、超额及observer异常负例均是另签后任务；任一失败保持OPEN、停止依赖项。静态库允许集只是镜像输入集，不是实际加载闭包或发行认证。原libzstd +hatch2字节保留，未换库、未启动NC2。

本轮静态编制中修正三次镜像组装失败（merged-/usr链接、未用Tk依赖、lib64目录）及一次准备脚本AST缩进错误；事实记录在05中。最终输入全集、mode/链接/字节/摘要及源文件镜像副本已回读核对。没有运行Git、fixture、observer、gateway、namespace、loopback或外网socket；没有读取/哈希真实PAT或使用真实仓库/待推片。仅离线生成并解析本包公开测试证书，以及读取/复制/解析静态输入。

封存根：[MANIFEST.json](../.localtools/bodhi-continuation/git-nc1-isokit-20261129/MANIFEST.json)，180,539 B，SHA256 `b24d79ad85e24270f58b7bf77d5c9151030a99049bf62f6dd2049e019218282c`（排除自身）。image-manifest SHA256 `e590be2bca9aaac312c10babb627f3392244970928de0c69f8f3cf05364d7e0e`。包内714个普通载荷文件合计91,750,498 B，另有manifest；所有成员已逐项回读MATCH。三份依据原件摘要亦复核无漂移；S385仍为58,260B / `0c8bcc556ba8b58fb25b28641c708577fe980beb3507eb11b34dc4fb0a0f192a`。

报告实际落盘于项目 `tasks/s389-result.md`。用户所指 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本会话允许写域（仅项目与/tmp），本轮不能声称已送达该目录；需由获权收集方接收本报告。未请求、未取得任何新的动态执行授权。
