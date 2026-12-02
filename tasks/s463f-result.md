# S463f · A9 Freeze-08 材料微修订交付报告

执行者：星驰 / S463f。材料版本：`S463f-final-01`。基线：`S463d-final-01`。写入仅限新 Freeze-08 材料子目录及本报告；goals 只读。

**材料已完成静态封存、全量重钉、两次间隔读回和最终文件 pin 重建；沉降式修法待 X148x 独立预检裁可。本轮未运行制备器、探针或正式命令。正式 test 仍为 0/28、未获授权；A9 未关闭，vet/build 不得启动。**

新修订入口：[.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01)。唯一新登记 base：`/home/levnote-freeze08-s463f-01`（未创建）。

## 沉降式 pin：语义、上限与证据边界

完整说明见 [PIN-STABILITY-SEMANTICS.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/PIN-STABILITY-SEMANTICS.md)；实际实现见 [common.py](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/common.py) 的 `pin()`。

事实链：S463d 的稳定性七字段从来不含 atime。S463e 指出这一点正确，但纯注释修订未改真实机制，禁止用于制备。事故 04 末尾 CORRECTION 已否定 Bodhi 的初始 atime 定性：其既有 300 次同构试验（建文件 + fsync + chmod + chown + 两次 lstat 夹完整哈希读）仅有 ctime_ns 在窗口内变化 9 次（约 3%），其余六字段 0 次，存量文件不受影响。此为既有控制器证据，本轮未复测。事故 04 含 CORRECTION 的当前原文完整纳入 basis（3,001 字节），不改历史原文。

每次 pin 调用最多 **5 次完整测量**；每轮严格为 `lstat → 全内容 SHA-256 读取 → lstat`。本轮前后全部七字段必须相等才算有效测量；窗口内任何不稳即丢弃该轮并清空连续性，该轮仍消耗上限。只有**连续两轮各自内部稳定，且全部七字段与 SHA-256 均相同**才返回后一轮的沉降值。最早第 2 轮返回；5 轮内无一致对就 ValueError 停机，不签收据。

仅在观察到窗口内不稳定或相邻有效完整测量不相等后，如仍需再测，下一轮前退避 **0.05 秒**；最多 4 次退避、合计 0.20 秒，不含哈希 IO。稳定文件的两轮完整测量之间无固定睡眠，避免 17,401 件及后续双边全量守卫逐件累计延时。IO、文件类型或符号链接错误立即抛出，不吞错、不无限重试。此退避实现仍受上述相同测量门槛与 5 轮上限约束，交 X148x 裁可。

**不降低校验强度**：返回仍为七个完整元数据字段 + 全内容 SHA-256；`FIELDS`、`verify()` 以及 common 中除 pin() 外的整个 AST 与 S463d 完全相同。copy-pins 的项目文件及辅助材料均经 pin() 记录沉降值；后续 verify 与既有沉降 expected pin 全字段精确比对，不符仍停机，绝不改写 expected。owner/xattr/目录/路径/独立 inode 等既有守卫保持。

不能简单把 ctime_ns 移出测量稳定性集：那仍会记录未沉降 ctime，污染 copy-pins，使后续全字段守卫误报；连后续比较也删除则削弱完整性证据。连续两轮一致不保证永远不再变化，后续若再变动仍由完整守卫停止；本轮不宣称宿主 5 轮必定沉降或预检通过。

## 参数差异表（S463d → S463f）

[parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/parameter-diff.json) 含实际最终文件重建的 **24 项 parameters 逐叶差异、9 项共享有效环境差异、72 项 execution-plan 逐叶差异**，另列 pin 上限与退避参数。计划变化均为 base/修订必然派生引用，28 条 argv、包/选择器和判据不变。

| 参数 | S463d | S463f |
|---|---|---|
| `/base` | `/home/levnote-freeze08-s463d-01` | `/home/levnote-freeze08-s463f-01` |
| `/consumed_bases/2` | — | `/home/levnote-freeze08-s463d-01` |
| `/copy_pin_manifest_path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/copy-pins.json` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/copy-pins.json` |
| `/copy_root` | `/home/levnote-freeze08-s463d-01/inputs` | `/home/levnote-freeze08-s463f-01/inputs` |
| `/environment_additions/GOMODCACHE` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache` |
| `/host_binding_path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/host-binding.json` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/host-binding.json` |
| `/limited_output` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01-r53-limited` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/test-s463f-01-r53-limited` |
| `/material_relative` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01` |
| `/material_revision` | `S463d-final-01` | `S463f-final-01` |
| `/material_root` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01` |
| `/path_mapping/copy_prefix` | `/home/levnote-freeze08-s463d-01/inputs` | `/home/levnote-freeze08-s463f-01/inputs` |
| `/readonly_module_cache` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache` |
| `/runs/build` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/build-s463d-01` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/build-s463f-01` |
| `/runs/test` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/test-s463f-01` |
| `/runs/vet` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/vet-s463d-01` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/runs/vet-s463f-01` |
| `/slot` | `/home/levnote-freeze08-s463d-01/slot/go.lock` | `/home/levnote-freeze08-s463f-01/slot/go.lock` |
| `/stage_root` | `/home/levnote-freeze08-s463d-01/evidence-stage` | `/home/levnote-freeze08-s463f-01/evidence-stage` |
| `/void_bases_registered_only` | — | `["/home/levnote-freeze08-s463e-01"]` |
| `/write_slots/0/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/gopath` |
| `/write_slots/1/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/build` |
| `/write_slots/2/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp` |
| `/write_slots/3/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/telemetry` |
| `/write_slots/4/path` | `/home/levnote-freeze08-s463d-01/home` | `/home/levnote-freeze08-s463f-01/home` |
| `/write_slots/5/path` | `/home/levnote-freeze08-s463d-01/evidence-stage` | `/home/levnote-freeze08-s463f-01/evidence-stage` |
| `/effective_environment/GOCACHE` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/build` |
| `/effective_environment/GOMODCACHE` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/module-cache` |
| `/effective_environment/GOPATH` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/gopath` |
| `/effective_environment/GOROOT` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/go1.27.3` |
| `/effective_environment/GOTMPDIR` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp` |
| `/effective_environment/HOME` | `/home/levnote-freeze08-s463d-01/home` | `/home/levnote-freeze08-s463f-01/home` |
| `/effective_environment/PATH` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bin:/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/bin:/home/levnote-freeze08-s463f-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` |
| `/effective_environment/TEST_TELEMETRY_DIR` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/telemetry` |
| `/effective_environment/TMPDIR` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463f-01/inputs/.localtools/linux-cache/tmp` |
| `/pin/full_measurements_max` | `1` | `5` |
| `/pin/consecutive_internally_stable_identical_measurements_required` | `1` | `2` |
| `/pin/instability_backoff_seconds` | `0` | `0.05` |
| 预检目录（仅登记） | `runs/preflight-s463d-01` | `runs/preflight-s463f-01` |
| root 持久归档根（仅登记） | `/var/lib/levnote/freeze08/s463d-01/` | `/var/lib/levnote/freeze08/s463f-01/` |
| 稳定性七字段及 SHA-256 | 原七字段 + SHA-256 | 完全保持；atime 原本不在其中 |
| 容量预算 | 1.0 + 1.0 + 2.0 + 1.0 + 1.5 = 6.5 GiB | 原样保持；持久归档另核至少 512 MiB |

R56 容量段除必然派生修订引用外逐字一致：副本 1.0 GiB、阶段证据/控制日志 1.0 GiB、Go 缓存 2.0 GiB、临时文件 1.0 GiB、安全余量 1.5 GiB。输入既有 pin 合计 480,048,781 bytes；13 件树外 provenance 不复制。Bodhi 须在实际执行命名空间重新记录 /home 所在挂载、可用空间及适用配额，证明 6.5 GiB 和持久归档门槛；旧 S463d 容量证明不沿用，不拿 /home/hatch 的设备容量替代 /home overlay。

R56 原文保持。身份 1000:1000、空附加组、五能力集全零、NNP=1、既定映射、逐命令降权取证、独立 inode/root 冻结、原件与副本独立进出守卫、原槽位协议、root 托管后台、真实 PID/起止/退出码或信号和原始 stdout/stderr 留据条件均不变。

## 已消费与仅登记作废 base

| base | 事实及保全要求 |
|---|---|
| `/tmp/levnote-freeze08-s463` | 已消费 15,940 件；无收据。R56-Q2 已追认先存清单后移除载荷；永久作废，不重建、修补、复用或补签。 |
| `/tmp/levnote-freeze08-s463c-01` | 已消费 91 件；无收据。与首个 base 共用不可变 16,031 项清单；末项部分复制事实照录，不把清单当完成收据。永久作废。 |
| `/home/levnote-freeze08-s463d-01` | 已消费 8 件；未签 copy-pins/host-binding。继续原位保全，禁止删除、修补、重建、复用或补签；R56-Q2 删除特例不扩及此 base。 |
| `/home/levnote-freeze08-s463e-01` | 从未创建，仅登记；现作废，禁止创建或复用。不是第 4 个已消费 base。S463e 材料原样保全，禁止作制备入口。 |

三个已消费 base 保全登记见 [consumed-base-preservation.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/consumed-base-preservation.json) 与 [consumed-base3-preservation.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/consumed-base3-preservation.json)；S463e 作废清单位于 [parameters.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/parameters.json) 的 `void_bases_registered_only`。本轮不检查、删除或改动任何宿主 base。

## Basis 清单

共 **12 件**，逐件与登记来源原字节核对；来源、bytes/hash 和一致性见 [basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/basis-inventory.json)。事故 04 特别包含末尾 CORRECTION；R56 原文仍命名历史 S463d，不据此虚构本轮宿主裁可或正式授权。

| basis 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

## 与 S463d 的逐件差异表

[revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/revision-diff.json) 覆盖 S463d 的全部 55 件及本修订全部 60 件，含前版完整八字段 pin、当前非递归内容 pin 和差异理由。旧材料没有覆盖或回基。以下表列每件；除允许项外与 S463d 逐字一致。

| 文件 | 状态 | 变化边界 |
|---|---|---|
| `BODHI-RUNBOOK.md` | `MODIFIED_COPY` | 修订/base 路径、沉降语义、事故04及作废保全交接；容量段和 R56 条件不变。 |
| `INPUT-CLASSIFICATION.md` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `PIN-STABILITY-SEMANTICS.md` | `ADDED` | 新增沉降语义、5轮上限、退避、强度说明及 X148x 裁可边界。 |
| `S437-DIFF.md` | `MODIFIED_COPY` | 本次范围说明及当前修订/账本派生名；历史适配表判据不变。 |
| `arrival-audit.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `artifact-inventory.md` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `basis-inventory.json` | `ADDED` | 12 件 basis 原件来源和摘要，事故04含 CORRECTION。 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | `ADDED` | 新增事故04当前原文，含完整末尾 CORRECTION。 |
| `basis/ctrl-nonroot-probe-20261201.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | `ADDED` | 新增第三已消费 base 的8项不可变清单原文。 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/r54-result.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/r55-result.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/root-ruling-r56-20261201.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/s463-brief.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/s463b-brief.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `boundary-probe.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `command-comparison.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `command-input-audit.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `common.py` | `MODIFIED_COPY` | 仅 pin() 沉降机制；非 pin 整模块 AST 不变，七字段/verify 不变。 |
| `consumed-base-preservation.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `consumed-base3-preservation.json` | `ADDED` | 逐字节复用 S463e 的第三 base 8项/无收据/原位保全登记。 |
| `delivery-verification.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `drop-exec.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `execution-plan.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `host-supervisor.py` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `input-classification.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `ledger-worker.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `material-pins.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `parameter-diff.json` | `MODIFIED_COPY` | 从 S463d 与最终 S463f 数据重建逐叶差异，并列沉降上限与退避。 |
| `parameters.json` | `MODIFIED_COPY` | base 派生引用/修订、第三已消费 base 与 S463e 仅登记作废列表。 |
| `pin-self-check.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `prepare-copy.py` | `MODIFIED_COPY` | 仅修订/base 派生字面值与第三已消费、S463e 仅登记作废禁用断言；其余归一 AST 不变。 |
| `preservation-baseline.json` | `MODIFIED_COPY` | 原样继承 S463d 基线并追加现存证据，302 件；不回基旧 pin。 |
| `previous-revision-pins.json` | `MODIFIED_COPY` | S463d 55 件完整八字段 pin，逐件核对原报告。 |
| `prior-material-candidate-pins.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `probe-contract.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `probe-exit0.elf` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `provenance-attributes.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `readback-01.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `readback-02.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |
| `receipt-schema.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/execution-plan-frozen.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/external-tools.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/frozen-inputs.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/r53-limited-contract.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/r53-limited-judge.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/s434-revision-01/audit-jsonl.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/s434-revision-01/expected-descendants.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `review-binding-contract.json` | `MODIFIED_COPY` | 仅新 base 必然派生路径或当前修订标识，其余逐字一致。 |
| `revision-diff.json` | `REGENERATED_DIFF_INDEX` | 本差异索引；自身由 manifest 与域外交付表绑定，避免递归。 |
| `seal-materials.py` | `MODIFIED_COPY` | 绑定 S463d 基线；沉降读回、事故04 CORRECTION、basis/作废保全、静态 AST 与 R56 预算核验；原守卫未移除。 |
| `slot-probe.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `source-attributes.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `static-audit.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存/重钉输出，最终物理 pin 见下表。 |

## 读回与自检结论

- 静态封存：17,401 件项目输入、13 件树外溯源件、1,838 个目录全量核验；旧域 1878 项、既有 Freeze-08 302 件保全，含 S463d 55 件与 S463e 60 件。28 条 argv/判据、S437 进程段和 R53 outcome 块保持。12 份 Python 仅 AST/compile，不导入载荷。
- 封存器内部：54 件材料 + manifest = 55 件；同版两次读回零漂移，间隔 2.065024074 秒；最终文件重建 55/55，mismatch=0。证据：[readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/readback-01.json)、[readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/readback-02.json)、[pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/pin-self-check.json)。
- 独立全目录第一次读回：2026-11-30T18:58:58.360+00:00 — 2026-11-30T18:58:58.463+00:00；第二次：2026-11-30T18:59:00.563+00:00 — 2026-11-30T18:59:00.662+00:00。版本均为 S463f-final-01，间隔 2.100254081 秒，完整八字段逐项相同，60/60、零漂移，文件集合无增减。
- 自最终物理文件再重建：2026-11-30T18:59:00.662+00:00 — 2026-11-30T18:59:00.760+00:00；60/60 与第二次读回及 manifest/自检/交付所登记各 pin 相符，**0 mismatch**。下表就是该次重建的全部结果（包括 manifest 和五件非递归读回/自证输出）。
- 最终再次独立核对全部 302 件既有 Freeze-08 文件 pin/集合与 12 件 basis 来源：零不符。common 中非 pin 整模块 AST 再核一致；30 件逐字节复用 S463d，8 件普通文件仅作当前修订/base 字面映射；其余逐项差异如上。
- 这些结论只证明材料静态封存与读回，不证明宿主制备成功、5轮必定沉降、非产品探针通过或正式授权。

## 新修订 pin 总表

完整目录 **60/60** 件均列下表。[material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463f-materials-final-01/material-pins.json) 权威覆盖 54 件执行/控制/数据/basis 材料；manifest 自身及五件读回/交付自证输出在本域外交付表补齐，避免递归自证。

| 文件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 17733 | `a3932d9938abee89b7b8f9377e8ea1d6bc8a0877c287ebc003f5094a1cd590e6` | 97 | 1517064 | `0o100660` | 1 | 1796064991080530567 | 1796064991080530567 |
| `INPUT-CLASSIFICATION.md` | 7738 | `700ed7c3ea7f6ab52fbe98ee5942b74dc59eeb09843d27935ffa993ebfdac1cd` | 97 | 1517065 | `0o100660` | 1 | 1796064842892401639 | 1796064842892478875 |
| `PIN-STABILITY-SEMANTICS.md` | 3591 | `08acd658287b8b385e7e752767c7c6275803e7367d5cda96d84f2bc8a2b05de9` | 97 | 1517118 | `0o100660` | 1 | 1796064991080333210 | 1796064991080333210 |
| `S437-DIFF.md` | 5918 | `c98292e1abf416f3c2ef2819c6edaa70a9eae22cb6d75d1c53dd200f37aaf210` | 97 | 1517066 | `0o100660` | 1 | 1796064843646852446 | 1796064843646852446 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1517067 | `0o100660` | 1 | 1796064842920206954 | 1796064842920273794 |
| `artifact-inventory.md` | 6297 | `12684a8bb897e595feba5356bb8dbeb16ab5111fa249156f19e283720ade651f` | 97 | 1517126 | `0o100660` | 1 | 1796065033685838831 | 1796065033685878160 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1517069 | `0o100660` | 1 | 1796064842933453251 | 1796064842933519760 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1517070 | `0o100660` | 1 | 1796064842942518567 | 1796064842942670235 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1517071 | `0o100660` | 1 | 1796064842951271374 | 1796064842951307669 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | 97 | 1517114 | `0o100660` | 1 | 1796064843556442857 | 1796064843556521656 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1517072 | `0o100660` | 1 | 1796064842963054523 | 1796064842963146531 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | 97 | 1517115 | `0o100660` | 1 | 1796064843565424578 | 1796064843565480392 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1517073 | `0o100660` | 1 | 1796064842972431988 | 1796064842972900033 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1517074 | `0o100660` | 1 | 1796064843002871219 | 1796064843003023979 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1517075 | `0o100660` | 1 | 1796064843015284925 | 1796064843015379708 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1517076 | `0o100660` | 1 | 1796064843027185731 | 1796064843027259141 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1517077 | `0o100660` | 1 | 1796064843039135640 | 1796064843039201319 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1517078 | `0o100660` | 1 | 1796064843052171550 | 1796064843052257309 |
| `basis-inventory.json` | 4418 | `ff2ec4e2f7c5e5f69203a257144157f424541f87db3ae52d3863e50f9e0a26ce` | 97 | 1517117 | `0o100660` | 1 | 1796064843602229220 | 1796064843602303742 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1517079 | `0o100660` | 1 | 1796064843061140192 | 1796064843061204949 |
| `command-comparison.json` | 228825 | `2925f23c277f79bf85476a34d8c09443f5389bcf78669d51a06ab1955fe7861f` | 97 | 1517080 | `0o100660` | 1 | 1796064843074504075 | 1796064843074864456 |
| `command-input-audit.json` | 267212 | `9ba801ac8cd68ac9162700339330142900c79148a9c4deabe222374e20d14b7d` | 97 | 1517081 | `0o100660` | 1 | 1796064843089414591 | 1796064843090162765 |
| `common.py` | 9331 | `e6360e36438945628ecfc6117f77fb21fc0ef1cb69c2c76b933200c386747e80` | 97 | 1517082 | `0o100660` | 1 | 1796064991079284295 | 1796064991079284295 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1517083 | `0o100660` | 1 | 1796064843118859038 | 1796064843130900040 |
| `consumed-base3-preservation.json` | 2513 | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | 97 | 1517116 | `0o100660` | 1 | 1796064843574190986 | 1796064843574307090 |
| `delivery-verification.json` | 2154 | `11255d0296cc14d93f27c39d0a9d029935f12a9775f4c42d643645c08f8cfde3` | 97 | 1517127 | `0o100660` | 1 | 1796065033699435133 | 1796065033699535013 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1517084 | `0o100660` | 1 | 1796064843161388920 | 1796064843161505615 |
| `execution-plan.json` | 550324 | `f03ff4e1b83e06502c1f2891871fa94920e6a593362fb561cf4765a26c73bd51` | 97 | 1517085 | `0o100660` | 1 | 1796064843171929031 | 1796064843172333148 |
| `host-supervisor.py` | 34539 | `b29b3c5540d23c469a7c232f02576a2882f66eee1dd0db794bbe181e7c76e19c` | 97 | 1517086 | `0o100660` | 1 | 1796064843189080644 | 1796064843189165331 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1517087 | `0o100660` | 1 | 1796064843202276414 | 1796064843202318077 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1517088 | `0o100660` | 1 | 1796064843211138195 | 1796064843211231766 |
| `material-pins.json` | 18140 | `f267a8ae7f2955bdb940a1b30ab7e029b404b91c620b2da1cf79465191d2f322` | 97 | 1517122 | `0o100660` | 1 | 1796065031316908050 | 1796065031318323211 |
| `parameter-diff.json` | 26271 | `8ff05086fe0475496fcda3bcc1396a8a5430a9d7f6de3208e1613cb3d0056787` | 97 | 1517119 | `0o100660` | 1 | 1796064991081714024 | 1796064991081714024 |
| `parameters.json` | 4210 | `162c82a2a354da794d204b7a7d6610143f410bd300b82bfae34e064c79e7777c` | 97 | 1517089 | `0o100660` | 1 | 1796064843616030791 | 1796064843616030791 |
| `pin-self-check.json` | 18112 | `b68164ddd583c1563edc0f79bc83348820af7724065886e297124dc3829d5d29` | 97 | 1517125 | `0o100660` | 1 | 1796065033670908150 | 1796065033672206885 |
| `prepare-copy.py` | 9496 | `db8a0bbcf13c79862fa677a3eef925e9372cd55e0faf59f9f1220fc69c5e8231` | 97 | 1517090 | `0o100660` | 1 | 1796064843620378451 | 1796064843620378451 |
| `preservation-baseline.json` | 120926 | `2b5bd6f3c8e37a03bc7c681b96ea02625d3dc1cbb87f30398ecf713cc8e1fb47` | 97 | 1517113 | `0o100660` | 1 | 1796064843534900057 | 1796064843535887562 |
| `previous-revision-pins.json` | 18030 | `e7c39e8d89f70671bd01864b71097d399e80dd90cffe021b577fdc3b31b9d559` | 97 | 1517112 | `0o100660` | 1 | 1796064843518900057 | 1796064843520111246 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1517091 | `0o100660` | 1 | 1796064843245654079 | 1796064843245713579 |
| `probe-contract.json` | 4251 | `200ae01e5aed6d1884ed80b96df77294d720945fc2ce57e4ad90a75b3bb3166b` | 97 | 1517092 | `0o100660` | 1 | 1796064843257782226 | 1796064843257845271 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1517093 | `0o100660` | 1 | 1796064843270094620 | 1796064843270131345 |
| `provenance-attributes.json` | 9834 | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | 97 | 1517094 | `0o100660` | 1 | 1796064843278649941 | 1796064843278713396 |
| `readback-01.json` | 17939 | `832e8f71c4c3dd9910d6241d8a8d8e595a43af7226f4dae905bbd42a39e7d139` | 97 | 1517123 | `0o100660` | 1 | 1796065031418908054 | 1796065031420403320 |
| `readback-02.json` | 17939 | `ba1cd316a7892a13bd91de0b843071cb06c061d33ef1671516db56518ddd3af1` | 97 | 1517124 | `0o100660` | 1 | 1796065033569908146 | 1796065033571337475 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1517095 | `0o100660` | 1 | 1796064843290639009 | 1796064843290674222 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1517097 | `0o100660` | 1 | 1796064843299788131 | 1796064843299900047 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1517098 | `0o100660` | 1 | 1796064843316395797 | 1796064843316465591 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1517099 | `0o100660` | 1 | 1796064843325895045 | 1796064843331900049 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1517100 | `0o100660` | 1 | 1796064843356505603 | 1796064843356642779 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1517101 | `0o100660` | 1 | 1796064843369076515 | 1796064843369173681 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1517103 | `0o100660` | 1 | 1796064843382130913 | 1796064843382227889 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1517104 | `0o100660` | 1 | 1796064843394552241 | 1796064843394900051 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1517106 | `0o100660` | 1 | 1796064843411532776 | 1796064843411679417 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1517107 | `0o100660` | 1 | 1796064843424760064 | 1796064843424901186 |
| `review-binding-contract.json` | 1444 | `36ebdaee82500f944f32eab906cba512cd45865fbea97adfa223a525dc8e8046` | 97 | 1517108 | `0o100660` | 1 | 1796064843437935645 | 1796064843438070517 |
| `revision-diff.json` | 40751 | `a34052ccc576c133f3a2b5a3452e3f59d93d1438f887abd814d8098b7bb2e5e4` | 97 | 1517120 | `0o100660` | 1 | 1796064991148835564 | 1796064991148835564 |
| `seal-materials.py` | 22833 | `3e080a36aa923b6a6e8b9aaf7c77e000b66f8b7c062e7a89951816e31813522f` | 97 | 1517109 | `0o100660` | 1 | 1796064991079928573 | 1796064991079928573 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1517110 | `0o100660` | 1 | 1796064843459013134 | 1796064843459075948 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1517111 | `0o100660` | 1 | 1796064843470011904 | 1796064843486900055 |
| `static-audit.json` | 3012 | `dcaab0fdffc80ba8d6cd8326a6277e8713ca51257600dfff6798c081bb42ba6e` | 97 | 1517121 | `0o100660` | 1 | 1796065031062530760 | 1796065031062701907 |

## 未运行声明与授权边界

本轮只运行材料文件生成、标准库静态封存、AST/compile 与只读哈希/元数据读回。**未运行 prepare-copy.py、host-supervisor.py、drop-exec.py、boundary/slot 探针、ELF、任何制备/身份/拒写/槽位实测、go version/list/test/vet/build 或正式命令。** 未创建新 base、copy-pins、host-binding、runs/preflight、PREFLIGHT_PASS 或授权；goals 始终只读。

Bodhi 负责实际宿主容量重测、pin 核验后依授权托管制备及非产品最终形态预检；X148x 负责沉降式修法和 13 件 ROOT_GUARD_IN_PLACE_NO_COPY 候选处置的独立预检复审/裁可，超权升级 Root。材料完成不代替其裁定。正式 test 仍 **0/28、未获授权**；A9 未关闭，vet/build 不得启动。
