# S463b · Freeze-08 审计接续交付报告

执行者：星驰 / S463b。材料生成名：`S463-A9-Base-Freeze-08`；最终材料修订：`S463b-final-01`。独立复审：X148，续审 `X148x`。

**结论：MATERIAL_DELIVERY_COMPLETE / HOST_CONSTRUCTION_AND_PREFLIGHT_PENDING。** 已完成简报第 1–6 项的材料编写、静态核验、两次同版本读回及最终物理文件 pin 自检；尚未制备宿主副本、取得宿主 namespace 绑定或执行任何边界/身份/槽位探针。因此 **Freeze-08 实际构建尚未完成，不签 PREFLIGHT_PASS，不申请关闭 A9**。正式 test 为 **0/28**，vet/build 未运行。

最终新增工件置于同一 Freeze-08 域的独立子目录：
`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463b-materials-final/`，下文简称 C。
首个 S463b 材料候选 `s463-continuation/` 的 40 文件另行原样保留；其完整八字段 pin 见 C/prior-material-candidate-pins.json。候选不能作为最终宿主入口。
最终修订补齐了新控制材料、host-binding/copy-pins 的非 root 实际读回/拒写，以及外部工具读取/执行权限检查。首个材料候选的 seal、读回与源文件未被覆盖；最终修订已独立重做两次读回和自检。
S462 同域原件未覆盖。项目/测试源码与旧域未写入、未改权限/属主/ACL。

已读取 S463/S463b 简报、R55/R54 goals 结果及项目裁定原件、Bodhi 原始身份可行性材料与 S463 完整运行日志。goals 任务目录为 ST_RDONLY，按用户明确的回退规则写本报告至 **项目 `tasks/s463b-result.md`**，未尝试越界写入。

## 1. 接续前盘点：日志叙述不作为落盘工件

S463 日志为 1,916,587 字节、23,483 行，末段为“Preparing / Patching / Validating / Designing”等思考摘要，最后停在“Preparing unique slot path / Reconnecting”。全日志共 31 个 exec 工具块，逐块核对均为搜索/列目录/读取/打印 JSON 的只读操作；没有写入、补丁、构建或语法校验工具命令。目录递归盘点也未找到叙述中的实现工件。不能据此认领“补丁已完成”“ELF 已构建”或“语法校验已通过”。

| S463 预期工件 | 到场状态 | 到场 pin | 认领/接续处理 |
|---|---|---|---|
| 降权启动器 | 未开始：无落盘文件 | 无，不能复算不存在的工件 | S463b 新写 drop-exec.py |
| S437/S460 宿主监督器补丁或派生件 | 未开始：无落盘文件 | 无 | 保留旧版原字节 reference，S463b 新写宿主适配 |
| 当前清单/身份/路径/28 命令参数 | 未开始；只有 S462 阻断候选件 | S462 原件 pin 在 arrival-audit.json | 候选保留，另写当前权威参数与计划 |
| 只读副本规程/检查脚本/源属性捕获 | 未开始：无 S463 落盘件 | 无 | S463b 新写规程、制备/边界脚本与源属性清单 |
| 非产品探针/ELF/锁测试载荷 | 未开始：无 S463 落盘件 | 无 | S463b 新写边界/锁探针与 129 字节 ELF；均未执行 |
| 当前绑定合同、入口与两次读回/自检 | 未开始：只有 S462 阻断快照合同和读回 | S462 原件独立保留 | S463b 新写当前合同、入口、材料 seal/读回 |
| S463 报告 | 未开始：未发现 s463-result.md | 无 | 本件交付 s463b-result.md |

**S463 本人可认领的已完成且合格落盘实现为 0 项。** 本次没有盲目重建或覆盖任何 S463 有效件，也没有从日志补造它曾经写过的文件。对缺失项的编写明确记为 S463b 新增。

S462 到场递归共有 **51 个文件**。其诊断、28 条静态对照、参考双账、副本要求、构建阻断及历史读回均原样保留；逐文件到场完整八字段 pin 见 C/arrival-audit.json 的 s462_baseline（51 行）。既有 construction-artifact-pins.json 的 45 个内容项加该清单自身，构成其历史 46 项封存覆盖；本次另检查全部 51 文件，未把历史阻断 pin 当作新的执行代 pin。

## 2. S463b 接续完成项与实测边界

1. **逐命令降权启动器**：清附加组，清 bounding/ambient，setresgid/setresuid 全部到 1000，清 capset 并核实五集零，NNP=1，关闭全部非 stdio/握手 FD。降权后捕获 PID/PPID、实/有效/保存/fs UID/GID、组、能力、namespace/maps、阶段/序号/槽位/实际 argv/env，原始管道收据由 root 归档；监督器 ACK 后同一 PID exec。后代继承证明和实际子 Python 身份观测写进探针。
2. **宿主监督器**：S437 原进程映射/组归属/扫描函数段及同锁违规发布 monitor 逐字节保留；新增身份状态扫描、握手、Popen 前纯 IO 全守卫、异常退出守卫与清理、管道原始流归档、独占槽位及非 root 离线双账。root 只执行受控编排/IO/清理/身份启动材料，产品包装脚本、探针、测试及判定器全部在降权之后执行。此适配需要 X148x 新复审，不能继承 S437 的行为通过结论。
3. **当前计划与参数**：28/28 序号、包、完整 argv（含选择器）、required_top_level 与 A9/A8/full-depth 合同一致；只把 cwd/go_cwd 搬至副本根。实际 exec 将 PATH 的 bash 规范解析为已 pin 的 /usr/bin/bash，同时保留计划原 argv。app 唯一且第 28 条。权威计划已移除所有 S460/X148v/旧域运行路径；旧完整计划仍逐字节保留为 reference。
4. **副本材料**：捕获 17414 源文件既有八字段 pin、类型、执行位、owner、xattr/ACL 及 1838 目录集合/属性。当前清单全为普通文件、无符号链接；链接/越界/共享 inode/未登记类型一律阻断。原件独立对旧 pin 核验；副本独立对旧 bytes/hash 核验，再封自己的八字段 pin，不以“两者相等”替代既有基线。
5. **边界与探针**：副本与全部新增控制材料真实读摘要、原/副本及宿主 pin 无截断拒写、外部工具按最终 UID 实读/执行权限、冻结目录 O_TMPFILE 拒写、指定写槽全周期、临时 ELF 执行、撤权 EACCES/恢复清理、继承身份、正常/失败 holder、两次 contender/误释检查、阶段持锁和退出后同 inode 复取，均有载荷、预期和失败判据。目录拒写采用无命名条目的 O_TMPFILE；对真实冻结文件没有设计删除/替换试错，目录项保护按 Linux 父目录写/搜索权限前提推导并如实标注。文件系统不支持或非 EACCES 即停。
6. **绑定与 seal**：唯一代码 REVIEW_ID 在 common.py，由其派生 preflight/x148x-result.md；入口检查 X148x、PREFLIGHT_PASS、本代生成名三字面串，以及材料/host-binding/report/具名授权 pin。阶段运行目录只登记，未创建；未创建 PASS 报告或授权。

未发现可认定为“S463 遗留件已损坏或与 R54/R55 冲突”的文件，因为那些实现没有落盘。新编写时发现直接照录旧候选计划会残留旧复审编号、旧运行目录和旧监督器 pin，已在 C 内消除；这不是对 S462 或旧域的修补。旧件全部保留。

详细逐项差异见 **C/S437-DIFF.md**；28 行命令对照见 **C/command-comparison.json**。严格审计器、限定判定器及五项合同原文件字节不变。ledger-worker 调用原严格 audit()；限定 outcome block 仅改三处 reference 路径，条件和诊断正则未改；旧运行格式的前置核验改为当前实际身份/自然等待/守卫/原始流核验。严格 FAIL 不重写，限定结果仍要求退出守卫、封存和独立阶段复审。

**Bodhi 待回交（本件不能记为已完成）**：实际独立副本；host-binding.json（真实 user/pid/mount namespace 与映射、外部工具物理 pin）；copy-pins.json；全量非 root 可读/拒写与写槽实测；每探针逐命令身份/等待/原始流、前后守卫、槽位和清理收据；最终形态预检运行归档。旧 Bodhi 可行性材料只给出映射 `0 131072 65536`，没有 user namespace inode，本件没有伪造。制备脚本现场捕获，监督器固定后拒绝变化。回交和 X148x 复审后才可判断完整构建；正式执行另需具名授权。

依赖材料使用全部 pinned vendor 与 modules.txt 包目录实读检查，指定 GOMODCACHE 为 root 所有的只读分支、GOPROXY/GOSUMDB off。**未实测 Go 依赖解析成功或缓存完全无需写回**；若宿主仍需下载/回写，按环境阻断，不放宽权限。临时 ELF 仅按固定 ELF64 头和 exit(0) 机器码构造并静态检查，不能称为已执行成功。

## 3. 与简报第 1–6 项的终表

| 项 | 到场 S463 状态 | 本件材料状态 | Bodhi/X148x 仍待 |
|---|---|---|---|
| 1 降权启动器与逐命令同 PID 收据 | 未开始/缺文件 | 编写完成、静态解析合格、已 pin | 系统调用成功、真实身份/继承与 exec 收据 |
| 2 S437 基础宿主监督器与差异表 | 未开始/缺文件 | 适配、保留段核对与差异表完成、已 pin | 宿主监视/门控/异常清理/双账行为与新复审 |
| 3 清单、命名空间/路径/环境/28 命令 | 只有 S462 阻断候选 | 材料完成；28/28 argv/顺序不变；目录/模式/owner 要求固定 | 宿主实际 namespace inode、外部工具物理 pin、副本物理 pin；这些未知项未冒充已冻结 |
| 4 副本制备与边界脚本/收据格式 | 未开始/缺文件 | 规程、源属性、制备器、检查载荷与格式完成 | 副本实物与真实可读/不可改写/写槽全周期 |
| 5 R54-Q2 全项预检包 | 未开始/缺文件 | 探针源码、ELF 字节、清单/预期/失败判据完成 | 最终形态非 root 探针、锁竞争、清理与守卫原件；本件未运行 |
| 6 单点 REVIEW_ID、内容门、两次读回、自检 | 仅 S462 阻断封存版本 | 当前材料版本全部完成并零漂移/零不符 | 宿主副本/绑定 pin 和实测归档后再独立预检；不签 PASS |

材料是可审阅、可复算的交付版本；这张表不把“有脚本”改写为“脚本已实测”，不把材料完成改写为实际执行代构建完成。

## 4. 完整工件、状态与 pin

以下均相对于 C。`reference/` 为 Freeze-07 原件字节复用且各自独立 pin；`basis/` 为简报/裁定/原始可行性材料归档；其余为 S463b 补齐或审计材料，均已静态核验。完整八字段在 material-pins.json，独立源/副本 pin 在 static-audit.json；可读全表另见 artifact-inventory.md。不存在的 S463 工件和未产生的宿主收据没有 pin。

| 工件 | 状态 | bytes | SHA-256 |
|---|---|---:|---|
| `BODHI-RUNBOOK.md` | S463b 补齐/静态合格 | 7845 | `0444dfaa7088a96727ce09bd5c85de327e6a4066a94cc757cb3badfb7385470d` |
| `S437-DIFF.md` | S463b 补齐/静态合格 | 5399 | `72356948eaa8c2ba33d90b4011a5cdea7507c490e4cdecb3c81b983ed90d093d` |
| `arrival-audit.json` | S463b 补齐/静态合格 | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 依据原字节归档 | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/r54-result.md` | 依据原字节归档 | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 依据原字节归档 | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/s463-brief.txt` | 依据原字节归档 | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 依据原字节归档 | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `boundary-probe.py` | S463b 补齐/静态合格 | 6645 | `6b883cbd3c785045baa6ecd73e627bd6e0a1e32da4f91accec4a66b533cf89de` |
| `command-comparison.json` | S463b 补齐/静态合格 | 228545 | `c153b0e8ab7f790cdb4b4729560f4ff6aca91ebf1abed74d3bc7fd029692016a` |
| `common.py` | S463b 补齐/静态合格 | 5658 | `8d066c97638fe8676e18e522ff76a2ac3052f4ef63d9f6f43341d1972bdc83da` |
| `drop-exec.py` | S463b 补齐/静态合格 | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` |
| `execution-plan.json` | S463b 补齐/静态合格 | 549777 | `ed1d4bd7b7fded2ed5d15b229096cbe8464a35392c2eec15f76fdf241b9aab71` |
| `host-supervisor.py` | S463b 补齐/静态合格 | 33989 | `089e19177674d1d172b1779413b7f875b4dc2738c1b25002ae459a01d1a55b4f` |
| `ledger-worker.py` | S463b 补齐/静态合格 | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` |
| `parameters.json` | S463b 补齐/静态合格 | 3362 | `0ffdec62fa2b9cfb5c8f4027cb3b75d4c4a1113d93dd4f6908dfb8078ab0877b` |
| `prepare-copy.py` | S463b 补齐/静态合格 | 5955 | `9657209c9836b959280a7174b45bcd436864e66cb5284325a3e78bc54a99d8fd` |
| `prior-material-candidate-pins.json` | S463b 补齐/静态合格 | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` |
| `probe-contract.json` | S463b 补齐/静态合格 | 4016 | `6a43164d35267bd8789efb824c5eda7fc5bca98f6488d3d18e0d1f21a06f9f3d` |
| `probe-exit0.elf` | S463b 补齐/静态合格 | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` |
| `receipt-schema.json` | S463b 补齐/静态合格 | 2367 | `5fe9dbeb970fa45a624173066a743a9b8fac13e7d37cf1cf7050dc9e49cf4070` |
| `reference/execution-plan-frozen.json` | 原字节保留/核齐 | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` |
| `reference/external-tools.json` | 原字节保留/核齐 | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` |
| `reference/frozen-inputs.json` | 原字节保留/核齐 | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` |
| `reference/r53-limited-contract.json` | 原字节保留/核齐 | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` |
| `reference/r53-limited-judge.py` | 原字节保留/核齐 | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` |
| `reference/s434-revision-01/audit-jsonl.py` | 原字节保留/核齐 | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |
| `reference/s434-revision-01/expected-descendants.json` | 原字节保留/核齐 | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 原字节保留/核齐 | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 原字节保留/核齐 | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` |
| `review-binding-contract.json` | S463b 补齐/静态合格 | 938 | `ba8cbb93d978fb491e09e1cc6c1b8ac98678da9729028ca8b325e09bec00aade` |
| `seal-materials.py` | S463b 补齐/静态合格 | 9601 | `b41727fbcf07b186afa79f71f3ded61b937339ed3decad24f98b2cd6a43a7c76` |
| `slot-probe.py` | S463b 补齐/静态合格 | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` |
| `source-attributes.json` | S463b 补齐/静态合格 | 14287050 | `13d423cf8408a7c97489f28b20959e82defea573cf505aea6348e4a4e2611a8b` |
| `static-audit.json` | S463b 补齐/静态合格 | 8507 | `7dd1a39c73f7379959a96353b9e5ef59eb0b1204de628fc8df593e97e472313d` |

材料清单及自证明工件单独 pin（自证明不递归纳入其所证明的同一 manifest；无可执行/控制输入因此被排除）：

| 工件 | bytes | SHA-256 |
|---|---:|---|
| `material-pins.json` | 11870 | `f8c6bc14959cf934881e4f0133dc8c3021956d2ea965499d8cfefb089695a6f2` |
| `readback-01.json` | 11740 | `84424ec3a8fdf30e096e7a4cd4858cc8e49c80d29d92a292f70c8d53e7fabb60` |
| `readback-02.json` | 11740 | `6a5f193d58c51a9a076dc142123379d3ae33e27f3ee9c43131fd5216cc274e2c` |
| `pin-self-check.json` | 11913 | `827e343c9ef07e3c43d6365a1aa5477a84dfc8ac65a57ab9a03f9ac930dc12da` |
| `delivery-verification.json` | 2081 | `6b38cedd19caa685295ecc33036043093f99b0a5400f860440016d82d0ed61e0` |
| `artifact-inventory.md` | 4031 | `d5c94513795e07b76bb5ca8f547b01beb84cc17f53f01b16856df4ead6b94e8e` |

## 5. 读回、自检及保全结论

- 定版可执行/控制/依据材料 **35 项**，连同 material-pins.json 共 **36 项**作两次同版本八字段读回。两次均零漂移，读回间隔 **2.074830163 秒**。随后从最终物理文件重建八字段 pin，36/36 相符，mismatch=0。读回字段为 bytes、sha256、device、inode、mode、nlink、mtime_ns、ctime_ns。
- **12 个 Python 文件**经 AST 解析和 compile 检查（不 exec）；JSON 均可解析。S437 原函数段/monitor 与 R53 限定 outcome 保留关系经静态逐字节核对；ELF 头/长度/机器码静态核对。没有通过导入或执行启动器/探针来“验证语法”。
- 全量冻结源 **17414 文件 / 1838 目录**与既有八字段/目录集合及执行属性核验一致；S462 到场 **51 文件**全部八字段和路径集合一致，七个旧域 **1878 项**元数据/文件摘要与路径集合一致，差异 0。首个 S463b 材料候选的 **40 文件**也按全部八字段核验一致；未覆盖其 seal 或回写其 pin。旧域与源文件只是只读核对。
- 新材料及保留的首个候选分别位于同域的 s463b-materials-final 与 s463-continuation；报告仅在任务指定回退位置 tasks；S462 文件没有改名、覆盖、chmod/chown、清理或重算回写。新增 C 会改变 Freeze-08 容器目录本身的成员；不将容器目录这种必然变化误说成 S462 封存文件 pin 漂移。
- 以上是**材料交付与原件保全**证据；不是宿主输入边界、降权成功、探针通过或产品测试通过证据。source material 的 inode/device 不作为宿主副本物理 pin 使用。

## 6. 未运行声明与旧账

本件未执行 prepare-copy.py、host-supervisor.py、drop-exec.py、boundary-probe.py、slot-probe.py、ledger-worker.py 或 ELF；未制备宿主副本，未运行任何探针、身份可行性试验、正式包装脚本或旧监督器。实际运行的新增控制工具仅为 **seal-materials.py 的本地静态解析/只读保全与材料读回封存**；它不导入/exec 载荷、不调用 subprocess 或 Go。

正式 Go test **0/28**；go version/list/test/vet/build 均未运行。没有新增 Skip、放宽断言或修改产品/测试源码；现有工作树脏项属于既有状态，以冻结源全量 pin 保全核验为证，不把旧改动归成本件。

本代严格账/限定账运行结果均 **NOT_RUN**；无 PREFLIGHT_PASS、具名正式授权、产品接受或 A9 关闭声明。Freeze-07 旧账保持严格 FAIL / 限定 FAIL_OR_INCOMPLETE，213 PASS / 1 FAIL，第 7–28 条未启动；S462 继续保持“沙箱身份映射阻断、构建未完成、非产品问题”，不追记为本件材料成功或后来宿主成功。
