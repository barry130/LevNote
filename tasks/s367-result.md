故障存储层未建成，R34 要求的两个样本均未运行（0/2）；本任务尚未完成、不能送 X120。当前沙箱的有效 capability 为零，直接 NFS mount(2) 返回 EPERM，内核未注册 NFS 客户端且没有 NFS 服务端工具，也没有独立健康持久化域；仍缺获准挂载能力、可注入实际 NFS WRITE/COMMIT 响应的故障服务、健康外层持久域，以及慢后返回和到原边界仍未返回两份实测。

# S367｜X61 最终 fsync 阻塞环境验证

构建者：星驰，S367。日期：2026-11-28 UTC。交付路径：tasks/s367-result.md。目标范围仅为 R34 裁定第 1 项。按要求先检查 R34 全文、R31 Q4、R32 Q1.2、S366-FSYNC-01、S364-FSYNC-01、S366-IO-04 及冻结 live-v2 的最终写入路径，再验证当前沙箱的 NFS 路线。新材料只写入 live-v2/evidence-v2/s367-20261128/ 与本报告；没有修改 v3 原件、live-v1、冻结 live-v2 源码、final3、S365 attempt-v5、S366 证据、已接受 PA 六件、已接受八件或 launcher。没有启动正式轮、消费正式 B、预填任何未来身份或签署生产件。

## 裁定口径与冻结写入路径

R34 Q1 采用真实可恢复故障存储及独立健康外层实测，不接受进程 SIGSTOP 作为 fsync 阻塞证据，也不把 ENOSPC 与管道 write 合并计证。Q2 的两个样本分别是实际慢 fsync 后返回、实际存储请求到原边界仍未返回。封存边界只由真实形成并采用的 D、Dclose、Dp 计算；没有 Dp 时不预填。外层须保存真实 wait 或按观察时刻写明 NO_TERMINAL_FACT、实际双流及各自 raw 副本的九字段 pin；完成时间是输出写入、文件与父目录 fsync、稳定回读全部完成后的单调时刻，并须严格早于 B。接管开始、结果开始写入、心跳停止都不能代替这一终点。

检查的冻结代码路径如下。

- source-freeze/live-v2/safeio.py 的 create_bytes()：写私有临时文件，调用 os.fsync(fd)，link 发布并 unlink 临时名，再调用 os.fsync(dfd)，最后稳定回读。可产生真实文件系统请求的两个 fsync 是文件 fsync 与父目录 fsync；最终样本须用内核/NFS 服务端的对应请求记录定位实际被延迟的操作。
- source-freeze/live-v2/x61_live_runtime.py 的 LiveRuntime._seal()：经 create_json() 写结果，再写 seal sidecar，并按 readback_monotonic 与边界比较。
- source-freeze/live-v2/x61_independent_outer.py 的 IndependentOuter._takeover()：接管并回收 registry，等待 O 或保留终态未知，封存 O 双流，再将 outer-result 与 completion-receipt 写到 self.evidence。测试接线必须将独立 outer 的 evidence 放入健康持久域，而将 O 的最终写入落到专用故障挂载。

三份被冻结源件 SHA-256 分别为 safeio.py eaa8ef4fe32cb926b63c33f92055de6f945f46c27d9779b59082ff3f7e71dfe0、x61_live_runtime.py 649cd3e820fa27c32db35ab0092c05df7ffe2e935094211fc4a6da0954071531、x61_independent_outer.py fc42e74d88bf2cd78e3ed6fe79a67166886fa5cd8eb298a9c219501e606627c9。各文件的完整九字段 pin 继续以 live-v2/source-freeze-manifest.json 为准。本任务未对这些源件做任何写入，不需要新源码代。

## NFS 路线与本机前提验证

探测范围是当前执行沙箱，不将其能力外推到任何宿主机或另一台机器。内核为 Linux htch-runtime 7.0.0-44-generic x86_64。进程显示 uid/gid 为 0，但 CapEff、CapPrm、CapBnd 都为 0，NoNewPrivs=1，Seccomp=2；root uid 并不提供 mount capability。

一次初始直接 mount(2) 调用误用了相对目标，返回 -1/errno 1/EPERM。该次仅作诊断，不作为有效挂载探针。随后用绝对目标在现有 mount namespace 中作了一次有效直接系统调用：source 为 127.0.0.1:/s367-fault-export，filesystem 为 nfs，target 为本轮新建的 evidence-v2/s367-20261128/nfs-mountpoint，mount data 为 vers=4,proto=tcp,soft,timeo=1,retrans=1,clientaddr=127.0.0.1。返回为 -1，errno 1（EPERM，Operation not permitted），约 0.000108 秒返回。没有建立挂载。调用因权限被拒，未到达 NFS 服务端，也没有发出 RPC。

交叉检查得到：/proc/filesystems 无 nfs/nfs4；/sys/module/nfs、/sys/module/sunrpc 与 /lib/modules/7.0.0-44-generic/kernel/fs/nfs 均不存在。只读查询 modprobe -n -v nfs 退出 1，原文为 “modprobe: FATAL: Module nfs not found in directory /lib/modules/7.0.0-44-generic”。mount.nfs、ganesha.nfsd、nfsd、rpc.nfsd、rpc.mountd、rpcbind、unfsd、unfs3 均不在 PATH；Python import 检查也没有 nfs、unfs、pynfs、pyNFS、ganesha 模块。/dev/fuse、/dev/mapper/control、/dev/loop-control、/dev/loop0 均不存在，/sys/fs/cgroup/cpu.max 为 ENOENT。NFS 路线因此同时缺少本地可用的 NFS client 注册/模块和用户态服务端；mount 的 EPERM 是直接系统调用的实际失败点。因为权限检查先失败，本次无法证明在可挂载内核下的 NFS 联通性。

工作区所在证据目录是 btrfs，/tmp 是 tmpfs；当前没有可给独立 outer 使用的另一健康持久化域。S366-ENV-01 对设备、capability 与 cgroup 的既有记录与此方向一致；S367 新增的直接 mount 尝试不建立 namespace，也没有重复尝试 mount namespace。完整现场观察和宿主续接清单见：

- live-v2/evidence-v2/s367-20261128/nfs-route-observation.md
- live-v2/evidence-v2/s367-20261128/host-handoff.md
- live-v2/evidence-v2/s367-20261128/live-v2-source-check.json
- live-v2/evidence-v2/s367-20261128/s367-evidence-index.json

live-v2-source-check.json 按 source-freeze-manifest.json 逐项核验 9 个冻结副本，9/9 的九字段完全相符；其 SHA-256 为 f1f04b086529593f85ea9744d7408b088365b60aa62f95efe68bcff0b835aebc。最终证据索引为 8,902 bytes，SHA-256 为 97247e9186a9a77a8bdf6f44dacc14d4a6306f2d6de9a3af24c27af1c21f2369；17 项均有完整九字段 pin。

## 样本登记与未完成项

| R34 样本 | writer、目标与真实文件系统请求 | O/outer 心跳与 wait | B、封存终点与九字段 pin | 状态 |
|---|---|---|---|---|
| (i) 慢 fsync 后返回 | 未启动 O；无 writer、目标文件或 NFS 请求 | 未启动 O/outer；无进程心跳与 wait | 未启动试验，未形成 D/Dclose/Dp/B；无 seal endpoint 或双流原件/raw pin | NOT RUN |
| (ii) 到 B 仍未返回 | 未启动 O；无 writer、目标文件或 NFS 请求 | 未启动 O/outer；无进程心跳与 wait；NO_TERMINAL_FACT 不适用，因为没有启动过对象 | 未启动试验，未形成边界；无 outer 封存、双流原件/raw pin | NOT RUN |

没有生成退出码，也没有以 exit 2 替代未知事实。无正式或非正式故障窗口，无 Dp 值可采用。环境探测不是 fsync 样本。这里没有伪造 O/outer 心跳、writer 身份、wait、文件系统请求、原件/raw 复制件或其 pin。

既有负例保持各自语义：S364-FSYNC-01 是 /dev/full 上最终 write 快速返回 ENOSPC；S366-IO-04 是匿名管道 write 阻塞到界，其中原始总边界那轮迟封存且 O/测试 outer 实际 exit 2。二者均不是最终文件 fsync 的慢返回/未返回，未合并用于第 1 项。本轮也没有执行 SIGSTOP 或以冻结进程替代存储请求。

## 宿主侧接手条件

由于 NFS 路线在本沙箱不可行，停止这里的 mount 尝试，交由宿主侧控制器提供运行条件。须逐项补齐：

1. 有 NFS client 的内核和对应模块、用户态 NFS client helper、可实际启动的用户态 NFS server；服务端可只针对试验请求延迟并释放真实 NFSv4 WRITE/COMMIT reply，并保存 request/reply 与故障控制日志。当前没有 server 程序，不能从本沙箱安装或替代实现。
2. 在 R31 批准的 user/PID namespace 与映射中获得一次获准的 private mount namespace 和 mount 权限；保持映射，不另建 PID namespace 或 PID 1。记录 mountinfo、NFS 版本和选项、server/export/地址、相关端口与隔离事实。当前 syscall 的精确失败是 EPERM。
3. 提供专用、可恢复的故障 NFS export 及不同设备/服务域中的健康持久化 outer evidence 目录；outer 结果、实际 wait/NO_TERMINAL_FACT、两路流及各自 raw copy 必须在健康域完成文件 fsync、父目录 fsync、稳定回读。工作区 btrfs 与 /tmp tmpfs 不满足此项。
4. 沿用冻结 live-v2 final-write 路径，每个样本用新的 evidence-v2/s367-20261128 子目录，保留实际 O/outer 版本、argv/env/cwd、解释器、负载、注册进程拓扑、CPU 配额/affinity、故障接线、CALL 与真实身份。没有实际采用的 Dp 不预写；若源码确需变化，先冻新代并记完整 diff 与 pin。
5. 慢样本须让对应实际文件 fsync 或父目录 fsync 的 NFS 请求真实慢后返回；另一样本须让请求跨越已形成的 B 仍无返回。保存 writer 与文件/文件句柄身份、客户端 syscall 进入/返回、匹配的服务端请求/回复、O 与 outer 各自心跳、outer 的真实 wait 或截至观察时刻 NO_TERMINAL_FACT。
6. 对第二样本保留实际 stdout/stderr、原件与 raw 副本分别九字段 pin。以所有 write、file fsync、parent-directory fsync、stable readback 完成后的单调时刻作为终点并证明严格早于 B。迟到终件、故障解除及清理另账，不能延长或重开 B；无终件不得补造 exit 2。

详细操作检查项见 evidence-v2/s367-20261128/host-handoff.md。异机实测只证明所列新环境中的冻结候选能力；NFS client、server 故障接线、outer 健康域与本沙箱不同，不能替代本机权限、namespace、keeper、余量或现场 ACK 准入。异机材料仍需 X120 独立复审及 Root 确认。当前第 1 项维持 BLOCKED / NOT RUN，G1–G5 状态不变。
