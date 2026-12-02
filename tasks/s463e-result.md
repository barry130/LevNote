# S463e · Freeze-08 材料微修订交付报告

执行者：星驰 / S463e。材料版本：`S463e-final-01`。本轮写入限于新 Freeze-08 材料子目录及本报告；goals 只读。

**材料静态封存、全量重钉和独立读回完成；宿主制备/非产品预检归 Bodhi，独立复审归 X148x。正式 test 仍为 0/28、未获授权；A9 未关闭，vet/build 不得启动。**

本轮发现：当前封存 S463d 的 `pin()` 已不含 atime，实际字段删除数为 0。S463e 采用更小等价方案：明确排除 atime 的语义、仅添加代码注释并静态锁定既有字段，未虚构修复或修改事故原文；方案及宿主执行字节对应差异留待 X148x 核清、裁可。

## 语义变更说明与预检交接

[PIN-STABILITY-SEMANTICS.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/PIN-STABILITY-SEMANTICS.md) 是理由与边界的完整说明；[BODHI-RUNBOOK.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/BODHI-RUNBOOK.md) 的“pin 语义与预检交接项”列明交接。

relatime 上的 atime 可因哈希读取本身变化，不承载此处防篡改证据。`st_atime` / `st_atime_ns` 不进入 changed-during-pin 判据；不调整挂载、不恢复时间、不暖读或更换读取方式。可用 S463d `common.py` SHA-256 `b2d638d0b989e28561a24be874624ac2ac5ebc1f2a8be27a53e8d62cd0c6b41e` 与旧封存 manifest 一致，已使用相同排除策略。

| 项目 | S463d 原件 | S463e |
|---|---|---|
| 稳定性比较 | st_dev、st_ino、st_mode、st_nlink、st_size、st_mtime_ns、st_ctime_ns | 完全相同；无 atime |
| 哈希及 pin | 全内容 SHA-256、完整八字段 pin | 算法、读取、返回值与 verify 字段逐项不变 |
| owner / xattr / 目录 / 输入守卫 | 既有独立校验 | 全部保留；不把独立 owner 断言说成原 pin 元组字段 |
| 可执行变化 | S463d common.py | 整模块 AST 相同；仅两行注释 |

事故 04 诊断与可用封存原件间存在证据对应差异，不能将材料完成写成宿主根因已修复。Bodhi 回交实际执行 common.py、解析路径、物理副本、日志及摘要对应证据；X148x 未核清不得签 PREFLIGHT_PASS。**若 X148x 认为此变更超出其权限，应升级 Root 而不是放行。** 这句话已写入 runbook 预检交接项。本轮不自签裁可或授权。

## 参数差异表

机器可读逐叶表见 [parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/parameter-diff.json)；含 23 项 parameters 差异、3 项计划环境引用及 72 项 execution-plan 差异。后者仅为新 base/修订派生值，28 条 argv、包/选择器和全部判据原样。

| 参数 | S463d | S463e |
|---|---|---|
| `/base` | `/home/levnote-freeze08-s463d-01` | `/home/levnote-freeze08-s463e-01` |
| `/consumed_bases/2` | — | `/home/levnote-freeze08-s463d-01` |
| `/copy_pin_manifest_path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/copy-pins.json` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/copy-pins.json` |
| `/copy_root` | `/home/levnote-freeze08-s463d-01/inputs` | `/home/levnote-freeze08-s463e-01/inputs` |
| `/environment_additions/GOMODCACHE` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/module-cache` |
| `/host_binding_path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/host-binding.json` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/host-binding.json` |
| `/limited_output` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01-r53-limited` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/runs/test-s463e-01-r53-limited` |
| `/material_relative` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01` |
| `/material_revision` | `S463d-final-01` | `S463e-final-01` |
| `/material_root` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01` |
| `/path_mapping/copy_prefix` | `/home/levnote-freeze08-s463d-01/inputs` | `/home/levnote-freeze08-s463e-01/inputs` |
| `/readonly_module_cache` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/module-cache` |
| `/runs/build` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/build-s463d-01` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/runs/build-s463e-01` |
| `/runs/test` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/runs/test-s463e-01` |
| `/runs/vet` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/vet-s463d-01` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/runs/vet-s463e-01` |
| `/slot` | `/home/levnote-freeze08-s463d-01/slot/go.lock` | `/home/levnote-freeze08-s463e-01/slot/go.lock` |
| `/stage_root` | `/home/levnote-freeze08-s463d-01/evidence-stage` | `/home/levnote-freeze08-s463e-01/evidence-stage` |
| `/write_slots/0/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/gopath` |
| `/write_slots/1/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/build` |
| `/write_slots/2/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/tmp` |
| `/write_slots/3/path` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/telemetry` |
| `/write_slots/4/path` | `/home/levnote-freeze08-s463d-01/home` | `/home/levnote-freeze08-s463e-01/home` |
| `/write_slots/5/path` | `/home/levnote-freeze08-s463d-01/evidence-stage` | `/home/levnote-freeze08-s463e-01/evidence-stage` |
| `/effective_environment/HOME`（28 条一致） | `/home/levnote-freeze08-s463d-01/home` | `/home/levnote-freeze08-s463e-01/home` |
| `/effective_environment/PATH`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bin:/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/bin:/home/levnote-freeze08-s463e-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` |
| `/effective_environment/GOROOT`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/go1.27.3` |
| `/effective_environment/GOPATH`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/gopath` |
| `/effective_environment/GOCACHE`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/build` |
| `/effective_environment/GOTMPDIR`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/tmp` |
| `/effective_environment/TMPDIR`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/tmp` |
| `/effective_environment/TEST_TELEMETRY_DIR`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/linux-cache/telemetry` |
| `/effective_environment/GOMODCACHE`（28 条一致） | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463e-01/inputs/.localtools/module-cache` |
| 预检运行目录 | `runs/preflight-s463d-01` | `runs/preflight-s463e-01`（仅登记） |
| root 持久归档根 | `/var/lib/levnote/freeze08/s463d-01/` | `/var/lib/levnote/freeze08/s463e-01/` |
| 容量预算 | 1.0 + 1.0 + 2.0 + 1.0 + 1.5 = 6.5 GiB | 不变；归档另须核足至少 512 MiB，按原规则计入/单独核算 |

Bodhi 必须在实际执行命名空间、制备前重新记录挂载、可用空间和适用配额并证明容量；旧 S463d 容量证明不沿用。R56 原文不改，其身份、映射、五能力集全零、NNP、降权、独立 inode/root 冻结、双边进出守卫、原槽位、托管后台与真实退出取证条件不变。

## 第三个已消费 base 与 basis 清单

`/home/levnote-freeze08-s463d-01`：事故 04 记载已复制 8 件、无 copy-pins/host-binding，保留原位；不得删除、修补、重建、复用或补签。登记见 [consumed-base3-preservation.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/consumed-base3-preservation.json)。`ctrl-void-base3-manifest-20261201.txt` SHA-256 为 `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313`，8 个不同路径。该清单为事故保全记录，非副本完成收据；本轮未检查或改动宿主 base，R56-Q2 的删除特例不扩及它。

basis 共 12 件，与所列原件逐字节一致；包括事故 01/02/03/04 原文、R56 原文和两个清单。来源与摘要见 [basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis-inventory.json)。

| basis 文件 | bytes | SHA-256 |
|---|---:|---|
| [basis/ctrl-freeze08-prepare-incident-01.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-freeze08-prepare-incident-01.md) | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| [basis/ctrl-freeze08-prepare-incident-02.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-freeze08-prepare-incident-02.md) | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| [basis/ctrl-freeze08-prepare-incident-03.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-freeze08-prepare-incident-03.md) | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| [basis/ctrl-freeze08-prepare-incident-04.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-freeze08-prepare-incident-04.md) | 1721 | `656570a0f9de01b798d855863a405668075496dedeb2e33cdd904eaab7ff94fd` |
| [basis/ctrl-nonroot-probe-20261201.txt](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-nonroot-probe-20261201.txt) | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| [basis/ctrl-void-base3-manifest-20261201.txt](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-void-base3-manifest-20261201.txt) | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| [basis/ctrl-void-bases-manifest-20261201.txt](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/ctrl-void-bases-manifest-20261201.txt) | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| [basis/r54-result.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/r54-result.md) | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| [basis/r55-result.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/r55-result.md) | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| [basis/root-ruling-r56-20261201.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/root-ruling-r56-20261201.md) | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| [basis/s463-brief.txt](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/s463-brief.txt) | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| [basis/s463b-brief.txt](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/basis/s463b-brief.txt) | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

## S463d → S463e 逐件差异表

[revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/revision-diff.json) 列前版全八字段 pin 和新内容 pin；索引自身及最终重钉输出由后附全量 pin 总表绑定，无递归自证。旧 S463d 全部 55 件与 Freeze-08 既有 242 件保全记录均零漂移。

| 文件 | 状态 | 变化边界 |
|---|---|---|
| `BODHI-RUNBOOK.md` | `MODIFIED_COPY` | 修订/base 派生项、第三已消费 base 保全、事故04、等价方案待裁可与越权升级 Root 的预检交接；容量预算和 R56 条件不变。 |
| `INPUT-CLASSIFICATION.md` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `PIN-STABILITY-SEMANTICS.md` | `ADDED` | 新增所要求的 pin 语义理由、边界与可用前版已排除 atime 的实证说明；方案待 X148x。 |
| `S437-DIFF.md` | `MODIFIED_COPY` | 仅当前修订/账本派生名与本次差异范围说明；历史适配表判据不变。 |
| `arrival-audit.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `artifact-inventory.md` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
| `basis-inventory.json` | `ADDED` | 新增 basis 原件来源、bytes/hash 与逐字节一致清单。 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | `ADDED` | 事故04/第三清单原文新增 basis。 |
| `basis/ctrl-nonroot-probe-20261201.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | `ADDED` | 事故04/第三清单原文新增 basis。 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/r54-result.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/r55-result.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/root-ruling-r56-20261201.md` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/s463-brief.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `basis/s463b-brief.txt` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `boundary-probe.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `command-comparison.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `command-input-audit.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `common.py` | `MODIFIED_COPY` | 仅增加 atime 排除理由注释；可执行 AST 与封存 S463d 相同，未删除任何既有稳定性字段。 |
| `consumed-base-preservation.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `consumed-base3-preservation.json` | `ADDED` | 新增第三已消费 base 的8项、无收据、保留原位禁止删除/复用登记。 |
| `delivery-verification.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
| `drop-exec.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `execution-plan.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `host-supervisor.py` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `input-classification.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `ledger-worker.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `material-pins.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
| `parameter-diff.json` | `MODIFIED_COPY` | 从实际 S463d/S463e 文件重建逐叶参数/环境/计划差异。 |
| `parameters.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `pin-self-check.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
| `prepare-copy.py` | `MODIFIED_COPY` | 仅修订/base 派生字面值与第三已消费 base 禁止复用断言/说明；其余可执行 AST 归一后相同。 |
| `preservation-baseline.json` | `MODIFIED_COPY` | 完整继承 S463d 基线并增加其目录及新出现证据；242件，未回基既有 pin。 |
| `previous-revision-pins.json` | `MODIFIED_COPY` | 直接前修订改为 S463d 的55件八字段 pin。 |
| `prior-material-candidate-pins.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `probe-contract.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `probe-exit0.elf` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `provenance-attributes.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `readback-01.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
| `readback-02.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |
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
| `review-binding-contract.json` | `MODIFIED_COPY` | 仅 base 必然派生路径或修订标识；其余内容逐字一致。 |
| `revision-diff.json` | `REGENERATED_DIFF_INDEX` | 本差异索引由 S463d→S463e 重建；自身当前 pin 由 material-pins 与交付总表绑定，避免递归。 |
| `seal-materials.py` | `MODIFIED_COPY` | 直接前版/修订/base 绑定、完整保全继承、事故04/第三清单/basis 核验和 pin 无 atime 的静态断言；原审查未移除。 |
| `slot-probe.py` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `source-attributes.json` | `UNCHANGED_COPY` | 逐字节复用 S463d。 |
| `static-audit.json` | `REGENERATED_AT_FINAL_SEAL` | 最终文件静态封存和重钉输出；最终 pin 由报告总表列出，非运行收据。 |

## 读回与自检结论

- 静态封存审查：17,401 件项目输入、13 件树外溯源、1,838 个目录逐项核验；旧域 1,878 项及既有 Freeze-08 242 件保全。28 条 argv/判据、S437 进程段与 R53 outcome 保持。12 份 Python 仅 AST/compile，不导入载荷。
- 封存器内部：54 件材料 + manifest = 55 件，同版两次读回零漂移；间隔 2.071748053 秒；从最终文件重建 55/55，mismatch=0。证据为 [readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/readback-01.json)、[readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/readback-02.json)、[pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/pin-self-check.json)。
- 独立全目录读回：60/60（含 6 件非递归自证输出），版本均为 S463e-final-01。第一次 2026-11-30T18:49:15.185+00:00–2026-11-30T18:49:15.243+00:00；第二次 2026-11-30T18:49:17.343+00:00–2026-11-30T18:49:17.392+00:00；间隔 2.100296434 秒。两次完整八字段逐项相同，零漂移。
- 最终物理文件再重建：2026-11-30T18:49:17.392+00:00–2026-11-30T18:49:17.439+00:00，60/60 与第二次读回相同，0 mismatch，文件集合无增减。下表即完整重建结果。
- 额外只读对照确认：30 件逐字节复用；所有普通修订引用变化等于仅替换新 base/修订名；common 整模块 AST、监督器/启动器/探针/账本归一 AST 不变；容量预算段除派生修订引用外逐字一致。

## 新修订 pin 总表

完整目录 60/60 文件均列下表。[material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463e-materials-final-01/material-pins.json) 权威覆盖 54 件执行/控制/数据/basis 材料；manifest 与五件读回/交付说明输出亦在总表。总表置于域外交付报告，避免修改已封文件或构造递归摘要。

| 文件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 17325 | `6e2ff89c607578e2ddf662081ca734af9aa6b875d96f6a3ce37fbfac2293e5c4` | 97 | 1516930 | `0o100660` | 1 | 1796064345974669197 | 1796064345974669197 |
| `INPUT-CLASSIFICATION.md` | 7738 | `f02dfde63d86fbc0dbd23c185a50d3674f44bb6b03d0c858ce171a427209b6ed` | 97 | 1516931 | `0o100660` | 1 | 1796064345845197985 | 1796064345845197985 |
| `PIN-STABILITY-SEMANTICS.md` | 2668 | `cc80ce7b03fd8ddebd8dfa518b7fd44ba514638e9ccecefec9c726b011964bc1` | 97 | 1516984 | `0o100660` | 1 | 1796064345969216486 | 1796064345969240903 |
| `S437-DIFF.md` | 5953 | `cbfbabedc7276af90c4fbd75786b94c2a5f5144491a01550c7c0ee1ecb41d73f` | 97 | 1516932 | `0o100660` | 1 | 1796064345975127024 | 1796064345975127024 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1516933 | `0o100660` | 1 | 1796064345690815096 | 1796064345693996885 |
| `artifact-inventory.md` | 6296 | `546005e1fbfdf32d8744e9ad922966da34ec23102acad25f219a807e19e1e55a` | 97 | 1516992 | `0o100660` | 1 | 1796064426871745483 | 1796064426871837481 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1516935 | `0o100660` | 1 | 1796064345691310219 | 1796064345693996885 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1516936 | `0o100660` | 1 | 1796064345692003010 | 1796064345693996885 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1516937 | `0o100660` | 1 | 1796064345692665705 | 1796064345693996885 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 1721 | `656570a0f9de01b798d855863a405668075496dedeb2e33cdd904eaab7ff94fd` | 97 | 1516978 | `0o100660` | 1 | 1796064345943881432 | 1796064345943943555 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1516938 | `0o100660` | 1 | 1796064345693369322 | 1796064345693996885 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | 97 | 1516979 | `0o100660` | 1 | 1796064345944082895 | 1796064345944082895 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1516939 | `0o100660` | 1 | 1796064345697878868 | 1796064345697878868 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1516940 | `0o100660` | 1 | 1796064345699997919 | 1796064345700210197 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1516941 | `0o100660` | 1 | 1796064345700724370 | 1796064345700751681 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1516942 | `0o100660` | 1 | 1796064345701389118 | 1796064345701389118 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1516943 | `0o100660` | 1 | 1796064345701762499 | 1796064345701778613 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1516944 | `0o100660` | 1 | 1796064345702333597 | 1796064345702333597 |
| `basis-inventory.json` | 4334 | `a83032b757c05072971faf8917cb57adb7c86e7f6d06ce351fa3e45a7b4fa380` | 97 | 1516983 | `0o100660` | 1 | 1796064345968994293 | 1796064345969085540 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1516945 | `0o100660` | 1 | 1796064345703084955 | 1796064345703084955 |
| `command-comparison.json` | 228825 | `9fd018a3f6e311838df60e1b891ee93d8fd5362359ff29faf200af0cdf5e24d0` | 97 | 1516946 | `0o100660` | 1 | 1796064345905988004 | 1796064345905988004 |
| `command-input-audit.json` | 267212 | `77f605e0898ce0cb57f7f7a54350c775d6a3938508150dcd474c675616784226` | 97 | 1516947 | `0o100660` | 1 | 1796064345924089734 | 1796064345924089734 |
| `common.py` | 8942 | `ce8067b87357fed774e9108a275bfa64c0a4441fde4a3134042a9e158ca0e4ca` | 97 | 1516948 | `0o100660` | 1 | 1796064345926929059 | 1796064345926929059 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1516949 | `0o100660` | 1 | 1796064345707878868 | 1796064345707878868 |
| `consumed-base3-preservation.json` | 2513 | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | 97 | 1516980 | `0o100660` | 1 | 1796064345944447162 | 1796064345944743968 |
| `delivery-verification.json` | 2154 | `e0df0ed5144c4e4922e6e3bcfadc74331ba8a59d574f5739d45bb6c23dfe51b4` | 97 | 1516993 | `0o100660` | 1 | 1796064426884076375 | 1796064426884140771 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1516950 | `0o100660` | 1 | 1796064345709438349 | 1796064345709471949 |
| `execution-plan.json` | 550324 | `a3b77390ddc7557ccb610d983792bcf51f9d9bde22533ccb91dc13bfed1d701b` | 97 | 1516951 | `0o100660` | 1 | 1796064345908865136 | 1796064345908865136 |
| `host-supervisor.py` | 34539 | `5887d8d6447c70fe88fdd69a3802663935a904a36de3d335920affcfb6b328fe` | 97 | 1516952 | `0o100660` | 1 | 1796064345912507467 | 1796064345912507467 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1516953 | `0o100660` | 1 | 1796064345710348015 | 1796064345710420444 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1516954 | `0o100660` | 1 | 1796064345710474625 | 1796064345710506233 |
| `material-pins.json` | 18139 | `f6ed6970098eef11373f45875eb87e5e6767f9354941a7260928cafe469b3c29` | 97 | 1516988 | `0o100660` | 1 | 1796064424623882227 | 1796064424624936030 |
| `parameter-diff.json` | 24651 | `cae05e6c3ae2e1fe964165282cb2d64e426f7a2f3ccabd0b855353dce247af1c` | 97 | 1516985 | `0o100660` | 1 | 1796064345990878880 | 1796064345992112026 |
| `parameters.json` | 4133 | `2da2f8fec70551c0b7146b8600683a0b5aa3ac029fcc97005bb60a1b20143eb5` | 97 | 1516955 | `0o100660` | 1 | 1796064345926180064 | 1796064345926180064 |
| `pin-self-check.json` | 18111 | `1fc6ab663b61a6f234e2adab1422786b53cc2bd07761284597155548c5f77974` | 97 | 1516991 | `0o100660` | 1 | 1796064426857474868 | 1796064426857632655 |
| `prepare-copy.py` | 9295 | `feedd208be99c4987013f8cce148a6aeb207dbe039f6e35a85858014ddeef96e` | 97 | 1516956 | `0o100660` | 1 | 1796064345926495748 | 1796064345926495748 |
| `preservation-baseline.json` | 96643 | `a4cffe1996d82041f86765896509df9b1ef461b7975f95c51bc072e206fe05ee` | 97 | 1516982 | `0o100660` | 1 | 1796064345949606241 | 1796064345949840373 |
| `previous-revision-pins.json` | 18030 | `e7c39e8d89f70671bd01864b71097d399e80dd90cffe021b577fdc3b31b9d559` | 97 | 1516981 | `0o100660` | 1 | 1796064345944743968 | 1796064345945153793 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1516957 | `0o100660` | 1 | 1796064345711145242 | 1796064345711323350 |
| `probe-contract.json` | 4251 | `167829a6212530af12c28ceea99bdee70829109d470bad59a92994857228b93f` | 97 | 1516958 | `0o100660` | 1 | 1796064345923215601 | 1796064345923215601 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1516959 | `0o100660` | 1 | 1796064345711447947 | 1796064345711485343 |
| `provenance-attributes.json` | 9834 | `4373310a617e21b1914ea34a28b95453151e0203a55bada326033052c7410050` | 97 | 1516960 | `0o100660` | 1 | 1796064345904948373 | 1796064345904948373 |
| `readback-01.json` | 17938 | `8f2d8e51a173a8499c298c3dae1c6b8da0d8fb2bd2726d76397c8958a3918b3c` | 97 | 1516989 | `0o100660` | 1 | 1796064424681882229 | 1796064424682863549 |
| `readback-02.json` | 17938 | `a333c8a7d6ee451dd423738ca29cd1c1ab5b369e35bc158495b02d6a68c092c3` | 97 | 1516990 | `0o100660` | 1 | 1796064426797882320 | 1796064426799466928 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1516961 | `0o100660` | 1 | 1796064345711863271 | 1796064345711874918 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1516963 | `0o100660` | 1 | 1796064345713878868 | 1796064345713878868 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1516964 | `0o100660` | 1 | 1796064345715902768 | 1796064345715902768 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1516965 | `0o100660` | 1 | 1796064345727878869 | 1796064345727878869 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1516966 | `0o100660` | 1 | 1796064345730878869 | 1796064345730878869 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1516967 | `0o100660` | 1 | 1796064345732878869 | 1796064345732878869 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1516969 | `0o100660` | 1 | 1796064345734878869 | 1796064345734878869 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1516970 | `0o100660` | 1 | 1796064345740878870 | 1796064345740878870 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1516972 | `0o100660` | 1 | 1796064345742878870 | 1796064345742878870 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1516973 | `0o100660` | 1 | 1796064345744878870 | 1796064345744878870 |
| `review-binding-contract.json` | 1444 | `3127ac875eb7c7088f0810ad46b9185a175e571e630636e4b53eb8f526475f00` | 97 | 1516974 | `0o100660` | 1 | 1796064345911866254 | 1796064345911866254 |
| `revision-diff.json` | 37713 | `c08d6609d2c02a1c6c719dea267bb4881f7fd63f63f072b58cb86b92ed112879` | 97 | 1516986 | `0o100660` | 1 | 1796064396345881023 | 1796064396345881023 |
| `seal-materials.py` | 20279 | `650659cd45ed68e5fbb7945b65f3a16d3f7946fdf5a502aa1251b10110905211` | 97 | 1516975 | `0o100660` | 1 | 1796064345975642969 | 1796064345975642969 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1516976 | `0o100660` | 1 | 1796064345748907002 | 1796064345748907002 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1516977 | `0o100660` | 1 | 1796064345819878873 | 1796064345819878873 |
| `static-audit.json` | 2832 | `51596624073db9942813a606be6aeda683df959e5d5fc05bbdf1aac4441ad416` | 97 | 1516987 | `0o100660` | 1 | 1796064424393271860 | 1796064424393414885 |

## 未运行声明与授权状态

本轮仅执行材料文件生成、标准库静态封存、只读哈希/元数据读回与 AST/compile 审查。**未运行制备器、host-supervisor、drop-exec、boundary/slot 探针、ELF、任何身份/拒写/槽位实测、go version/list/test/vet/build 或正式命令。** 未创建新 base、copy-pins、host-binding、runs/preflight、PREFLIGHT_PASS 或授权；goals 只读。

正式 test 仍 **0/28，未获授权**；A9 未关闭，vet/build 不得启动。Bodhi 负责宿主容量重测、托管制备和非产品预检；X148x 负责 pin 等价方案、事故执行字节对应与 13 件候选处置的独立预检裁可，超权升级 Root。
