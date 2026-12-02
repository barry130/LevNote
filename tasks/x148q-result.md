# X148q · Freeze-05 test 阶段结果复审

**结论：Freeze-05 test 阶段 FAIL；机械审计为 `AUDIT_FAILED`。** 运行与归档记录基本可信，但 app 包有两个产品缺陷、一个测试预期错误；另一个 A9 测试在清理阶段挂住，触发 Go 包级 300 秒超时。其余 27 条命令未运行，不能据此验收或放行 vet/build。

## 1. 运行完整性：PASS

- **归档组装正确。** S453 记录的组合件为 5,047 B、SHA-256 `79ca8c5b…4640a7`。原报告前缀、补充正文都与来源逐字节相等；63 B 是两侧 LF 和分隔行。原报告、补充、组合件分别有独立 pin，更新后的绑定文件为 1,872 B。证据：[archive-assembly.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/archive-assembly.json)。
- **X148p 补充 pin 属报告数字错误，不是交付缺损。** X148p 报告声称 4,245 B / `c0c7867a…fcbd5a`；实际交付正文为 1,909 B / `9fcdba3e…e54fb77`，S453 记录的 `supplement_source_byte_equal=true`。原文与交付内容完整相等，没有证据显示补充被截断或改写。错误 pin 本身不能绑定该正文；但 S453 按授权对实际交付正文重算并记录独立 pin，且组合件重新 pin，因此**有效的是 S453 的实际补充 pin 和组合件绑定**，不是 X148p 声称的补充 pin。
- **守卫与冻结 pins：PASS。** S453 记录 17,539 次 pin 比对全部匹配；开跑和结束输入守卫均 `match=true`，冻结输入 17,291 件、原始证据 34 件保持匹配。证据：[full-pin-summary.json](/home/hatch/workspace/projects/LevNote/tasks/s453-evidence/full-pin-summary.json)、[test-01 command result](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/commands/test-01/command-result.json)。
- **停跑合规：PASS。** 只启动 test-01；包失败退出后没有继续 test-02 至 test-28，也没有重试或改源码。27 条确为 NOT_RUN；vet/build 未运行。执行记录：[S453 报告](/home/hatch/workspace/projects/LevNote/tasks/s453-result.md)、[commands-completed.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/commands-completed.jsonl)。

## 2. FAIL 定性

原始 JSONL 有三个测试级 FAIL，身份与 S453 报告一致；包级超时另有一条包终态，不能算作第四个测试 FAIL。证据：[原始 test.jsonl](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-05/runs/test-s445-01/commands/test-01/test.jsonl)。

| 测试 | 裁定 | 证据与机制 |
|---|---|---|
| `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable` | **测试预期/编排错误** | JSONL 第 200 行的失败输出是 `app_test.go:1385: export did not reach runner`。测试在 [app_test.go](/home/hatch/workspace/projects/LevNote/native/app/app_test.go:1385) 创建 `ui.Tester` 后，立即等待受控 exporter；等待前没有调用 `tester.Frame()`。同类预览测试通过 frame 驱动 UI，才能使只读思维导图预览请求到达 exporter。此次是测试没触发请求，不足以证明产品布局或只读预览功能失败。 |
| `TestA9AssetCleanupFailureRecordsActualOrphan` | **产品缺陷，批次③ cleanup 孤儿记录合同** | JSONL 第 2165 行显示 orphan 路径是完整绝对路径，但记录的 bounded cause identity 不符合断言。测试要求 `DetailSHA256` 对应实际“published verification cause”原因。当前 [assets.go](/home/hatch/workspace/projects/LevNote/native/app/assets.go:365) 在组合多个错误时用组合后的 `err.Error()` 重建 Detail 和摘要；摘要因而标识重复包装后的错误串，而非实际原因。ledger 为有界序列化清空 `Cause` 后，原始原因身份无法恢复。修复域应在产品错误组装/摘要逻辑，保留合同要求的实际 cause 摘要及完整路径。 |
| `TestA9AssetTargetAdmissionRejectsReadonlyUnsavedIMEAndDraft` | **产品缺陷，批次③ admission 优先级合同** | JSONL 第 2178 行输出 `input-not-ready（admission）`，而测试在**同一 View 有草稿，同时叠加只读、未保存**时要求 draft 拒绝优先：`ResourceDraftNotReady` / `source-mutation-readiness`。当前 [assets.go](/home/hatch/workspace/projects/LevNote/native/app/assets.go:722) 先返回 `SourceMutationError`，之后才检查 draft、readonly 和 unsaved；因此 mounted input 的通用拒绝遮住了草稿原因及约定优先级。修复域是产品 admission 判定顺序，且需保持纯检查、不 flush 草稿、不触碰文件 IO。 |

## 3. 超时与 app 包用时：FAIL（用例挂起；未证实预算不足）

时间线以原始 JSONL 与进程回执为准：

- test-01 命令启动：**12:45:01.391 UTC**；首个测试终态：12:45:45.028 UTC。
- `TestReadonlyMindmapAtMinimumSizeKeepsTabModeAndCanvasUsable` 于 **12:45:56.825** 失败，耗时 5.01 秒。
- 最后一个正常测试终态是 **12:46:22.106** 的 `TestA9AssetSaveReopenPreservesBOMCRLFAndPercent20` PASS；紧接着 `TestA9AssetRetiredReportCannotReachSuccessor` 开始，之后没有该测试终态。
- Go 在 **12:50:45.008** 输出 `panic: test timed out after 5m0s`，栈明确指出这个测试运行 4m23s；包 FAIL 终态在 12:50:45.022。launcher 于 12:50:45.402 收到 exit 1，进程回执为 `timed_out=false`。

`TestA9AssetRetiredReportCannotReachSuccessor` 的缺终态**是测试内真实挂起**，不是单纯因为整套 app 测试还没轮到它。其函数在 [markdown_image_reference_app_test.go](/home/hatch/workspace/projects/LevNote/native/app/markdown_image_reference_app_test.go:1919) 直接 `a.shuttingDown.Store(true)` 模拟关闭；随后 `t.Cleanup(a.Shutdown)` 发现标志已置位，进入 [workspace.go](/home/hatch/workspace/projects/LevNote/native/app/workspace.go:59) 等待 `shutdownJoined`。没有首次 Shutdown 在执行，也就没人关闭该 channel，测试清理永久等待。应将这项列为**测试清理缺陷**，改用真正完成的 Shutdown 生命周期，或避免只设置标志却不完成 shutdown join。

300 秒是 Go test 进程内的 `-timeout`：包终态耗时 300.032 秒；命令总墙钟 344.011 秒，包含包测试启动前的约 44 秒。观察到的正常前缀在约 37 秒内完成 530 个测试身份；按相同速率线性外推，1,650 个顶层与子例身份约需 **116 秒的包测试时间**。这是粗估，测试耗时并不均匀；但现有证据更支持“一个测试清理挂死耗尽了预算”，不支持把 300 秒定为已证实不足。无挂起时的精确完整用时不能从部分运行证明。单命令超时、拆分包命令或调整冻结计划都属于冻结参数变更，须 Root 裁定，不能由本复审自行改定。

## 4. 阶段裁定与后续路径

阶段应记 **FAIL**：app 包已有两个产品合同失败；测试预期/清理缺陷也必须修正；其余 27 个包没有结果。`AUDIT_FAILED` 是与不完整执行集相符的审计状态，不代表已跑部分均失败。Freeze-05 不满足继续宣告全阶段通过的条件。

建议修复写域分开处理：

- **产品：** `native/app/assets.go` 修正 cleanup orphan 的错误摘要来源；修正 admission 对 draft、readonly、unsaved 的合同顺序。
- **测试：** `app_test.go` 的只读思维导图测试在等待预览前驱动 UI frame；`TestA9AssetRetiredReportCannotReachSuccessor` 使用真实完成的 Shutdown 路径，避免只置 `shuttingDown` 标志导致 cleanup 等待永不关闭的 channel。

下一轮建议以新冻结代纳入这些修正和新的预期身份/摘要，先完成 app 目标包的定向复核，再按新冻结计划执行全套 test。是否更改 300 秒、是否把 app 或其他包拆成独立命令、是否相应重算命令数与执行预算，均需 Root 明确裁定；测试通过前不建议启动 vet/build 阶段。

按“只读复审，不改文件”的要求，本次**未创建** `x148q-result.md`，也未运行 Go。以上为完整复审结果。