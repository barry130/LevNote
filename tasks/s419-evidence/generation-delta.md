# Freeze-03 → Freeze-04 全部差异

基线清单 530,079 B / `ba2df77f80822496b3e16bf7747e7b273268d772f1cd761e6c66e98c4f7ccf77`。新代 1,541 文件 / 137 目录 / 119,127,035 B。

| 文件 | 类型 | Freeze-03 bytes / SHA-256 | Freeze-04 bytes / SHA-256 | 来源 |
|---|---|---|---|---|
| `native/app/source_language_rename.go` | MODIFIED | 28,651 / `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` | 31,463 / `e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323` | S417b approved product fix; X134h source after-image review PASS; not execution acceptance. |
| `native/modules/markdownview/image_reference.go` | ADDED | 不存在（未列入 Freeze-03） | 6,112 / `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` | Added by S413 A9 batch 02; S418 terminal/reentry correction supplies current after-image; O05-O10 NOT_REGISTERED / NOT_RUN. |
| `native/modules/markdownview/image_reference_test.go` | MODIFIED | 16,963 / `9ef851fa5a414e0f0f26512822cc4e63ad62f128c9cc9e271a1c6c44e57000bc` | 42,132 / `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` | S413 A9 batch 02 expanded tests; S418 minimum-review corrections supply current after-image; no test executed. |

两个既有文件仅 bytes/SHA-256/mtime_ns/ctime_ns 改变，inode/mode 均未变；新增文件完整 stat 如下。其余 1,538 文件完整行（含 stat）与旧清单精确相同，无其他内容或元数据刷新。

| 文件 | 字段 | Freeze-03 | Freeze-04 |
|---|---|---:|---:|
| `native/app/source_language_rename.go` | inode | 535165 | 535165 |
| `native/app/source_language_rename.go` | mode | 33200 | 33200 |
| `native/app/source_language_rename.go` | mtime_ns | 1795929836474480730 | 1795946619700783253 |
| `native/app/source_language_rename.go` | ctime_ns | 1795929836474480730 | 1795946619700783253 |
| `native/modules/markdownview/image_reference.go` | inode | 不存在 | 1488220 |
| `native/modules/markdownview/image_reference.go` | mode | 不存在 | 33200 |
| `native/modules/markdownview/image_reference.go` | mtime_ns | 不存在 | 1795946588622782525 |
| `native/modules/markdownview/image_reference.go` | ctime_ns | 不存在 | 1795946588622782525 |
| `native/modules/markdownview/image_reference_test.go` | inode | 31244 | 31244 |
| `native/modules/markdownview/image_reference_test.go` | mode | 33188 | 33188 |
| `native/modules/markdownview/image_reference_test.go` | mtime_ns | 1795087334000000000 | 1795947356169800505 |
| `native/modules/markdownview/image_reference_test.go` | ctime_ns | 1795274236065638626 | 1795947356169800505 |

目录唯一变化：`native/modules/markdownview` 新增成员 `image_reference.go`，无移除。其余 136 目录精确成员集合不变，无目录新增/移除。当前递归成员独立重新枚举，未只按旧文件名回读。

期待 pin 派生更新恰好两处：`inputs-28-check.json` 与 `four-stopped-check.json` 中 rename.go 从 28,651 B / `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` 换为 31,463 B / `e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323`；来源都是 S417b / X134h。其余 R37 27 项、四停写 3 项、全部 5 caller 与 8 S374 期待及 stat 不变。历史 pin 原件不改。

新代计划改变的登记项：代号/时间/来源、当前清单 pin 与文件数、证据及 run 路径、S420 控制方席位绑定、X134 本代前置核定 PENDING、已完成源码复审与 A9 批次①复审的消费来源、批次②未验收声明及旧成绩不继承声明。三阶段对象、T02、九禁跑、argv、selector、预算、预期根/全深度与 SKIP 深相等；自身 fd 锁、试抢与 /proc 协议不变；全量守卫仅把覆盖计数改为 1,541，背靠背与实际间隔口径不变。Markdown 的 Ordered test commands 及其后全部文字与 Freeze-03 逐字节相同；S420 绑定只在新前言和机器计划登记。新 source-reviews、consumed-inputs 与 artifact 清单均为显式新增编制材料，未并入源冻结数，也不冒充历史 pin 不变。

机器可读逐字段前后像、全部成员变化和 pin 更新见 `generation-delta.json`；完整当前树路径/后像见 `frozen-inputs.json`；新原件 pin 与审查来源见 `consumed-inputs.json`。
