# S378 · A11-S1 / X124-F01 修复交付

**X124-F01 已在实现层封住：旧 inferShape 的 Unicode 空白归一化结果不能绕过 A11 准入发布三种规范名。停写后的独立新证据轮 S378 run02 同组 14 项逐项为 14 PASS / 0 FAIL / 0 SKIP / 0 NOT_RUN（下表列完整身份），Go exit=0；run01 为启动前输入守卫拒绝，未启动 Go，不计测试终态。消费的 S376 校准测试基线 pin 为 `408d79529072420a227ee9743c506d0d520e4622798fdeed07d07726ef00fe27`，R36 函数原样保留，错误分类校准与本次 F01 修复分别记账。工程已停写并释放写权；仍缺后续独审对实际后像的核对，以及四全包回归、后续受控验收；本报告不代签源码独审或整片接受。**

写者：星驰，S378。日期：2026-11-29。实施根 `/home/hatch/workspace/projects/LevNote`。本地报告为 `tasks/s378-result.md`，证据为 `tasks/s378-evidence/`，全部 create-only；输出路径限制见末段。

## 依据与 S376 前置条件

已读项目 `HANDOFF.md`、`native/AGENTS.md`，goals 任务目录 `x124-result.md` 中 X124-F01 全段与最小修复清单，项目 S370 报告、S376 完整报告及最终验证记录，R35/R36 正文、ready-01 的 `a11-policy.md`，并逐段读取 parse.go 的 parseCell/A11 准入与旧 styleValue/inferShape。

开工先检查目标文件 mtime 和 S376 报告是否落盘。目标测试 mtime 为 `2026-11-29 13:45:55.227511622 +0800`；S376 报告 mtime 为 `2026-11-29 13:49:03.374516029 +0800`，已明确“工程已停写并释放写权”，报告 SHA-256 为 `c3d1d789befd04779ed324eb2a608685df8dbf12fb3b658629d12bc037701a4f`。目标测试实际字节、哈希均等于 S376 后像，因此本次无需等待活动写者；未消费 S370 的旧 ErrUnsupported 断言前像。

| 消费的工程基线 | bytes | SHA-256 |
|---|---:|---|
| `native/formats/drawio/parse.go` | 44156 | `a4eef6933a05a0c5beaaad8375fe5205381c13068194d46d508e214db1c0d51b` |
| `native/formats/drawio/complex_shapes_test.go`（S376 后像） | 22493 | `408d79529072420a227ee9743c506d0d520e4622798fdeed07d07726ef00fe27` |
| `native/modules/graphview/drawio_shapes_test.go` | 11158 | `7a3343b7fddca4ac96e3c6e6f0cd40acfdb660d89bb9a9e47b208d4d09c5d3b7` |

写前均为普通文件、非符号链接、nlink=1，与 A7 candidate 对应路径不共 inode。完整前像、mtime_ns、文件属性和保护清单登记在 `pre-edit.json`。

## 修复与负控

工程修改严格限定三个授权文件，逐文件读取、补丁、回读，未用脚本批量改工程源码，未执行 gofmt。

- **parse.go：** 将准入返回值保留到独立变量；若当前旧推断结果属于三规范名、而 A11 检查返回 candidate=false，则设为拒绝候选，原因 `selector-conflict`，复用既有 `a11-unsupported`、Unsupported 标记和定位 issue 出口。此前 image/stencil 优先处理仍先执行；拒绝路径不会把这些专门占位变成新 polygon。成功分支仍须通过 selector、参数、geometry 全部检查才发布规范名。旧 styleValue/inferShape 与 ASCII-only 准入解析规则均不改，非 A11 语义保留。
- **complex_shapes_test.go：** 在 `TestA11ComplexShapeSelectorAndTransformDisclosure` 普通循环内补三形状 × NBSP U+00A0 / EM SPACE U+2003 / IDEOGRAPHIC SPACE U+3000 × key 前/后/两端 × 无变换/`rotation=90` × 原始 Unicode/数字实体，共 108 个负控输入。每个都核 `a11-unsupported`、完整 Style、Unsupported 标记、唯一 IssueUnsupportedElement、Page/CellID 与完整字面定位消息；导出无 polygon 且为圆角占位；Serialize、OriginalBytes、Source、Dirty 与完整私有状态均不变。数字实体版本直接覆盖 X124 的 `&#xA0;shape=triangle;rotation=90` 反例。另补非 A11 Unicode key 旧语义正控，以及 Unicode A11 selector 与 image/custom 冲突时的专门占位负控。
- **drawio_shapes_test.go：** 在既有 `TestA11ComplexShapeNativeAndSVGSupportParity` 身份内保留原 direction=west 负例，补上述三形状/三空白/key 三位置/两变换共 54 个 mounted 负控输入。真实 Adapter → View.Draw → Painter/Tester；固定 760×480、zoom=1、pan=(48,48)，核 canvas 整像素原点、frameNodes=1、a11-unsupported、哨兵像素、圆角空白及应由矩形填充而 polygon 不应填充的固定点。每点仍按 3×3 RGBA 核对。实际 Export SVG 无 polygon、有圆角矩形及定位 warning；稳定 frame 后核 Buffer、完整选择/history、model、owner、Changed、Source、OriginalBytes 与 Serialize 不变。

没有新建、删除、改名测试身份，没有 t.Run/Skip，仍为原 10+4 个顶层身份。没有从生产几何 helper 生成像素 want，也没有 native/SVG 互比替代独立预期。该反例在旧代码中的失败是静态路径推导，本次未另跑旧实现 RED。

**R36 的 `TestA11ComplexShapePositionAndCreationRemainRefused` 整个函数与消费的 S376 后像逐字节相同。** 三形状 × 三位置入口的 ErrInvalidShape 口径、nil alignment plan、批改不部分生效、AddShape 空 ID/ErrInvalidShape 及全部状态断言均未变。`positions.go`、旧 positions_test.go、svg.go、draw.go、scene_preview.go，以及 ready-01 和旧报告/证据均在保护清单内，前后 SHA-256 相同。

## 停写与新轮逐项终态

工程停写时刻 `2026-11-29T05:52:38.837256Z`。三工程完整后像和逐文件 diff 已保存。停写后新立 S378 命名空间，没有复用 S370 attempt01/02 或 S376 run01。

唯一测试命令与 S370/S376 同组（仓库根 cwd）：

```bash
bash .localtools/native-go.sh test -json -vet=off -p=1 -count=1 -timeout=300s -run '^TestA11ComplexShape' ./formats/... ./modules/...
```

| 包 | 完整测试名 | S378 run02 新终态 |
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

全部终态来自 S378 run02 原始 `stdout.jsonl`，按 `(Package, Test)` 核一次 run 和一次后续终态，14 个唯一身份、0 子例，与 S376 同组集合精确相等。两个目标包终态均 PASS。其余包的“无匹配测试”未计入这 14 项，也未称为完整回归。没有从任何旧轮搬用 PASS。

## Go 槽与真实启动前拒绝

共享 `/tmp/levnote-native-go.slot.lock`，shell FD9 排他 flock；取得锁后扫描 `/proc/*/cmdline`，覆盖 go/compile/link/gofmt/test2json/asm/cgo/*.test。冲突扫描会记录并每 10 秒等待；实际两次锁均 immediate，/proc 空且无读取错误，无 Go 槽冲突等待。

1. **S378 run01：PRELAUNCH_INPUT_GUARD_FAILED，Go 未启动。** 首次停写清单扩大记录 core/formats/modules/ui/vendor、工具 wrapper/env、旧证据等共 1275 个文件。持锁后、Go 前的守卫发现 `native/core/i18n/inventory_test.go` 被另一写者改动：15285 bytes / `b281f34f3db9f2014a72f89af2fb17d6b4978b1f676cb34af3c40657f2aaba8a` → 15459 bytes / `0c15a4e497535a96ecc37d695c3a88f89dd629a7817588718db9fda494da011e`。本片三文件、受保护文件未变；runner 在 assert 前置门退出，shell exit=1，无 Go 命令、stdout 或 14 项终态。不伪装成测试 FAIL/PASS；保留原 frozen-inputs.json、run.sh/run.py、锁/扫描记录与 prelaunch-rejection.json。该退出发生于显式释放回执之前，FD 随进程关闭释放锁，没有冒充已有 run01 正常释放回执。
2. **S378 run02：新的实际测试轮。** 不改工程后像；重新核保护文件及三文件停写 pin，另建 `frozen-inputs02.json` 和 create-only `run02.sh/run02.py`，消费上述外围文件当前 pin。1275 件运行前后哈希相等；结束后再次核仍相等。

run02 时间与证据：

- 请求锁 `2026-11-29T05:53:49.556448071Z`，取得锁 `05:53:49.564428244Z`，正常释放 `05:54:15.027140269Z`，无锁等待。
- 实跑前记账 `05:53:49.793259Z`；实跑后记账 `05:54:14.991640Z`。前扫描无 Go/读取错误，后扫描 `05:54:14.994205Z` 同为空。
- `before.json`、`running-lock.json`、`after.json` 均保存 OS `/proc/self/fdinfo/9` 的 FLOCK ADVISORY WRITE 行；运行中回执含 runner PID、Go wrapper 子 PID、锁 FD 与 inode。锁持有至子进程结束和后读完成，之后才显式释放。
- Go exit=0，stderr=0 bytes，14 项 runCount=terminalCount=1，0 FAIL/SKIP/NOT_RUN。stdout=22317 bytes，SHA-256 `aeebe4a6939f938c739dafc63b5f2ba1e37ecb5d12c339b27f02f5c11c31cda2`。

本轮只执行这一次真正 Go test；没有 vet/build（含隐式 vet）、全仓 `./...`、四全包、A8 拟议身份、worker、X61、提交或推送。启动前拒绝原件完整保留，未覆盖为绿色。

## 停写后像与交接

| 工程文件 | bytes | SHA-256 |
|---|---:|---|
| `native/formats/drawio/parse.go` | 44524 | `470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c` |
| `native/formats/drawio/complex_shapes_test.go` | 24539 | `3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e` |
| `native/modules/graphview/drawio_shapes_test.go` | 12626 | `4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da` |

三份工程均保持 UTF-8/no-BOM/LF、无行尾空白、nlink=1，mode 分别 644/660/660 与写前相同。源码在上述停写时刻后未再修改。`git diff --check -- native/formats/drawio/parse.go` 无输出，两测试另做字节与行尾核对；完整 diff 基于本次实际前像，避免把 S370/S376 或其他写者工作归到本修复。

S370 attempt01 仍为 11 PASS / 3 FAIL / 0 SKIP；attempt02 仍为 13 PASS / 1 FAIL / 0 SKIP，九条分类诊断原样保留。S376 校准轮仍独立为 14 PASS。原报告和两证据目录所有原文件哈希均与本次开工前相同；新结果不改写旧 verdict，也不跨轮拼绿。

证据目录含三文件 `.before/.after/.patch`、`pre-edit.json`、两次冻结清单、两次 create-only runner、run01 启动拒绝、run02 完整命令/前后记账/原始 JSONL/stderr/exit/锁与扫描记录、`final-verification.json`，另有证据哈希清单 `evidence-manifest.json`。独审请消费上述精确三工程后像及 S378 run02；本执行者停写等待独审，不自签 X124 关闭或 A11-S1 接受。Linux Tester 的像素断言不等同物理 Windows/IME/worker 或发行验收。

**报告路径限制：** 本会话可写范围仅 `/home/hatch/workspace/projects/LevNote` 与 `/tmp`，审批策略为 never；用户要求的 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在可写范围。完整报告已保存于项目 `tasks/s378-result.md`，未声称已写入 goals；需有该目录写权的协调者原样转存。本限制不影响三工程修复、停写与新证据轮交付。
