# S463p · Freeze-08 材料微修订交付报告

署名：星驰（S463p）。日期：2026-12-01。生成名：`S463-A9-Base-Freeze-08`；新修订：**`S463p-final-01`**。

**结论：材料域微修订、静态交叉检查、全量重钉与双读回已完成。** 这不是宿主预检通过或正式授权。两条 `PREFLIGHT_FAIL` 仍按 X148x 原文保留：容量证明实质不足，以及关闭归档不完整；managed-job 两记录已闭合，技术七项中身份/边界/slot/工具口径/材料一致性/授权边界成立。

## 交付根与换代参数

材料根：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/`。新 base 只登记为 `/home/levnote-freeze08-s463p-01`，未创建；controller archive `/var/lib/levnote/freeze08/s463p-01`，capacity proof `/var/lib/levnote/freeze08/s463p-01/capacity-proof.json`，persistent archive `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-host-archives-01`。预检运行目录为 `runs/preflight-s463p-01`。

消费清单在 `consumed-bases.json` 追加 `/home/levnote-freeze08-s463o-01`；该记录写明技术大部成立、managed-job 闭合，X148x `PREFLIGHT_FAIL` 的两类控制方缺口及原件保留于 `s463o-host-archives-01`。

## 逐文件差异与程序换代字面量

完整逐文件表：[revision-diff.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/revision-diff.md)；机器表：[revision-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/revision-diff.json)。共 126 件：UNCHANGED_BYTES=86、CHANGED_BYTES=32、ADDED=1、REMOVED=7。新增仅为 `basis/x148x-s463o-result.md`；其余变化是授权换代和派生证明文件。

[literal-change-inventory.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/literal-change-inventory.md) / [JSON](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/literal-change-inventory.json) 记录程序逐项清单（33 个行级字面量变更；站点外零差异）。

| 程序 | 变更行级项 | 允许站点 |
|---|---:|---|
| `prepare-copy.py` | 2 | 换代 base/consumed、运行目录、静态审计与封存代次/派生锚点 |
| `host-supervisor.py` | 1 | 换代 base/consumed、运行目录、静态审计与封存代次/派生锚点 |
| `static-cross-check.py` | 12 | 换代 base/consumed、运行目录、静态审计与封存代次/派生锚点 |
| `seal-materials.py` | 18 | 换代 base/consumed、运行目录、静态审计与封存代次/派生锚点 |
| `boundary-probe.py` | 0 | 逐字节继承 |
| `common.py` | 0 | 逐字节继承 |
| `continuation-audit.py` | 0 | 逐字节继承 |
| `drop-exec.py` | 0 | 逐字节继承 |
| `evidence_io.py` | 0 | 逐字节继承 |
| `ledger-worker.py` | 0 | 逐字节继承 |
| `reference/r53-limited-judge.py` | 0 | 逐字节继承 |
| `reference/s434-revision-01/audit-jsonl.py` | 0 | 逐字节继承 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 0 | 逐字节继承 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 0 | 逐字节继承 |
| `replay/offline-replay.py` | 0 | 逐字节继承 |
| `slot-disjointness.py` | 0 | 逐字节继承 |
| `slot-probe.py` | 0 | 逐字节继承 |

四个程序中仅列明站点变化；`prepare-copy.py` 更新 base 与 consumed 列表，`host-supervisor.py` 更新 preflight/test 运行目录字面量，`static-cross-check.py` 与 `seal-materials.py` 更新直接前代、计数、路径、修订及报告/日志派生锚点。

## 参数差异

[parameter-diff.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/parameter-diff.md) / [JSON](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/parameter-diff.json) 共 **721** 条 JSON pointer 差异；前版 `S463o-final-01`，本版 `S463p-final-01`。

| 参数域 | 说明 |
|---|---|
| base/派生目录 | `/home/levnote-freeze08-s463p-01` 及所有 material/run/controller/capacity/persistent 派生路径 |
| revision | `S463p-final-01` |
| consumed | 追加 `s463o-01`，共 12 项 |
| preflight | `preflight-s463p-01` |
| basis | 追加 X148x s463o 原文，basis 共 25 件 |

## basis 清单

[basis-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/basis-inventory.json) 共 **25** 件；新增报告原文 `basis/x148x-s463o-result.md` 为 11722 B，SHA-256 `d7c961f0ef5d9e6cc2a7b53183e2ebbc7c53ce2af53542f68b5c65a2cb162f4c`，源为 `tasks/x148x-s463o-result.md`。

| basis | bytes | SHA-256 |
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
| `basis/x148x-result.md` | 13678 | `e33fb99c198ee9cd5fe1433384550e7532db25f5924f6a89248511eed3023d32` |
| `basis/x148x-supplement-result.md` | 6045 | `b71686faaadfe7c536d0f1888962c936d9405b2265278732e0cd2d011c5163e0` |
| `basis/x148x-s463n-result.md` | 11428 | `3da0f77e832a9c5abc258914ee21dd53fc41201211154ec7beca76822f5e80e9` |
| `basis/x148x-s463o-result.md` | 11722 | `d7c961f0ef5d9e6cc2a7b53183e2ebbc7c53ce2af53542f68b5c65a2cb162f4c` |

## 新修订 pin 总表

[material-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/material-pins.json) 钉住 **120** 个输入；[artifact-inventory.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/artifact-inventory.md) 为输入加 manifest 的 **121** 件全八字段 pin 总表；最终材料文件共 126 件。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| `material-pins.json` | 39773 | `0c6f051f31310393f6def3ff1b791b3f6087a5f364d798808095ea7bbc55c7f7` |
| `readback-01.json` | 39553 | `1d18673c466f087d13db79238e47e396d8f0794f0c718de717f3905f53839f39` |
| `readback-02.json` | 39553 | `ea3b6b6fff64354d5697161fef3a645adf8e17a5a75759e8dfa1567ef830b6ad` |
| `pin-self-check.json` | 39771 | `db77e841806b51b8555fd4ddf7b3348312e33fb1170dd05be0d1303f6b2e502a` |
| `artifact-inventory.md` | 13848 | `9e287e46a696d1cfbf54dec57cef8de3c4d9966c74e22879f51a3fd235c0016f` |
| `delivery-verification.json` | 2511 | `3c4d34f365d029fd5f4ffd7fe4f113f8371f4919fe7621764eb21f86e313991e` |
| `static-audit.json` | 3471 | `2fd90ae98bdee877f0f5b87bcfc60a3e190a07db54019f328b3a9faa62328a67` |

## 静态检查、读回与自检

- `static-cross-check.json`：247 个检查点、330 个制备器字面量/容器，`all_match=true`、`mismatch_count=0`。
- `slot-disjointness.json`：19422 条保护路径、6 个写槽，`all_match=true`、`mismatch_count=0`。
- `static-audit.json`：`all_match=true`，参数差异 721，basis 原件 25。
- 两次完整读回：[readback-01.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/readback-01.json) 与 [readback-02.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/readback-02.json) 均 `match=true`、`mismatch_count=0`；间隔 2065740220 ns。
- 最终文件重建：[pin-self-check.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/pin-self-check.json) `checked=121`、`match=true`、`mismatch_count=0`。
- 交付绑定：[delivery-verification.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463p-materials-final-01/delivery-verification.json) `all_match=true`、`preflight_pass=false`、`formal_commands_run=0`。
- 静态封存原始观察：[s463p-seal-stderr.log](s463p-seal-stderr.log)，stdout：[s463p-seal-stdout.log](s463p-seal-stdout.log)。

## 未运行声明与职责

本轮只进行材料域副本编辑、JSON/路径/AST 静态复核、`static-cross-check.py`、`slot-disjointness.py` 与 `seal-materials.py` 静态封存，以及全八字段读回；未运行 `prepare-copy.py` 制备器、任何探针、任何 host-supervisor/运行期 helper 或正式命令。未创建、查询或修改新 base，未读取 `/proc` 取证，未发信号，未改权限/ACL/xattr，未执行 Go test/vet/build；goals 只读。

宿主执行归 Bodhi；容量实质、祖先 ACL/持久性与关闭归档缺口由控制方执行层闭合，预检复审归 X148x。正式 test 仍 **0/28、未获授权**，vet/build 未启动，A9 未关闭。
