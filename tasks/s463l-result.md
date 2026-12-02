# S463l-b（星驰）Freeze-08 材料审计接续交付

## 接续盘点

接续者 **S463l-b**；材料标识继续为 **S463l-final-01**，不另造修订或宿主代。先读取 goals 原简报 `s463l-brief.txt`、项目事故 11 与事故 06、HANDOFF，再盘点原目录。本报告不是原中断会话的补造报告，所有新增结论均为本次实测静态结果。goals 全程只读。

| 对象 | 接续时状态 | 本次处理与结果 |
|---|---|---|
| 原目录 | 实存 92 件；前会话无最终 manifest、读回、自检、交付证明或报告 | 完整捕获接续时八字段 pin；未将日志中的计划当作已完成证据 |
| S463k 前代 | 100 件，已有封存/交付证明 | 先复验既有 manifest、证明链，再复验全 100 件八字段 pin；零不符，不重封前代 |
| Freeze-08 保全域 | 841 件 | 继承旧基线原样复验，完整文件集相同；不刷新旧 pin |
| basis | 20 件，含事故 11 原文 | 与各来源原文逐字节、长度、SHA-256 全匹配，保留原件 |
| 原始归档 | 21 件可用 | 原件八字段 pin 与材料内副本内容均复验；未重放或补造历史收据 |
| 来源与 provenance | 17,401 件源输入、13 件 provenance 原件均可用 | 全部既有八字段 pin 复验；封存再核来源目录 1,838 件和严格 xattr 期望 |
| 已完成内容 | 制备器与参数均为八项已消费清单；新 base、派生路径和事故 11 basis 已落盘 | 原样保留复验；不重新生成制备器或源清单 |
| 未完成内容 | 静态交叉检查器/契约/结果未入材料目录；参数与逐文件差异表、封存及报告均缺失 | 基于已验证原件补完新静态实现并重新计算，不从日志猜测重建结果 |
| 现有半成品 | `seal-materials.py` 已有检查接线但目标文件未落盘；`xattr-policy.json` 尚缺新文件覆盖 | 在原件上补完：封存检查器接线落地，计划宿主路径改为纯词法检查，新增文件精确纳入 xattr 策略 |

原目录 92 件中，**90 件连同 bytes/SHA-256/device/inode/mode/nlink/mtime_ns/ctime_ns 全八字段原样保留**；仅上述两件未封存半成品因补完发生变更。S463k 及其他旧材料没有写入。接续盘点原始清单：[tasks/s463l-continuation-inventory.json](/home/hatch/workspace/projects/LevNote/tasks/s463l-continuation-inventory.json)；最终独立复验：[tasks/s463l-final-verification.json](/home/hatch/workspace/projects/LevNote/tasks/s463l-final-verification.json)。

本次重启清除 `/home` 各 base，按用户明确事实与事故 06 处理；**未查询、验证、重建或修改其现场**。`consumed-bases.json/bases` 的既有状态文字保留为历史记录，不解释为本代现场仍存在。S463k 未创建、未消费由事故 11 原文证明；新 S463l base 仅登记。

## 交付范围与状态

材料目录：[.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01)。本次只完成静态材料交付；`material_delivery_complete=true`、`preflight_pass=false`、`final_runtime_freeze_complete=false`、`formal_authorized=false`、`host_execution_pending=true`。宿主执行归 Bodhi，预检复审归 X148x；正式 **test 仍 0/28、未获授权**，vet/build 未启动，A9 未关闭。

## 封存期静态交叉检查清单与结果

- 检查清单及逐件结果：[STATIC-CROSS-CHECK.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/STATIC-CROSS-CHECK.md)、[static-cross-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-cross-check.json)。
- 审定契约：[static-cross-check-contract.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-cross-check-contract.json)；可复算实现：[static-cross-check.py](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-cross-check.py)。
- **296 个字面量/容器、47 条语义规则、128 个检查点，全部 PASS，mismatch_count=0。**
- 覆盖制备器完整 AST 字面量目录、八项已消费和登记作废清单、参数键、文件数、base/copy/material/receipt/cache 派生路径、六写槽、uid/gid/groups、slot 父目录/锁 mode 与属主、收据身份与未授权常数、修订/预检名以及跨表绑定。
- 无 `parameters.json` 对应项的 schema、诊断和结构常数逐件明示为冻结结构策略，并与 S463k 制备器最小允许差异逐字核对；没有虚构对应参数。目录或 AST 锚点新增、删除、改值及跨表不一致均使封存在 manifest 签发前停止。契约不会由封存或 audit 自动再生成。
- 只解析 AST/JSON 和继承字节；不导入或调用制备器、`validated_plan`、运行辅助器或探针。

| 纯内存静态反例 | 结果 | 拒绝检查点 |
|---|---|---|
| `incident11_stale_seven_consumed` | 已识别 | `INVENTORY`, `REVIEWED_SOURCE`, `CONSUMED_LIST`, `PREPARER_MINIMAL_DIFF` |
| `parameter_uid_disagrees` | 已识别 | `RECEIPT_UID`, `WRITE_0_uid`, `WRITE_1_uid`, `WRITE_2_uid`, `WRITE_3_uid`, `WRITE_4_uid`, `WRITE_5_uid` |
| `parameter_slot_mode_disagrees` | 已识别 | `SLOT_OPEN_MODE`, `SLOT_FCHMOD`, `SLOT_CHECK_MODE` |
| `unregistered_source_constant` | 已识别 | `INVENTORY`, `REVIEWED_SOURCE`, `PREPARER_MINIMAL_DIFF` |

这四项只改内存中的源码文本/JSON 副本，验证同一静态审计的拒绝行为，不是宿主探针。真实八项清单包括 `s463j-01`，不包括 `s463k-01`；`s463k-01` 单列 `not_created_not_consumed`。

## 相对 S463k 的参数与逐文件差异

| 项目 | S463k | S463l |
|---|---|---|
| 修订 | `S463k-final-01` | `S463l-final-01` |
| base | `/home/levnote-freeze08-s463k-01` | `/home/levnote-freeze08-s463l-01`（仅登记） |
| material root | `.../s463k-materials-final-01` | `.../s463l-materials-final-01` |
| 新预检目录 | `runs/preflight-s463k-01`，未创建 | `runs/preflight-s463l-01`，仅登记 |
| 制备器硬编码消费清单 | 7 项，止于 s463i | 8 项，含 s463j；与参数同序相等 |
| 参数消费清单 | 8 项 | 同样 8 项，未追加 s463k |
| s463k 状态 | 事故 11：验证屏障处自停、零副作用 | 明确记为未创建/未消费；遵守一修订一 base，不复用名称 |
| 封存防线 | 只有各文件 pin，不保证同修订语义一致 | 新增封存期 AST/JSON 交叉检查及逐件契约/结果 |
| basis | 19 件 | 20 件，新增事故 11 原文 |
| xattr 输出覆盖 | 前代 95 项 | 100 项，完整纳入事故 11 和四件静态检查材料；继承项逐值不变 |

[parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/parameter-diff.json) 对原 10 张控制表重新计算 **530 个 JSON leaf 差异**。[revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/revision-diff.json) 有 **105 行**，覆盖前代 100 件和本代 105 件的并集：`ADDED=5`、`CHANGED=19`、`UNCHANGED_BYTES=73`、`ATTESTATION_BOUND_BY_DELIVERY_OR_REPORT=8`。五项新增为事故 11 原文及四件静态检查材料。普通工件逐项列出前后内容 pin；自指证明通过 manifest → delivery → 本报告闭合，不声称递归自哈希。

除清单同步、静态检查及必需的修订/路径/登记/新 basis 与 pin 披露外，全部继承前代。保留：事故 10 的 slot 目录显式 chmod/self-check；R57 精确三项标记只观测的口径；沉降 pin 与 mtime_ns/ctime_ns；扫描器原文和 drop-exec；28 条正式 argv、包序与判据、app 最后、R53 双账；13 件 provenance 原地守卫；容量 **1+1+2+1+1.5=6.5 GiB**、持久归档至少 **512 MiB**、R55/R56 条件。封存对这些继承约束全部复验。

## basis 清单

权威清单：[basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/basis-inventory.json)；20 件均与来源原文逐字节一致。

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `basis/ctrl-freeze08-preflight-incident-08.md` | 1734 | `6cc9edab83af93ecbfd6976e92cbe653e1b4e59bffa05d6acae85e2560fe6195` |
| `basis/ctrl-freeze08-prepare-incident-09.md` | 1831 | `55473330fb83d89d771035e7240027c68fec9124948cf45e4a9d9bfff0baa392` |
| `basis/root-ruling-r57-20261201.md` | 2592 | `61c1f3ebbde47240a65e5c0a4e813d638081637088099ea160fea2f189ea7122` |
| `basis/ctrl-freeze08-preflight-incident-10.md` | 1441 | `da03d897b025c0a886253ddd2b18345748ac60be78a06e6081da4e4dccccaafd` |
| `basis/ctrl-freeze08-prepare-incident-11.md` | 864 | `6a4f991367f084cea5a9d1241abcce8d7bc4ec4df188403a6ed67048d1ff7b51` |

## 新修订 pin 总表

人读总表：[artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/artifact-inventory.md)；权威八字段总表：[material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/material-pins.json)。manifest 覆盖 **99 件材料输入**；含 manifest 的封存读回集合为 **100 件**。全部最终材料共 **105 件**，其余自证明由 delivery 及本报告绑定；独立复验记录列出全部 105 件八字段 pin。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| [`material-pins.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/material-pins.json) | 33040 | `9b1400833049ae8b2306801a11c49fb67b37a4d4fe7a0c1071dd68947a656ec8` |
| [`static-cross-check-contract.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-cross-check-contract.json) | 176698 | `e023aeddfb3f1f2d69fc3a337a8a0b934ae8300a2bba6efbb34778caf550948b` |
| [`static-cross-check.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-cross-check.json) | 214127 | `5e071afeeb8748ad9707445cf31b2b6c2ec85f8f0519aa409397514977faead7` |
| [`static-audit.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-audit.json) | 2980 | `f3793e82afb48864516c0f7e205ab696813635fd33dbe56d5e97440d89207318` |
| [`readback-01.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/readback-01.json) | 32819 | `d374d27032a6edd2cba11e70be61b23fac5be56982ef523435009043b2045632` |
| [`readback-02.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/readback-02.json) | 32819 | `9b1104517aced018378e06298264952c26464b7df183522efcb37d45db11b7c0` |
| [`pin-self-check.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/pin-self-check.json) | 33039 | `95380c772bc0da4416ef26f60e6ffa4b09213c82d0c27aa4baa58bfc0d211c4e` |
| [`artifact-inventory.md`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/artifact-inventory.md) | 11589 | `af2285311dfca448f35e8e06f6c6b71eddeed14a368e9686c6dff19aeff29545` |
| [`delivery-verification.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/delivery-verification.json) | 2379 | `27e6c687f22d8d68d5d2448f73b4a1df332827fb0541508310c94ff72c97734b` |

## 两次读回与最终文件 pin 自检

- 静态 `seal-materials.py` 真实退出码 **0**；只运行静态封存入口。
- [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/readback-01.json) 与 [readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/readback-02.json)：各 **100 件**，均 `match=true`、`mismatch_count=0`；同一版本读回间隔 **2.069942952 秒**。
- [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/pin-self-check.json)：从最终文件独立枚举并重建 **100 件**全八字段 pin，`match=true`、`mismatch_count=0`、`two_readbacks_same_version=true`。
- [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463l-materials-final-01/static-audit.json)：17,401 source files、1,838 directories、13 provenance、20 basis、100 前代文件、841 件 Freeze-08 保全文件均复验；旧基线未刷新。
- [tasks/s463l-final-verification.json](/home/hatch/workspace/projects/LevNote/tasks/s463l-final-verification.json)：封存后独立重建全 **105 件**，manifest、读回、自检及 attestation 链全匹配，零不符；90 件接续前文件八字段原样保留。
- 原始 R57 stderr 共 **19,657 条**观测，序号连续、全部 COMPLETE、零失败；每次读回/最终重建的 100 条记录、17,414 条原件观测和 1,838 条目录观测均齐全。原始流完整保留，不采样或重建。

## 外部证据绑定

这些外部工件由本报告直接绑定，避免 material manifest 的自指循环。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| [`tasks/s463l-continuation-inventory.json`](/home/hatch/workspace/projects/LevNote/tasks/s463l-continuation-inventory.json) | 32156 | `ef5b3042a00fe91e3b11bc4692eb591a473b24510449dd010ab9b7e8221e4e5c` |
| [`tasks/s463l-final-verification.json`](/home/hatch/workspace/projects/LevNote/tasks/s463l-final-verification.json) | 36321 | `3ad84296090a9e03b78383bd12590ecadc16b3aa0a87f5a0e02d40cfae5cd39a` |
| [`tasks/s463l-seal-stdout.log`](/home/hatch/workspace/projects/LevNote/tasks/s463l-seal-stdout.log) | 382 | `d80b9bd967adbf904dd94cb76588561a02e007fc01718ecc9180ab9b443b2a58` |
| [`tasks/s463l-seal-stderr.log`](/home/hatch/workspace/projects/LevNote/tasks/s463l-seal-stderr.log) | 11361009 | `9e6238217525c0f8f91a1c6fc4cf4c0dbb5f411d8b83183f59a294522f8d5869` |

## 未运行声明

本次仅做只读盘点、AST/JSON 与文件/xattr 静态核验、未封存材料补完、静态封存、间隔读回和最终 pin 自检。**没有运行 `prepare-copy.py`、`host-supervisor.py`、`drop-exec.py`、`boundary-probe.py`、`slot-probe.py`、continuation/offline-replay 执行入口，或任何 Go version/list/test/vet/build、正式命令。没有检查 `/home` base 现场、创建或修改宿主 base、预检运行目录、授权收据或载荷，没有伪造进程身份/等待/ACK/宿主收据。**

静态检查构造阶段的临时辅助脚本曾因动态写槽 AST 不可字面求值自停，另一次为优化重复 AST 索引而中止；均发生在审定契约和结果生成前，仅有未封存的新检查器源码，不涉及制备器、探针或产品执行。随后读取实际文件状态，保留半成品并修正，只签发一次成功的最终静态封存；没有覆盖失败的宿主证据或已有封存输出。

宿主执行仍归 **Bodhi**，预检复审仍归 **X148x**；正式 **test 仍 0/28、未获授权**。本报告证明材料交付完成，不证明宿主制备、PREFLIGHT_PASS 或正式运行已完成。
