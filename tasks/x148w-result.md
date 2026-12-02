X148w 复审完成。当前工作区为只读，无法写入 goals，也无法按回退路径创建 `tasks/x148w-result.md`；报告正文如下。未运行 Go，未改动文件。

**结论：test 阶段维持 FAIL / `FAIL_OR_INCOMPLETE`，不放行 vet/build。** 唯一已观察到的测试失败不是产品缺陷证据；主要归属是冻结计划未规定非 root 执行身份（执行形态缺口），运行时表现为测试的非 root 前置条件未满足。现有记录不能由复审者改判为 void 或通过，须 Root 裁定。

### 1. 停跑与完整性：PASS

- X148v 归档与项目副本均为 3,948 字节、SHA-256 `baed3b398a3a380e0d7b1e5ce2392455461bd118e67fa4a5c005f93514838e10`，字节一致。
- 我对启动前、结束后的 17,836 条 pin 记录逐条回读文件复核：两组均零不符。四份启动前后输入守卫均 `match=true`，覆盖 17,414 个文件、1,838 个目录记录。
- 六条已执行命令的 JSONL 终态复算为 **RUN 214 / PASS 213 / FAIL 1 / SKIP 0**。test-01 无测试身份，包终态 SKIP、命令正常退出；test-02 至 test-05 分别 19、12、52、9 项全 PASS；test-06 为 121 PASS、1 FAIL。原始流摘要与封存记录相符。
- `delivery-verification.json` 记录 134 项封存 pin、20 项输入守卫、六条命令自然等待、清理和槽位释放均通过；未见源码变化。test-07 至 test-28 共 22 条未启动，包含 app 的 test-28；没有重试。vet/build 均未启动。

证据见 [S461 执行报告](</home/hatch/workspace/projects/LevNote/tasks/s461-result.md:16>)、[严格终态账](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/strict-terminal-ledger.json>)、[交付核验](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/s461-control/delivery-verification.json>)。

A9 33 项和 Q2 四项本轮均为 RUN/PASS/FAIL/SKIP 全零，复审记为 **NOT_RUN / 未观测**；账本中的 `FAIL_OR_MISSING` 是覆盖判定，不是这些测试实际 FAIL。A8 九行事件数为零，但流集合不完整，故 `FAIL_OR_INCOMPLETE` 合理，不能宣称 `ZERO_EVENTS`。

### 2. 失败定性：执行形态缺口；未证明产品缺陷

[test 源码](</home/hatch/workspace/projects/LevNote/native/core/document/fingerprint_directory_sync_public_linux_test.go:14>) 在第 17–18 行检查 `os.Geteuid() == 0`，随后立即 `Fatal`，明确要求真实非 root 进程，**不是权限位行为检查，也没有 Skip 条件**。因此本次失败发生在测试前置检查；目录权限设置和 `SaveAs` 的 EACCES 断言（第 57–70 行）没有执行。运行环境与 test-06 invocation 均记 UID 0，见 [阶段环境](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01/environment.json>)、[test-06 invocation](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/runs/test-s460-01/commands/test-06/invocation.json>)。

冻结计划规定 Linux/amd64 等环境参数，但没有规定非 root UID；R53 限定判定只允许匹配指定 app 失败，而本项属于 `core/document`。故结论为：

- **主归属 (c)：执行形态缺口。** 冻结计划没有确保测试所需的非 root 身份。
- **直接表现 (b)：** UID 0 下测试的真实权限前置条件不成立；源码有意以 FAIL 阻止把未经验证的权限路径冒充 PASS。
- **(a) 产品缺陷：无证据。** 失败发生在调用产品保存逻辑之前。

JSONL 中的真实 FAIL 必须保留；R53 限定账当前为 STOP。阶段不能由本复审直接改成通过或 void。

### 3. 同类身份前置扫描

当前产品测试树中，直接检查 `Geteuid/Getuid` 并要求非 root 的测试只有上述这一项。仓库 vendor 中有 `os.Getuid` 用于 socket 命名，但不是测试身份前置。

其余 `Chmod(0400)` 用例不等同于此条件：它们检查文件模式驱动的 `ReadOnly` 状态、应用层拒绝写入或另存副本。例如 [document_test.go](</home/hatch/workspace/projects/LevNote/native/core/document/document_test.go:183>)、[disk_test.go](</home/hatch/workspace/projects/LevNote/native/core/document/disk_test.go:204>)、[preview_worker_bundle_test.go](</home/hatch/workspace/projects/LevNote/native/app/preview_worker_bundle_test.go:73>)、[format_routing_test.go](</home/hatch/workspace/projects/LevNote/native/app/format_routing_test.go:224>)、[drawio_route_test.go](</home/hatch/workspace/projects/LevNote/native/app/drawio_route_test.go:132>)、[drawio_alignment_app_test.go](</home/hatch/workspace/projects/LevNote/native/app/drawio_alignment_app_test.go:121>) 和 [source_language_route_test.go](</home/hatch/workspace/projects/LevNote/native/app/source_language_route_test.go:253>)。未发现另一条明确要求非 root 的同类身份前置。

### 4. 历史执行与处置方案

失败测试文件在 Freeze-05、Freeze-06、Freeze-07 清单中的摘要相同（7,142 字节；SHA-256 `8f68c732927b6375edeb8b589facef356a360f944512b4564968afaa6fe51951`）。历史解释成立：Freeze-05 的 core/document 原排 test-07 且未运行；Freeze-06 同样在 app 的 test-01 失败后停跑，core/document test-07 未运行。Freeze-07 将原 test-07 调整为 test-06，并把完整 app 移至 test-28，因此本代首次执行到此测试。见 [Freeze-05 结果表](</home/hatch/workspace/projects/LevNote/tasks/s453-result.md:52>)、[Freeze-06 命令状态](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-06/runs/test-s455-01/command-status.json>)、[Freeze-07 命令映射](</home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-07/test-command-order.json>)。

可供 Root 裁定的路径：

1. **后续新冻结代以非 root 身份完整执行 28 条。** 计划明确约束测试子进程有效 UID 非零；留存 UID 与命令进程的绑定证据，并验证其能读取冻结输入、写入专属临时目录/缓存/运行证据，同时保持输入守卫、独占槽位及清理证据。需 Root 控制方另行批准新运行；只重跑 test-06 不满足 R53 全套关闭条件。
2. **由 Root 裁定当前尝试为环境无效或给予环境例外。** 这超出结果复审权限，也不属于当前 R53 已列的 app 例外；须保留原始 FAIL，并由 Root 明确如何记录及是否需要新冻结。
3. **独立做非 root 定向诊断。** 可帮助验证身份前置影响，但不能替代完整阶段、不能把本代判为 PASS，且不能作为同代重试；须另有授权。

### 5. 门控与 Root 待裁定事项

test 记账保留为 **真实测试 FAIL，根因归属执行形态/身份前置未满足，未证明产品缺陷**；严格账仍不完整，R53 为 STOP。vet/build 维持 **NOT_RUN / HOLD**：当前授权明确未授权这两阶段，test 结果复审也没有自动放行权。

请 Root 裁定：当前阶段是否按冻结合同保持 FAIL，或是否将本次认定为环境无效并授权新冻结；后续是否要求完整 28 条在非 root 身份下执行；以及账本是否要将 `FAIL_OR_MISSING` 明确标注为 A9/Q2 的覆盖缺失而非测试结果。