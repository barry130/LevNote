**S408（星驰，续 S397 的 A9 写入线）已仅修复批次① `image.go` 的 DecodeImage 预约字节类型缺陷：改为全程 int64 相减并显式钳制到零，移除误调包内 int 版 max；新后像为 31,147 B / SHA-256 `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c`。目标包 `levnote.local/native/formats/markdown` 经唯一入口、项目 Go 槽 flock 独占下单次 build PASS，exit 0，原始 stdout/stderr 各 0 B。image_test.go 与 contract.go 动前动后 pin 均不变；所有 image_test 测试身份仍 NOT_RUN。仍缺预先任命的 X141（星驰）对批次①（含本修复）的独立复审、A9 批次②③④、全片冻结/身份登记及分阶段验证与 Root 接受；本席位未执行或自称完成复审。**

## 输入与根因

执行日期：2026-11-29 UTC；项目根 `/home/hatch/workspace/projects/LevNote`。本次授权为缺陷最小修复及一次目标包编译，不恢复历史宽域开发或验证任务。

已读 [S407 报告](s407-result.md)、[run-01 原始 JSONL](s406-evidence/run-01/01-full-twenty-two.jsonl) 第 114–121 行、image.go 第 860–895 行、`asset.admission` 的真实类型 `raster.Admission`、`ImageCharge` 定义与 [S397 报告](s397-result.md)。原始第 115–117 行为：

```text
formats/markdown/image.go:877:15: cannot use int64(0) (constant 0 of type int64) as int value in argument to max
formats/markdown/image.go:877:25: cannot use asset.admission.DecodePayloadBytes - asset.admission.CompressedBytes (value of type int64) as int value in argument to max
formats/markdown/image.go:878:58: cannot use extra (variable of type int) as int64 value in struct literal
```

`native/formats/raster/admission.go` 的 `CompressedBytes`、`DecodePayloadBytes` 均为 int64；image.go 的 `ImageCharge.Memory` 亦为 int64。`native/formats/markdown/parser.go:562` 已声明 `func max(a, b int) int`，遮蔽内建 max，原调用因此并非 int64 的内建最大值运算。

## 唯一产品修复与 pin

仅修改 image.go 的同一缺陷区域，完整修复 diff 保存为 [image.diff](s408-evidence/image.diff)：

```diff
- extra := max(int64(0), asset.admission.DecodePayloadBytes-asset.admission.CompressedBytes)
+ extra := asset.admission.DecodePayloadBytes - asset.admission.CompressedBytes
+ if extra < 0 {
+     extra = 0
+ }
```

两个操作数直接保留 admission 字段的 int64 类型，extra 推导为 int64；比较和赋值的零常量按该类型使用，`ImageCharge{Memory: extra, Decoders: 1}` 字段对齐。此处不再调用 max，故无异型实参或向 int 收窄。数学含义仍为 `max(0, DecodePayloadBytes - CompressedBytes)`；admission 语义、预算数值、Reserve 调用及其全部错误路径均未改。

| 文件 | 动前 bytes / SHA-256（匹配 S397） | 动后 bytes / SHA-256 |
|---|---|---|
| `native/formats/markdown/image.go` | 31,129 / `92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd` | 31,147 / `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34,735 / `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` | 34,735 / `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/ui/editor/contract.go` | 13,981 / `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` | 13,981 / `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |

动前见 [pins-before.json](s408-evidence/pins-before.json)，编译前后见 [pins-pre-build.json](s408-evidence/pins-pre-build.json)、[pins-after.json](s408-evidence/pins-after.json)。将修复后文件只反向替换上述一个区块，重算完整文件 SHA-256 恰为 S397 的 `92becf4c…`，确认无其他区域改动。本席位未修改任何其他产品文件、测试、contract.go、旧证据或历史报告；新增文件仅为本报告及 S408 证据。

## 单次编译原始结果

实际 cwd 为项目根，唯一 build argv（[原件](s408-evidence/build-command.json)）：

```bash
bash .localtools/native-go.sh build -p=1 levnote.local/native/formats/markdown
```

| 项目 | 实际结果 |
|---|---|
| 显式包目标 | 仅 `levnote.local/native/formats/markdown` |
| build 次数 | 1；无重试 |
| UTC 起止 | 2026-11-29 08:21:48.062631 至 08:21:49.983537 |
| 退出 | 0，父进程完整 wait，PASS |
| 原始 stdout | [build.stdout.raw](s408-evidence/build.stdout.raw)，0 B |
| 原始 stderr | [build.stderr.raw](s408-evidence/build.stderr.raw)，0 B |
| 两条空流各自 SHA-256 | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |

[启动收据](s408-evidence/build-launch.json)、[等待/退出收据](s408-evidence/build-receipt.json)、[原始双流 pin](s408-evidence/build-streams.json) 均已保存。没有运行 test、vet、gofmt 或其他包目标；build 的正常依赖编译不作为其他包的单独验证成绩。没有重跑 S407 或据此宣称 app 构建/测试通过。

执行器自身打开 `/tmp/levnote-native-go.slot.lock`，以自身 fd 3 取得 `flock(LOCK_EX|LOCK_NB)`，首次成功；锁设备 88、inode 1237，fd 与路径为同一普通文件。持锁后独立子进程不继承锁 fd，另开同一路径试抢，因 errno 11（EAGAIN/EWOULDBLOCK）被拒且 exit 0。锁 fd 传给 build 子进程，父进程从启动前 pin 核对至 build wait、动后 pin 核对及原始双流 pin 保存均持续持有，最后显式释放。见 [取得锁](s408-evidence/lock-acquired.json)、[独立试抢](s408-evidence/lock-independent-probe.json)、[释放前](s408-evidence/lock-release-requested.json)、[已释放](s408-evidence/lock-released.json)。互斥结论限于遵守同一项目 flock 纪律的执行，不声称全系统扫描排除违规进程。

## 停点与待办

本次没有运行任何测试身份。image_test.go 中旧有身份及 A9 O01–O04（`TestA9ImageReferenceRoundTripExactBytesAndRanges`、`TestA9ImageReferencePathRepresentationRefusesAmbiguity`、`TestA9ImageAdmissionFormatAndBudgetBoundaries`、`TestA9ImageAdmissionAggregateReservations`）均保持本次 **NOT_RUN**，留待 A9 正式分阶段验证，不将编译 PASS 当作测试 PASS。

批次①复审者仍为控制方预先任命的 **X141（星驰）**，本修复纳入其复审范围；S408 仅登记该任命，未作独立复审、未签复审结论。仍缺批次①（含本修复）复审、A9 批次②③④、全片实际后像冻结与正式身份登记，以及 `test → review → vet → review → build` 分阶段验证和 Root 片级接受。本次窄域 build 不闭合或替代上述阶段。修复后停写；没有提交、推送、打包或发布。
