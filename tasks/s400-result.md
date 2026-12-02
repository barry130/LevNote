四项修正已在新代静态落实：①镜像预置并逐项 pin `/home/hatch → /work/home`、`/tmp/s389 → /work/tmp`，launcher 删除启动建链，根始终只读；②验证专用 cgroup v2 的分配绑定、挂载/组身份与入组闸门后的实际成员/限额原文，`control.stderr` 与 observer 原始日志合并预算，异常/超额返回具名非零停止状态并要求全域清空确认；③冻结16个短命子进程逐项 birth/exec快照/death、空E的helper ENOENT且无回退/联网、拒绝前解码端点、独立期望pin及complete与逐行账本守恒；④冻结observer稳定身份、存活tracee停点和终止→退出→外层清场时序，observer与bwrap分开，不明身份不发信号，不可区分的EXITKILL归因保留OPEN。新 `MANIFEST.json` 为 **185,403 B**，SHA256 **`bba443bc3a4bd89d15cf08ad80bf4129fdba54feb81c0e1b03c9de6d41aa2ef7`**，登记858个成员、逐项回读MATCH。**仍缺 X142 离线独立复审与重呈 Root 签发**；本轮没有动态执行，资格保持 `NOT_RUN / QUALIFICATION_OPEN / NOT_DETERMINED / GIT_HOLD`。

编制者：星驰，S400。依据：R42“不签发Q，退回静态修订”。已先读R42全文、S389报告与原代运行件。新证据代为 [git-nc1-isokit-20261129-r2](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/00-SUBMISSION.md)，create-only新建；S389原代未改。报告实际写入本次指定的项目 `tasks/s400-result.md`。

|R42修正|交付及可审阅实现|实际状态|
|---|---|---|
|只读根可启动|[01-IMAGE.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/01-IMAGE.md)、image-manifest.json、image-revision.json、rootfs两链接；launch.py无启动建链参数，package-image.py同步预置|静态实物/链接/摘要已回读；启动NOT_RUN|
|限额可证、可停|[07-BUDGET-STOP.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/07-BUDGET-STOP.md)、launch.py与enter-domain.py：statfs cgroup2、mount/root→hierarchy、签署device/inode/专用分配原件；入组后SIGSTOP闸门，实际/proc/PID/cgroup及成员/限额原文匹配才放行bwrap；stderr同管道预算；70 STOP_DOMAIN、71 STOP_CLEANUP_UNCONFIRMED、72 STOP_PREFLIGHT|宿主委派/实际组/限额/清场均NOT_RUN，登记值未分配；日志写失败不得绕过清场，未确认空域不得宣告收尾|
|正反例的具体原因|[11-Q-CRITERIA.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/11-Q-CRITERIA.md)、probe.py/observer.py/verify-log.py、expected-pins.json：索引0–15逐项对应，真实helper缺失路径尝试及-ENOENT，network-denied先落端点/时点再抛错，exec成功必须有对应快照，complete四计数复算|全部正反例与离线派生负例NOT_RUN；普通非零/笼统INCOMPLETE不成立|
|observer异常终止归因|[12-OBSERVER-TERMINATION.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/12-OBSERVER-TERMINATION.md)：boot/run/cgroup绑定、host PID/starttime/NS/exe/source/cmdline与自报交叉核验；真实EXEC停点hold/live TracerPid；经pidfd信号，退出观察及清场前tracee样本，再外层cgroup.kill|未启动/未发送信号。身份不可核验则NO_SIGNAL/OPEN；observer为私有PID1，namespace teardown与EXITKILL无法单独区分，专项OPEN|

[完整差异](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/16-DIFF.md)及16-DIFF.json登记49个载荷内容/mode/type差异，逐项前后字节、SHA256、链接原文可查；MANIFEST与差异文件自身作为封存元数据明确排除递归自hash，差异两文件由最终MANIFEST pin。原Git/DSO字节、E/S别名、TLS、common/fixture/suite/gateway及34行06-CASES.json未换字节。继承的S389静态记录均有来源标注，未冒作S400本轮实测。

新镜像776项：657个普通文件、53个链接，普通文件合计91,014,917 B。`image-manifest.json` SHA256为 `051d3d502700891b48d90bc2363ffa6ef75baad62fe27bbee3cfbdee0a5485ed`。13份源码与镜像副本逐字节匹配；observer源码SHA256为 `ff0ce6a8437260df633629978a684b83891c7ae6057d8f729735a3497b22a13e`。独立冻结的expected-pins SHA256为 `d016e3de276cd4c35292c490c9f0f1e11ead0a117bb744a25cdf278b481ea393`；该期望从未变S389 contract/image提取，不由待检日志计算，尚待X142与Root域外收据确认。包内735个普通载荷文件合计91,971,445 B，另有manifest。

重呈附件已备：

- [宿主控制工具表](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/13-HOST-CONTROL-TOOLS.md)：host bwrap/Python及静态ELF依赖10项，另列573项host Python输入候选的逐文件pin。身份一致性不等于来源认证或实际加载资格，内核/LSM/委派/晚加载TCB仍待独审与另签。
- [UTC窗口表述](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/14-UTC-WINDOW.md)：静态编制开始 `2026-11-29T07:11:12.183463+00:00`，封存 `2026-11-29T07:23:55.262103+00:00`；使用工具内UTC实钟原值，不以文件mtime或环境显示时区换算。动态窗口、X142审阅起止均未填写。launcher要求另签ISO UTC与Unix相等且处于签署边界。
- [逐次绑定格式](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/15-Q-REGISTRATION.md)及JSON：mode/run-id/ordinal、唯一绝对输出目录、专用空cgroup路径/hierarchy/device/inode/分配原件/UTC。实际目录与组字段为null，未假称已分配。Q最多10域：POSITIVE、LATE_LOAD、MISSING_ALIAS、DENY_EXEC、UNEXPECTED_HELPER、ARGV_LIMIT、BAD_NET、THREAD、OVERLOG各一次，再OBSERVER_ABORT一次；串行、不重试。专用锁与consumed独占登记阻止复用；前一域须清空、封存并具名审核才可进入下一已签独立例。**SUITE明确不属Q，本launcher拒绝SUITE。**
- [独审预先任命登记](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r2/17-INDEPENDENT-REVIEW.md)：控制方Bodhi在本简报预先指定 **X142（星驰）**；原简报存inputs/S400-brief.md。状态仅 `APPOINTED_NOT_REVIEWED`，review receipt与起止为null。S400未以同显示名冒认X142，未启动复审代理、未自称已复审。由Bodhi接收冻结件后交付X142离线独审。

静态核对只做文件复制/读取、链接/mode/摘要回读、13脚本AST解析和ELF头/NEEDED字节解析；没有导入或运行本包任何运行脚本。新代858项全部回读MATCH；S389原manifest仍为180,539 B / `b24d79ad85e24270f58b7bf77d5c9151030a99049bf62f6dd2049e019218282c`，其835个登记成员全集、type/mode/内容/链接全部MATCH，无缺项或额外项。原代核对原件与本轮静态核对记录分别存static/original-generation-verification.json、static/s400-static-checks.json。

未启动隔离域、observer、Git、gateway、fixture、namespace、ptrace、网络连接或loopback；未创建/写cgroup、未发信号、未读取/哈希真实PAT、真实索引或业务远端。本轮仅完成可审阅的静态修订件，不签Q，不把R42填成启动收据。EXITKILL归因OPEN及全部动态资格缺口保留；SUITE、F/H/P1、真实C1/C2/C3、NC2均未放行。
