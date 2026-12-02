# S463k（星驰）Freeze-08 材料微修订交付

本次交付是 **S463k-final-01** 的静态材料修订。材料目录为 [.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01)。宿主制备与非产品预检归 Bodhi，预检复审归 X148x；正式 **test 仍 0/28、未获授权**，vet/build 未启动。goals 只读。

## 目录 mode/属主复核清单

这是制备器材料中声明并由事故 10 修正覆盖的最终权限清单；本会话未创建新 base，因此这些是待 Bodhi 落盘后必须满足的检查项。

| 类别 | 路径 | mode | uid:gid | 用途/结论 |
|---|---|---:|---:|---|
| 穿越入口 | `/home/levnote-freeze08-s463k-01` | `0755` | `0:0` | base，显式 chmod |
| 穿越入口 | `/home/levnote-freeze08-s463k-01/slot` | `0755` | `0:0` | slot 父目录；事故 10 修正为显式 chmod |
| 穿越入口 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01` | `0755` | `0:0` | material root，既有冻结参数 |
| 穿越/只读树 | `/home/levnote-freeze08-s463k-01/inputs` 及其非写槽目录 | `0555` | `0:0` | 既有最终只读硬化；uid 1000 可穿越/读取 |
| 穿越/只读模块 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/module-cache` | `0555` | `0:0` | 只读模块缓存 |
| 私有类 | `/home/levnote-freeze08-s463k-01/home` | `0700` | `1000:1000` | uid 1000 私有 HOME |
| 私有类 | `/home/levnote-freeze08-s463k-01/evidence-stage` | `0700` | `1000:1000` | 阶段证据私有目录 |
| 写槽 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/linux-cache/gopath` | `0700` | `1000:1000` | 冻结写槽 |
| 写槽 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/linux-cache/build` | `0700` | `1000:1000` | 冻结写槽 |
| 写槽 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/linux-cache/tmp` | `0700` | `1000:1000` | 冻结写槽 |
| 写槽 | `/home/levnote-freeze08-s463k-01/inputs/.localtools/linux-cache/telemetry` | `0700` | `1000:1000` | 冻结写槽 |
| 锁文件 | `/home/levnote-freeze08-s463k-01/slot/go.lock` | `0660` | `0:1000` | 必须可由 uid 1000 打开；不得 unlink |

`prepare-copy.py` 在 `slot.parent.mkdir(mode=0o755)` 后显式调用 `os.chmod(slot.parent,0o755)`；锁文件关闭后、任何收据签发前，断言 slot 目录 `0755 root:root`、锁 `0660 root:1000`，任一不符即停止。home、evidence-stage 与六个写槽的 `0700 1000:1000` 保持既有冻结设计；事故 10 的全类清扫确认它们不是错误。

## 参数差异（相对 S463j）

| 项目 | S463j | S463k |
|---|---|---|
| 修订 | `S463j-final-01` | `S463k-final-01` |
| base | `/home/levnote-freeze08-s463j-01` | `/home/levnote-freeze08-s463k-01` |
| material root | `.../s463j-materials-final-01` | `.../s463k-materials-final-01` |
| 新预检目录 | `runs/preflight-s463j-01`（已消费） | `runs/preflight-s463k-01` |
| 消费状态 | 制备成功、收据已发、预检停于事故 10、原样保全 | 新代登记；不创建、不复用旧 base |
| 制备器 | slot 父目录受 `umask 077` 影响为 `0700` | 显式 chmod `0755` + 收据前 mode/属主自检 |
| basis | 18 件 | 19 件，新增事故 10 原文 |

`parameter-diff.json` 对 10 张控制表记录 **526** 个 JSON leaf 差异；仅涉及上述修正、必然派生路径/修订、消费状态、预检目录和 basis/pin 披露。R57 xattr 口径、沉降 pin、扫描器修订、17,401 文件/1,838 目录/13 件 provenance、28 条正式 argv/判据、容量 **1+1+2+1+1.5=6.5 GiB**、持久归档至少 512 MiB、R55/R56 条件均保持。

## basis 清单

19 件 basis 均与来源原文逐字节一致；事故 10 原文已纳入并钉存。

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` |
| `basis/ctrl-freeze08-preflight-incident-08.md` | 1734 | `6cc9edab83af93ecbfd6976e92cbe653e1b4e59bffa05d6acae85e2560fe6195` |
| `basis/ctrl-freeze08-prepare-incident-09.md` | 1831 | `55473330fb83d89d771035e7240027c68fec9124948cf45e4a9d9bfff0baa392` |
| `basis/ctrl-freeze08-preflight-incident-10.md` | 1441 | `da03d897b025c0a886253ddd2b18345748ac60be78a06e6081da4e4dccccaafd` |
| `basis/root-ruling-r57-20261201.md` | 2592 | `61c1f3ebbde47240a65e5c0a4e813d638081637088099ea160fea2f189ea7122` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |

## 新修订 pin 总表与差异

完整 94 件材料输入 + manifest 的全八字段 pin 总表在 [artifact-inventory.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/artifact-inventory.md)，权威 manifest 为 [material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/material-pins.json)。材料 manifest：**31,416 bytes**, SHA-256 `c877740d8dce9138498f7b637729146b5079ace24980cc117b5e9ca37b2f3135`。

与 S463j 的 [revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/revision-diff.json) 逐项结果：前代 99 件、当前最终 100 件、100 行；`ADDED=1`、`CHANGED=19`、`UNCHANGED_BYTES=72`、`ATTESTATION_BOUND_BY_DELIVERY_OR_REPORT=8`。前代完整 99 件 pin 已由 [previous-revision-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/previous-revision-pins.json) 验证。

## 读回与最终文件自检

- 静态 seal **exit 0**；材料输入 94 件，含 manifest 的读回集合 95 件。
- `readback-01.json` 与 `readback-02.json` 均 `match=true`、`mismatch_count=0`；同一版本两次读回间隔 **2.066439527 s**。
- [pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/pin-self-check.json) 从最终文件独立重建 95 件，`match=true`、`mismatch_count=0`、`two_readbacks_same_version=true`。
- [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463k-materials-final-01/static-audit.json) 报告：17,401 source files、1,838 directories、13 provenance、basis 19、slot correction/self-check true；S463j 前代 99 件与现有 Freeze-08 740 件保全文件均复核。
- `delivery-verification.json` 为 `all_match=true`、`material_delivery_complete=true`；`preflight_pass=false`、`formal_authorized=false`、`formal_commands_run=0`、`new_base_created=false`。

关键 attestation pin：

| 工件 | bytes | SHA-256 |
|---|---:|---|
| `static-audit.json` | 2717 | `7415b7b12ecbafc76e464bd0b70fa733deb3d9b4c0d86a745d4a3086a6f24587` |
| `readback-01.json` | 31197 | `c4df30dd3fa0ace3ec439a2ba299791dd8d69c88310c38605de78cf3624a56af` |
| `readback-02.json` | 31197 | `a98f37c6180bf8b91a062bdb86dcc165dc5eeff50c364115ed98dfdfc60e3fa8` |
| `pin-self-check.json` | 31414 | `707e2bd5fc176249e66e7c1bd054721a5ae9324cbb852228c8fbe8660beb5965` |
| `artifact-inventory.md` | 11030 | `b736e63cbe987df82a08e862b8ed8764d31f5b6c41f5ad58013abab2cae8247e` |
| `delivery-verification.json` | 2379 | `7751d0ca440835d836c06a2ba36a494b4007a7d38e0ce80ef26597986792d769` |

## 未运行声明

本次只做材料编辑、静态语法/AST/文件与 xattr 只读校验、静态 seal、两次间隔读回和最终文件 pin 自检。**没有运行 `prepare-copy.py` 制备器、`host-supervisor.py`、`drop-exec.py`、`boundary-probe.py`、`slot-probe.py`、continuation/offline-replay 执行入口、任何 Go version/list/test/vet/build 或正式命令；没有创建 S463k 宿主 base、预检目录、授权收据、载荷或发送信号。** 宿主执行归 Bodhi，预检复审归 X148x；正式 **test 仍 0/28、未获授权**。

静态 seal 原始日志：`tasks/s463k-seal-stdout.log` SHA-256 `e85ebac9c1aeb320cb671cdda372bd6d6ad76ac93848e6dce9bcb8d95b53721a`；`tasks/s463k-seal-stderr.log` SHA-256 `693dda1163962fcfe4b993b0b56d7befd982c4fc197cc60c78382e9f9cff6ed2`。
