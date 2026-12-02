# 接续盘点

审计接续者：星驰 **S463n-b**。日期：2026-12-01。生成名：`S463-A9-Base-Freeze-08`；保留修订：`S463n-final-01`。

**接续结论：S463n 材料静态交付完整，补齐交付报告；原 120 件封存工件全部保留，未重做或改写。** 三项新增要求已核到实现、机器定义与运行手册。新代容量实测、两个独立托管作业及宿主预检仍由 Bodhi 执行，之后交 X148x 复审。正式 test 保持 **0/28、未获授权**，A9 未关闭。

先读了 goals 原简报 `s463n-brief.txt`、接续简报，以及项目 `tasks/x148x-result.md`、`tasks/x148x-supplement-result.md`。X148x 两份项目原文、goals 原文及本修订 basis 副本已逐字核对相同；goals 全程只读。

| 到达对象 | 到达状态与本次处置 |
|---|---|
| 原会话日志 | 尾部证实封存 exit 0，随后独立 final verifier 已完成，最后才发生重连；不止是生成 delivery 后尚未核验。 |
| 材料目录全部 120 件 | 已完备；逐件重建 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns，与原记录一致。保留，不重封。 |
| manifest / delivery / 读回 / 自检 | 114 个输入、115 件同版本读回、120 件完整交付链均闭合；原两次读回间隔 **2.074238986 秒**，全部零不符。 |
| 原最终独立核验 | `tasks/s463n-final-verification.json` 已存在，45,006 B；与中断日志给出的摘要相符，原样保留。 |
| 静态检查、槽位证明、差异表、basis | 已完成且自洽；本次复核其源、字段、完整集合与差异，未执行原封存器、静态检查程序或回放程序。 |
| 交付报告 | 唯一尚缺的交付件；本次补写 `tasks/s463n-result.md`。另附本次逐件盘点和接续核验，不纳入或改写原封存目录。 |
| 新代宿主收据 | 本阶段不应生成；没有为未执行的容量核查、制备、预检、探针或作业回收补造原件。 |

[接续逐件状态及 120 件 pin 总表](s463nb-artifact-inventory.md)逐件列出路径、S463m 差异类别、接续状态、bytes 和 SHA-256。完整八字段在 [接续核验终版](s463nb-continuation-verification-02.json) 的 `files[]`。本次另复核项目内 S463m 全部 **113 件**材料、**1,345 件**历史保全文件、**23 件** basis 来源及原外部日志，均相符；这些是项目内已存原件，**没有核查 `/home` 上 s463m base 现场**，也没有检查、创建或重建任何新旧宿主 base。

接续检查中保留了两类自身比较口径误报：首轮把增项数组按整体替换计数，得到 555 而非原表逐索引的 578 条；另一次直接比较 literal 契约与结果时未先分离结果独有的派生 `status=PASS`。核清原件结构后，按逐索引比较重建全部 578 条，并单独检查 328 个 PASS 状态，均相符。材料从未因此修改。首轮输出 `s463nb-continuation-verification.json` 原样保留，终版 `-02.json/resolved_first_verifier_issue` 与 `independent_comparator_adjustments` 记录排除依据。

## 交付边界与原裁定

X148x 原报告与补充裁定维持 **PREFLIGHT_FAIL**：s463m 的技术七项、13 项 provenance 原地处置和唯一 telemetry 排除裁可保留；补充裁定取乙，未压缩观测落盘 **1,292,583,028 B** 超过 **1,073,741,824 B**，多出 **218,841,204 B**，旧代预检作废，容量证明形式及主管托管作业回收记录形式也未闭合。补充裁定已关闭两条旧 stderr 的源/归档内容绑定子项。本修订不把这些执行/取证失败改成产品失败，不补签旧代，不复用旧目录。

本次保留新修订而非重新生成：`material_revision=S463n-final-01`、新 base 名 `/home/levnote-freeze08-s463n-01`、新预检名 `runs/preflight-s463n-01` 均已登记。`consumed-bases.json` 在 S463m 的九项旧记录后追加 s463m-01，共十项；明列技术七项、两处置裁可、预算越界及两项形式缺口、原件保留和禁止复用。s463k 仍未创建、未消费；注册-only 的 s463e 状态未变。上述是参数和历史记账复核，不是宿主现场检查。

## 新增一：观测压缩、全部落盘计数与停线

核读 `evidence_io.py` 全文及三处接入差异：

| 原件位置 | 核到的实施内容 |
|---|---|
| `common.py:22–31` | 原始 JSON 字段、前缀、换行、序号与 hex 编码保留；只将原 root stderr 运输改为 `write_observation()`。失败观测与显式空集路径保留。 |
| `evidence_io.py:95–112,165–190` | prepare 或主管自身安装 `EvidenceSession`，进程内 gzip level 6，create-only 压缩文件；每 256 行 `Z_SYNC_FLUSH` + fsync；全源流同步算 bytes/hash/行数。结束写完整 gzip 尾，逐行流式解压核同一内容、行数及连续序号；不将解压流落盘。 |
| `evidence_io.py:114–163` | 无扩展名过滤递归计数路径并集；每个普通文件取 `st_size`，gzip 取压缩长度；不同硬链接名分别计，同一路径不重复。符号链接、非普通文件、枚举/stat 错误拒绝。0.25 秒监视，每 2 秒及停线事件落计数 ledger。 |
| `common.py:73–81`、`host-supervisor.py:423–427` | 控制 put 前后、每段子进程流捕获后追加计数。 |
| `host-supervisor.py:594–595,650–665` | 正常停线回调接既有 process-violation；阻止后续载荷，沿既有停止/回收路径退出。退出前进入 finalization，留退出守卫、wait、释放及压缩尾证据；finish 停止状态使真实退出失败。 |
| `prepare-copy.py:154–162` | 先完整只读路径验证，再安装自己的 gzip/容量门，最后进入 main；无预检串链。 |
| `BODHI-RUNBOOK.md:57–65`、`evidence-contract.json` | 统一落盘口径、停线、计数范围、外部增长监督及估算限制。 |

计数范围为以下路径并集：`material_root/runs` **全部文件**、`stage_root` 全部文件、`limited_output` 全部文件、`controller_archive_root` 全部文件、`persistent_archive_root` 全部持久副本，另加 `host_binding_path` 与 `copy_pin_manifest_path`。因此原始 stdout/stderr、守卫/扫描/manifest、观测 gzip、容量原件、作业记录、预算 ledger 及归档均计入；不按 `.raw` 过滤，不借换盘规避预算。

| 边界 | 字节数与行为 |
|---|---|
| 正常提前停线 | **960 MiB = 1,006,632,960 B**，禁止新载荷、停止自有作业、落停线记录。 |
| 退出留痕余量 | **64 MiB = 67,108,864 B**，供退出守卫、真实 wait、槽释放、完整观测与 gzip 尾使用。 |
| 绝对失败线 | **1 GiB = 1,073,741,824 B**，达到即失败并保留现场；不截断、不挪预算。 |
| `/home` 总容量预算 | 1+1+2+1+1.5 = **6.5 GiB = 6,979,321,856 B**，其中 1.5 GiB 安全余量保持独立。 |

采样并非原子配额保证；扫描耗时、采样间突增、退出后的 job-record/归档增长均可能触线。Bodhi 必须另监督外层 stdout/stderr、真实 wait 记录、最终归档副本与 `/home` 低水位，把主管关闭后的增长计入同一边界；任一硬线越界均不签通过。这些是材料中明确的执行义务，尚无本代实测通过声明。

### 正式 28 命令量级估算

完整估算原件：[BUDGET-DESIGN.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BUDGET-DESIGN.md)；机器字段 `evidence-contract.json/formal_estimate`。

| 项目 | 估算及复算 |
|---|---|
| 基础完整守卫 | 28×2=56 次命令进出，加阶段/槽/账本/释放 8 次，共 64 次。 |
| 持续完整守卫 | 按 6 小时、40 秒/次，540 次；总计 604 次，按 **640 次**留量。 |
| 历史参照 | X148x 既有 45 次完整守卫，gzip 32,751,531 B，约 727,811.8 B/次（0.694 MiB/次）；不取代新代实测。 |
| 压缩观测留量 | 按 1 MiB/次 ×640 = **671,088,640 B（640 MiB）**。 |
| 其他全部证据 | **268,435,456 B（256 MiB）**。 |
| 总计 | **939,524,096 B（896 MiB）**；距 960 MiB 停线 64 MiB，距 1 GiB 硬线 128 MiB。 |

40 秒/次与 1 MiB/次均是设计假设，不是实测边界。更快的持续守卫、更长总时程、较差压缩率或更多产品输出可以提前 STOP；不得为跑完 28 条削弱守卫、截流或放大 1 GiB。原 8 GiB raw 上限仍保留，新增全文件预算先约束。本次只核估算与算术，未运行正式命令。

## 新增二：制备前联合容量证明字段

权威原件为 [运行手册字段表](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BODHI-RUNBOOK.md)、[capacity-proof-schema.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/capacity-proof-schema.json)、`evidence-contract.json`；`evidence_io.py:55–93` 为入口前读取、字段/命名空间/原始流绑定及容量门。字段缺失会拒绝，schema 不作为真实 PASS 实例。

| 必填字段组 | 原件要求与阻断条件 |
|---|---|
| `schema, material_revision, capture_id, started_utc, ended_utc` | `freeze08-capacity-proof-v1` / `S463n-final-01`；由控制方在实际执行命名空间一次 capture 完成，必须先于 prepare 启动，禁止事后拼接。 |
| `controller_pid, controller_uid, controller_gid, mount_namespace, user_namespace` | 真实控制 PID、root:root、mount/user namespace 原始输出，须与执行位阶一致。 |
| `namespace_raw_command_ids, home_mount_raw_command_id, home_df_raw_command_id` | 绑定 namespace、`findmnt -T /home`、`df -B1 /home` 等原始命令，不能由文字说明代替。 |
| `raw_commands[]` | 每条含 `id, argv, pid, started_utc, ended_utc, return_code, signal, stdout, stderr`；每条流含 `path, bytes, sha256`，包括空流、失败输出。 |
| `quota_checks.user/group/project/overlay` | 四类逐项含 `status, raw_command_ids, effective_available_bytes, reason`；适用核限制/用量/剩余，无配额必须 `NOT_APPLICABLE_PROBED` 并有探测原件。工具缺失或 backing/upperdir 不可见不能直接判无配额，无法判断即阻断。 |
| `home_available_bytes, home_effective_available_bytes, budget_bytes, budget_comparison` | 磁盘与最紧适用配额均 >=6,979,321,856 B；预算同值，比较字段 `AVAILABLE_GE_6979321856`。 |
| `archive.path, mount_namespace, user_namespace, persistent` | 精确 `/var/lib/levnote/freeze08/s463n-01`；绑定持久落点与命名空间，不能使用 `/tmp`。 |
| `archive.available_bytes, effective_available_bytes` | 归档磁盘及最紧可用配额均 >=536,870,912 B（512 MiB），同盘也单独证明。 |
| `archive.root_exclusive, uid, gid, mode` | true / 0 / 0 / `0700`；核实际祖先/目录权限与 ACL，不只写计划 chmod。 |
| `archive.acl_raw_command_id, mount_raw_command_id, df_raw_command_id, quota_raw_command_ids, permission_raw_command_ids` | 逐项绑定归档原始命令输出，支持权限、ACL、挂载、容量和配额结论。 |
| `result` | 原始证明齐全且全部核足才 `CAPACITY_PROOF=PASS`；否则 `ENVIRONMENT_BLOCKED`，不得启动制备。 |

本阶段仅交付字段定义与入口门，没有运行任何容量探测或代写容量证明。四类配额命令的选择、原始输出能否支持结论、是否确实在启动前完成，均须 Bodhi 在当前宿主取得原件并由 X148x 独立复审。

## 新增三：两个独立托管作业记录字段

权威原件为 [运行手册作业表](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/BODHI-RUNBOOK.md) 第 85–99 行、[managed-job-schema.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/managed-job-schema.json)、`evidence-contract.json/job_required_fields`。材料明确 prepare 与 preflight 分别提交、分别真实回收，禁止 shell 串链、合并 PID/exit 或用内部探针 wait 替代主管 wait。实际记录由 Bodhi 的托管 API/服务管理器产生，schema 不会代抓 PID 或回收状态。

| 必填字段组 | 原件要求 |
|---|---|
| 独立记录文件 | `/var/lib/levnote/freeze08/s463n-01/prepare/job-record.json` 与 `/var/lib/levnote/freeze08/s463n-01/preflight/job-record.json`，各自 create-only。 |
| `schema, material_revision, job_id, stage, argv, cwd` | `freeze08-managed-job-v1` / `S463n-final-01`，绑定该次独立作业。 |
| `pid, started_utc, ended_utc` | 实际 prepare 或主管进程 PID、真实 UTC 起止，不能以外层工具 PID 或说明文字替代。 |
| `wait.waited_pid, wait_completed, return_code, signal, reaped_utc, wait_source` | waited_pid=pid，真实 wait/服务管理器封套，wait_completed=true。正常退出：整数 exit + null signal；信号退出：null exit + 真正信号号，二者互斥。 |
| `stdout, stderr` | 各自 `source, archive, content_equal`；两侧均 `path, bytes, sha256`，对全流独立计算并相等。空流也绑定；gzip 归档另列压缩 pin 与解压 pin，以解压内容对源。 |
| `observation_binding` | 同作业完整 gzip 的 observation-binding.json 的 path/bytes/hash，含源与解压全流绑定及连续序号。 |
| `capacity_proof, budget_final` | 各自 path/bytes/hash，绑定制备前联合证明、同作业预算 final 与 ledger；关闭后的外层新增量仍计数。 |
| `result` | SUCCESS / STOP / FAILED / ENVIRONMENT_BLOCKED；真实回收、全流或预算缺证均不得 SUCCESS；退出 0 不授予预检通过或正式权限。 |

本次没有签发上述宿主记录，也没有把 s463m 的串链说明迁作新证据。Bodhi 必须先独立完成 prepare 的真实回收与记录，再检查副本和绑定，随后独立提交 preflight；这不在本次材料接续中执行。

## S463m → S463n 差异与技术保留

完整 [逐项修订差异表](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/revision-diff.json) 有 120 行；[参数差异表](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/parameter-diff.json) 有 **578 条**，本次独立按 JSON pointer 逐索引重建，逐行内容与存在性全等。

| 修订差异分类 | 件数 | 核验结果 |
|---|---:|---|
| `UNCHANGED_BYTES` | 75 | 与 S463m 逐字相同，包括 source/provenance/exclusion 原登记、边界/槽探针、drop-exec、R53 双账、历史回放及历史审计。 |
| `CHANGED` | 30 | 所需 IO/预算/证明字段/路径/已消费记录和必要封存依赖；三份核心 JSON（execution-plan、command-input-audit、guard-diff）除 m→n 路径/修订替换逐字相同。 |
| `ADDED` | 7 | evidence_io.py、evidence-contract.json、capacity-proof-schema.json、managed-job-schema.json、BUDGET-DESIGN.md 及两份 X148x basis。 |
| `ATTESTATION_BOUND_BY_DELIVERY_OR_REPORT` | 8 | manifest/delivery/读回/自检/总表与自引用差异、static-audit，按链钉存；没有删除项。 |

参数变化按文件计数如下；零变化的两张登记表也在原差异核查范围内。

| 核查文件 | 参数差异条数 |
|---|---:|
| `parameters.json` | 27 |
| `execution-plan.json` | 72 |
| `command-input-audit.json` | 308 |
| `review-binding-contract.json` | 4 |
| `receipt-schema.json` | 1 |
| `input-classification.json` | 0 |
| `consumed-bases.json` | 3 |
| `xattr-policy.json` | 8 |
| `probe-contract.json` | 2 |
| `command-comparison.json` | 114 |
| `exclusion-attributes.json` | 0 |
| `preparer-change-operations.json` | 36 |
| `evidence-contract.json` | 1 |
| `capacity-proof-schema.json` | 1 |
| `managed-job-schema.json` | 1 |
| **总计** | **578** |

新活动路径包括 `/home/levnote-freeze08-s463n-01/{inputs,home,evidence-stage,slot/go.lock}` 及六写槽，材料根映射到新 inputs；`runs/preflight-s463n-01`、test/vet/build 登记名和 limited_output 一并换代。test/vet/build 的目录登记不是授权；vet/build 入口继续拒绝。控制归档为 `/var/lib/levnote/freeze08/s463n-01`，持久副本为项目 `-08/s463n-host-archives-01`，容量证明路径及新增计数根已跨表核对。

保持未变的技术原件/口径：八字段 pin 与 verify 函数逐字相同（mtime_ns/ctime_ns 未删，expected 未刷新）；主管 scanner 区域逐字相同；drop-exec、边界和槽探针逐字相同；R57 仅三项精确名称且值为 hex `31` 的观测规则、不等待标记、不改写 xattr、其他名值严格比较均保持；原 13 项 provenance 继续 root 原地守卫；唯一 telemetry/mode 原登记不改、不复制、不生成、不登记为辅助项。历史文档及 `continuation-audit.json` 的旧修订标识是原件归属，明确保留为历史，不作为本代运行结果。

28 条命令的原 argv/包/选择器/判据及 app 最后一条、R53 严格账与限定账未改。旧 19 案回放结果保留原字节，本次未重跑，也没有拿它作为本代在线扫描通过。

## 静态交叉检查与槽位集合

已有静态结果是 **247 个检查点、328 个字面量/容器位置、零不符**。本次重新定位 328 项 AST 类型、行列、表达式和 AST 字符串，核全部 PASS 派生状态与契约一致，并核 247 个检查 ID 唯一、结果无失败。新增检查实际覆盖：预算常数、全部文件计数根、st_size、gzip/序号/内容绑定、主管接入、容量与作业字段、JSON schema 与手册对应、正式估算及四个新增静态反例。预算及字段的源码锚点由人工核读，不仅依赖原 all_match 声明。

原静态制备器四反例、预算/形式四反例及槽位两反例均保留；本次不运行这些脚本。独立词法展开得到保护路径 **19,416 项**，与 slot-disjointness.json 的路径及类别全等；六写槽无交集；全部计算仅用参数字符串，没有查询宿主路径。

原 `s463n-audit-review-01-stderr.log` 的断言失败原件保留：原会话在完成前发现重复静态记账检查点，去重后 audit-review-02、封存和 final verification 才通过。静态第一次 stdout 246 与最终 247 的历史也原样保留，不用成功记录覆盖失败日志。

## basis 原件清单

[basis-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/basis-inventory.json) 全部 **23 件**与各自所列 source 逐字相符；两份 X148x 新增原文均在其中，其余 21 件继承。事故 12 含 CORRECTION，R55/R56/R57、历史消费/作废记录均未裁剪。

| basis 文件名 | bytes | SHA-256 |
|---|---:|---|
| `ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` |
| `ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` |
| `ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `ctrl-freeze08-preflight-incident-08.md` | 1734 | `6cc9edab83af93ecbfd6976e92cbe653e1b4e59bffa05d6acae85e2560fe6195` |
| `ctrl-freeze08-prepare-incident-09.md` | 1831 | `55473330fb83d89d771035e7240027c68fec9124948cf45e4a9d9bfff0baa392` |
| `root-ruling-r57-20261201.md` | 2592 | `61c1f3ebbde47240a65e5c0a4e813d638081637088099ea160fea2f189ea7122` |
| `ctrl-freeze08-preflight-incident-10.md` | 1441 | `da03d897b025c0a886253ddd2b18345748ac60be78a06e6081da4e4dccccaafd` |
| `ctrl-freeze08-prepare-incident-11.md` | 864 | `6a4f991367f084cea5a9d1241abcce8d7bc4ec4df188403a6ed67048d1ff7b51` |
| `ctrl-freeze08-preflight-incident-12.md` | 2022 | `3f544adbf9b685c82fd5677dcd1d8728fa40022591685a4106e4a44ed550ddce` |
| `x148x-result.md` | 13678 | `e33fb99c198ee9cd5fe1433384550e7532db25f5924f6a89248511eed3023d32` |
| `x148x-supplement-result.md` | 6045 | `b71686faaadfe7c536d0f1888962c936d9405b2265278732e0cd2d011c5163e0` |

## pin 总表与读回、自检闭合

原材料根 `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/` 不变。权威 [material-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/material-pins.json) 钉 114 个输入的八字段；原 [artifact-inventory.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/artifact-inventory.md) 展示 115 件输入加 manifest 的内容 pin；其余自证由 [delivery-verification.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463n-materials-final-01/delivery-verification.json) 及本报告闭合。另附 [本次完整 120 件逐件 pin 表](s463nb-artifact-inventory.md)。

| 链层 | bytes | SHA-256 |
|---|---:|---|
| `material-pins.json` | 37847 | `812c4e941f8ee830c2ae4b322404718877622f3244278e9827c4f9bbfd60e2b8` |
| `delivery-verification.json` | 2511 | `cf669b716a027206215ced2b77b79da457fc0d9ed7fc934220ae8d0316f530b3` |
| `static-audit.json` | 3471 | `7c40ecf49a4f05cbcf0a3e6829a6f0ffc414aa9949f82589e28fc858789728a5` |
| `readback-01.json` | 37627 | `a5d850882e9b59cd77e30f3807e94b42f212a2893763cededb99d7c8ab12b871` |
| `readback-02.json` | 37627 | `f02f8df108de448adb6513aa01b9f7fa32c33998659d6a03f8e1b2aef2f7efd5` |
| `pin-self-check.json` | 37845 | `af8339a09c258c105f50ca01524f89024863d5f01e752047f1f01fb04341a6cf` |
| `artifact-inventory.md` | 13200 | `1f8f37ecb28bc3ef65755a18f5b37b15490983af6a94a18df7b72271e682ad6f` |
| `evidence_io.py` | 14610 | `f5c4dc83a542d5d26ee954391b3f9192429f1b504a6b56f3b89389eff17449cd` |
| `evidence-contract.json` | 4637 | `af06e3e97cf3e3fcb5d1f12233cd62b4b016ec4d3076e9c594b3161e189e9401` |
| `capacity-proof-schema.json` | 2315 | `8317908e37cba1854961e495911970f5bbfe8a65e5b3148dd68218f785acae6d` |
| `managed-job-schema.json` | 2862 | `f84b17a3c926ec00eb5f6c0efbdc718f74e6101bdbf7c48a5b1784290a13feea` |
| `tasks/s463n-final-verification.json` | 45006 | `de27db07344a324bd032545a6e8012a92a92c6198b23fada8e0f7a84b54217c9` |

原两次读回与 pin 自检的 115 个条目完全相同，间隔 **2,074,238,986 ns**；两次 mismatch_count 与最终 selfcheck 均为 0。新接续核验从现存最终文件独立重建 120 件八字段，未发现漂移；完整文件集合既无漏项也无额外项。原封存结果与本次终版均显示没有创建新 base、没有宿主执行、正式 0/28。

原静态观测是封存/审计阶段的外部 stderr 全流，源运行材料已明确作为历史静态日志单独钉存；它们不是 Bodhi 新代 prepare/preflight 的运行期运输。新代运行期观测只走自有 gzip，不能因下表保留了旧静态 stderr 而继续沿用未压缩运行方式。

| 原外部工件 | bytes | SHA-256 |
|---|---:|---|
| `tasks/s463n-audit-review-01-stderr.log` | 406 | `c8496af6613eb249c3648c023ad992a6658cc13756a104da37e4c84c144fcd98` |
| `tasks/s463n-audit-review-01-stdout.log` | 0 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `tasks/s463n-audit-review-02-stderr.log` | 11192284 | `7a5c4932e9c09e8c8db11499a711d22c87e2a0ccbfb68abe90d0767f2d2f518b` |
| `tasks/s463n-audit-review-02-stdout.log` | 3471 | `7c40ecf49a4f05cbcf0a3e6829a6f0ffc414aa9949f82589e28fc858789728a5` |
| `tasks/s463n-seal-stderr.log` | 11420153 | `05704242d2b0bfaad2b73c601e84046ab3a412eccfcde194b5c0048f455f6104` |
| `tasks/s463n-seal-stdout.log` | 383 | `b9ce0ded9ba93231fdf918e1da52afc9164715fbe1f67a4d0137d604d39a28de` |
| `tasks/s463n-static-review-01-stderr.log` | 0 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `tasks/s463n-static-review-01-stdout.log` | 76 | `339f0911910e25b86bd3210969a0d7d6f0bb317716774cf5fb3e4c898c58ff8d` |
| `tasks/s463n-static-review-02-stderr.log` | 0 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `tasks/s463n-static-review-02-stdout.log` | 76 | `6e278a6346cab530b80fc1372d98c213f972c794cfc2ed57ce75565475d30b19` |

两条成功静态观测流已逐行解析：seal stderr **19,718 行**，audit-review-02 stderr **19,366 行**；各自从 1 连续编号，全部 COMPLETE，无 FAILED。其他外部原日志按原最终核验逐件八字段复验。首轮失败日志保持其失败事实，不称全套日志均通过。

接续附加工件如下，均只写项目 tasks；不引入材料 manifest 的环依赖。

| 新增接续工件 | bytes | SHA-256 |
|---|---:|---|
| `tasks/s463nb-continuation-verification.json` | 45062 | `984fbd72130c5ee0fb8774af093f9d868db0d900d58395b608ddd7e6a9c014d1` |
| `tasks/s463nb-continuation-verification-02.json` | 46410 | `cdb71ecc7410cde1d8b984e0ec27d83cb91d0138a797d87f88cfe286e457c6f0` |
| `tasks/s463nb-artifact-inventory.md` | 21729 | `8086ff53459e5dc1033100cbd16c191498c6d5d50c3b9bb5fe417da74d8801d0` |

## 未运行声明与后续职责

本次只做文件读回、摘要/元数据复核、AST 解析、字段/集合/差异计算与文档落盘。**未运行制备器、任何探针或正式命令；未执行 Go version/list/test/vet/build；未导入或调用运行期 helper；未重跑 seal、static-cross-check、slot-disjointness 或 offline replay；未读取 /proc 作宿主取证、未发信号、未改权限/基线/历史原件。** goals 只读，未验证已清掉的 s463m base，也未创建或验证新 base。

Bodhi 后续须依新手册先在实际执行命名空间完成一次联合容量原件，再分别提交并真实回收 prepare 与 preflight 两个独立作业，完整计数和持久归档；任何缺证、漂移、越界或状态未知即停止保留。X148x 负责新代绑定复审。正式轮仍须 Root 另行具名授权并绑定材料、宿主和预检 pin；**正式 test 仍 0/28、未获授权，A9 未关闭**。

本报告完成原简报的材料交付，不代签新代宿主证明、PREFLIGHT_PASS 或正式授权。署名：星驰 S463n-b。
