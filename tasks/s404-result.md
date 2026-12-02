两处修正已在新证据代静态落实：①清场以保留的 cgroup 目录 fd 与签署的 device/inode 独立核验原组，诊断读取失败不再阻断对该原组的 cgroup.kill 尝试；身份不明不向替代组写信号，转另签具名外层管理者并向 Bodhi 控制升级。开域前保守置跨 main 状态，收尾写盘/散列/关闭或兜底异常不得把已开域未确认全空覆盖为72，恒保留 **71 STOP_CLEANUP_UNCONFIRMED**，无 finished、无下一域。②异常终止把根 PTRACE_EVENT_EXEC 快照、abort-ready 的指定 tracee_pid/快照引用、宿主所见同一进程的 PID namespace/NSpid/starttime、TracerPid 及小写 t 跟踪停点对应核验，pidfd 后及临发前重读，缺失/歧义/已离开停点一律 **NO_SIGNAL**；pidfd 仅固定 observer 接收者。新 **MANIFEST.json：189,804 B，SHA-256 `49e503d2a1320ed9ff73c5ede8da64754206124396d6a058b8d2bdc52555c4c6`，880 个成员逐项回读 MATCH**。仍缺 **X144 具名离线复审、重呈 Root，以及真实启动另签的宿主身份/控制工具、清场责任人、固定 UTC 起止窗口与逐次分配原件**；当前未签发或启动 Q。

编制者：星驰 S404。授权仅 R43 裁定一的两处静态修订与新证据代，未据 R43 裁定二/三执行其他任务。已先读 HANDOFF、R43 裁定一全文、R42、S400 报告、X142 原件及 r2 源码/冻结合同。新代：[git-nc1-isokit-20261129-r3](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/00-SUBMISSION.md)。通过项目内暂存后 `renameat2(RENAME_NOREPLACE)` 排他发布；没有覆盖已有最终目录、没有硬链接到原代，封存后未再修改本代成员。

|R43失败分支|实际修订及可查原件|边界与未完成项|
|---|---|---|
|诊断失败跳过清场|[launch.py](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/source/launch.py) 的 before-outer-cleanup 诊断在独立 try/except，后续核原组 fd/path 后用 dir_fd 打开并写 cgroup.kill；必要清空读回独立于全统计快照|诊断失败仍要尝试清场；身份不明不写替代组；真实故障效果 NOT_RUN|
|收尾异常盖成72|跨 main 的 DOMAIN_STATE 在 Popen 前保守置 may_have_opened；各 sink flush/fsync/close、hash、result 写入分别捕获；最外层亦按已开/已确认空选择71/70，仅未开可72|原组 procs/threads 空且精确 populated=0，并确认 helper 退出，才可设空；未空恒71。launcher不写finished，下一域额外核前域结果/封存及阻断件|
|清场责任与升级|[07](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/07-BUDGET-STOP.md)、[15](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/15-Q-REGISTRATION.md)及ROOT模板登记实际具名主体/责任人、boot、host PID/starttime/NS/NSpid/exe/cmdline/cgroup、allocation、supervision与escalation_route；缺项在开域前拒绝|Bodhi是控制升级收件人，实际宿主清场责任人尚未分配；没有冒认本席位/X144，也没有伪造通知送达或清空确认。连写盘/stderr失效时仍以71交另签的域外监督管理者|
|发信号前只核任意live tracee|[observer.py](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/source/observer.py)补根EXEC快照seq、实际wait_status、stat/status/starttime/NS/NSpid；ready引用该根并冻结hold截止。launcher核根→ready→宿主唯一指定tracee及t停点，完整序号与时效，pidfd后重枚举及临发前重读|指定tracee缺失而另一个仍被跟踪也NO_SIGNAL；不以pidfd成功替代停点证明。observer仍为私有PID1，EXITKILL与namespace teardown因果区分保持OPEN|

[18-X144-REVIEW.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/18-X144-REVIEW.md)按上述两失败分支将原代码、新代码、接受判据与负例形态并列；review/branch1-r2.py.txt、branch1-r3.py.txt、branch2-r2.py.txt、branch2-r3.py.txt存逐字全文，source-map.json登记源摘要与精确行范围，implementation.diff提供三份实现文件逐行差异。负例表共 **27 项，全部 NOT_EXECUTED_STATIC_REVIEW_SHAPE，observed_result=null**，覆盖诊断EIO/ENOSPC、换组/身份不可读、kill/必要读回/helper等待失败、flush/fsync/close/hash/result/兜底异常、续域拒绝，以及根快照/指定PID/引用/NS/NSpid/starttime/t停点/TracerPid/歧义/hold过期/重读漂移/证明写失败。它们是待复审形态，未冒作测试PASS或动态证据。

与 r2 的[48项差异](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/16-DIFF.md)逐项可查：新增22、修改26、删除0；16-DIFF.json给出旧/新type、mode、bytes、SHA256及链接原文。实际实现仅launch.py、observer.py及对应镜像副本；package-image.py及镜像副本只改generation，contract两份也只改generation。清单/摘要、R43/X142/S400/S404输入副本、任命/合同/交接与静态记录纳入差异。MANIFEST与16自身排除递归自比对，旧件原文另存inputs/R2-*，新16由最终MANIFEST pin。

已接受部分保持：只读根 `/home/hatch → /work/home`、`/tmp/s389 → /work/tmp` 预置链接及根只读绑定；全部镜像外部Git/DSO文件、mode、每条链接及TLS字节不变。独立 expected-pins.json 仍为 SHA-256 `d016e3de276cd4c35292c490c9f0f1e11ead0a117bb744a25cdf278b481ea393`，11-Q-CRITERIA.md、06-CASES.json/Markdown、probe/verify-log/gateway/fixture等字节不变。原Q九模式各一次加OBSERVER_ABORT一次，**最多10域、串行、不重试；SUITE明确拒绝**。仅逻辑run-id换NC1-R3-Q01..10防混代，实际目录/cgroup/UTC均未分配。PID1因果OPEN本身不阻断未来Q取证，也不得据此签发SUITE，未改口径。

新镜像仍776项：657文件、53链接、66目录，普通文件合计91,031,084 B；image-manifest SHA-256 `04456d92994f2416eea483b54048920bf555976b1621a47880afbf678ef3f83e`。13份源码与镜像逐字节一致、AST仅解析。launch.py SHA-256 `5eeee58f2a817a8ee6d0c2736f2b02baf3fe45a6154ce357025a7b62d5ffa697`；observer.py SHA-256 `8da9c4a4cd5f535389214ffd13e72e1cd0d7c41e4a64b7e8c53f0938b80f9db7`。静态封存UTC `2026-11-29T08:03:59.189673+00:00`；不是Q动态窗口。

新代发布后再次回读880成员全集、type/mode/字节/摘要/链接全MATCH；S389原代835成员、r2的858成员连同各自manifest仍原样匹配。S389 manifest仍180,539 B / `b24d79ad85e24270f58b7bf77d5c9151030a99049bf62f6dd2049e019218282c`；r2仍185,403 B / `bba443bc3a4bd89d15cf08ad80bf4129fdba54feb81c0e1b03c9de6d41aa2ef7`。X142原报告仍SHA-256 `dd6edfe8322dec8122f09b0153e81e3e9900eb52fc00ac903609540eb804b163`，只复制原文、未改写其结论；R43指出的两处阻断以R43为准。前后核对原件及本席位自查存static/s404-originals-before.json、s404-originals-after.json、s404-static-checks.json；发布后终检由本次工具结果确认。

X144任命已如实登记：[17-INDEPENDENT-REVIEW.md](../.localtools/bodhi-continuation/git-nc1-isokit-20261129-r3/17-INDEPENDENT-REVIEW.md)与review-appointment.json均为 **Bodhi预先任命X144（星驰），APPOINTED_NOT_REVIEWED，review收据/起止均null**。编制者S404未自称X144、未启动复审代理、未自称已复审。由控制方Bodhi收取冻结件后交具名X144离线复审，再重呈Root。

编制过程另如实记录两项恢复：初次 `/tmp` 静态复制ENOSPC，最终r3尚不存在；仅清除本席位该不完整临时副本，改用项目内暂存完成，未动旧证据。静态检查器曾以ast.literal_eval读取含乘法的BUDGET而被拒，之后改用AST结构相等检查，未因此改运行件源码、未执行运行件函数；分别见static/s404-staging-failure.json及s404-checker-correction.json。这些是编制工具事件，不是Q实测FAIL/PASS。

本轮未启动隔离域、observer、Git（含status/diff）、gateway、bwrap/namespace、ptrace、网络或loopback；未创建/写cgroup、未发送信号、未运行任何本包或提取代码，未读取/哈希真实PAT、真实索引或业务远端。只做文件/链接/mode/摘要与AST静态核对。资格保持 **NOT_RUN / QUALIFICATION_OPEN / NOT_DETERMINED / GIT_HOLD**；SUITE、F/H/P1、真实C1/C2/C3与NC2均未放行。

输出路径限制：本报告实际create-only写入项目 `/home/hatch/workspace/projects/LevNote/tasks/s404-result.md`。当前文件写权限只允许项目与 `/tmp`；用户指定的goals任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在可写域，未尝试绕过、未向该目录写入，也不声称其报告已落盘。r3最终证据代位于用户指定的项目路径，已完成发布与静态回读；本报告可由控制方转存至goals指定位置。
