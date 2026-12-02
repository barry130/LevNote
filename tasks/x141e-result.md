# X141e 静态复审结果

结论：**FAIL，批次④不可开。** 未运行 Go、gofmt、test、vet、build 或 worker。

## 1. 范围与基线：PASS（按批次证据）

五件当前后像：

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/app/assets.go` | 56152 | `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` |
| `native/app/reference.go` | 11656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/app/markdown_image_reference_app_test.go` | 78587 | `68a7573c7ed9538ac03c043d4ccfe8bff4d11128ea0d3eb244b5403f1f7eb264` |
| `native/modules/markdownview/source_mutation_readiness.go` | 596 | `e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586` |
| `native/modules/markdownview/image_reference_controlled.go` | 444 | `42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5` |

批次①②五件保护后像均与 S428 报告一致。`reference.go` 与接续前像逐字相同。R51 readiness 只读 `v.draft`；R52 bridge 只有一行转发。生产 `BeginResource` 仍为 nil，测试在 `Adapter.Create` 前注入。

当前工作树另有历史修改；“零改动”结论仅依据 S428 完整 diff 与五件写域证据。

## 2. F1–F6

| 项 | 结论 | 静态依据 |
|---|---|---|
| F1 | **PASS** | `assets.go:649-660` 在读回前后均复核文件、目录身份；`assetOwnedFile` 提供稳定归属清理与发布；`assets.go:547-562` 在发布前重新授权。O19 的读回替换、目录替换和后继重入反例在 `markdown_image_reference_app_test.go:1105-1178`。 |
| F2 | **FAIL** | readiness 实现本身符合 R51，且 `assets.go:715-740` 顺序正确。但 O17 没有验证“草稿同时处于只读/未保存”时仍优先返回 `ResourceDraftNotReady`；现有普通块、fenced、只读、未保存场景是分开的。 |
| F3 | **FAIL** | 同父预约和真实 View→Provider→App 链存在，但联合生命周期验证不完整：`a9JointProvider.policy`（`markdown_image_reference_app_test.go:428`）从未参与授权，测试只旋转 target（`1324`），没有 policy、mount、input、operation 全轴 ABA。`tryBegin` 总是使用未来一分钟截止时间（`600`），没有截止路径测试。取消后只直接 `ResourceResult.Release`（`1249-1263`），没有通过真实 View 回调验证迟到/重复交付及后继 B 隔离；`1267-1298` 也没有在取消后调用真实 completion。16 MiB 边界和读完成后再次撤权的 seam 亦无断言。 |
| F4 | **FAIL** | 诊断记录按实际 JSON 长度累计（`assets.go:231-249`），但 O14 在 `markdown_image_reference_app_test.go:781-782` 要求 16 条记录的实际字节数恰好等于 64 KiB；代码没有任何机制保证该等式，静态上不成立。`remove-stage`、destination-stat 失败等故障模式也只定义未覆盖。 |
| F5 | **FAIL** | 实现已有阶段事实和 `publication=unknown` 分支（`assets.go:561-579`、`368-383`），但测试从未使用 `publish-unknown` 或 `publish-receipt-error`（测试 helper 仅在 `360-367` 定义），没有核对发布已发生、回执未知、主因/次因及 `errors.Is/As` 链。 |
| F6 | **PASS** | `assetReportSession` 只在原 session 仍有效时写 Message，并把退休事实写入 Issues（`assets.go:1105-1145`）。O26 已使用 `var retained *editor.ResourceError`，并检查实际 Issues 中的完整路径、摘要和截断字段（测试 `1425-1453`）。 |

## 3. 测试像

| Oracle | 结论 |
|---|---|
| O11 | PASS |
| O12 | PASS；directory-sync 后保留 `Published=true` |
| O13 | PASS |
| O14 | **FAIL**；64 KiB 等式断言错误，故障矩阵也不完整 |
| O15 | PASS；补了历史裁剪披露 |
| O16 | PASS |
| O17 | **FAIL**；缺草稿与只读/未保存并存的错误优先级 |
| O18 | **FAIL**；缺 policy/mount/input/operation 生命周期轴 |
| O19 | PASS |
| O20 | PASS |
| O21 | PASS；检查了真实挂载 Changed 链和 900 ms timer seam |
| O22 | **FAIL**；没有真实 View 的迟到/重复 completion |
| O23 | **FAIL**；缺截止路径、取消后 completion 和后继 B 隔离 |
| O24 | PASS；明确是函数级 crash-window，而非进程崩溃模拟 |
| O25 | PASS |
| O26 | PASS |

另有明确的身份违规：S421b 原有 16 个顶层 `TestA9...`，当前新增了两个顶层测试：

- `TestA9AssetJointViewDeliveryPublishesThroughOriginalMount`：`markdown_image_reference_app_test.go:1301`
- `TestA9AssetJointAuthorityRetirementStopsTheSameOperation`：`markdown_image_reference_app_test.go:1315`

这违反“无新顶层身份”。应并入既有 O18/O23，改为子测试或既有函数内场景。

S428 报告所称 O11–O26 `NOT_REGISTERED / NOT_RUN` 仍属实；报告明确记载未运行（`tasks/s428-result.md:2073-2077`）。

## 4. 最小修复清单

1. **O17/F2**：在同一真实 View 草稿场景中叠加只读、未保存，断言错误优先级、零 IO、零 Patch。
2. **O18/F3**：扩展 `a9JointProvider` 的 policy lease，并覆盖 operation/mount/input/policy ABA、覆盖缺失和正例全链。
3. **O22/O23/F3**：使用真实返回的 cancel handle，取消后通过 View completion 派发迟到/重复结果；加入截止时间触发、后继 B 隔离及发布/Patch 零效果断言。
4. **F3**：补 16 MiB 边界和“读完成后撤权、发布前拒绝”场景。
5. **O14/F4**：将 `retainedBytes == 64 KiB` 改为实际计账上限断言；补 destination-stat、staging cleanup、预约余额和实存路径对账。
6. **F5**：实际执行 `publish-unknown`、receipt error、主因/次因场景，核对 publication、verification、durability、cleanup 和错误链。
7. 删除两个新增顶层测试身份，合并进原 O18/O23。

由于 F2–F5 及测试身份仍未闭合，**批次④不可开**，需修复后重新静态复审。

`/home/hatch/workspace/goals/levnote/hidden_files/tasks` 与项目 `tasks/` 当前均不可写，因此未能落盘 `x141e-result.md`；本答复为完整复审报告。