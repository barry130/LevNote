# S382b · A11-S1 分阶段验证结果

test 阶段逐包逐项结果：`formats/code` 194 PASS / 0 FAIL / 0 SKIP，`formats/drawio` 219 / 0 / 0，`formats/markdown` 323 / 0 / 0，`formats/mindmap` 59 / 0 / 0，`formats/raster` 95 / 0 / 0，`formats/sourceoutline` 15 / 0 / 0；`modules/graphview` 589 / 0 / 3，`modules` 根包 12 / 0 / 0，`modules/imageview` 23 / 0 / 1，`modules/markdownview` 671 / 0 / 3，`modules/sourceview` 14 / 0 / 0。合计 **2,214 PASS / 0 FAIL / 7 SKIP**（2,221 个逐项身份），11/11 命令 exit 0。graphview 事前白名单核对 **PASS**：实际执行集合为 **206 个顶层、592 个含子例完整身份**，逐名集合相等；S374 六个 Scene 身份均未执行。当前冻结清单 **1,417 项**，stage-start、每个命令前后及最终守卫均相等，**零漂移**。仍缺控制方独立复审；复审通过后才可进行 vet，再经后续衔接执行 build，本轮未运行 vet/build。

执行者：星驰，S382b；日期：2026-11-29 UTC。项目根：`/home/hatch/workspace/projects/LevNote`。本轮只执行 test，不修改产品或测试源码。

## 开工复核与冻结

开工先逐件复核 A11 五件后像，均与 S378/X128 复审基线一致：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/formats/drawio/parse.go` | 44524 | `470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c` |
| `native/formats/drawio/svg.go` | 16106 | `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c` |
| `native/modules/graphview/draw.go` | 12366 | `8204dcc684231e0663ecdba054074d78b49ae6aaa3c820a059bfd35c7c45de8f` |
| `native/formats/drawio/complex_shapes_test.go` | 24539 | `3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e` |
| `native/modules/graphview/drawio_shapes_test.go` | 12626 | `4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da` |

上述 5/5 均匹配。另按 S383 后像逐件核对 i18n 八件，8/8 均匹配；`inventory_test.go` 为 17,316 B、SHA-256 `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062`。

当前 live 树重新冻结为 1,417 项：九个 S382 产品/vendor 根及支持输入、Go wrapper/toolchain、`go.mod`/`go.sum` 和事前 graphview 白名单/S374 排除记录。冻结自检的产品根集合精确相等，所有 pin 相等；执行期间的每次输入守卫也为 `equal=true`。冻结与运行证据均为本轮新目录 `tasks/s382b-evidence/`，不覆盖 S382 旧代。

## 执行纪律

唯一入口为 `bash .localtools/native-go.sh`。唯一 Go 槽为 `/tmp/levnote-native-go.slot.lock`，以 `flock` 持有；本轮最终 test03 记录了锁取得、持锁期间 `/proc` 扫描、命令前后守卫和释放。test01/test02 因编排器初版将自身 PID 命名空间中的 Go 进程误判为外部重叠而停止，均在枚举阶段被 SIGTERM，stdout/stderr 为空，没有测试身份终态；原件保留在 `tasks/s382b-evidence/test/` 与 `test02/`，不计入本轮 PASS/FAIL/SKIP。修正归属后从全新 `test03/` 开始唯一完整执行。

执行顺序为 formats 全包回归、graphview 白名单选择器、modules 其余包。枚举使用 `-run ^$`，未执行测试；实际测试均使用 `-count=1 -p=1 -parallel=1 -vet=off`，没有调用 app/ui/core，也没有执行 A8 RED/GREEN。graphview 选择器排除了 S374 六个 Scene 身份；JSONL ledger 对每个身份核验唯一 run、唯一终态和集合相等。SKIP 是 Go 测试运行时实际报告的终态，未改写为 PASS。

完整逐包 ledger、原始 JSONL/stdout/stderr、命令 exit、锁与进程扫描、输入前后 pin 和执行计划见 `tasks/s382b-evidence/test03/`。执行器机械复核结果为 PASS，但不代替独立复审或阶段接受。

## 阶段边界

test 已完成且全绿（含 7 个真实 SKIP），现在停在控制方独立复审衔接点。本轮 **未执行 vet/build**，没有为这两个阶段创建伪终态或签署授权。后续应由控制方派独立复审；只有复审通过后，再按新阶段指令运行 vet，之后再衔接 build。

## 输出限制

报告实际写入 `/home/hatch/workspace/projects/LevNote/tasks/s382b-result.md`。用户指定的 goals 外部落点不在本执行者可写根，本轮未越权写入；本文件与 `tasks/s382b-evidence/` 是 create-only 项目副本，需由控制方按权限归档并回读。
