**S401（星驰）｜新冻结代 `S401-A15-Tab-Freeze-01` 已按实际树建立，清单为 1,540 个文件与 137 个目录成员表（六产品根、vendor、依赖补丁、Go 模块文件、wrapper/env、仅取 hash 的 Go 工具链、裁定/设计/既有证据及本代准备材料）；冻结后两次间隔约 3.6 秒的全量回读均为 1,540/1,540 文件、137/137 目录零漂移。完整计划已固定唯一入口 `bash .localtools/native-go.sh`、唯一槽 `/tmp/levnote-native-go.slot.lock`、一个 S402 执行席位与 `tasks/s401-evidence/run-01/` 专属输出目录；同一 `flock -n` 锁须从首轮 `/proc` 基线扫描前持续持有至全部阶段、子进程等待、末次守卫和证据封存，运行中每 250ms 扫描 `/proc`、每 1 秒复核输入哈希/stat 与目录成员。**本代没有运行 Go 或持有 Go 槽。**仍缺 X134 对本代实际后像重新前置核定（此前 `PREFLIGHT_FAIL` 尚未解除）、控制方指派 S402 唯一执行者并排槽实跑、X134 从原始运行证据独立审查、Root 片级接受。**

## 冻结与双回读

新代输出目录为 `tasks/s401-evidence/`，未复用 S395/S399 路径；唯一计划运行输出目录 `run-01/` 已创建且保持空。冻结清单为 [frozen-inputs.json](s401-evidence/frozen-inputs.json)，包含文件 SHA-256、字节数和 stat 身份，以及冻结范围目录的完整子项名集合；共 1,540 个文件、137 个目录。组成包括 `native/app`、`cmd`、`core`、`formats`、`modules`、`ui` 六产品根，vendor 824 项、dependency-patches 8 项、Go 模块文件、执行 wrapper/env、10 个仅读取 hash/stat 的工具链文件、裁定/设计材料、S368/S374/S395/S399 既有证据及本代固定准备材料。工具链未执行。

`freeze-readback-01.json` 与 `freeze-readback-02.json` 分别记录冻结后两次全量回读，间隔约 3.6 秒。两次都检查 1,540 个文件和 137 个目录，`drift=[]`、`membership_drift=[]`。这两次是静态准备时的回读，不代表未来运行期监视已启动；运行计划另要求运行前、阶段间、运行中和最终等待后重复守卫。

冻结文件清单 SHA-256：`03c0408d55f1c1ee55c5c17f0f7f59b4fd0ceddac30592adb20f1315c6ec53bf`。完整逐名白名单和命令参数见 [execution-plan-frozen.json](s401-evidence/execution-plan-frozen.json)，SHA-256：`6ebc990ec9911365a1151ddcbf47529389056f2a1eb7bcee23725d83b5f46795`；便于执行者审阅的逐阶段命令文本见 [execution-plan.md](s401-evidence/execution-plan.md)。

## 输入与停写后像复核

调用方指定的 S397 消费依赖及 S399 停写后像均逐项匹配；另将 R37/S374 的 `workbench_chrome.go` pin 单独核对：

| 文件 | 字节 | SHA-256 | 结果 |
|---|---:|---|---|
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` | 匹配，S397 已消费依赖 |
| `native/formats/markdown/image.go` | 31,129 | `92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd` | 匹配，S397 已消费依赖 |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` | 匹配，S397 已消费依赖 |
| `native/app/source_language_rename_tab_a15_test.go` | 25,304 | `7811d1f91b12e1176c6768d4b4563611b285b66e6805b67a51d783d16711cb7d` | 匹配，S399 停写后像 |
| `native/app/workbench_chrome.go` | 8,521 | `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec` | 匹配，R37 输入/S374 后像；不回滚、不覆盖 |

[caller-pins-check.json](s401-evidence/caller-pins-check.json) 为 5/5 匹配；[inputs-28-check.json](s401-evidence/inputs-28-check.json) 为 R37 的 28/28 项匹配，含上述 chrome 文件；[four-stopped-check.json](s401-evidence/four-stopped-check.json) 为 S399 四个停写保护文件 4/4 匹配；[s374-after-check.json](s401-evidence/s374-after-check.json) 为 S374 八个后像 pin 8/8 匹配。九个 S374 新增身份已冻结为每阶段禁跑集合：

- `levnote.local/native/app::TestHostFindFocusAdmissionOrderAndOwnedErrors`
- `levnote.local/native/app::TestHostFindFocusRoutesRejectWithoutPanelOrFocusEffects`
- `levnote.local/native/app::TestHostFindFocusRequestDoesNotCrossCurrentOwner`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusReadyLoadedLabel`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusLoadingFailureAndMissingProvider`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusRefreshReleaseAndLateCompletion`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusBufferIdentityAndVersion`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusTruncationAndReadableDetail`
- `levnote.local/native/modules/graphview::TestSceneHostFindFocusRepeatedObservationPreservesState`

三场景合同文件 [scenario-contract-s399-as-registered.json](s401-evidence/scenario-contract-s399-as-registered.json) 是 S399 登记内容的逐字节副本，SHA-256 `d8f63a8ca5a9a1ad008015e469118a01020e1d68857b1cbcffd34019f6f57bc6`；本轮未改合同。其 name-group、find、goto 场景摘要沿用 S399：仅名称组取消、仅清除查找组合态、仅清除转到行组合态；各自预期源目标仍有效、同面板和名称字段保留且获焦、不重放旧键。source-retained 的裁定按 R41 登记；X134 仍须核对本代实际后像和这些预期。

## 完整运行计划

计划正文 [execution-plan.md](s401-evidence/execution-plan.md) 为每一阶段列出精确 `bash .localtools/native-go.sh test ...` argv、启动时 `-run '^(名称|...)$'` 锚定选择器和完整根身份；[execution-plan-frozen.json](s401-evidence/execution-plan-frozen.json) 保存完整命令数组、22 身份和回归全深度 EXPECTED 清单。选择集合在启动前由冻结源声明与既有 EXPECTED 清单比对，要求根集合相等，然后将锚定 selector 直接传给 wrapper；不允许运行宽集合后从 JSONL 事后筛选。

| 顺序 | 白名单 | 命令包 | 计划身份数 | 预先允许 SKIP |
|---|---|---|---:|---|
| 01 | 完整 A15 | `./ui/editor/ ./app/` | 22 根 / 22 全深度 | 无 |
| 02 | app 相关回归、T02、主题/颜色 | `./app/` | 55 根 / 168 全深度 | 无 |
| 03 | 既有 Editor 回归 | `./ui/editor/` | 166 根 / 525 全深度 | 仅既有 `levnote.local/native/ui/editor::TestRenderAcceptance` |

T02 明确包括 `TestCommandPaletteStaleActionAndModalLifecycle` 和 `TestCommandPaletteKeyboardFilterExecuteAndEscape`；颜色回归包括 `TestWorkbenchThemeReadableColors` 与 `TestSyntaxPalettesMeetContrastAndFollowTheme`。app 全包继续 DEFERRED，不夹带 A8 RED/GREEN、vet、build，也不运行 GraphView 包。所有阶段按 `-p 1 -parallel 1 -count=1 -timeout=300s -shuffle=off -failfast` 顺序执行；本轮 22 项及回归全部是 `NOT_RUN`，没有把旧 PASS 拼入。三阶段精确命令和所有预期身份以链接计划文件为准。

唯一 Go 入口是 `bash .localtools/native-go.sh`，禁止直接调用 Go 或另一个 wrapper。控制方指派的一名 S402 执行者以唯一常驻 supervisor 执行；该 supervisor 先对 `/tmp/levnote-native-go.slot.lock` 执行非阻塞 `flock -n`，失败即停止、不排队。一个锁描述符由同一 supervisor 从首轮进程基线扫描之前持有，贯穿三个阶段、阶段间扫描、最终子进程 wait、末次守卫与证据封存；阶段间不释放或重取锁。本 S401 编制者没有获取槽。

进程扫描读取 `/proc/[0-9]*/cmdline`、`comm`、`exe`、`stat`、`status`、`cwd` 和 `boot_id`；保存 NUL 分隔 argv 及 PID、PPID、PGID、SID、`stat` starttime，以识别 PID 重用和进程归属。执行前在锁已持有时记录完整基线；运行中独立监视器从 wrapper 启动前至最终 child wait 每 250ms 采样，识别 wrapper 实际 argv、Go 1.27.3、编译/链接子进程和测试进程树。发现外部 Go/test 进程、第二 wrapper、无归属进程或进程身份缺项，均判重叠并停本代，不终止外部进程。

输入守卫在启动前检查全部冻结文件的 hash/stat 和冻结目录子项名集合，并核验五个调用方 pin、28 项 R37 输入、四个停写文件、八个 S374 后像及九个禁跑身份交集为空；每阶段之间全量复查，运行中每秒全量复查，最终等待后再复查。任何文件不可读、hash/stat 漂移、目录成员变化、argv/wrapper 不符、重叠、失败退出、超时或 wait 不完整，都立即停止本代并保留原始 stdout/stderr/JSONL 和部分收据，后续阶段登记 `NOT_RUN`；不得重试或覆盖，不杀外部进程。所有新运行产物只可 create-only 写入 `run-01/`。

## 当前状态与后续门

[execution-status.json](s401-evidence/execution-status.json) 将 22 个 A15 身份逐项记为 `NOT_RUN`；两组回归均执行数 0、`NOT_RUN`。未产生本代测试终态或 PASS/FAIL/SKIP；现有唯一允许 SKIP 只是计划政策，不是实测结果。状态为 `A15-K12-TAB-001 = OPEN`。

后续须依次完成：X134 对这份实际冻结后像、写域与合同重新前置核定并解除 `PREFLIGHT_FAIL`；控制方正式命名 S402 执行者并排定唯一 Go 槽；该执行者在同一冻结代及持续守卫下完成三阶段；X134 独立检查原始 JSONL、双流、退出与 wait 记录，核对完整身份、唯一终态、允许 SKIP 和 S374 禁跑交集；最后交 Root 作片级接受。冻结材料与执行计划不是运行授权，也不是产品接受。

本代证据索引见 [artifact-manifest.json](s401-evidence/artifact-manifest.json)。S399/S395 既有证据和 S397 已消费依赖保持原件；没有运行 Go、测试、vet、build 或 Git 操作。
