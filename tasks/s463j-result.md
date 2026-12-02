# S463j（星驰）Freeze-08 材料微修订交付

已完成 R57-Q1 限定口径与 R57-Q2 复审权限修订，当前版本 **S463j-final-01**。本报告仅交付静态材料；宿主制备与非产品预检仍待 Bodhi，独立裁可仍待 X148x。正式 **test 0/28、未获授权**，A9 未关闭，vet/build 不启动。goals 只读，未写入。

## 交付入口

材料目录：[s463j-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01)。

| 交付项 | 路径 |
|---|---|
| GUARD-DIFF.md | [GUARD-DIFF.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/GUARD-DIFF.md) |
| guard-diff.json | [guard-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/guard-diff.json) |
| parameter-diff.json | [parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/parameter-diff.json) |
| revision-diff.json | [revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/revision-diff.json) |
| basis-inventory.json | [basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/basis-inventory.json) |
| artifact-inventory.md | [artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/artifact-inventory.md) |
| material-pins.json | [material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/material-pins.json) |
| readback-01.json | [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/readback-01.json) |
| readback-02.json | [readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/readback-02.json) |
| pin-self-check.json | [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/pin-self-check.json) |
| static-audit.json | [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/static-audit.json) |
| delivery-verification.json | [delivery-verification.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/delivery-verification.json) |
| XATTR-POLICY.md | [XATTR-POLICY.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/XATTR-POLICY.md) |
| BODHI-RUNBOOK.md | [BODHI-RUNBOOK.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/BODHI-RUNBOOK.md) |
| consumed-bases.json | [consumed-bases.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/consumed-bases.json) |

## 精确口径与逐守卫差异

仅 user.hatch_tainted、user.hatch_tainted.n、user.hatch_tainted.u，且值为单字节 0x31，改为记录性观测。允许源侧漂移检查、副本比对、生成件期望中缺失/部分/全部出现，不等待补齐，不写入、清除或复制标记制造相等。任一三项出现其他值即 STOP；其余 xattr 仍按原冻结期望逐名逐值严格相等。不按零字节分流，不按名称前缀豁免。

GUARD-DIFF.md / guard-diff.json 覆盖 32 项：制备源/副本/材料/目录、13 件 provenance、copy-pins 实测与后续复核、telemetry、材料 manifest、全部 put/JSONL/raw/流与输出扫描、payload/stage/live 双侧守卫、静态封存和 Bodhi 日志/归档；旧审计回放脚本明确仅作历史原件。每行列出旧判据 → R57 新判据及侧别，不用全局“忽略 xattr”替代。

每次实际观测完整保存路径、侧别、检查点、名称和原始值（无损 hex）；成功空集显式记录。枚举/读取失败记录 FAILED 与部分结果并抛错；日志写入/flush 失败同样停止，不得作为空集或签通过。观测通过控制器原始 stderr 的 R57_XATTR_OBSERVATION 行交付，Bodhi 必须完整捕获、钉存、按阶段归档并复核覆盖，缺证即停。copy-pins 的文件、辅助文件及目录另存实际 xattrs，不填充或消除三项。

独立 inode、sha256、size、mode、uid/gid、nlink、目录项、双侧进出/持续守卫、退出先于清理不变。mtime_ns/ctime_ns 继续进入各侧沉降 pin 与后续复核；不得猜测原因或刷新基线放行。

## 新参数与消费状态

| 项目 | 本代值 |
|---|---|
| 修订 | S463j-final-01 |
| base | /home/levnote-freeze08-s463j-01 |
| copy_root | /home/levnote-freeze08-s463j-01/inputs |
| material_relative | .localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01 |
| stage_root | /home/levnote-freeze08-s463j-01/evidence-stage |
| slot | /home/levnote-freeze08-s463j-01/slot/go.lock |
| 新预检运行目录 | runs/preflight-s463j-01（位于本代 material_root） |
| 正式登记目录 | runs/test-s463j-01、runs/vet-s463j-01、runs/build-s463j-01；限定账 runs/test-s463j-01-r53-limited |
| Bodhi 作业原始记录 | /var/lib/levnote/freeze08/s463j-01/ 下分阶段 create-only |
| 阶段后工作区归档 | -08/s463j-host-archives-01/ 下分阶段 create-only |

parameters.json 中 material_root、host_binding_path、copy_pin_manifest_path、各写槽、HOME/缓存/module-cache、运行目录和环境均由新 base 派生。上述宿主路径仅登记，本会话均未创建。

parameter-diff.json 对直接前修订 S463i 的 **10 张控制表、545 个 JSON leaf 差异**逐项列旧值/新值及字段是否存在；revision-diff.json 对前代全部 95 件和本代最终 99 件逐工件列状态与内容 pin。自指工件以 material-pins → delivery → 本报告闭合，未伪造递归自哈希。

consumed-bases.json 在原清单不变的基础上新增 **s463i-01：17,476 件、材料环停止、无制备收据、原样保全**；项目输入已复制 17,401 件，未运行预检，不续拷、不补签、不修补、不复用。既有七个已消费 base 与仅登记作废 S463e 分列；未检查或改动任何旧宿主 base。

## 原件、不变量及权限

basis 清单共 **18 件**，逐件与源原文 bytes/SHA-256 一致；事故 04 CORRECTION、事故 01–09、R55/R56 原文及既有作废清单全部保留。新增原文 pin：

| 原文 | bytes | SHA-256 |
|---|---:|---|
| [basis/ctrl-freeze08-prepare-incident-09.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/basis/ctrl-freeze08-prepare-incident-09.md) | 1831 | `55473330fb83d89d771035e7240027c68fec9124948cf45e4a9d9bfff0baa392` |
| [basis/root-ruling-r57-20261201.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/basis/root-ruling-r57-20261201.md) | 2592 | `61c1f3ebbde47240a65e5c0a4e813d638081637088099ea160fea2f189ea7122` |

S463i 的 PIN-STABILITY-SEMANTICS.md、SCANNER-AMENDMENT.md 逐字保留；common.py 的 pin()/verify() 字节不变，S463i 扫描器整段及 drop-exec.py 字节不变，宿主各函数 AST 除 guard 检查点标签与新运行目录外一致。历史文档内旧 xattr/旧活动路径/权限升级说明由本代 R57 策略明确取代。continuation/replay 原脚本、结果与 21 件归档输入保留原字节，未重跑；不将旧 19/19 回放写成当前宿主验证。

容量原块仅替换必然派生路径与修订名，**1+1+2+1+1.5=6.5 GiB**、持久归档至少 **512 MiB**、宿主实际命名空间挂载/可用空间/配额证明、后台真实退出状态/原始流/权限与持久性、同 host generation 等 R55/R56 条件均不变。不能证明就环境阻断，不改道或加挂载。原始观测流计入既定预算，不借此次修订增加容量。

17,401 项项目文件、1,838 目录、13 件树外来源的分列及原地候选处置保持；全部既有 source/provenance 冻结 pin 与 xattr 期望记录未刷新。28 条正式 argv、包、选择器、required/forbidden 与严格/限定双账判据保持，app 第 28 条。S463i 95 件前代与继承保全基线逐项按原 pin 验证；仅对新到达证据路径追加保全条目。

R57-Q2 已定：Bodhi 回交本代原始宿主制备与非产品预检证据后，X148x 可一并裁可 xattr 修订、13 件原地来源处置、沉降 pin 与 S463i 扫描器修订；可签 PREFLIGHT_PASS，无需 Root 再审 xattr。**PREFLIGHT_PASS 不授权正式开跑**。正式轮必须 Root 另行具名签发，绑定本代材料、宿主、预检 pin、stage=test、精确运行目录及 controller/executor。本报告不签上述任何裁可或授权。

## 重钉、读回与自检结论

- 静态封存 exit 0；material-pins.json 钉存 **93 件材料输入**，加 manifest 共 **94 件**。
- 两次读回同版本全部八字段 match=true、mismatch_count=0，间隔 **2.066154300 秒**；没有刷新已有 pin。
- pin-self-check 从最终文件独立重新枚举并重建 **94 件**，全量零不符；两次读回与重建结果完全一致。
- 读回、自检、inventory 等自证工件由 delivery-verification.json 独立钉存，本报告钉存 delivery 与外部原始流，最终 99 件全部有 pin 覆盖。
- 完整静态 xattr 原始记录 **19,633 条**，序号 1–19633 连续、全部 COMPLETE，**1,850 条显式空集**；覆盖 17,414 件 source/provenance、1,838 来源目录及材料/生成件/两次读回/最终重建检查点。宿主副本尚未创建，没有伪造副本观测。
- delivery 保持 provenance_disposition_approved=false、preflight_pass=false、formal_authorized=false、final_runtime_freeze_complete=false、host_execution_pending=true。

以下内容 pin 为报告读取最终文件后所得；全八字段权威值在 material-pins、readbacks/self-check 和 delivery 中。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| [material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/material-pins.json) | 31076 | `144372174b642069f7fa1a63e9f6fef85b1e95d89e4fd6eb439b3c0ae9923767` |
| [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/static-audit.json) | 2620 | `31e7d6f40b7797461b91a0dd3f764001f0bab3240fe1e859f480cf9bad7c0cea` |
| [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/readback-01.json) | 30857 | `7ed95fc0010e57c14dda9a0ea7eca64ab9d2a607417262a3e35c2e09898c4034` |
| [readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/readback-02.json) | 30857 | `206e390992fa8f467e763a2ddbe894d7d3414b8309347d05219f1dfc7892dd83` |
| [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/pin-self-check.json) | 31074 | `b457a049d17022e75c4febf125ff9cba622a623115b2c7dd728f8d944a4b1b6b` |
| [artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/artifact-inventory.md) | 10903 | `9ce4adf73559ec78a790f0adad23436f6dc3cdb9337da5487f6e00e12b05b585` |
| [delivery-verification.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463j-materials-final-01/delivery-verification.json) | 2379 | `19778ac1dfe3f403c32b854bc5befdbbcae995a0ce4ce73bb92c3a4434e2d674` |
| [s463j-seal-stdout.log](/home/hatch/workspace/projects/LevNote/tasks/s463j-seal-stdout.log) | 379 | `a824f3ecfece6d1831351b08ddbaa48b24887a5fdfcca2378011a1f487905af6` |
| [s463j-seal-stderr.log](/home/hatch/workspace/projects/LevNote/tasks/s463j-seal-stderr.log) | 11364907 | `607071046dfb48cf1259a85c4b0dd945b541079a89b13641dffbf1309a6ed44c` |

## 未运行声明

本次只运行了材料编辑、只读静态语法/AST/文件与 xattr 校验、静态 seal、间隔读回和最终文件 pin 自检。**没有运行 prepare-copy.py 制备器、host-supervisor.py、drop-exec.py、boundary/slot 探针、continuation/offline-replay 执行入口、任何 Go version/list/test/vet/build 或正式命令；没有启动载荷、读取 /proc、发送信号或创建宿主 base/预检目录/授权收据。** 静态材料交付不等于宿主制备、预检通过或正式授权。正式 **test 仍 0/28、未获授权**。
