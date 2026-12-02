# S396 · A11-S1 build 阶段结果

**build 逐条结果：`bash .localtools/native-go.sh build -p=1 ./formats/...`＝PASS，exit 0；`bash .localtools/native-go.sh build -p=1 ./modules/...`＝PASS，exit 0；两条命令的 stdout/stderr 均各为 0 B，原件完整保留。开工复核 A11 五件 pin 与 S378/X128 基线 5/5 一致；S382b test03 原冻结清单 1,417 项中，1,416 项完全一致，仅 `native/app/source_language_rename_tab_a15_test.go` 为已核实的 S395 授权在域修改，九根集合无增删，formats/modules 及依赖闭包零漂移。唯一 Go 槽 flock 立即取得，锁冲突等待 0 次、/proc 冲突等待 0 次；运行中无外部 Go 重叠、无扫描错误。两条 build 完成后已停手；仍缺预先具名的 X139 独立复审、Bodhi 控制方登记，以及 goals 外部目录归档，不自行宣布 A11-S1 片级接受，A9 未开工。**

执行者：星驰，S396。日期：2026-11-29 UTC。仓库根：`/home/hatch/workspace/projects/LevNote`。独立复审者：**X139（星驰）**，由 Bodhi 在 S396 简报中预先任命；运行前 `execution-plan.json` 于 **06:52:26.478544 UTC** 登记其身份及 **PENDING** 状态。本报告及机械核验是执行者证据，不是 X139 复审。

## 开工基线与他片差异

已读 HANDOFF、原生协作约束、S378/S382b/S392 报告、goals 的 X128/X136/X138 复审及 S395/S396 简报。X136 对 S382b test03 的 test 阶段为 PASS，X138 对 S392 vet 阶段为 PASS；本轮仅消费其报告，未重跑 test/vet。消费文件长度和 SHA-256 登记在 `baseline-consumption.json`。

| A11 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/formats/drawio/parse.go` | 44524 | `470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c` |
| `native/formats/drawio/svg.go` | 16106 | `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c` |
| `native/modules/graphview/draw.go` | 12366 | `8204dcc684231e0663ecdba054074d78b49ae6aaa3c820a059bfd35c7c45de8f` |
| `native/formats/drawio/complex_shapes_test.go` | 24539 | `3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e` |
| `native/modules/graphview/drawio_shapes_test.go` | 12626 | `4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da` |

五件 live pin 与 S378 `frozen-inputs02.json`、S382b 原冻结 pin 一致，X128 所审基线及原登记也已回读。开工直接消费 `tasks/s382b-evidence/frozen-inputs.json`：334,695 B，SHA-256 `6552527ec8d11001c0264a843a5b80a35c9fc793050785cf5831c97109a3ec77`，未替换或重冻结旧清单。原清单为九根下 1,402 个文件＋15 项支持输入；核对 bytes、SHA-256、mode、nlink、symlink 及九根实际文件集合。

开工守卫于 **06:52:27.349167 UTC** 记录唯一差异：

| S395 app 测试文件 | bytes | SHA-256 |
|---|---:|---|
| S382b 原冻结／S395 实际前像 | 18242 | `ebb6b1f384cdc2bb0faf0d4f182cf865f40ce264c84900d45051ae5bc20e87a6` |
| 本轮观察到的 S395 后像 | 21762 | `4fed602fbc823bb24ed85d54efb23042fa04ebb18e35f8e7acb5ad5211a9aeb1` |

来源判断使用 S395 简报的精确写域与 `tasks/s395-evidence/source_language_rename_tab_a15_test.go.before`：前像长度／哈希与原冻结完全相同；逐函数块比对仅两项发生变化，其他声明块逐字节相等，未增删身份。`TestA15TabfixReadyButtonsAndListSequence` 补固定七站连续段的正向六次 Tab、逆向六次 Shift+Tab；`TestA15TabfixForeignInputsBlockTraversal` 修改 source-preedit 清理后退休断言，相关准备与后续帧核对均在该身份内。实际 diff 已逐段读取，与 S395 授权两项 oracle 修正相符。因此按 S396 简报允许的例外登记为 **AUTHORIZED_OUTSIDE_A11_SCOPE_CHANGE**；这是写域与来源判断，不代替 X134 对 A15 的独审。

前像、观察后像与完整 diff 分别保留为 `s395-app-test.before`、`s395-app-test.observed`、`s395-app-test.patch`，判定原件为 `s395-exception-assessment.json`。未把全清单冒记为零差异：各守卫如实记录 **`equal=false`、`a11RelevantEqual=true`**，唯一 accepted difference 为上述精确后像，blocking differences 为空。

依赖保护采用保守范围：原 1,417 项中除这一个 app `_test.go` 外的全部 **1,416 项**继续逐项原 pin 守卫，包括 formats/modules、core/ui/vendor、dependency-patches、其余 app/cmd/examples、wrapper/toolchain、go.mod/go.sum 及支持清单。另扫描 formats/modules/core/ui/vendor 的 **1,113 个 Go 文件**，无引用 `levnote.local/native/app` 或 `cmd` 的反向 import。证据见 `dependency-scope-check.json`；未额外调用 Go list。开工、stage-start、两命令各自前后、stage-final 共 **7 份**守卫均保留同一合法差异，九根集合精确相等，A11 相关输入零漂移，观察到的 S395 后像在本轮也未再变化。

## 两条 build 与 Go 槽

| 原件前缀 | 完整 argv | 登记—完成窗口（UTC） | exit | stdout / stderr |
|---|---|---|---:|---:|
| `01-formats` | `bash .localtools/native-go.sh build -p=1 ./formats/...` | 06:52:28.174453—06:52:29.709381 | 0 | 0 B / 0 B |
| `02-modules` | `bash .localtools/native-go.sh build -p=1 ./modules/...` | 06:52:30.531585—06:52:31.351545 | 0 | 0 B / 0 B |

命令 cwd 均为仓库根，既有 wrapper 进入 `native/`；`-p=1` 限制内部包并行。实际 launch 分别为 **06:52:28.176236、06:52:30.533188 UTC**。逐条保存 command、launch、completion、原始 `.exit`、`.stdout` 和 `.stderr`。两份 exit 原始字节均为 `0\n`；四份输出原件为空，SHA-256 均为 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。

共享槽 `/tmp/levnote-native-go.slot.lock` 使用 `fcntl.flock(LOCK_EX | LOCK_NB)`，锁 FD 传给子进程，覆盖两条 build 和最终守卫。请求 **06:52:27.769869 UTC**，取得 **06:52:27.770347 UTC**，显式释放回执 **06:52:32.148306 UTC**；取得耗时 0.000243966 秒，首次即成功，无冲突重试。取得、两次 launch 与释放请求均保留同一排他 `FLOCK ADVISORY WRITE` 行，释放回执已无 FLOCK 行。

**本次未观察到 S395 占槽，不能把可能等待写成实际等待。** 四次命令外 `/proc` 扫描均为空、无错误；9 条运行中扫描均 `foreign=[]、errors=[]`。扫描覆盖 Go、compile/link/gofmt/test2json/asm/cgo/vet 等及测试二进制，按 `/proc/self` 的真实 proc PID **14381**与后代关系确定本轮归属。实际观测到 Go PID **14384**执行 formats build、PID **14425**执行 modules build，均为 runner 子进程，argv 与登记相同。

## 证据与停点

新证据全部 create-only 位于 `tasks/s396-evidence/`：runner、消费基线、五件 pin、S395 差异与判定、依赖范围、执行计划、7 份输入守卫、逐条命令／原始输出／exit、槽锁与进程扫描、`stage-result.json`。`mechanical-check.json` 为 **EXECUTOR_MECHANICAL_CHECK_NOT_INDEPENDENT_REVIEW**；`artifact-manifest.json` 登记报告与证据文件长度及哈希，清单不自包含。没有改产品／测试源码、wrapper、原冻结清单或旧证据。

两条 build 均通过后已停手；本轮未执行新 test/vet、打包、worker、提交推送或 A9，不将 build PASS 扩大为片级／Windows 发行接受。等待 **X139 独立复审与 Bodhi 登记**；片级闭合后 A9 才可由控制方安排。

实际报告路径为 `/home/hatch/workspace/projects/LevNote/tasks/s396-result.md`。简报指定的 goals 目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本会话可写根；权限配置仅允许项目目录与 `/tmp` 写入，且审批策略为 never，不能申请提权。本轮未写入该外部目录；须由有写权的控制方将报告及证据归档并回读，外部归档仍待完成。
