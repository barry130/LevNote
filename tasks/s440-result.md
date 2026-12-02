# S440 · A9 基础片新冻结代构建交付

**冻结代 `S440-A9-Base-Freeze-02` 已构建；12/12 后像匹配，完整静态回读零漂移。预先具名复审者仍为 X148，本代冻结预检为 X148j_PENDING。只构建冻结与计划，test／vet／build 全部 NOT_RUN。**

报告实际路径：`/home/hatch/workspace/projects/LevNote/tasks/s440-result.md`。指定 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 实测 `ST_RDONLY=true`、`W_OK=false`，不在本会话可写根中；依用户回退授权保存到项目 tasks，没有越权写入或宣称已归档 goals。

新证据域：`.localtools/bodhi-continuation/a9-smallchain-20261130-02/`，排他新建，继承 `S433-A9-Base-Freeze-01`。旧域、S434 revision-01、S437 以及两个已消费运行目录均保持原件（S435b 继续 void，S438 保留真实 FAIL）；942 件既有证据的完整文件集、bytes/SHA-256 和钉存元数据逐件复核一致。

## 开工声明与 12 件后像

开工核验始于 **2026-11-30T09:46:31.200545+00:00**，观察完成于 **2026-11-30T09:46:31.280567+00:00**。先逐件核对十二件后像，全部匹配后才建立新域；收尾 12/12 同像。**开工时点当前可读进程命名空间未见其他工程写线或 Go 进程**：只有本次独立 Codex 执行链及宿主／sandbox 辅助链。该结论结合停写交接和间隔全量稳定回读，限于可读命名空间与文件观察，不声称取得文件系统排他写锁或证明全宿主无其他写者；未来执行须重新检查。

工作树并非干净树；保留开工 Git 原始状态，不将历史未提交改动归为 S440。S440 没有修改工程源码、测试、wrapper、env、旧证据、身份登记或追踪设置。详见 `initial-tree-state.json`、`initial-proc-scan.json`、`initial-twelve-pins.json`、`final-twelve-pins.json`。

| A9 工程文件 | bytes | SHA-256 | 本次核验 |
|---|---:|---|---|
| `native/app/assets.go` | 56,152 | `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` | 匹配 |
| `native/app/reference.go` | 11,656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` | 匹配 |
| `native/app/markdown_image_reference_app_test.go` | 108,070 | `6eaf29eff095b3dd643a90f515c0ecaad8bb12e1c8fae031781909d8c0c52830` | 匹配 |
| `native/modules/markdownview/source_mutation_readiness.go` | 596 | `e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586` | 匹配 |
| `native/modules/markdownview/image_reference_controlled.go` | 444 | `42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5` | 匹配 |
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` | 匹配 |
| `native/formats/markdown/image.go` | 31,147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` | 匹配 |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` | 匹配 |
| `native/modules/markdownview/image_reference.go` | 6,112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` | 匹配 |
| `native/modules/markdownview/image_reference_test.go` | 42,132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` | 匹配 |
| `native/formats/markdown/export.go` | 42,871 | `f12d02a717dbb2f83df09f6e06f7c40fc97922a7fb9c8c6d18f311423ca7baa2` | 匹配 |
| `native/formats/markdown/export_bytes_test.go` | 46,008 | `479a38345ada26236f917b0c24daae48b9dd6f5899aa294ebfd1c002ea4506b5` | 匹配 |

`export.go` 采用 X148i 确认的新后像；App 测试沿用 S432／X148b 后像，其余十件沿用 S431／X148 清单。另确认 `parser.go` 为冻结旧像，未发生变化。

## Manifest 与计划交付指纹

| 交付文件（相对新证据域） | bytes | SHA-256 |
|---|---:|---|
| `frozen-inputs.json` | 6,864,697 | `196448a8755dc4930da65b0a9c5edd9249ace34d79eb22c853cb169fa34d93f9` |
| `execution-plan-frozen.json` | 553,991 | `fbd460842cecfe5e397facda655b947b7e91bfd68029c991a33f6607df43575d` |
| `execution-plan.md` | 113,338 | `81270ec3710a4051d262dfd5880d047bd3e411363453a28684e6cb696e77120f` |

`execution-plan-frozen.json` 另有 `s434-revision-01/execution-plan-frozen.json` 逐字节相同的运行消费副本。阶段、工具与输入交叉 pins 由本代 `contract-pins.json`、`delivery-pins.json` 和 `artifact-manifest.json` 共同封存，明确排除自身以避免循环哈希。

输入总计 **17,155 件文件／283,292,758 B／1,838 个递归目录成员集**。按 S433 相同方法记录逐文件 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns；逐目录记录精确成员名、device、inode、mode，拒绝 symlink。覆盖六产品根实际 568 件（含平台不活跃源码与全部非 Go fixture）、vendor、dependency-patches、examples、wrapper/env、go.mod/go.sum、完整已安装 Go 分发 15,657 件，以及固定消费材料与准备输入。缓存、tmp、.git、无关历史源码快照及未来运行输出均排除。清单/计划/回读/最终封存作为封存输出另 pin，避免自包含。

同口径公共输入仍 **17,105 件**，字节由 267,809,094 增至 **267,809,177**，只多出 export.go 的 **83 B**。本代额外显式纳入 **50 件固定准备工具与来源证据／15,483,581 B**；其中包括新域准备材料、已审完整目录/审计器/守卫副本、新路径绑定、旧 manifest/修订 pins 与本次消费的报告/任务书。它们是证据及运行工具增量，不是额外工程源码变更；全部 50 件路径、bytes、SHA-256 逐项列在 `generation-delta.json` 的 `added_preparation_inputs`。因此 17,155 不能表述成新增 50 个产品文件。

两次间隔全量回读均使用逐字节未改的 S434 revision-01 `verify-inputs.py`，同时核原 34 件证据：

| 回读 | 开始 UTC | 完成 UTC | 文件／目录 | 结果 |
|---|---|---|---:|---|
| 01 | 2026-11-30T09:51:55.940902+00:00 | 2026-11-30T09:52:05.713603+00:00 | 17,155／1,838 | match=true，errors=[] |
| 02 | 2026-11-30T09:53:01.068223+00:00 | 2026-11-30T09:53:13.323351+00:00 | 17,155／1,838 | match=true，errors=[] |

两次之间实际间隔 **55.354620 秒**；最后另复核 12 件后像及当前进程观察。静态回读不冒充运行期守卫。

## 与上一冻结代的逐项差异

| 对象／口径 | S433 前像 | S440 后像 | 差异 |
|---|---|---|---|
| `native/formats/markdown/export.go` | 42,788 B；`4be0bce2147c525685e0bfc11a347e7347eda07238a7cd999d8f5244c946ba94` | 42,871 B；`f12d02a717dbb2f83df09f6e06f7c40fc97922a7fb9c8c6d18f311423ca7baa2` | 唯一公共输入内容变化；+83 B，mtime/ctime 随修复变化 |
| 其余 11 件 A9 工程文件 | X148／X148b 清单 | 完全同像 | 0 |
| 其余 17,104 件公共输入（包含上述 11 件） | 原 bytes/SHA 与钉存元数据 | 完全同像 | 0 |
| 六产品根 | 568 件 | 568 件 | 新增 0、删除 0、内容变化 1 |
| 递归目录成员集 | 1,838 个 | 1,838 个 | 零增删、零成员/目录元数据变化 |
| 许可顶层／子身份 | 1,999／3,541 | 1,999／3,541 | 逐名零增删变化 |
| 公共输入字节 | 267,809,094 | 267,809,177 | +83 |
| 本代固定准备／来源输入 | 不属于旧代活跃工具输入 | 50 件／15,483,581 B | 逐件列于 generation-delta.json |
| 总输入 | 17,105 件 | 17,155 件 | +50 件准备/证据输入，无额外源码变更 |

S439 实际源码补丁只有新增 `minInt64(int64,int64) int64` 和两处 `min` → `minInt64` 调用。采用 X148i 的数字订正：**前像 42,788 B、实际增量 +83 B**；S439 报告中的 42,789／+82 是记录数字笔误。S440 不覆盖历史报告，也不将静态通过当作编译通过。

## 已审修订工具链与 test 计划

- **子例目录**：保留 S434 revision-01 完整法及预期合同原字节，并对当前源码重新调用其只读 `build()`。296 件 Linux 活跃测试源、839 个 `.Run`（824 个 testing.T、15 个明确排除的 benchmark）；得到 **1,999 许可顶层＋3,541 子身份＝5,540 身份、28 包流**，identities/helper bindings 与已审合同完全相同，unresolved 为空。Windows-only 清单及其调用点继续显式保留。export.go 的生产代码修复不改变任何声明、子名、helper、Skip 或调用位点，目录增减明细为空。
- **审计器**：revision-01 完整性加固版原字节，12,371 B／`c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4`。依次核齐原始流、schema、逐名父子身份、包/父子生命周期、唯一 run/terminal、Skip 分支、A9 结果，所有检查零错后才允许 A8 的 ZERO_EVENTS。缺流的纯内存控制仍产生 9 行 FAIL_OR_INCOMPLETE、0 行 ZERO_EVENTS；这只是工具检查，不是产品运行成绩。
- **守卫**：完整原字节 S437 修复代，48,265 B／`a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`。不替换成 S433 原版或 S436 前版。扫描锁内违规发布、Popen 紧前同锁复检、命名空间归属与定向清理函数全部原样。

28 条 test 命令的精确 argv、包名和正向选择式与已审 revision-01 一致，全部写入机器与可读计划。App 排除 3 个、graphview 排除 6 个 A8 顶层；九禁名及任意子名均须零事件，不能运行后扣除。A9 **33 项全部在事前白名单内**，每项要求一次 run、一次 PASS、零 FAIL/SKIP/子例；冻结时仍是 NOT_REGISTERED／NOT_RUN。未来保留未过滤 stdout 原始 JSONL、stderr、真实 exit/wait、28 条映射，输出 `a9-33-check.jsonl`（33 行）和 `a8-nine-check.jsonl`（9 行），并核 5,540 身份账本；不完整时九名一律 FAIL_OR_INCOMPLETE。本代未运行状态行实际计数全部为 null，不把未运行写成已证明零执行。

新计划的运行目录为 **`runs/test-s440-01`、`runs/vet-s440-01`、`runs/build-s440-01`**（均相对新证据域），全部未创建；不使用或续用 `runs/test-01`、`runs/test-s437-01`。

原 S437 源码内硬编码旧证据域。新 `s440-launch-test.py` 只在非 __main__ 命名空间定义原字节源码，重绑定 DOMAIN/REV/PLAN/CONTRACT/AUDITOR/VERIFIER/RUN，保留所有函数、锁、守卫、信号与预算。入口额外要求本代 `tasks/x148j-result.md` 的 PREFLIGHT_PASS 与 SHA pin，以及独立控制方/执行者具名授权收据；尚未调用 main、未导入守卫执行体或打开 slot。**这是需 X148j 审查的新域绑定，不宣称已获独立通过。** 原源码内 S435b/X148d 等历史收据字段保留，只作兼容标签，不替代本代审签。绑定明细见 `runner-binding-contract.json`。S437 main 仅实现 test；vet/build 当前冻结阶段定义，执行时还需单独放行和相应阶段的独立审查绑定，不能把 test main 当作 vet/build 执行器。

## vet/build、守卫与未运行声明

顺序固定为 **X148j 预检 → 控制方具名席位/身份处置/唯一槽 → test → X148 结果复审 → 单独放行 vet → X148 结果复审 → 单独放行 build → X148 结果复审**。本代构建者不自动成为执行者。

vet/build 各六条串行命令，六根为 `./app/ ./cmd/... ./core/... ./formats/... ./modules/... ./ui/...`；不得用根 `./...` 混入历史 handoff。vet 的 A8 测试源码分析/编译范围须在阶段边界明确放行，不执行或接受 A8 身份；build 只是编译证据，不宣称发行文件/打包。

沿用离线 env、原 wrapper/env、native cwd、每命令外层 900s、test 内部 300s、test 整段 21,600s、vet/build 各 7,200s、输出与关闭/清理预算。监督器须自己 fd 持有 `/tmp/levnote-native-go.slot.lock`，独立同设备/inode 竞争者取得 EAGAIN/EWOULDBLOCK，保留真实进程命名空间/归属证据；命令前后、边界、末次以及运行中背靠背完整守卫。漂移、未知成员、读错、禁名、额外/缺身份、非零、超时、wait/清理不完整均 STOP，保全原件、后续 NOT_RUN，同代不重试。

准备过程一次未封存的复制顺序检查中断已如实保存：原准备器在关闭写流前校验 task-brief.txt；回读确认 8 件输出完整、当时无 manifest/plan/runs 后，以先关闭再校验的 helper 从未完成尾段接续。保留原准备器、接续源码与 `preparation-recovery.json`；不是工程漂移或 Go 失败，没有消费运行代。

**S440 未运行任何 Go 命令（包括 version/list/gofmt）、test、vet、build、native-go wrapper、产品、worker 或渲染器；未请求/持有 Go 槽、未启动运行期监视器、未登记身份、未提交或推送。test/vet/build 全部 NOT_RUN；产品 PASS/FAIL/SKIP 成绩为零，历史成绩导入为零。S438 的真实 FAIL 保留，X148i 仅是静态修复通过；本次不代签 X148j、阶段结果复审或 Root 接受。**
