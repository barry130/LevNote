# S376 · A11-S1 错误断言校准结果

**本轮同一组 14 项定向测试的新逐项终态为 14 PASS / 0 FAIL / 0 SKIP（formats/drawio 10 项、modules/graphview 4 项，完整逐名结果紧接下表；14 个唯一 run、14 个唯一终态、0 子例），Go exit=0。精确校准仅在 `TestA11ComplexShapePositionAndCreationRemainRefused` 内：将 ValidatePositionTargets、PlanAlignment、UpdatePositions 的 3 处 `errors.Is(err, ErrUnsupported)` 改为 `errors.Is(err, ErrInvalidShape)`，并同步 3 条诊断文案为 R36 的 ErrInvalidShape 合同，共 6 行；该文件其余字节不变。仍缺独审对该校准后像的核对；X124 对其余 13 项的并行复审不由本执行者代签。四全包回归及后续受控验收仍未执行，本轮未运行 vet/build。**

| 包 | 完整测试名 | S376 run01 新终态 |
|---|---|---|
| `formats/drawio` | `TestA11ComplexShapeExactTokenAdmission` | PASS |
| `formats/drawio` | `TestA11ComplexShapeSelectorAndTransformDisclosure` | PASS |
| `formats/drawio` | `TestA11ComplexShapeSharedGeometryFixedVertices` | PASS |
| `formats/drawio` | `TestA11ComplexShapeUneditedExactRoundTrip` | PASS |
| `formats/drawio` | `TestA11ComplexShapeTargetPatchesPreserveSource` | PASS |
| `formats/drawio` | `TestA11ComplexShapeParseAndEditFailuresAreAtomic` | PASS |
| `formats/drawio` | `TestA11ComplexShapePositionAndCreationRemainRefused` | PASS |
| `formats/drawio` | `TestA11ComplexShapeSVGStructureGeometryAndSafety` | PASS |
| `formats/drawio` | `TestA11ComplexShapeSVGOutputBudgetAtomicity` | PASS |
| `formats/drawio` | `TestA11ComplexShapeIssuePageAndCellAttribution` | PASS |
| `modules/graphview` | `TestA11ComplexShapeNativeFixedGeometry` | PASS |
| `modules/graphview` | `TestA11ComplexShapeNativeAndSVGSupportParity` | PASS |
| `modules/graphview` | `TestA11ComplexShapeVisibleIssueDetails` | PASS |
| `modules/graphview` | `TestA11ComplexShapeDrawPreservesDocumentState` | PASS |

以上 14 项全部来自本轮 `tasks/s376-evidence/run01/stdout.jsonl`，逐项核对 `Package`、`Test`、一次 `run` 和一次 `pass/fail/skip` 终态；不是由退出码推断，也未从 S370 attempt02 取用 PASS。实际 run 身份集合与 S370 attempt02 的 14 项完全相等，无新增、删除、改名或子例。两个目标包本轮终态均 PASS；其他 formats/modules 包的无匹配测试结果不计作额外测试，也不当作全包回归通过。

写者：星驰，S376。实施根：`/home/hatch/workspace/projects/LevNote`。日期：2026-11-29。本次明确派工授权校准、停写及同组重跑；独审对校准后像的核对按派工安排在本执行之后。

## 已读依据与精确差异

已读 `HANDOFF.md`、`native/AGENTS.md`、R36 全文、S370 的逐项结果表及“真实失败与处理”第 3 项、目标测试与状态 helper，并核对 R35 的唯一 Go 槽约束。R36 实际路径为 `.localtools/bodhi-continuation/a7-candidate/root-ruling-r36-20261129.md`；S370 实际报告为项目 `tasks/s370-result.md`。

工程写入仅 `native/formats/drawio/complex_shapes_test.go` 一个文件中的以下 6 行：

| 入口 | 原断言 | 校准后断言 | 校准后诊断 |
|---|---|---|---|
| `ValidatePositionTargets` | `!errors.Is(err, ErrUnsupported)` | `!errors.Is(err, ErrInvalidShape)` | `%s position error=%v; R36 requires ErrInvalidShape` |
| `PlanAlignment` | `!errors.Is(err, ErrUnsupported) \|\| plan != nil` | `!errors.Is(err, ErrInvalidShape) \|\| plan != nil` | `%s alignment plan=%v error=%v; R36 requires nil/ErrInvalidShape` |
| `UpdatePositions` | `!errors.Is(err, ErrUnsupported)` | `!errors.Is(err, ErrInvalidShape)` | `%s position batch error=%v; R36 requires ErrInvalidShape` |

第一条旧诊断中的 `(legacy API currently uses ErrInvalidShape)` 已移除，三条旧诊断的 `policy requires ErrUnsupported` / `nil/ErrUnsupported` 均换为 R36 合同。没有使用“两类任一”的 OR 放宽。

保留 `triangle`、`hexagon`、`parallelogram` 三形状逐项循环；每形状仍实跑 3 个位置入口及 AddShape。对齐仍要求 `plan == nil`；批改仍先放有效 rectangle 更新、后放不支持形状更新，并检查整份文档状态，防止部分生效。AddShape 原有空 ID / `ErrInvalidShape` 断言原样保留。每形状 4 次 `a11Unchanged` 均原样保留，覆盖全部入口拒绝后的公开与私有状态。

逐文件读取、单文件精确补丁、完整字节回读核对后即停写。静态校验将前像仅施以上述 6 行变换，与实际后像逐字节比较相等；目标函数之外字节不变。未用脚本批量改工程源码，未执行 gofmt；保留 UTF-8/no-BOM/LF、mode=660、nlink=1，写前已确认与 A7 candidate 对应文件不共 inode。

## 停写后同组新实跑

仓库根 cwd 下唯一命令，与 S370 相同：

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -count=1 -timeout=300s -run '^TestA11ComplexShape' ./formats/... ./modules/...
```

只经 `bash .localtools/native-go.sh` 进入本地离线 Go 工具链。只选 formats/modules 两个产品根，`-p=1`，没有运行全仓 `./...`。`-vet=off` 禁止隐式 vet；没有另跑 vet/build，也没有执行 A8 的九个拟议身份、worker、X61 或正式全量轮。

- 共享锁：`/tmp/levnote-native-go.slot.lock`，排他 flock，全程持有至测试及后读完成。
- 请求锁：`2026-11-29T05:46:48.309020025Z`；取得锁：`2026-11-29T05:46:48.316632007Z`。`lock-mode.txt` 为 `immediate`，本轮没有锁冲突或等待。
- 持锁后扫描 `/proc/*/cmdline`：`2026-11-29T05:46:48.428Z`，Go/compile/link/gofmt/test2json/asm/cgo/*.test 进程列表为空、读取错误列表为空，确认空槽才启动。
- 启动前记账：`2026-11-29T05:46:48.432Z`；执行后记账与扫描：`2026-11-29T05:47:05.168Z`。Go exit=0，signal=null，stderr=0 bytes；执行后 Go 进程及扫描错误均为空。
- 新运行全体 14 项为 PASS，0 FAIL、0 SKIP、0 NOT_RUN；每项 runCount=1、terminalCount=1，身份集合核对一致。
- 冻结文件在运行前与停写清单相等，运行后所有已记录文件 SHA-256 仍相等，`inputsUnchanged=true`。

## 前后像与原件保全

| 文件 | bytes | SHA-256 |
|---|---:|---|
| 目标测试 S370 前像 | 22540 | `0f4efcc83016b80cf8a91faee2b876aa2631a0f72b35919d4b70f8f78d15e541` |
| 目标测试 S376 停写后像 | 22493 | `408d79529072420a227ee9743c506d0d520e4622798fdeed07d07726ef00fe27` |
| `native/formats/drawio/parse.go`（未改） | 44156 | `a4eef6933a05a0c5beaaad8375fe5205381c13068194d46d508e214db1c0d51b` |
| `native/formats/drawio/svg.go`（未改） | 16106 | `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c` |
| `native/modules/graphview/draw.go`（未改） | 12366 | `8204dcc684231e0663ecdba054074d78b49ae6aaa3c820a059bfd35c7c45de8f` |
| `native/modules/graphview/drawio_shapes_test.go`（未改） | 11158 | `7a3343b7fddca4ac96e3c6e6f0cd40acfdb660d89bb9a9e47b208d4d09c5d3b7` |

写前逐项核对 S370 的 5 个工程后像及 wrapper/env 共 7 件，全部与 attempt02 记录相同；本轮只改变目标测试。另对 `positions.go`、旧 `positions_test.go`、R36、ready-01 的 `a11-oracles.json` / `a11-policy.md`、S370 报告与两轮全部原始证据记录哈希，前后相同。没有修改生产代码、旧位置测试、ready-01、A7 candidate、validation6 或其他写者文件。

S370 attempt01 仍为 11 PASS / 3 FAIL / 0 SKIP，attempt02 仍为 13 PASS / 1 FAIL / 0 SKIP；两轮原件和九条错误类型诊断全部保留。R36 是 ready-01 的后继勘误，不回写旧矩阵。本轮 run01 是独立新证据代，没有覆盖旧轮次或跨轮拼绿。

## Create-only 证据

全部存于项目 `tasks/s376-evidence/`，目录及文件均新建，不覆盖既有证据：

- `complex_shapes_test.go.before` / `complex_shapes_test.go.after`：完整逐字节工程前后像。
- `pre-edit.json`：写前文件哈希、字节、编码与文件属性；`frozen-inputs.json`：停写时刻、身份集合和运行冻结清单。
- `run01/command.txt`、`before.json`、`stdout.jsonl`、`stderr.txt`、`exit.txt`、`after.json`：本轮命令、前后输入、完整 Go JSON 原始输出、错误输出、退出码和逐项终态。
- `run01/lock-requested.txt`、`lock-acquired.txt`、`lock-mode.txt`、`proc-scans.json`：锁与进程扫描原始记录。
- `evidence-manifest.json`：上述证据文件的字节数和 SHA-256。

本轮 stdout 为 22322 bytes，SHA-256 `535a252040741b9429cfffb4107d0cda1c0ea257577d5dfb9f363a42e18ceca7`；`after.json` SHA-256 `e4a13b4de09d83a23d49495f2fd8080d39ac16eaf644399282739beb0d684085`。

## 待交接

校准工程已停写并释放写权。独审需针对目标后像 `408d7952…00fe27` 核对精确差异、错误合同与保全断言，并结合 X124 对其余 13 项的独立结论；本执行者不自签源码独审或整片接受。14 项新定向 PASS 不代表四全包回归、A7 行为验收、A17/L5、Windows/物理输入或发行接受，也不启动 vet/build、提交或推送。

输出路径限制：本会话可写根仅项目目录与 `/tmp`，goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在可写范围，且禁止提权。因此完整报告保存于项目 `tasks/s376-result.md`，证据保存在同项目 `tasks/s376-evidence/`；未声称已写入 goals 任务目录，待有该目录写权的协调者转存。
