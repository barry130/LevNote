# S463g · Freeze-08 材料接续封存报告

复验时间：2026-11-30T19:50:56.531991+00:00。修订：`S463g-final-01`。结果范围仅为材料静态封存；X148x 独立预检裁可仍待完成。

## 接续盘点

### 中断时点完成度

| 简报要求 | 中断时磁盘状态 | 本次接续结果 |
|---|---|---|
| xattr 等值集与全面清扫 | `common.py`、`prepare-copy.py`、`host-supervisor.py` 与 runbook 已有部分改动，crosswalk 草稿存在；`xattr-policy.json` 缺失，生成类守卫的期望集没有机器可读绑定，无法验收。 | 补齐逐材料路径 policy、源/副本/目录/收据与 supervisor 输出检查；清扫结果见 xattr 对照表及静态审计。 |
| 新 base 与派生路径、新预检目录、S463f 状态 | `parameters.json` 等已写入 G base 与派生路径，`runs/preflight-s463g-01` 已登记；S463f 状态写在 runbook。新 base 未创建。 | 保留并复核 G 派生路径；S463f 状态继续登记。当前命名空间没有 S463f base，物理保全不能在本次复验。 |
| 事故 05 入 basis | incident 05 原文已复制到 `basis/`，但 basis inventory 仍为 12 件且未纳入 pin 集。 | 按原文 1,596 bytes / SHA-256 重核，纳入 13 件 basis 清单及全量 pins。 |
| 全量重钉、两次读回、自检、S463f 逐项差异 | 读回、自检、材料 manifest 和 delivery verification 均是 S463f 版本；revision diff 还是 S463d→S463f。 | 重建 63 项物理 pin；S463g 两次间隔读回 58 项、零漂移；最终自检 58/58、0 mismatch；更新 63 行 S463f→S463g 差异表。 |
| 运行边界 | 中断前未运行制备器、探针或正式命令。 | 本次继续保持未运行；只做材料静态审计、哈希/元数据读回并执行材料封存器。 |

### 保留件

- S463f 材料目录原样保留，60 件逐文件八字段 pin 与其当前磁盘状态相符；没有回写 S463f。详见 [previous-revision-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/previous-revision-pins.json)。
- G 目录中与 S463f 字节相同的 35 件按原样保留；其余差异均逐项列在 [revision-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/revision-diff.json)。
- S463f 原有事故、容量和已消费现场证据保留；扩充后的 Freeze-08 保全集合为 363 件，见 [preservation-baseline.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/preservation-baseline.json)。
- S463f 报告记录 base 制备成功、预检被拦且原样保全；但本次只读查看发现 `/home/levnote-freeze08-s463f-01` 在当前命名空间不存在。未尝试重建或移动；报告与材料如实标记物理状态不可复核。

### 补完件

- 新增 `xattr-policy.json`，对全部 57 件制备材料与 `material-pins.json` 列明期望集；补全 `common.py`、`prepare-copy.py`、`host-supervisor.py`、静态封存器及 probe contract 的完整集合守卫。
- 更新 `BODHI-RUNBOOK.md`、`XATTR-POLICY.md`、pin 语义说明、S463f→S463g 参数/工件差异；明确 X148x 裁可与超权升级 Root 的交接。
- 将事故 05 原文字节加入 basis 和 inventory；将即时前版 pin 更新至完整 60 项，保全基线扩到 363 项。
- 重新生成静态审计、材料 manifest、两次读回、自检、pin inventory 和 delivery verification；没有重制任何 base。

## 交付状态

封存目录：../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/（本轮未创建 `/home/levnote-freeze08-s463g-01`；新 base 仅登记）。G 预检目录只登记为 `runs/preflight-s463g-01`，没有创建运行结果。S463f base 状态按原记录为“制备成功、`runs/preflight-s463f-01` 在探针启动前被 xattr 守卫拦下、`completed_commands=0`、保全待 X148x 处置”；当前命名空间路径缺失这一限制已记录在 runbook。

## xattr 政策对照表

完整逐材料路径期望集见 [xattr-policy.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/xattr-policy.json)；以下列出每种守卫由旧期望到新期望的变化。每个集合均按“属性名→值字节十六进制”精确比较，不忽略属性、不清洗属性。

| 守卫 / 文件类别 | S463f 旧期望 | S463g 新期望 |
|---|---|---|
| 原始项目文件（prepare/common） | 与 `source-attributes.json` 记录相等 | 不变：来源记录的完整名值集 |
| 原始项目目录 | 与目录记录相等 | 不变：来源目录记录的完整名值集 |
| 17,401 个复制输入（`common.guard`） | 空集 | 按路径与 `source-attributes.json` 原件记录完整相等 |
| 1,838 个复制目录（`common.guard`） | 空集 | 按路径与来源目录记录完整相等 |
| 材料源文件（`material_check`） | 只核内容/物理 pin | 与 `xattr-policy.json` 的逐路径集合相等 |
| 制备时复制输入 / 目录 | 无复制后 xattr 比较 | 写入后立即与各自来源记录比较 |
| 材料辅助副本 | 只核内容/物理 pin | 按材料路径与冻结集合相等；来源、复制后、每次 guard 均复核 |
| `telemetry/mode` | 无显式断言 | 三项运行时标记；写后复核并入 auxiliary receipt |
| `copy-pins.json` / `host-binding.json` | 只核内容/物理 pin | 三项运行时标记；每次 guard 复核 |
| `common.put` 生成的控制文件 | 无写后断言 | 三项运行时标记；每次写后立即检查 |
| supervisor receipts / JSONL / identity/raw / stdout/stderr | 只核内容或捕获结果 | 写后检查，阶段退出递归复核三项运行时标记 |
| Bodhi 持久作业日志及记录 | 无豁免/未设完整集合核对 | 三项运行时标记；宿主证据须记录逐项结果 |
| 13 件 provenance 原件 | 与 provenance 清单相等 | 不变：原地完整名值集，仍不复制 |

运行时实测集合为 `user.hatch_tainted=31`、`user.hatch_tainted.n=31`、`user.hatch_tainted.u=31`（值均为 ASCII `1` 的单字节）。S463f 的零集合策略在本环境不可满足，且在任何 probe 启动前停机；本策略对每件文件冻结完整来源集合，新增、缺失或变值仍立即失败。因此它不降低本环境可执行的完整性校验强度。制备辅助文件及 supervisor 类的全新目标收据尚未实际生成，期望值只作为待裁材料；X148x 必须独立裁可，若超权须升级 Root，裁可前不得执行预检。

## 参数差异表

相对 S463f：直接参数 23 个叶差异；派生环境 9 项；execution plan 72 个叶差异；pin 沉降参数无变化。28 条 argv、包、选择器、判据不变。完整 JSON：[parameter-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/parameter-diff.json)。

| 参数路径 | S463f | S463g |
|---|---|---|
| `/base` | `"/home/levnote-freeze08-s463f-01"` | `"/home/levnote-freeze08-s463g-01"` |
| `/consumed_bases/3` | `null` | `"/home/levnote-freeze08-s463f-01"` |
| `/copy_pin_manifest_path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/copy-pins.json"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/copy-pins.json"` |
| `/copy_root` | `"/home/levnote-freeze08-s463f-01/inputs"` | `"/home/levnote-freeze08-s463g-01/inputs"` |
| `/environment_additions/GOMODCACHE` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/module-cache"` |
| `/host_binding_path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/host-binding.json"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/host-binding.json"` |
| `/limited_output` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/test-s463f-01-r53-limited"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/runs/test-s463g-01-r53-limited"` |
| `/material_relative` | `".localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01"` | `".localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01"` |
| `/material_revision` | `"S463f-final-01"` | `"S463g-final-01"` |
| `/material_root` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01"` |
| `/path_mapping/copy_prefix` | `"/home/levnote-freeze08-s463f-01/inputs"` | `"/home/levnote-freeze08-s463g-01/inputs"` |
| `/readonly_module_cache` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/module-cache"` |
| `/runs/build` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/build-s463f-01"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/runs/build-s463g-01"` |
| `/runs/test` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/test-s463f-01"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/runs/test-s463g-01"` |
| `/runs/vet` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/vet-s463f-01"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/runs/vet-s463g-01"` |
| `/slot` | `"/home/levnote-freeze08-s463f-01/slot/go.lock"` | `"/home/levnote-freeze08-s463g-01/slot/go.lock"` |
| `/stage_root` | `"/home/levnote-freeze08-s463f-01/evidence-stage"` | `"/home/levnote-freeze08-s463g-01/evidence-stage"` |
| `/write_slots/0/path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/gopath"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/gopath"` |
| `/write_slots/1/path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/build"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/build"` |
| `/write_slots/2/path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/tmp"` |
| `/write_slots/3/path` | `"/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/telemetry"` | `"/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/telemetry"` |
| `/write_slots/4/path` | `"/home/levnote-freeze08-s463f-01/home"` | `"/home/levnote-freeze08-s463g-01/home"` |
| `/write_slots/5/path` | `"/home/levnote-freeze08-s463f-01/evidence-stage"` | `"/home/levnote-freeze08-s463g-01/evidence-stage"` |

派生环境：

| 环境变量 | S463f | S463g |
|---|---|---|
| `GOCACHE` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/build` |
| `GOMODCACHE` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/module-cache` |
| `GOPATH` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/gopath` |
| `GOROOT` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/go1.27.3` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/go1.27.3` |
| `GOTMPDIR` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/tmp` |
| `HOME` | `/home/levnote-freeze08-s463f-01/home` | `/home/levnote-freeze08-s463g-01/home` |
| `PATH` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bin:/home/levnote-freeze08-s463f-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/bin:/home/levnote-freeze08-s463g-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` |
| `TEST_TELEMETRY_DIR` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/telemetry` |
| `TMPDIR` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463g-01/inputs/.localtools/linux-cache/tmp` |

execution plan 的 72 个完整逐叶差异在 `parameter-diff.json` 的 `execution_plan_changes`；其内容均为新 base、材料版本或必然派生路径。容量仍 6.5 GiB（副本 1.0 + 阶段证据/控制日志 1.0 + Go 缓存 2.0 + 临时文件 1.0 + 安全余量 1.5），持久归档至少 512 MiB；R56 其他身份、命令与守卫条件不变。

## S463f → S463g 逐工件差异

完整 63 行差异表：[revision-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/revision-diff.json)。35 件 unchanged、18 件 modified、3 件 added、7 件 final-seal regenerated。S463f 每件旧八字段 pin 与当前目录逐一匹配；当前 sha 来自下方完整最终 pin 表。

| 工件 | 状态 | S463f SHA-256 | S463g SHA-256 | 变化理由 |
|---|---|---|---|---|
| `BODHI-RUNBOOK.md` | `MODIFIED_COPY` | `a3932d9938abee89b7b8f9377e8ea1d6bc8a0877c287ebc003f5094a1cd590e6` | `a47b52a19ed8dfc2c5f923450a91f8965c6d998ac4db69587b9afaa2e8eed4ea` | Adds the S463g xattr review gate/crosswalk and new paths; records that the S463f base is absent in this namespace. |
| `INPUT-CLASSIFICATION.md` | `MODIFIED_COPY` | `700ed7c3ea7f6ab52fbe98ee5942b74dc59eeb09843d27935ffa993ebfdac1cd` | `373beb078f8b277318ffe9aef72763328f99789f2dcf847a5717cabdb47e4c17` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `PIN-STABILITY-SEMANTICS.md` | `MODIFIED_COPY` | `08acd658287b8b385e7e752767c7c6275803e7367d5cda96d84f2bc8a2b05de9` | `640504d76e2b4222c8e7db77d2d5d03afbc89ebb63f8c6bc8aba77c2d0e78a96` | Clarifies the exact-set xattr guard and consumed-base lineage; pin settling behavior remains unchanged from S463f. |
| `S437-DIFF.md` | `MODIFIED_COPY` | `c98292e1abf416f3c2ef2819c6edaa70a9eae22cb6d75d1c53dd200f37aaf210` | `6dc8f9462db72eceef99ceb14c75551de91a036058a2ed44f43b85c8c7589eef` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `XATTR-POLICY.md` | `ADDED` | `—` | `31869fbf9079e532da93700bd5ee334100349be187cd972a415e625fece54d45` | Documents the old-to-new guard crosswalk, evidence limits and required independent review. |
| `arrival-audit.json` | `UNCHANGED_COPY` | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | Byte-for-byte unchanged from S463f. |
| `artifact-inventory.md` | `REGENERATED_AT_FINAL_SEAL` | `12684a8bb897e595feba5356bb8dbeb16ab5111fa249156f19e283720ade651f` | `23449c70a6e3f8f136a1005e055e3ce424e32642461a483cb9302c578220410f` | Regenerated S463g content-pin listing. |
| `basis-inventory.json` | `MODIFIED_COPY` | `ff2ec4e2f7c5e5f69203a257144157f424541f87db3ae52d3863e50f9e0a26ce` | `d899d60a8966ac5b30dca6fa0ee7e827b79414b6800d008788a5346cdd942695` | Adds and pins incident 05; records S463g revision and complete basis count. |
| `basis/ctrl-freeze08-prepare-incident-01.md` | `UNCHANGED_COPY` | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-02.md` | `UNCHANGED_COPY` | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-03.md` | `UNCHANGED_COPY` | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-04.md` | `UNCHANGED_COPY` | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-05.md` | `ADDED` | `—` | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` | Adds the exact original incident 05 bytes. |
| `basis/ctrl-nonroot-probe-20261201.txt` | `UNCHANGED_COPY` | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-void-base3-manifest-20261201.txt` | `UNCHANGED_COPY` | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-void-bases-manifest-20261201.txt` | `UNCHANGED_COPY` | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | Byte-for-byte unchanged from S463f. |
| `basis/r54-result.md` | `UNCHANGED_COPY` | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | Byte-for-byte unchanged from S463f. |
| `basis/r55-result.md` | `UNCHANGED_COPY` | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | Byte-for-byte unchanged from S463f. |
| `basis/root-ruling-r56-20261201.md` | `UNCHANGED_COPY` | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | Byte-for-byte unchanged from S463f. |
| `basis/s463-brief.txt` | `UNCHANGED_COPY` | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | Byte-for-byte unchanged from S463f. |
| `basis/s463b-brief.txt` | `UNCHANGED_COPY` | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | Byte-for-byte unchanged from S463f. |
| `boundary-probe.py` | `UNCHANGED_COPY` | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | Byte-for-byte unchanged from S463f. |
| `command-comparison.json` | `MODIFIED_COPY` | `2925f23c277f79bf85476a34d8c09443f5389bcf78669d51a06ab1955fe7861f` | `610a8bf8300f48d4ad7bcb157eb73c6208f0b2a5bbf7aab3fa4d76769373825e` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `command-input-audit.json` | `MODIFIED_COPY` | `9ba801ac8cd68ac9162700339330142900c79148a9c4deabe222374e20d14b7d` | `b32dbca68ba23c20ae0191a84c549fc02cbc17c1683abab071f8b5aaa1bb3411` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `common.py` | `MODIFIED_COPY` | `e6360e36438945628ecfc6117f77fb21fc0ef1cb69c2c76b933200c386747e80` | `dcd4a490f62b978879927213c2800265a0a57c7c715b480696d135ff48e33a19` | Adds complete per-path and generated-class xattr checks to source/material/copy/receipt guards. |
| `consumed-base-preservation.json` | `UNCHANGED_COPY` | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | Byte-for-byte unchanged from S463f. |
| `consumed-base3-preservation.json` | `UNCHANGED_COPY` | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | Byte-for-byte unchanged from S463f. |
| `delivery-verification.json` | `REGENERATED_AT_FINAL_SEAL` | `11255d0296cc14d93f27c39d0a9d029935f12a9775f4c42d643645c08f8cfde3` | `aebd63df79f50284cae746dbb55341bb0417b60aa4ef049ebf0630afd445e0e2` | Regenerated final delivery attestations and pending authorization state. |
| `drop-exec.py` | `UNCHANGED_COPY` | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | Byte-for-byte unchanged from S463f. |
| `execution-plan.json` | `MODIFIED_COPY` | `f03ff4e1b83e06502c1f2891871fa94920e6a593362fb561cf4765a26c73bd51` | `bacf9499de4296af1bc96b7a96339d911638a6b4d27c0f545809401ca84ecb6f` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `host-supervisor.py` | `MODIFIED_COPY` | `b29b3c5540d23c469a7c232f02576a2882f66eee1dd0db794bbe181e7c76e19c` | `502bc2b905973a342249cc2786a8a22bde63a3e43b9408cde38222329cf6df57` | Checks controller-generated files after writes and recursively checks supervisor outputs. |
| `input-classification.json` | `UNCHANGED_COPY` | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | Byte-for-byte unchanged from S463f. |
| `ledger-worker.py` | `UNCHANGED_COPY` | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | Byte-for-byte unchanged from S463f. |
| `material-pins.json` | `REGENERATED_AT_FINAL_SEAL` | `f267a8ae7f2955bdb940a1b30ab7e029b404b91c620b2da1cf79465191d2f322` | `8b00a27c7fc9dbb572510113327e43c71aeb6133b4da0c87f5d7bddedbac60a1` | Regenerated over final S463g material inputs. |
| `parameter-diff.json` | `MODIFIED_COPY` | `8ff05086fe0475496fcda3bcc1396a8a5430a9d7f6de3208e1613cb3d0056787` | `3e9f2d2047daaab232bf7238d91101d75e712b25ca3085fc205106fdd716b776` | Rebuilds parameter/environment/execution-plan leaf changes from S463f to S463g. |
| `parameters.json` | `MODIFIED_COPY` | `162c82a2a354da794d204b7a7d6610143f410bd300b82bfae34e064c79e7777c` | `b63739a2e7a49517d2ffa1e845093c06c8372ed9bdbc54f477c46540e9b4e16b` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `pin-self-check.json` | `REGENERATED_AT_FINAL_SEAL` | `b68164ddd583c1563edc0f79bc83348820af7724065886e297124dc3829d5d29` | `dec4cbb62b1836cd677a506211e594860d89b96817ffb3c30551df47415fcfae` | Reconstructs pins from the final physical S463g files. |
| `prepare-copy.py` | `MODIFIED_COPY` | `db8a0bbcf13c79862fa677a3eef925e9372cd55e0faf59f9f1220fc69c5e8231` | `c644bf14a3a14f18eb07397aeece8965b0a1341d1c5e44e7ca28cc96e99f488c` | Adds exact copied-input, copied-directory, material-copy, telemetry and auxiliary-receipt xattr checks. |
| `preservation-baseline.json` | `MODIFIED_COPY` | `2b5bd6f3c8e37a03bc7c681b96ea02625d3dc1cbb87f30398ecf713cc8e1fb47` | `2d98b01a7cb718bc32f08db2c4402fca8fa9446b7048690c767fc90c4ff6e8e7` | Inherits S463f preserved baseline, adds its full 60-file material directory, and preserves the existing S463f capacity proof in the complete Freeze-08 file-set guard. |
| `previous-revision-pins.json` | `MODIFIED_COPY` | `e7c39e8d89f70671bd01864b71097d399e80dd90cffe021b577fdc3b31b9d559` | `852b00c7d00f758652c1906087d2af7345426a3cd267237edd2af636c8a98891` | Rebuilds immediate-predecessor pins to cover all 60 S463f files. |
| `prior-material-candidate-pins.json` | `UNCHANGED_COPY` | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | Byte-for-byte unchanged from S463f. |
| `probe-contract.json` | `MODIFIED_COPY` | `200ae01e5aed6d1884ed80b96df77294d720945fc2ce57e4ad90a75b3bb3166b` | `1689e185a794dbcb1b967cf857c857a0ce8ee19b3540f908df4708da32e1e0a2` | Adds xattr exact equality to expected outcomes and all name/value mismatches to stop conditions. |
| `probe-exit0.elf` | `UNCHANGED_COPY` | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | Byte-for-byte unchanged from S463f. |
| `provenance-attributes.json` | `UNCHANGED_COPY` | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | Byte-for-byte unchanged from S463f. |
| `readback-01.json` | `REGENERATED_AT_FINAL_SEAL` | `832e8f71c4c3dd9910d6241d8a8d8e595a43af7226f4dae905bbd42a39e7d139` | `122a42ffeb40b22009945580dd14510dae8bc96ededc011cde3bcedb215b5803` | First complete S463g full-pin readback. |
| `readback-02.json` | `REGENERATED_AT_FINAL_SEAL` | `ba1cd316a7892a13bd91de0b843071cb06c061d33ef1671516db56518ddd3af1` | `380d3a438e0fca8772617e6dc490d0dea130b1fc9071c67a9be16219d77beaac` | Second complete S463g full-pin readback after a delay. |
| `receipt-schema.json` | `UNCHANGED_COPY` | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | Byte-for-byte unchanged from S463f. |
| `reference/execution-plan-frozen.json` | `UNCHANGED_COPY` | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | Byte-for-byte unchanged from S463f. |
| `reference/external-tools.json` | `UNCHANGED_COPY` | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | Byte-for-byte unchanged from S463f. |
| `reference/frozen-inputs.json` | `UNCHANGED_COPY` | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | Byte-for-byte unchanged from S463f. |
| `reference/r53-limited-contract.json` | `UNCHANGED_COPY` | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | Byte-for-byte unchanged from S463f. |
| `reference/r53-limited-judge.py` | `UNCHANGED_COPY` | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | Byte-for-byte unchanged from S463f. |
| `reference/s434-revision-01/audit-jsonl.py` | `UNCHANGED_COPY` | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | Byte-for-byte unchanged from S463f. |
| `reference/s434-revision-01/expected-descendants.json` | `UNCHANGED_COPY` | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | Byte-for-byte unchanged from S463f. |
| `reference/s436-runner-fix/s437-supervisor-source.py` | `UNCHANGED_COPY` | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | Byte-for-byte unchanged from S463f. |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | `UNCHANGED_COPY` | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | Byte-for-byte unchanged from S463f. |
| `review-binding-contract.json` | `MODIFIED_COPY` | `36ebdaee82500f944f32eab906cba512cd45865fbea97adfa223a525dc8e8046` | `dcb550bd9540b27ba6994c0fee85f262fe6c9575c76fbca5ca628e718fd5f74b` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `revision-diff.json` | `UNCHANGED_COPY` | `a34052ccc576c133f3a2b5a3452e3f59d93d1438f887abd814d8098b7bb2e5e4` | `0670bc70fe273295b4e45a8c5e890696e1ea816f6b0c742a7c6c7de035b7f7fc` | Byte-for-byte unchanged from S463f. |
| `seal-materials.py` | `MODIFIED_COPY` | `3e080a36aa923b6a6e8b9aaf7c77e000b66f8b7c062e7a89951816e31813522f` | `0965d345271edbc54c4ac62125af5eda99bf8511c890eb458f73aa36eca75426` | Adds safe continuation from byte-identical inherited S463f outputs and audits/reseals G policy artifacts. |
| `slot-probe.py` | `UNCHANGED_COPY` | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | Byte-for-byte unchanged from S463f. |
| `source-attributes.json` | `UNCHANGED_COPY` | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | Byte-for-byte unchanged from S463f. |
| `static-audit.json` | `REGENERATED_AT_FINAL_SEAL` | `dcaab0fdffc80ba8d6cd8326a6277e8713ca51257600dfff6798c081bb42ba6e` | `edda21a67e8265c565b0360c1d9cf24b042a4aee0cd00e50991db1a2a66fd7ba` | Regenerated by the final S463g static material seal. |
| `xattr-policy.json` | `ADDED` | `—` | `8ba3abdeb5bb7e8627bfb383f71908991c7593a56644f1c8bb3e4197e826c265` | Adds exact per-path prepared-material mappings and explicit generated-class expectations. |

## Basis 清单

13 件原始来源均与封存字节逐项相等，inventory 已纳入 manifest：[basis-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/basis-inventory.json)。事故 05 原文 `basis/ctrl-freeze08-prepare-incident-05.md`：1,596 bytes，SHA-256 `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc`。

| Basis 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

## 两次读回与 pin 自检

两次读回同为 `S463g-final-01`，每次覆盖材料与 manifest 共 58 项；间隔 `2.065430752` 秒。读回 01 单调时钟区间 `1504154256525–1504255805103` ns；读回 02 `1506321235855–1506435679412` ns。58/58 全字段+SHA 相等，文件集合没有增减。最终文件重新测量与 readback-02 相比 0 mismatch；自检 `checked=58, mismatch_count=0`。

| 证据 | revision | 项数 | 结果 |
|---|---|---:|---|
| [readback-01.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/readback-01.json) | `S463g-final-01` | 58 | match=true, mismatch=0 |
| [readback-02.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/readback-02.json) | `S463g-final-01` | 58 | match=true, mismatch=0 |
| [pin-self-check.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/pin-self-check.json) | `S463g-final-01` | 58 | match=true, mismatch=0, same version=true |
| [delivery-verification.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/delivery-verification.json) | `S463g-final-01` | 63 directory files | all_match=true; preflight_pass=false; formal_commands_run=0 |

## S463g 完整修订 pin 总表

权威材料 manifest：[material-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/material-pins.json)（57 材料项 + manifest 自 pin = 58）。完整目录外部输出和 manifest 共 63 项如下；mode 以八进制显示。

| 工件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 20280 | `a47b52a19ed8dfc2c5f923450a91f8965c6d998ac4db69587b9afaa2e8eed4ea` | 97 | 1517267 | `0o100660` | 1 | 1796067311137876512 | 1796067311137876512 |
| `INPUT-CLASSIFICATION.md` | 7738 | `373beb078f8b277318ffe9aef72763328f99789f2dcf847a5717cabdb47e4c17` | 97 | 1517268 | `0o100660` | 1 | 1796065947879114964 | 1796065947879114964 |
| `PIN-STABILITY-SEMANTICS.md` | 3723 | `640504d76e2b4222c8e7db77d2d5d03afbc89ebb63f8c6bc8aba77c2d0e78a96` | 97 | 1517321 | `0o100660` | 1 | 1796067336719876411 | 1796067336719876411 |
| `S437-DIFF.md` | 5918 | `6dc8f9462db72eceef99ceb14c75551de91a036058a2ed44f43b85c8c7589eef` | 97 | 1517269 | `0o100660` | 1 | 1796065947881511514 | 1796065947881511514 |
| `XATTR-POLICY.md` | 4558 | `31869fbf9079e532da93700bd5ee334100349be187cd972a415e625fece54d45` | 97 | 1517332 | `0o100660` | 1 | 1796067297288876566 | 1796067297288876566 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1517270 | `0o100660` | 1 | 1796064842920206954 | 1796065848267631422 |
| `artifact-inventory.md` | 6623 | `23449c70a6e3f8f136a1005e055e3ce424e32642461a483cb9302c578220410f` | 97 | 1517329 | `0o100660` | 1 | 1796067823541866264 | 1796067823541866264 |
| `basis-inventory.json` | 4730 | `d899d60a8966ac5b30dca6fa0ee7e827b79414b6800d008788a5346cdd942695` | 97 | 1517320 | `0o100660` | 1 | 1796067460759485814 | 1796067460759485814 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1517272 | `0o100660` | 1 | 1796064842933453251 | 1796065848267769379 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1517273 | `0o100660` | 1 | 1796064842942518567 | 1796065848268084553 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1517274 | `0o100660` | 1 | 1796064842951271374 | 1796065848268084553 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | 97 | 1517282 | `0o100660` | 1 | 1796064843556442857 | 1796065848269063042 |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` | 97 | 1517331 | `0o100660` | 1 | 1796066204288340968 | 1796066204288420067 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1517275 | `0o100660` | 1 | 1796064842963054523 | 1796065848268084553 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | 97 | 1517283 | `0o100660` | 1 | 1796064843565424578 | 1796065848269118926 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1517276 | `0o100660` | 1 | 1796064842972431988 | 1796065848268430743 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1517277 | `0o100660` | 1 | 1796064843002871219 | 1796065848268560608 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1517278 | `0o100660` | 1 | 1796064843015284925 | 1796065848268688179 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1517279 | `0o100660` | 1 | 1796064843027185731 | 1796065848268768109 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1517280 | `0o100660` | 1 | 1796064843039135640 | 1796065848268844234 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1517281 | `0o100660` | 1 | 1796064843052171550 | 1796065848268977083 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1517284 | `0o100660` | 1 | 1796064843061140192 | 1796065848269184114 |
| `command-comparison.json` | 228825 | `610a8bf8300f48d4ad7bcb157eb73c6208f0b2a5bbf7aab3fa4d76769373825e` | 97 | 1517285 | `0o100660` | 1 | 1796065947889452922 | 1796065947889452922 |
| `command-input-audit.json` | 267212 | `b32dbca68ba23c20ae0191a84c549fc02cbc17c1683abab071f8b5aaa1bb3411` | 97 | 1517286 | `0o100660` | 1 | 1796065947887815813 | 1796065947887815813 |
| `common.py` | 10758 | `dcd4a490f62b978879927213c2800265a0a57c7c715b480696d135ff48e33a19` | 97 | 1517287 | `0o100660` | 1 | 1796065986089948688 | 1796065986089948688 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1517288 | `0o100660` | 1 | 1796064843118859038 | 1796065848269576764 |
| `consumed-base3-preservation.json` | 2513 | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | 97 | 1517319 | `0o100660` | 1 | 1796064843574190986 | 1796065848273450112 |
| `delivery-verification.json` | 2154 | `aebd63df79f50284cae746dbb55341bb0417b60aa4ef049ebf0630afd445e0e2` | 97 | 1517330 | `0o100660` | 1 | 1796067823554308164 | 1796067823554308164 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1517289 | `0o100660` | 1 | 1796064843161388920 | 1796065848269913219 |
| `execution-plan.json` | 550324 | `bacf9499de4296af1bc96b7a96339d911638a6b4d27c0f545809401ca84ecb6f` | 97 | 1517290 | `0o100660` | 1 | 1796065947884150037 | 1796065947884150037 |
| `host-supervisor.py` | 35011 | `502bc2b905973a342249cc2786a8a22bde63a3e43b9408cde38222329cf6df57` | 97 | 1517291 | `0o100660` | 1 | 1796066088075953029 | 1796066088075953029 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1517292 | `0o100660` | 1 | 1796065947891010932 | 1796065947891010932 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1517293 | `0o100660` | 1 | 1796064843211138195 | 1796065848270298368 |
| `material-pins.json` | 19105 | `8b00a27c7fc9dbb572510113327e43c71aeb6133b4da0c87f5d7bddedbac60a1` | 97 | 1517325 | `0o100660` | 1 | 1796067821129320178 | 1796067821129320178 |
| `parameter-diff.json` | 35560 | `3e9f2d2047daaab232bf7238d91101d75e712b25ca3085fc205106fdd716b776` | 97 | 1517322 | `0o100660` | 1 | 1796067461039315040 | 1796067461039315040 |
| `parameters.json` | 4249 | `b63739a2e7a49517d2ffa1e845093c06c8372ed9bdbc54f477c46540e9b4e16b` | 97 | 1517294 | `0o100660` | 1 | 1796065947894532311 | 1796065947894532311 |
| `pin-self-check.json` | 19077 | `dec4cbb62b1836cd677a506211e594860d89b96817ffb3c30551df47415fcfae` | 97 | 1517328 | `0o100660` | 1 | 1796067823527436991 | 1796067823527436991 |
| `prepare-copy.py` | 10009 | `c644bf14a3a14f18eb07397aeece8965b0a1341d1c5e44e7ca28cc96e99f488c` | 97 | 1517295 | `0o100660` | 1 | 1796066031437950618 | 1796066031437950618 |
| `preservation-baseline.json` | 145643 | `2d98b01a7cb718bc32f08db2c4402fca8fa9446b7048690c767fc90c4ff6e8e7` | 97 | 1517318 | `0o100660` | 1 | 1796067777931874668 | 1796067777931874668 |
| `previous-revision-pins.json` | 19706 | `852b00c7d00f758652c1906087d2af7345426a3cd267237edd2af636c8a98891` | 97 | 1517317 | `0o100660` | 1 | 1796067461006080054 | 1796067461006080054 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1517296 | `0o100660` | 1 | 1796064843245654079 | 1796065848270560772 |
| `probe-contract.json` | 4397 | `1689e185a794dbcb1b967cf857c857a0ce8ee19b3540f908df4708da32e1e0a2` | 97 | 1517297 | `0o100660` | 1 | 1796066057793951740 | 1796066057793951740 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1517298 | `0o100660` | 1 | 1796064843270094620 | 1796065848270752530 |
| `provenance-attributes.json` | 9834 | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | 97 | 1517299 | `0o100660` | 1 | 1796064843278649941 | 1796065848270842475 |
| `readback-01.json` | 18904 | `122a42ffeb40b22009945580dd14510dae8bc96ededc011cde3bcedb215b5803` | 97 | 1517326 | `0o100660` | 1 | 1796067821245599452 | 1796067821245599452 |
| `readback-02.json` | 18904 | `380d3a438e0fca8772617e6dc490d0dea130b1fc9071c67a9be16219d77beaac` | 97 | 1517327 | `0o100660` | 1 | 1796067823425717857 | 1796067823425717857 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1517300 | `0o100660` | 1 | 1796064843290639009 | 1796065848270922055 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1517302 | `0o100660` | 1 | 1796064843299788131 | 1796065848271041705 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1517303 | `0o100660` | 1 | 1796064843316395797 | 1796065848271151820 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1517304 | `0o100660` | 1 | 1796064843325895045 | 1796065848271227724 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1517305 | `0o100660` | 1 | 1796064843356505603 | 1796065848271616999 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1517306 | `0o100660` | 1 | 1796064843369076515 | 1796065848271690499 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1517308 | `0o100660` | 1 | 1796064843382130913 | 1796065848271805622 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1517309 | `0o100660` | 1 | 1796064843394552241 | 1796065848271895217 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1517311 | `0o100660` | 1 | 1796064843411532776 | 1796065848272100144 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1517312 | `0o100660` | 1 | 1796064843424760064 | 1796065848272190560 |
| `review-binding-contract.json` | 1444 | `dcb550bd9540b27ba6994c0fee85f262fe6c9575c76fbca5ca628e718fd5f74b` | 97 | 1517313 | `0o100660` | 1 | 1796065947890781027 | 1796065947890781027 |
| `revision-diff.json` | 40930 | `0670bc70fe273295b4e45a8c5e890696e1ea816f6b0c742a7c6c7de035b7f7fc` | 97 | 1517323 | `0o100660` | 1 | 1796067777955874668 | 1796067777955874668 |
| `seal-materials.py` | 22944 | `0965d345271edbc54c4ac62125af5eda99bf8511c890eb458f73aa36eca75426` | 97 | 1517314 | `0o100660` | 1 | 1796067557729875538 | 1796067557729875538 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1517315 | `0o100660` | 1 | 1796064843459013134 | 1796065848272541457 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1517316 | `0o100660` | 1 | 1796064843470011904 | 1796065848272629139 |
| `static-audit.json` | 3302 | `edda21a67e8265c565b0360c1d9cf24b042a4aee0cd00e50991db1a2a66fd7ba` | 97 | 1517324 | `0o100660` | 1 | 1796067820949005687 | 1796067820949005687 |
| `xattr-policy.json` | 10811 | `8ba3abdeb5bb7e8627bfb383f71908991c7593a56644f1c8bb3e4197e826c265` | 97 | 1517364 | `0o100660` | 1 | 1796067523908875671 | 1796067523908875671 |

## 未运行与授权边界

- 未运行 `prepare-copy.py`、`host-supervisor.py`、`drop-exec.py`、boundary/slot probe、ELF 或任何身份/拒写/槽位探测；未创建 G base、`copy-pins.json`、`host-binding.json`、预检运行结果或 `PREFLIGHT_PASS`。
- 未运行 Go version/list/test/vet/build 或正式命令。正式 test 仍 `0/28`、未获授权；A9 未关闭。
- 本次允许的校验限于材料 AST/compile 静态解析、哈希与八字段读回、xattr/文件集对照、运行材料封存器；未改写 goals。
- X148x 负责独立审查 xattr 期望与 pin 方案；若 xattr 政策超出权限，升级 Root。Bodhi 负责实际命名空间容量复测、现场保全、授权后制备及预检。
