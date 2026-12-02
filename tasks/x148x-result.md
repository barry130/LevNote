X148x  
PREFLIGHT_FAIL  
S463-A9-Base-Freeze-08

reviewer=X148x  
预检运行目录：`preflight-s463m-01`

**目标报告路径为 `tasks/x148x-result.md`，但当前环境仅允许读取，该文件尚未写入。以下为完整复审报告。** 本次没有修改 goals、材料、收据或宿主现场，没有运行 Go 命令、制备器或探针。

材料与技术探针的主要证据成立；不签通过的原因是 **R56 要求的容量、运行期预算及托管作业取证链尚不完整**。宿主报告的退出 0、`failure=null` 和 `REVIEW_PENDING` 均保留，不改写成产品失败。

为缩短定位，下文使用：

- `M`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/`
- `H`：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/host-receipts-s463m-01/`
- `P`：`H/preflight-run/`

三个摘要已独立复算，相符：

| 对象 | SHA-256 |
|---|---|
| material_manifest | `4a2a6b691e37cc3fa73521ab1749d4d00ff6d1b2dc8a326841c99142e57a2e1a` |
| host-binding.json | `f9a732cb9b958c1eeab6f1c7da9d2471390f390367ea9c430fceed53502e1e25` |
| copy-pins.json | `bcc153b6662267d0031850dc65142c2dd8b1a9f0221cb42491a428fc56a85499` |

已读取全部 113 件材料；107 件 manifest 输入、5 件 delivery 所绑定证明文件的内容摘要复算无不符。运行归档中，`artifact-manifest.json/files[]` 的 120 件及 final manifest 绑定的清单、释放收据和 9 件 post-release 证据均复算相符。

1. **身份与收据链：成立。**

   下表各目录的 `identity.raw` 第 1 行均与 `identity.json` 等值；其摘要对应 `launch-ack.json/receipt_sha256`，参数对应 `invocation.json`，PID 对应 `wait.json/pid` 及探针 `stdout.raw`。全部父 PID 为主管进程 **7049**。

   | 探针目录 | PID | wait return_code |
   |---|---:|---:|
   | slot-hold | 7181 | 0 |
   | slot-hold-contend-0 | 7263 | 0 |
   | slot-hold-contend-1 | 7427 | 0 |
   | slot-hold-after-release | 7681 | 0 |
   | slot-fail-hold | 7839 | 17 |
   | slot-fail-hold-contend-0 | 7926 | 0 |
   | slot-fail-hold-contend-1 | 8099 | 0 |
   | slot-fail-hold-after-release | 8349 | 0 |
   | stage-slot-contender | 8517 | 0 |
   | boundary | 8687 | 0 |
   | post-release | 8911 | 0 |

   每条原件均有 `status.Uid=Gid=["1000","1000","1000","1000"]`、`Groups=[]`、五能力集全零、`NoNewPrivs=["1"]`，以及 `same_pid_exec=true`、`privileged_fds_forwarded=false`。各 `wait.json` 的 `wait_completed/expected/cleanup_group_empty` 均为 true，剩余成员、信号为空，`stop_reason=null`。

   实现依据为 `M/drop-exec.py:22–65`：关闭多余 FD，握手 FD 不跨 exec，清空能力与附加组，real/effective/saved UID/GID 全降为 1000，自读身份后等待 ACK，再同 PID `execve`。`P/boundary/stdout.raw` 第 1 行的 `descendant_identity` 另实测子 PID **8690**、父 PID **8687**，身份、能力和 NNP 继承相符。未发现本执行链保留可恢复的 root 身份、能力或特权 FD。

2. **出入守卫及两类处置：分别成立。**

   - **17,401 项双侧守卫成立。** `M/source-attributes.json/files[].original_pin` 与 `M/reference/frozen-inputs.json/files[]` 的既有记录逐项相同；`H/copy-pins.json/files[]` 与其原 bytes/SHA-256 相同，每件均为独立 inode、`nlink=1`，模式为 17,347 件 `0444`、54 件 `0555`。没有把副本物理 inode、时间戳强求成原件值。
   - `P/input-before.json`、`input-after.json`、全部 22 件逐探针进出守卫及 21 件 `guard-live-0000…0020.json`，共 **45 次完整守卫**，均记录 `match=true`、双侧各 17,401 项、provenance 13 项及相同材料／副本 manifest 摘要。`cleanup.json/guard_before_cleanup` 与阶段退出守卫相同，退出守卫先于清理。
   - **裁可 13 项 provenance“原地守卫、不复制”。** 原始 17,414 项恰分为项目 17,401 项及 provenance 13 项，原 pin 未改。定位：`M/provenance-attributes.json/files[]`、`M/command-input-audit.json/rows[]`、`M/common.py:151–166`。28 条静态命令寻址核查不引用这 13 件；制备前后和上述完整守卫均有原地核验。该裁定不要求 UID 1000 访问 goals。
   - **另行裁可唯一 telemetry mode 排除。** 定位：`M/exclusion-attributes.json/files[0]`、`copy_policy`，以及 `M/EXCLUSION-REGISTER.md:7–11`。它不在 17,401 项项目输入中，也不在本代副本及辅助文件集合中；制备器不复制、不生成、不登记为辅助项。`M/prepare-copy.py:115–117,125–127` 检查写槽初始为空及副本排除项缺席；`M/common.py:194–199` 在完整守卫中持续检查副本缺席。源 pin 仅记录排除来源，不被误当作运行期输入基线。

3. **边界实证：成立，证据来自非根进程。**

   `P/boundary/identity.raw` 第 1 行绑定 PID **8687** 的降权身份；同目录 `stdout.raw` 第 1 行记录：

   - 17,401 件副本全部读回并核摘要；副本文件和原件各 **17,401 次**无截断写打开返回 EACCES。
   - **1,889 个副本冻结目录**的 O_TMPFILE 写打开返回 EACCES；原项目输入父目录亦由探针执行拒写检查，代码定位 `M/boundary-probe.py:57–69`。原件父目录检查未单列输出计数，不夸报该计数。
   - 108 件辅助材料读回并拒写，2 件宿主 pin 文件拒写，3 件外部工具读回并核摘要／执行权限。
   - 六个指定写槽各自 `create_write_close_read=true`、`temporary_binary_exit=0`、`revoked_errno=13`、`restored=true`；对应 `cleanup[].removed` 全为 true。

   全周期实现定位 `M/boundary-probe.py:73–93`：创建、写入、fsync、关闭、读回、删除；复制 129 字节静态 ELF 后实际执行；自有目录撤权后写入获得 EACCES，恢复权限后由同一非根进程清理。`P/cleanup.json/objects=[]`，没有把 root 补清理冒充非根全周期成功。

4. **slot 协议：逐项成立。**

   以下原始输出均位于各目录 `stdout.raw` 第 1 行；共同槽位为 **device=42、inode=43093**。

   - 正常持有者 `slot-hold`：PID 7181，`acquired=true`；两竞争者 PID 7263、7427 均 `acquired=false`、`errno=11`、`foreign_unlock_attempt=true`，正常持有者退出 0。
   - 失败持有者 `slot-fail-hold`：PID 7839，`acquired=true`；两竞争者 PID 7926、8099 同样拒绝，持有者按预期退出 **17**。
   - 两组竞争者均在各自独立 FD 上执行 unlock；第二竞争者仍被拒，证明没有误放持有者锁。实现定位 `M/slot-probe.py:12–27`、`M/host-supervisor.py:474–500`。
   - 正常／失败释放后，PID 7681、8349 分别重新取得同 inode。
   - `P/lock-proof.json` 记录主管 PID 7049 持正式槽；`stage-slot-contender` 的 PID 8517 被拒。
   - `P/slot-release.json` 记录 `released_own_description=true`、`lock_path_never_removed=true`；释放后 PID 8911 以非根身份取得同 inode，`independent_release_verified=true`。

5. **四项工具口径：均裁可其技术规则与本轮适用性。**

   - **沉降 pin。** `M/common.py:85–119` 保持最多五次完整测量；每轮 lstat—全内容哈希—lstat，七字段轮内稳定，连续两轮完整结果相同才返回；不稳定轮清除连续性；后续 verify 仍与既有基线精确比较。与直接前代的 `pin/verify` 函数字节比较相同。mtime/ctime 未移除，expected 未刷新。
   - **R57 xattr。** `M/common.py:13–69` 仅允许三个精确名称且值为 `31` 的标记作观测；其余名值严格比较；枚举、读取、日志写入失败均传播。制备 stderr 全流为 **94,709** 条、预检为 **1,745,405** 条，均 COMPLETE，序号连续。45 个完整检查点各覆盖项目原件／副本 17,401、目录双侧各 1,838、provenance 13、辅助副本 108；未以失败代空集。预检解压原始流 SHA-256 为 `1802e41f56c77ab96a406193f9adf8d3a25cac138eada79f5cc1cfb8945321cb`。
   - **扫描器修订。** `M/host-supervisor.py:195–334,360–403` 将例外限定于自家 Popen、专用管道收据、stat 子集及 ACK 绑定的 PID；仅 status-mapping/exe 的 EACCES 可按该绑定处理。未知 Go、stat 矛盾、非 EACCES、缺 ACK 等仍拒绝。相关函数与 S463i 原实现逐字相同；`M/replay/replay-result.json/cases[0…18]` 的 19 项历史谓词结果保持。**本轮实证**另有 `P/process-scans.jsonl` 第 1–3129 行：零扫描失败、零 relevant Go，已绑定子进程的预期读取错误留存；不是拿历史回放代替本轮成功。
   - **S437 宿主适配。** 八个原收集／监视函数逐函数字节比较相同；新宿主入口的实际身份、守卫、等待、锁和清理由本轮原件独立支持。没有继承 S437 的行为通过结论；也没有宣称未执行的正式 test 已验证。

6. **材料一致性和历史账目成立；容量与托管证据未闭合，是本次不通过项。**

   已成立部分：

   - `M/static-cross-check.json` 的 **143 个检查点**按其规则逐项核对通过；321 个 AST 字面量／容器位置与源代码相符。四个静态反例均登记检出。
   - `M/prepare-copy.py:118–123` 明确 chmod slot 父目录为 `0755`，并在签发收据前核对目录 `root:root/0755`、锁文件 `root:1000/0660`；本轮非根实际取得锁。
   - 独立重建得到 **19,409 条保护路径**，与 `M/slot-disjointness.json/protected_paths[]` 全等；六写槽零交集。两项不交反例亦登记检出。
   - 21 件 basis 均与所列来源逐字节相符，包含事故 05–12 全文及事故 12 CORRECTION。
   - `M/consumed-bases.json` 如实保留：s463f 已发收据后因 runtime replacement 丢失；s463g 部分复制 98 件、无收据；s463h 预检停于扫描器问题并保留归档及后续丢失状态；s463i 17,476 件、材料环停止、无收据；s463j 停于 slot 父目录权限；s463k 在首次变更前停止，未创建、未消费；s463l 槽套件通过而边界探针失败。没有把这些历史失败回写为通过，也没有补签旧代。

   **未闭合部分：**

   **a. 容量数值比较成立，但完整 R56-Q1 证明不足。**  
   `ctrl-capacity-proof-s463m.txt:1–4` 给出可用 **7,519,162,368 字节＝7.0027656555 GiB**，确实大于 6.5 GiB，差额 539,840,512 字节。但该四行原件未记录适用配额或“不适用”的核查依据，也未记录容量观测的 mount namespace 身份、控制归档存储条件及至少 512 MiB 可用配额。`host-binding.json/mount_namespace` 本身不能补成容量观测原件。要求定位：`M/basis/root-ruling-r56-20261201.md:3,14`、`M/BODHI-RUNBOOK.md:28–53`。

   **b. 1 GiB 阶段证据预算的实际遵守情况不能确认。**  
   `H/preflight-stderr.log.gz` 为 32,751,531 字节，完整解压后 **1,292,583,028 字节＝1.203811754 GiB**。解压第 **1,448,184 行**、`sequence=1448184` 时累计达到 **1,073,742,182 字节**，已超过 1 GiB；该条位于 boundary 的 payload entry、project original 检查点。  
   `M/BODHI-RUNBOOK.md:7,38,50–53` 明定观测日志计入预算，实际用量达到 1 GiB 应停止。现有证据没有采集时流式压缩方式、峰值实际占用、低水位监控与停止记录。因此**不能把解压大小直接断言为磁盘已超限，也不能仅凭最终 gzip 很小就裁定预算合规**。

   **c. 托管作业与外部流归档链缺少要求的原件字段。**  
   `H/prepare-job.meta:1`、`preflight-job.meta:1` 均只有 job 名和启动时间。未含作业真实 PID、结束时间、wait／服务管理器退出状态或信号，以及外部原始流源侧／归档侧的长度摘要绑定。`P/run.json/started`、子探针 wait 和主管最终 stdout 不能替代主管托管作业的完整回收记录。宿主转述的主管退出 0 与最终 stdout 一致，但归档原件不足以独立完成这一层复核。要求定位：R56 第 14 行、`M/BODHI-RUNBOOK.md:65–71,91–95`。

7. **授权边界：成立，继续保持关闭。**

   `H/host-binding.json/formal_authorized=false`；`P/run.json/authorization=null`。`H/preflight-stdout.log` 第 1 行明确：

   `completed_commands=1`、`formal_commands_attempted=0`、`formal_commands_not_run=28`、`failure=null`、`preflight_result=REVIEW_PENDING`、`formal_product_pass=false`。

   本轮运行归档只有上述 11 个探针目录，没有正式 commands 子树或 vet/build 执行收据。正式 test 保持 **0/28**；本次复审没有启动 test、vet 或 build。`M/host-supervisor.py:502–520` 仍要求独立报告 pin 和另行具名授权，vet/build 继续拒绝。

最小修正清单：

1. **补交同一宿主代已经存在的容量、托管作业和归档原件**：适用配额或无配额依据、容量观测 namespace、归档条件；两作业的 PID／起止／真实退出状态；外部流源与归档的长度摘要绑定。不得用事后叙述补造制备前观测。
2. **闭合运行期预算证据**：提供实际采集方式、峰值占用和低水位监控原件，说明完整 xattr 流如何计入 1 GiB 阶段预算。若本轮没有这些记录，或确曾越界，则保留 s463m 原件，按新修订／新 base 重新制备与预检；不得原位补跑、刷新旧基线、截断观测或复用已消费目录。

**最终结论：PREFLIGHT_FAIL。** 四项技术口径、13 项 provenance 处置及单项 mode 排除可接受；上述运行取证缺口关闭前不签通过。本结论不要求 Root 重审 R57 xattr 口径，也不授权正式运行；正式轮仍须 Root 另行具名授权。目标路径 `tasks/x148x-result.md` 当前未写入。