# S463d · Freeze-08 微修订交付报告

执行者：星驰 / S463d。裁定依据：R56（2026-12-01）。材料版本：`S463d-final-01`。

**状态：材料修订、封存与全量重钉完成；宿主制备/预检待 Bodhi，预检独立复审及 13 件处置裁可待 X148x。正式 test 仍为 0/28，未获授权，A9 未关闭。** 本报告仅记录 Freeze-08 材料域修改。

修订入口：[s463d-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01)。

## 逐项参数与路径差异

旧值取自 S463c-final-01；新值是本修订冻结值。除 base 派生引用、两个旧 base 的作废登记、容量预算与后台记录路径外，身份/能力/映射、候选处置与正式命令判据不变。

| 参数/引用 | S463c | S463d | 理由 |
|---|---|---|---|
| `/base` | `/tmp/levnote-freeze08-s463c-01` | `/home/levnote-freeze08-s463d-01` | R56-Q1 唯一批准的新 create-only base |
| `/copy_root` | `/tmp/levnote-freeze08-s463c-01/inputs` | `/home/levnote-freeze08-s463d-01/inputs` | base 派生路径 |
| `/material_relative` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01` | `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | S463d 修订目录 |
| `/material_root` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01` | copy_root + material_relative |
| `/stage_root` | `/tmp/levnote-freeze08-s463c-01/evidence-stage` | `/home/levnote-freeze08-s463d-01/evidence-stage` | base 派生路径 |
| `/slot` | `/tmp/levnote-freeze08-s463c-01/slot/go.lock` | `/home/levnote-freeze08-s463d-01/slot/go.lock` | base 派生路径 |
| `/write_slots/0/path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | base 派生写槽路径；身份/模式不变 |
| `/write_slots/1/path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | base 派生写槽路径；身份/模式不变 |
| `/write_slots/2/path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | base 派生写槽路径；身份/模式不变 |
| `/write_slots/3/path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | base 派生写槽路径；身份/模式不变 |
| `/write_slots/4/path` | `/tmp/levnote-freeze08-s463c-01/home` | `/home/levnote-freeze08-s463d-01/home` | base 派生写槽路径；身份/模式不变 |
| `/write_slots/5/path` | `/tmp/levnote-freeze08-s463c-01/evidence-stage` | `/home/levnote-freeze08-s463d-01/evidence-stage` | base 派生写槽路径；身份/模式不变 |
| `/runs/test` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/test-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01` | 修订专属运行目录，未创建 |
| `/runs/vet` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/vet-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/vet-s463d-01` | 修订专属运行目录，未创建 |
| `/runs/build` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/build-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/build-s463d-01` | 修订专属运行目录，未创建 |
| `/limited_output` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/test-s463c-01-r53-limited` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01-r53-limited` | base/material 派生路径；未创建 |
| `/readonly_module_cache` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | base/material 派生路径；未创建 |
| `/environment_additions/GOMODCACHE` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | base 派生只读模块缓存路径 |
| `/path_mapping/copy_prefix` | `/tmp/levnote-freeze08-s463c-01/inputs` | `/home/levnote-freeze08-s463d-01/inputs` | 新 copy_root |
| `/material_revision` | `S463c-final-01` | `S463d-final-01` | 修订标识 |
| `/host_binding_path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/host-binding.json` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/host-binding.json` | 新 revision/base 派生收据引用 |
| `/copy_pin_manifest_path` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/copy-pins.json` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/copy-pins.json` | 新 revision/base 派生收据引用 |
| `/consumed_base` | `/tmp/levnote-freeze08-s463` | — | 由 Q2 两旧 base 作废状态替代 |
| `/consumed_bases` | — | `["/tmp/levnote-freeze08-s463","/tmp/levnote-freeze08-s463c-01"]` | 原样列明两个永久作废 base；不重建、不修补、不复用 |
| `/environment/HOME` | `/tmp/levnote-freeze08-s463c-01/home` | `/home/levnote-freeze08-s463d-01/home` | 固定环境变量的 base 派生值 |
| `/environment/PATH` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bin:/tmp/levnote-freeze08-s463c-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bin:/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3/bin:/usr/bin:/bin` | 固定环境变量的 base 派生值；不含 `/usr/bin:/bin` 公共后缀 |
| `/environment/GOROOT` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/go1.27.3` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/go1.27.3` | 固定环境变量的 base 派生值 |
| `/environment/GOPATH` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/gopath` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/gopath` | 固定环境变量的 base 派生值 |
| `/environment/GOCACHE` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/build` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/build` | 固定环境变量的 base 派生值 |
| `/environment/GOTMPDIR/TMPDIR` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/tmp` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/tmp` | 固定环境变量的 base 派生值 |
| `/environment/TEST_TELEMETRY_DIR` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/linux-cache/telemetry` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/linux-cache/telemetry` | 固定环境变量的 base 派生值 |
| `/environment/GOMODCACHE` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/module-cache` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/module-cache` | 固定环境变量的 base 派生值 |
| `/execution-plan/cwd` | `/tmp/levnote-freeze08-s463c-01/inputs` | `/home/levnote-freeze08-s463d-01/inputs` | base 派生解析引用 |
| `/execution-plan/go_cwd` | `/tmp/levnote-freeze08-s463c-01/inputs/native` | `/home/levnote-freeze08-s463d-01/inputs/native` | base 派生解析引用 |
| `/execution-plan/evidence/registered_runs/test` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/test-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/test-s463d-01` | base 派生解析引用 |
| `/execution-plan/evidence/registered_runs/vet` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/vet-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/vet-s463d-01` | base 派生解析引用 |
| `/execution-plan/evidence/registered_runs/build` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/build-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/build-s463d-01` | base 派生解析引用 |
| `/execution-plan/evidence/preflight_run` | `/tmp/levnote-freeze08-s463c-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463c-materials-final-01/runs/preflight-s463c-01` | `/home/levnote-freeze08-s463d-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/runs/preflight-s463d-01` | base 派生解析引用 |
| `/execution-plan/supervision/slot` | `/tmp/levnote-freeze08-s463c-01/slot/go.lock` | `/home/levnote-freeze08-s463d-01/slot/go.lock` | base 派生解析引用 |
| `/command-comparison/new_cwd` | `/tmp/levnote-freeze08-s463c-01/inputs` | `/home/levnote-freeze08-s463d-01/inputs` | 28 行共享的 cwd base 映射；old_cwd 与 argv 不变 |
| `/command-comparison/new_go_cwd` | `/tmp/levnote-freeze08-s463c-01/inputs/native` | `/home/levnote-freeze08-s463d-01/inputs/native` | 28 行共享的 go_cwd base 映射；argv 不变 |
| `/host-persistent-records/prepare` | — | `/var/lib/levnote/freeze08/s463d-01/prepare/` | R56-Q3 托管后台真实状态及原始流的 root 持久归档 |
| `/host-persistent-records/preflight` | — | `/var/lib/levnote/freeze08/s463d-01/preflight/` | R56-Q3 托管后台真实状态及原始流的 root 持久归档 |
| `/capacity_budget` | `未登记` | `{"copy_gib":1.0,"stage_evidence_and_controller_logs_gib":1.0,"go_cache_gib":2.0,"temporary_files_gib":1.0,"safety_margin_gib":1.5,"minimum_home_free_and_quota_gib":6.5}` | R56-Q1 新增逐项容量预算；实际宿主仍须制备前证明 |
| `/capacity_proof_mount` | `未登记` | `Bodhi 实际执行命名空间中的 /home overlay；记录 mount/free bytes/applicable quota` | R56-Q1，不采纳 /home/hatch 设备空间替代 |
| `/host_job_execution` | `foreground/short-lived capture not established` | `root-managed background prepare and preflight with persistent PID/start/end/real exit/raw stdout+stderr under /var/lib/levnote/freeze08/s463d-01/` | R56-Q3 托管后台取证要求；不依赖 /tmp |

参数完整机器差异见 [`parameter-diff.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/parameter-diff.json)。`copy_root`、`material_root`、`stage_root`、`slot`、六个 `write_slots`、HOME/PATH/GOROOT/GOPATH/GOCACHE/GOTMPDIR/TMPDIR/telemetry/GOMODCACHE、runs/limited output、host-binding/copy-pins 均列出旧值与新值。

## 容量预算与实测门槛

17,401 件输入 pin 的文件 bytes 合计为 **480,048,781 bytes（约 457.8 MiB）**；13 件树外 provenance 不复制。S463d 最终材料副本为 **33,653,687 bytes（约 32.1 MiB）**。副本预算向上取整并包括目录/inode/copy-up 开销。

| `/home` 同时占用项 | 预算 | 口径 |
|---|---:|---|
| 冻结副本与材料副本 | 1.0 GiB | 17,401 件输入与独立材料副本、inode/overlay copy-up 余量 |
| 阶段证据与控制日志 | 1.0 GiB | copy-pins/host-binding、非产品预检、evidence-stage 及 root 持久原始流 |
| Go 缓存 | 2.0 GiB | build/gopath 写槽预留；GOMODCACHE 只读 |
| 临时文件 | 1.0 GiB | GOTMPDIR/TMPDIR 与制备/预检临时项 |
| 安全余量 | 1.5 GiB | 不可分配；低水位余量 |
| **`/home` 最低可核足量** | **6.5 GiB** | **可用空间与适用配额都须核足** |

制备前由 Bodhi 在真实执行命名空间记录 mount namespace、`findmnt -T /home`、`df -B1 /home` 与全部适用配额，并逐项核对上述 6.5 GiB 预算；缺证明或不足即记 `ENVIRONMENT_BLOCKED`，不开工。R56 指明 `/home` 是约 7.5 GiB overlay，150 GiB 设备挂在 `/home/hatch`；不能用后者替代。当前材料会话的只读观测不构成 Bodhi 容量通过。

后台作业原始输出及生命周期记录须落在 root 控制的持久 `/var/lib/levnote/freeze08/s463d-01/`，不依赖 `/tmp`；Bodhi 还须确认该位置持久、root 独占且至少 512 MiB 配额。制备与预检均以托管后台进程运行，并保留真实子 PID、起止时间、wait/服务管理器实际退出码或信号、原始 stdout/stderr 字节流及其长度/hash；低水位达到预算即停并保留现场。

## Basis 清单

以下 10 件 basis 中，三份事故记录、R56 原文与作废清单均按原字节纳入；作废清单未改写，末项部分复制事实照录。

| Basis 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

作废清单 SHA-256 为 `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2`，含 **15,940 + 91 = 16,031** 行；末项只记录部分副本，不证明该项完整复制。两旧 base 均永久作废，不重建、不修补、不复用、不补签。

## 与 S463c 逐工件差异表

差异表覆盖前修订 51 件与 S463d 最终 55 件；27 件逐字节复用，17 件在许可范围内修订，4 件新增 basis，7 件封存自证材料重建。

| 状态 | 工件 | 变化说明 |
|---|---|---|
| `MODIFIED_COPY` | `BODHI-RUNBOOK.md` | base/修订路径、R56 容量预算及宿主托管流程更新 |
| `MODIFIED_COPY` | `INPUT-CLASSIFICATION.md` | base/修订路径、R56 容量预算及宿主托管流程更新 |
| `MODIFIED_COPY` | `S437-DIFF.md` | base/修订路径、R56 容量预算及宿主托管流程更新 |
| `UNCHANGED_COPY` | `arrival-audit.json` | 逐字节复用 S463c 材料 |
| `REGENERATED_AT_FINAL_SEAL` | `artifact-inventory.md` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `UNCHANGED_COPY` | `basis/ctrl-freeze08-prepare-incident-01.md` | 逐字节复用 S463c 材料 |
| `ADDED` | `basis/ctrl-freeze08-prepare-incident-02.md` | R56-Q2 事故原件/不可变清单新增 basis |
| `ADDED` | `basis/ctrl-freeze08-prepare-incident-03.md` | R56-Q2 事故原件/不可变清单新增 basis |
| `UNCHANGED_COPY` | `basis/ctrl-nonroot-probe-20261201.txt` | 逐字节复用 S463c 材料 |
| `ADDED` | `basis/ctrl-void-bases-manifest-20261201.txt` | R56-Q2 事故原件/不可变清单新增 basis |
| `UNCHANGED_COPY` | `basis/r54-result.md` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `basis/r55-result.md` | 逐字节复用 S463c 材料 |
| `ADDED` | `basis/root-ruling-r56-20261201.md` | R56-Q2 事故原件/不可变清单新增 basis |
| `UNCHANGED_COPY` | `basis/s463-brief.txt` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `basis/s463b-brief.txt` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `boundary-probe.py` | 逐字节复用 S463c 材料 |
| `MODIFIED_COPY` | `command-comparison.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `MODIFIED_COPY` | `command-input-audit.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `UNCHANGED_COPY` | `common.py` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `consumed-base-preservation.json` | 逐字节复用 S463c 材料 |
| `REGENERATED_AT_FINAL_SEAL` | `delivery-verification.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `UNCHANGED_COPY` | `drop-exec.py` | 逐字节复用 S463c 材料 |
| `MODIFIED_COPY` | `execution-plan.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `MODIFIED_COPY` | `host-supervisor.py` | R56-Q1/Q2 必要 base/收据派生路径或 Q2 事故证据核验；未改正式命令判据及其他硬化守卫 |
| `UNCHANGED_COPY` | `input-classification.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `ledger-worker.py` | 逐字节复用 S463c 材料 |
| `REGENERATED_AT_FINAL_SEAL` | `material-pins.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `MODIFIED_COPY` | `parameter-diff.json` | base/修订路径、R56 容量预算及宿主托管流程更新 |
| `MODIFIED_COPY` | `parameters.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `REGENERATED_AT_FINAL_SEAL` | `pin-self-check.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `MODIFIED_COPY` | `prepare-copy.py` | R56-Q1/Q2 必要 base/收据派生路径或 Q2 事故证据核验；未改正式命令判据及其他硬化守卫 |
| `MODIFIED_COPY` | `preservation-baseline.json` | 重新绑定 S463c 直接前修订及现有 Freeze-08 文件保全基线 |
| `MODIFIED_COPY` | `previous-revision-pins.json` | 重新绑定 S463c 直接前修订及现有 Freeze-08 文件保全基线 |
| `UNCHANGED_COPY` | `prior-material-candidate-pins.json` | 逐字节复用 S463c 材料 |
| `MODIFIED_COPY` | `probe-contract.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `UNCHANGED_COPY` | `probe-exit0.elf` | 逐字节复用 S463c 材料 |
| `MODIFIED_COPY` | `provenance-attributes.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `REGENERATED_AT_FINAL_SEAL` | `readback-01.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `REGENERATED_AT_FINAL_SEAL` | `readback-02.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |
| `UNCHANGED_COPY` | `receipt-schema.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/execution-plan-frozen.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/external-tools.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/frozen-inputs.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/r53-limited-contract.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/r53-limited-judge.py` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/s434-revision-01/audit-jsonl.py` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/s434-revision-01/expected-descendants.json` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/s436-runner-fix/s437-supervisor-source.py` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `reference/s436-runner-fix/s460-supervisor-bound.py` | 逐字节复用 S463c 材料 |
| `MODIFIED_COPY` | `review-binding-contract.json` | 新 base 派生引用或 S463d 修订标识；17,401/13 分列、候选处置与 28 argv 不变 |
| `MODIFIED_COPY` | `revision-diff.json` | 逐项比较 S463c→S463d；不在差异表中自引用摘要 |
| `MODIFIED_COPY` | `seal-materials.py` | R56-Q1/Q2 必要 base/收据派生路径或 Q2 事故证据核验；未改正式命令判据及其他硬化守卫 |
| `UNCHANGED_COPY` | `slot-probe.py` | 逐字节复用 S463c 材料 |
| `UNCHANGED_COPY` | `source-attributes.json` | 逐字节复用 S463c 材料 |
| `REGENERATED_AT_FINAL_SEAL` | `static-audit.json` | S463d 最终物理文件封存后重建；通过 delivery-verification 与最终交付报告钉存 |

详见材料内 [`revision-diff.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/revision-diff.json)，含逐件前版 pin 与当前内容 pin。确认范围：17,401 项项目输入、13 件树外分列及候选处置、硬化断言、28 条 argv 与判据均保持；仅 base/派生路径和修订标识、basis 增补、seal 的 Q2 证据门、runbook/预算及必要重钉材料变化。

## S463d 新修订 pin 总表

下表对最终材料目录全部 **55/55** 个文件给出完整八字段；`material-pins.json` 是其中 49 件执行/控制/数据/basis 材料的权威清单，六件非递归自证输出亦在本表内。

| 文件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 15697 | `3493149a59ed359fc83a96e698af214cf774fc037f7fcaa4d03767febc442e53` | 97 | 1516717 | `0o100660` | 1 | 1796063363462837061 | 1796063363462837061 |
| `INPUT-CLASSIFICATION.md` | 7738 | `87b2d352305acc537c83270e4a66271ceadc3e3bbf1ec7cbff64a23d2126f692` | 97 | 1516763 | `0o100660` | 1 | 1796063055412823949 | 1796063055412823949 |
| `S437-DIFF.md` | 5864 | `802ea8e59c87cfb93100f49cf72dfd9de5a7c218fc110785f7fabe1b505e80c1` | 97 | 1516718 | `0o100660` | 1 | 1796063047705823621 | 1796063047705823621 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1516719 | `0o100660` | 1 | 1796061105322309687 | 1796062648958903925 |
| `artifact-inventory.md` | 5718 | `c352dc399ae9e78c8984e85abac4465024d0eaad85228486ce08f9f4c425b567` | 97 | 1516793 | `0o100660` | 1 | 1796063705923784957 | 1796063705923852358 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1516726 | `0o100660` | 1 | 1796061105594581781 | 1796062648965867334 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1516772 | `0o100660` | 1 | 1796062846101815040 | 1796062846103296241 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1516773 | `0o100660` | 1 | 1796062846115427152 | 1796062846115483827 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1516721 | `0o100660` | 1 | 1796061105322675987 | 1796062648959039329 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1516774 | `0o100660` | 1 | 1796062846136815042 | 1796062846136815042 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1516722 | `0o100660` | 1 | 1796061105322883559 | 1796062648965303788 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1516723 | `0o100660` | 1 | 1796061105323102718 | 1796062648965379352 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1516775 | `0o100660` | 1 | 1796062846154815042 | 1796062846154815042 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1516724 | `0o100660` | 1 | 1796061105323295668 | 1796062648965411350 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1516725 | `0o100660` | 1 | 1796061105323494897 | 1796062648965551500 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1516759 | `0o100660` | 1 | 1796061106517820796 | 1796062648969927603 |
| `command-comparison.json` | 228825 | `4f82fe8d6a86c4c95dbe0a804984a46ca00a4eb370963dd819f40c0745269c2a` | 97 | 1516751 | `0o100660` | 1 | 1796062846202384516 | 1796062846202384516 |
| `command-input-audit.json` | 267212 | `ccf14181231f3d7fc6e861254fc25cc96b0938e095d26b06d896e7783bc520f3` | 97 | 1516762 | `0o100660` | 1 | 1796062846195700786 | 1796062846195700786 |
| `common.py` | 8773 | `b2d638d0b989e28561a24be874624ac2ac5ebc1f2a8be27a53e8d62cd0c6b41e` | 97 | 1516756 | `0o100660` | 1 | 1796061214912501623 | 1796062648969768594 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1516747 | `0o100660` | 1 | 1796061105545740956 | 1796062648968014580 |
| `delivery-verification.json` | 2154 | `a2f1c275719810139ddca7ecdc4b59468b3376cdafa4c66fa526dbeaec7cac24` | 97 | 1516794 | `0o100660` | 1 | 1796063705936955990 | 1796063705937027748 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1516727 | `0o100660` | 1 | 1796061105325278607 | 1796062648966012783 |
| `execution-plan.json` | 550324 | `5a6b88967194ca7410d7b069de4d486fa522b0127bdfb930d478a0f5f0c6ae2e` | 97 | 1516753 | `0o100660` | 1 | 1796062846182114890 | 1796062846182114890 |
| `host-supervisor.py` | 34539 | `a829dd0057320e4d35bb952c797ad8439b78a07256e041166bf034f092fe9309` | 97 | 1516758 | `0o100660` | 1 | 1796062846218786883 | 1796062846218786883 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1516750 | `0o100660` | 1 | 1796061106271740987 | 1796062648969164447 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1516728 | `0o100660` | 1 | 1796061105326536706 | 1796062648966095217 |
| `material-pins.json` | 16496 | `0e3db8adff6f2f907fb881a2d53d767fd2c6bd59b593530e9948dab59a8f7d6c` | 97 | 1516789 | `0o100660` | 1 | 1796063703683420284 | 1796063703683543369 |
| `parameter-diff.json` | 15486 | `e12933e40c35c3b40f0ba549fab0fccc6d15f4daa4ca265697628ab86566f623` | 97 | 1516761 | `0o100660` | 1 | 1796063514234563610 | 1796063514234563610 |
| `parameters.json` | 4094 | `46bc4cd54e75ac90cf45b3cd3d45d3109adba5c96fefeebb9eaff4d7f7fbac6c` | 97 | 1516752 | `0o100660` | 1 | 1796062846162380508 | 1796062846162380508 |
| `pin-self-check.json` | 16468 | `adf8e893349d06a3799e623b575f92f53da3f82565910f09df7b087ea2357783` | 97 | 1516792 | `0o100660` | 1 | 1796063705909851636 | 1796063705910829136 |
| `prepare-copy.py` | 9231 | `6fa384ff7fccee5b71d470084fed55611ec92d6c9d6c4064436e0b1ae93b748e` | 97 | 1516757 | `0o100660` | 1 | 1796062846228276456 | 1796062846228276456 |
| `preservation-baseline.json` | 73664 | `4467a2398cc1e990345c330406efd09e5d4a9efd47d0799faf86c43433d8d37f` | 97 | 1516746 | `0o100660` | 1 | 1796063144541250131 | 1796063144541250131 |
| `previous-revision-pins.json` | 16683 | `1125164ba65d3e538cc0d0963496c4472c71b3a3feab47f6e330ea2f7d211ef3` | 97 | 1516745 | `0o100660` | 1 | 1796063144283294140 | 1796063144283294140 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1516729 | `0o100660` | 1 | 1796061105327562607 | 1796062648966169969 |
| `probe-contract.json` | 4251 | `9f1cb803b613a8ac8ca579e961823df6f2f564277a6d27d9911a182c4c0574cc` | 97 | 1516760 | `0o100660` | 1 | 1796062846213820894 | 1796062846213820894 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1516730 | `0o100660` | 1 | 1796061105328106064 | 1796062648966274025 |
| `provenance-attributes.json` | 9834 | `848096eff5bd3bcf8e4a12b2118301a1702d9423581ec590fecc913d6312b5d2` | 97 | 1516749 | `0o100660` | 1 | 1796062846215692214 | 1796062846215692214 |
| `readback-01.json` | 16295 | `0fa9f4c6f3ec3f9faf37fde5dd7f995d3fff0984db7222b4cbab2d082cc93a33` | 97 | 1516790 | `0o100660` | 1 | 1796063703741851544 | 1796063703742942358 |
| `readback-02.json` | 16295 | `7c11ce1e2ee6fb6cfd9332c7ea9d178416e6ab1fa83163809cd18a0f6b2905be` | 97 | 1516791 | `0o100660` | 1 | 1796063705851851634 | 1796063705852792693 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1516755 | `0o100660` | 1 | 1796061106467740996 | 1796062648969681814 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1516732 | `0o100660` | 1 | 1796061105328758423 | 1796062648966452433 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1516733 | `0o100660` | 1 | 1796061105329631555 | 1796062648966552864 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1516734 | `0o100660` | 1 | 1796061105334740947 | 1796062648966588908 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1516735 | `0o100660` | 1 | 1796061105336094703 | 1796062648966980476 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1516736 | `0o100660` | 1 | 1796061105336379911 | 1796062648967054057 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1516738 | `0o100660` | 1 | 1796061105336700062 | 1796062648967200156 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1516739 | `0o100660` | 1 | 1796061105337740948 | 1796062648967269541 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1516741 | `0o100660` | 1 | 1796061105338981359 | 1796062648967496992 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1516742 | `0o100660` | 1 | 1796061105339351505 | 1796062648967577363 |
| `review-binding-contract.json` | 1444 | `9618bca86c46b056609b65cd060b85847442a7e6ddf81250f20333add58c2aa7` | 97 | 1516754 | `0o100660` | 1 | 1796062846196280698 | 1796062846196280698 |
| `revision-diff.json` | 35090 | `0ad22ec8d16563a8a6f90d01c56647aeb63aea50ae8d6ed4db12c85f722eee91` | 97 | 1516764 | `0o100660` | 1 | 1796063665487792758 | 1796063665487792758 |
| `seal-materials.py` | 16814 | `6fc625424754764e7d8262299ce75e25650fa46a63c087122544bd97b2059ff9` | 97 | 1516743 | `0o100660` | 1 | 1796063635739848650 | 1796063635739848650 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1516744 | `0o100660` | 1 | 1796061105340010825 | 1796062648967776983 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1516748 | `0o100660` | 1 | 1796061106191740984 | 1796062648968347059 |
| `static-audit.json` | 2389 | `fbb2e0a2e064abc0dad74fcc96753d4f811352b00ad85ccc0f61f92582c8b7eb` | 97 | 1516788 | `0o100660` | 1 | 1796063703540555895 | 1796063703540766532 |

材料内 [`material-pins.json`](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463d-materials-final-01/material-pins.json) 的 49 件内容 pin 与两次各 50 件读回均无 mismatch；本报告独立补齐全部 55 件最终物理 pin。

## 读回与自检结论

- seal-materials 内部读回：版本 `S463d-final-01`，50 件（49 材料 + manifest），两次均 match，零漂移，间隔 2.065s；从最终文件重建 50/50，mismatch=0。
- 独立全目录读回：版本 `S463d-final-01`，第一次 `2026-11-30T18:38:48.049Z`–`2026-11-30T18:38:48.107Z`，第二次 `2026-11-30T18:38:50.207Z`–`2026-11-30T18:38:50.256Z`，间隔 2.100s；两次对 55/55 文件的完整八字段完全相同。
- 最终文件重建 pin 自检：从最终 55 个物理文件重建八字段 pin，与第二次读回逐项相等，**55/55、0 mismatch**。材料集无增减。
- Q2 清单按原件 SHA-256、行数、两组数量与末项部分复制路径复核；事故 01/02/03 与 R56 basis 原文字节匹配。
- S463c 直接前修订 51 件按八字段逐件回读，与 `previous-revision-pins.json` 相符；S463c 原目录未修改。

## 未运行与授权状态

- 本轮只执行本地材料静态封存与只读 pin/读回；`seal-materials.py` 未导入或执行任何载荷。
- **未运行** `prepare-copy.py`、`host-supervisor.py`、`drop-exec.py`、boundary/slot 探针、ELF、任何制备/身份/拒写/槽位命令、`go version/list/test/vet/build` 或正式命令。正式 test 仍为 **0/28**，未授权。
- 未创建 `/home/levnote-freeze08-s463d-01`、copy-pins、host-binding、runs/preflight 目录、PASS 或授权；Bodhi 仍须先作容量证明，再托管后台制备与预检。
- 13 件树外处置候选 `ROOT_GUARD_IN_PLACE_NO_COPY` 仍为 `PENDING_X148x_PREFLIGHT_RULING`；预检独立复审与处置裁可归 X148x。R56 不授权正式 test，A9 未关闭。
- 本件写入仅限 S463d Freeze-08 材料目录及本报告；goals 保持只读。
