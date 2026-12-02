# S463m（星驰）Freeze-08 微修订交付

材料标识 **S463m-final-01**；材料目录 [s463m-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01)。仅完成 Freeze-08 材料修订、静态核验、重钉、读回与自检。宿主执行归 **Bodhi**，预检复审与逐项排除裁定归 **X148x**；正式 **test 仍 0/28、未获授权**，vet/build 未启动，A9 未关闭。goals 全程只读。

## 事故依据与处置范围

已先读事故 12 原文及其 CORRECTION、S463l 材料与最终报告。CORRECTION 是本次边界判断依据：17,401 项项目输入清单在 `.localtools/linux-cache` 下没有输入；冲突仅来自一个 telemetry/mode 辅助文件的父目录进入冻结集，同时该父目录又是 write_slots[3]。探针无误，保留 boundary-probe.py 和 slot-probe.py 原字节。S463l 守卫、slot 套件及 post-release 已通过，预检停于边界探针；不把历史通过移植为新代通过。

## 逐项排除登记

- 权威原件：[exclusion-attributes.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/exclusion-attributes.json)；可读索引：[EXCLUSION-REGISTER.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/EXCLUSION-REGISTER.md)。
- 唯一源项 `/home/hatch/workspace/projects/LevNote/.localtools/linux-cache/telemetry/mode`；Go 工具链遥测运行时产物、非项目输入。源 bytes=4，SHA-256=`b470b84cf0cd3189e10615bffea7d5cbd9f61134ba1c2cfd513ddd45b776a5f6`，regular、uid=0、gid=65534；完整八字段 pin 与原始 xattr hex 在原件逐项列明。
- 登记形状沿用 13 项 provenance 的 files/original_pin/type/uid/gid/xattrs；13 项 provenance 原登记与原地守卫逐字不改。运行时排除另表登记，不把 17,401 项改成 17,402 项。
- 制备器不复制、不生成、不作为辅助项登记 mode；六写槽创建后显式核对空目录，副本 mode 必须不存在。双侧守卫只检查副本缺席与登记摘要绑定，不访问或约束源 mode。源产物存在不构成制备停机，源文件未修改、删除或迁移；其源 pin 只记录登记来源。
- `EXCLUDE_RUNTIME_ARTIFACT_NO_COPY`、`PENDING_X148x_PREFLIGHT_RULING`、`approved=false`。X148x 在预检裁定；正式门要求该裁定与排除清单摘要绑定，未伪造任何通过或授权。

## 新增封存静态检查及原检查继承

- 新增结果：[slot-disjointness.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/slot-disjointness.json)；逐槽可读结果：[SLOT-DISJOINTNESS.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/SLOT-DISJOINTNESS.md)；静态实现：[slot-disjointness.py](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/slot-disjointness.py)。
- 完整列出 **19,409 个保护路径**及来源类别、匹配槽、逐项结果；冻结集包含映射到副本的项目文件、所有计划复制材料辅助文件、两份宿主收据、冻结目录及全部父目录。**6/6 写槽 PASS，交集为空，mismatch_count=0**。
- 内存反例重新引入 `.localtools/linux-cache/telemetry/mode` 辅助项，准确拒绝 write_slots[3]；把槽放在冻结 basis 父目录亦被拒。仅作路径集合计算，没有实际运行探针。
- 原 AST/JSON 静态交叉检查继续执行并钉存：[static-cross-check-contract.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-cross-check-contract.json)、[static-cross-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-cross-check.json)、[STATIC-CROSS-CHECK.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/STATIC-CROSS-CHECK.md)。**143 个检查点、321 个字面量/容器位置、44 条语义规则，全部 PASS**；4 个既有类型的内存反例均被识别，加新集合检查的 2 项共 6 项。
- [preparer-change-operations.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/preparer-change-operations.json) 列出与 S463l 的 11 项精确制备器操作，以及 common.py/host-supervisor.py 的精确局部操作。审计从 S463l 原字节应用这些审定文本操作并比较，绝不导入或执行制备器。
- [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-audit.json) 在 manifest 签发前重做原 pin、目录、保全域、完整前代链、R57 与新增集合检查。

## 参数与逐文件差异

参数差异原件：[parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/parameter-diff.json)，**546 项**（原 10 表叶差异，加 2 个此前不存在的新登记/操作表完整对象）；逐文件差异：[revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/revision-diff.json)，覆盖 **113 行**。

| 项目 | S463l | S463m |
|---|---|---|
| 修订 | S463l-final-01 | S463m-final-01 |
| base | /home/levnote-freeze08-s463l-01（已消费） | /home/levnote-freeze08-s463m-01（仅登记） |
| material relative | .../s463l-materials-final-01 | .../s463m-materials-final-01 |
| 新预检目录 | runs/preflight-s463l-01 已消费 | runs/preflight-s463m-01 仅登记 |
| 已消费清单 | 8 项 | 9 项：追加 S463l；参数与制备器同步 |
| S463l 状态 | 已发收据，停于事故 12 | 原样保全、不续拷、不补签、不复用 |
| mode | 生成只读辅助文件，父目录与写槽冲突 | 独立逐项排除；副本缺席、槽起始为空 |
| 封存检查 | 既有 AST/JSON 全常数交叉核验 | 保留并同步，加冻结路径/全部父目录与写槽不交 |
| basis | 20 件 | 21 件，新增事故 12 全文含 CORRECTION |
| xattr 清单覆盖 | 100 项 | 108 项，原期望逐值保留并仅加新增材料 |
| 13 provenance / source | 原登记与既有 pin | 原字节不变、基线不刷新 |

逐文件计数：`{'CHANGED': 25, 'ADDED': 8, 'UNCHANGED_BYTES': 72, 'ATTESTATION_BOUND_BY_DELIVERY_OR_REPORT': 8}`。普通工件逐项列出前后 bytes/SHA-256；8 项自指证明行通过 manifest → delivery → 本报告闭合，未宣称递归自哈希。未改的材料逐字相同；历史 basis、reference、replay、pin/verify 算法及 mtime_ns/ctime_ns 沉降语义、扫描器、drop-exec、R57 精确三名/0x31 只观测规则、slot 目录 chmod/收据前自检均保留。28 条正式 argv、包序与判据、app 最后、R53 双账保持原样。容量仍 **1+1+2+1+1.5=6.5 GiB**，持久归档至少 **512 MiB**；容量证明块除新修订/路径外逐字不变，R55/R56 原文条件不变。

## basis 清单

权威清单：[basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/basis-inventory.json)；**21/21 与来源原文逐字节、bytes 与 SHA-256 全匹配**。事故 12 的 CORRECTION 与原文一起保存，不截取、不改写。

| basis 文件 | bytes | SHA-256 |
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
| `basis/ctrl-freeze08-preflight-incident-12.md` | 2022 | `3f544adbf9b685c82fd5677dcd1d8728fa40022591685a4106e4a44ed550ddce` |

## 新修订 pin 总表与证据闭合

权威八字段总表：[material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/material-pins.json)；人读总表：[artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/artifact-inventory.md)。manifest 覆盖 **107 件材料输入**；含 manifest 的封存读回集合为 **108 件**；全部最终材料 **113 件**，由 manifest、delivery 与本报告完整绑定。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| [exclusion-attributes.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/exclusion-attributes.json) | 2240 | `ae61a9d6e6f6f9d800a1c8c287cda40e9290cb45c06fa420c1b40821dc561aa8` |
| [slot-disjointness.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/slot-disjointness.json) | 4622688 | `63ad297ba07d3268ee1ee1dc23258dfa6e812e834c748487f709f0a01c270c09` |
| [parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/parameter-diff.json) | 187519 | `df4e6cdc812e1e9c974f5e594aa6c58f9b00b72ce4f90148599b455ad5cad41f` |
| [revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/revision-diff.json) | 51962 | `e7399181e64cb88ae61937e0b6393e18e9fa9bdc210d9b41cb2e23f719812ceb` |
| [basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/basis-inventory.json) | 7200 | `f51fab01be98165c7b90d1c4f7449c4ff3a984b6c700d74fa832145f3d95abca` |
| [material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/material-pins.json) | 35618 | `4a2a6b691e37cc3fa73521ab1749d4d00ff6d1b2dc8a326841c99142e57a2e1a` |
| [static-cross-check-contract.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-cross-check-contract.json) | 204438 | `8e0aa6e3529d6cc3f2d56ea8feacefca6f51e1ebdc999267e070660fca3d3f6e` |
| [static-cross-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-cross-check.json) | 250478 | `3e613f6be100d93a09c31020db5b94d05aa1c37ffbbd2ac0d3c2a5b74e6a5f50` |
| [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/static-audit.json) | 3364 | `b1f264de10fdf7df87ff64aae507f993da6fe862db86951509427c1d2486314d` |
| [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/readback-01.json) | 35398 | `e0cc6504ed72580e2af7f684cde8e9a354cfae6f8b1b5ccae86a8753e884e19c` |
| [readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/readback-02.json) | 35398 | `551fb3b841f29cc08f2082cc90ee02a29bd583d3941dbfea2d08c8a8199d1695` |
| [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/pin-self-check.json) | 35616 | `b586ecd75732b809f7766875924642322a45ace5433c37d00f12b7bb1e08fc98` |
| [artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/artifact-inventory.md) | 12462 | `3e1c31f3ca0a3077f41fc1099318f380f142b88b94c4fa794b21896f621198e3` |
| [delivery-verification.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/delivery-verification.json) | 2422 | `fb31803000fdc4eb6055c9dbb5e893bf2d5fa9cac8dd2509a6d8c7d5c7496213` |

## 间隔读回与最终重建结论

- 静态 seal 真实退出码 **0**。两次 [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/readback-01.json) / [readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/readback-02.json) 各 **108 件**全八字段，均 `match=true`、`mismatch_count=0`；间隔 **2.066880298 秒**，同一版本零漂移。
- [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463m-materials-final-01/pin-self-check.json) 从最终文件独立枚举重建 **108 件**全八字段 pin，`reconstructed_from_final_files=true`、`two_readbacks_same_version=true`、`mismatch_count=0`。
- [s463m-final-verification.json](/home/hatch/workspace/projects/LevNote/tasks/s463m-final-verification.json) 封存后再次独立重建 **113/113 件**，核对 manifest、所有 attestation、readback 与 selfcheck，零不符；同时复验 S463l 原 **105 件**及 Freeze-08 保全域 **1,087 件**，继承的 841 项旧基线未刷新。
- 完整 R57 原始 stderr **19,690 条**观测，序号连续、全部 COMPLETE、零失败；17,415 项源观测（17,401 项目+13 provenance+1 本次排除登记来源）与 1,838 目录齐全，三轮各 108 件封存读回/重建观测齐全。

## 外部证据及静态自停披露

封存前静态核对曾识别新 host-binding 冻结集合引用导致契约出现次数从 3 到 4，已逐行核对后同步。独立静态预审另因新增断言误要求无该字段的 command-input-audit.json 提供 material_revision 而 exit 1，在任何 manifest/static-audit 签发前停止；仅修正该断言，保持原表 schema，随后完整 seal 重新验证并 exit 0。初次预审原 stdout/stderr 原样保留，未覆盖失败日志。两次都是静态材料检查，不是宿主预检或产品测试。

| 外部工件 | bytes | SHA-256 |
|---|---:|---|
| [tasks/s463m-static-review-01-stdout.log](/home/hatch/workspace/projects/LevNote/tasks/s463m-static-review-01-stdout.log) | 0 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| [tasks/s463m-static-review-01-stderr.log](/home/hatch/workspace/projects/LevNote/tasks/s463m-static-review-01-stderr.log) | 11188048 | `52dd5f14da1f96ee86787504808c0c366634eb5a8a5bc4561675e5630ce8b30b` |
| [tasks/s463m-seal-stdout.log](/home/hatch/workspace/projects/LevNote/tasks/s463m-seal-stdout.log) | 383 | `4e1e4256e4090f87c8661b06624bfb24950d0e4fdb631544b27d63b1734914c3` |
| [tasks/s463m-seal-stderr.log](/home/hatch/workspace/projects/LevNote/tasks/s463m-seal-stderr.log) | 11402065 | `d1155dc52812f2912e6471c2e622c2e540e05cb2a673359cae3e594e079cf579` |
| [tasks/s463m-final-verification.json](/home/hatch/workspace/projects/LevNote/tasks/s463m-final-verification.json) | 40092 | `05695031bb29b6af120ef5efebed0377a7f42dcbbbd6596d41ca1b13412e8b07` |

## 未运行声明

本次只执行材料域读写、AST/JSON 与文件/xattr 静态核验、静态封存和读回/重建。**未运行 prepare-copy.py、host-supervisor.py、drop-exec.py、boundary-probe.py、slot-probe.py、continuation/offline-replay 入口、任何 Go version/list/test/vet/build 或正式命令。未查询旧/新宿主 base 现场，未创建 /home/levnote-freeze08-s463m-01，未创建预检运行目录，未补造宿主身份、wait/ACK、收据、PREFLIGHT_PASS 或授权。**

宿主执行仍归 **Bodhi**，预检复审与排除登记裁定归 **X148x**；**正式 test 仍 0/28、未获授权**。材料交付完成不代表宿主制备、预检通过或正式冻结完成。
