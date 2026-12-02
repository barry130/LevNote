X129 F1 的两条括号形式均已封住：括号包裹的转换目标与显式类型均先递归剥除 ParenExpr，再识别 ServiceOperation，进入 operations 全集比较并被拒绝。停写后定向实跑 i18n 包全部测试为 **12 顶层＋73 直接子例＝85 个身份，逐项全部 PASS，0 FAIL、0 SKIP，包 PASS、exit 0**；身份与 S379 完全相同，A17 增量为 0。仍缺本次修复的独立复审及其后按需授权的 vet/build 阶段；本轮未执行这些阶段。指定 goals 目录不在当前可写根内，尚缺该外部落点交接；本报告是项目 tasks/ 内的 create-only 副本，不表示 goals 已送达。

执行者：星驰，S383；2026-11-29 UTC。已读 HANDOFF.md、native/AGENTS.md、goals 任务目录 x129-result.md 第 1 项全段、inventory_test.go 原 323–390 行解析逻辑及 S379 F1 修复段。本次授权仅恢复本项检查器修复与停写后的定向 test，历史开发不自动恢复。

## 修复与负控

工程写域仅 `native/core/i18n/inventory_test.go`，逐文件读取、apply_patch 编辑、再读回。未用脚本批量修改工程源码，未运行 gofmt；辅助 Python 仅做只读审计、运行编排和新证据/报告创建。其余七件 i18n 文件与任何生产文件均未修改。

- 新增 `unparenExpression(ast.Expr) ast.Expr`，递归剥除任意层外层 `*ast.ParenExpr`，保留最终底层表达式；没有对名称、常量值或两条字面反例做特判。
- 收集显式类型时改为 `expression(unparenExpression(v.Type))`；转换目标比较改为 `expression(unparenExpression(value.Fun)) == "ServiceOperation"`。原 const 继承、前向/链式引用及全集 DeepEqual 比较保持原逻辑；原文仍独立保留在 `constant.original`，不把去括号后的文本当成内容 oracle。
- 在既有 `implicit-extra-enum` 子例的 fixture 集中增加两条原反例与两条多层括号反例。每条均重新 `readInventorySources(t)`，只向该独立内存副本追加一条声明，逐条调用正常 `checkInventory`，严格断言 `inventory-extra-enum`。没有把多条额外枚举混在同一 fixture，也没有增加 t.Run、中间父层或测试身份。

该子例实际遍历的八份独立 fixture 如下。实跑子例 PASS，且循环没有提前成功出口；因此八次严格断言均完成。没有单独建立以下 fixture 的测试身份或伪造其独立 RUN/终态。

| fixture 声明 | 检查器期望与实跑断言结果 | 来源 |
|---|---|---|
| `const ServiceNewA15 = ServiceOperation("new-a15")` | `inventory-extra-enum`，断言通过 | S379 保留 |
| `const ServiceNewA15 = (ServiceOperation)("new-a15")` | `inventory-extra-enum`，断言通过 | X129 原反例 1 |
| `const ServiceNewA15 (ServiceOperation) = "new-a15"` | `inventory-extra-enum`，断言通过 | X129 原反例 2 |
| `const ServiceNewA15 = (((ServiceOperation)))("new-a15")` | `inventory-extra-enum`，断言通过 | S383 多层转换目标 |
| `const ServiceNewA15 (((ServiceOperation))) = "new-a15"` | `inventory-extra-enum`，断言通过 | S383 多层显式类型 |
| `const ServiceNewA15 = ServiceDiagnostics` | `inventory-extra-enum`，断言通过 | S379 保留 |
| `const ServiceNewA15 = (ServiceLaterA15); const ServiceLaterA15 = ServiceDiagnostics + "-new"` | `inventory-extra-enum`，断言通过 | S379 保留；实际 fixture 两行 |
| `const (ServiceNewA15 = ServiceOperation("new-a15"); ServiceNextA15)` | `inventory-extra-enum`，断言通过 | S379 保留 |

## 停写后定向实跑

唯一 Go 入口（仓库根 cwd，wrapper 切入 native）：

```sh
bash .localtools/native-go.sh test -vet=off -count=1 -timeout=300s -p=1 -v ./core/i18n/...
```

本轮显式使用 `-vet=off`，未单独执行 vet/build 阶段；测试所需编译属于此次 go test，不当成独立 build 验收。未运行其他包的产品测试、UI、Tester、worker、Windows 或发行检查。

Go 槽沿用 `/tmp/levnote-native-go.slot.lock`，以 `fcntl.flock(LOCK_EX)` 持有排他锁直至命令返回并完成后扫。锁申请在取锁前落盘，实际等待 0.000353370 秒、busy 观察 0 次；持锁前扫与命令结束后扫均逐个读取 `/proc/[0-9]*/comm`，针对 go/compile/link/asm/cgo/gofmt/gccgo/vet 均无冲突。编排器对锁冲突每 2 秒等待并计数，对进程冲突每 2 秒等待且记录完整扫描；本轮没有发生需等待的冲突。读取期间消失的进程条目被略过。此为观测窗口内证据，不扩大为外部写者或全工作树冻结承诺。

| 轮次 | 开始／结束 UTC | 包终态 | exit | 身份结果 |
|---|---|---|---:|---|
| run01（唯一运行） | `2026-11-29T06:12:32.807261+00:00` / `2026-11-29T06:12:34.508978+00:00` | PASS，`ok levnote.local/native/core/i18n 0.089s` | 0 | 85 PASS／0 FAIL／0 SKIP |

原始 stdout：10,808 B，SHA-256 `3aed1d016097f5125a37f1ef26f8acdc8223d1b61b9defd4f811d53bbe598813`；stderr 0 B，SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。85 个 RUN 与 85 个终态各自唯一、集合完全相等，并与 S379 的 85 身份全集逐一比较相同。包终态另计，不混入测试身份数。

运行前后共 13 项输入的 bytes/hash/regular/nlink 记录相同，pre/post 摘要文件 SHA-256 同为 `7a18e3202568a23e750edaccb80302dae3115323e1a5bf5f196ba8c7a815badc`。目标文件自 source-frozen.json 起未再编辑，运行后与报告归档前再次核对最终 pin。

## 字节保全与证据

目标文件：**17,316 B**，SHA-256 `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062`；普通文件、nlink=1、UTF-8 无 BOM、仅 LF、末尾 LF，与起点编码/EOL 属性一致。修复前为 16,859 B、`6abf4e83490554032df0799c2d2249fcde5d6ea7a89de157bbd7bcc0e975d68c`。没有编码/EOL 规范化。

其余七件（message.go、catalog.go、resources_en.go、resources_zh_cn.go、message_test.go、catalog_test.go、清单 JSON）及三个真实 AST 输入、wrapper/env 五项，共 12 项保护输入在编辑前、停写后、运行前后和归档前 bytes/hash 均一致。S379 manifest 登记的 22 件旧证据只读重新核验，全部匹配，run01/run02 原件未覆盖。

新证据 create-only 位于 [s383-evidence](s383-evidence/)：

- [run-validation.py](s383-evidence/run-validation.py)：本轮唯一运行的实际编排脚本，未编辑工程源码；日志文件以 x/xb 排他创建，持续写入仅限本轮已新建文件的打开句柄。
- [before-inputs.json](s383-evidence/before-inputs.json)、[原字节副本](s383-evidence/inventory_test.go.before)、[source-change.patch](s383-evidence/source-change.patch)、[source-frozen.json](s383-evidence/source-frozen.json)：编辑前后与停写绑定。
- [command.json](s383-evidence/run01/command.json)、锁申请/取得/释放 JSON、[proc-scans.jsonl](s383-evidence/run01/proc-scans.jsonl)、pre/post 输入、[completion.json](s383-evidence/run01/completion.json)：实际 argv、时序、进程与 exit 证据。
- [stdout.txt](s383-evidence/run01/stdout.txt)、[stderr.txt](s383-evidence/run01/stderr.txt)、[terminal-statuses.txt](s383-evidence/run01/terminal-statuses.txt)、[audit.json](s383-evidence/audit.json)：原始结果与逐项终态副本。
- [final-integrity.json](s383-evidence/final-integrity.json)、[evidence-manifest.json](s383-evidence/evidence-manifest.json)：最终源码、保护面、旧证据复核与新增证据/报告 bytes/hash。manifest 不自含其自身哈希。

## 逐项实跑终态（A17 可消费，增量 0）

包统一为 `levnote.local/native/core/i18n`。保持 S379 的 12 顶层＋73 直接子例，全部 85 身份原名保留；下表直接来自本轮原始 stdout 的 RUN/终态解析。两条原反例及新增多层括号 fixture 归于既有 `implicit-extra-enum`，不新增身份。

| 身份 | 实跑终态 |
|---|---|
| `TestA15S1CatalogExactResources` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.diagnostics` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.diagnostics` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.symbols` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.symbols` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.definition` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.definition` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.references` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.references` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.info` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.info` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.completion` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.completion` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.rename` | PASS |
| `TestA15S1CatalogExactResources/en__source.operation.rename` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.title` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.title` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.scope` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.scope` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.empty` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.empty` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.shown` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.shown` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.confirm` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.confirm` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.cancel` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.cancel` | PASS |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.row_label` | PASS |
| `TestA15S1CatalogExactResources/en__source.completion.row_label` | PASS |
| `TestA15S1FallbackDisclosure` | PASS |
| `TestA15S1FallbackDisclosure/missing-selected` | PASS |
| `TestA15S1FallbackDisclosure/missing-default` | PASS |
| `TestA15S1FallbackDisclosure/bad-template` | PASS |
| `TestA15S1FallbackDisclosure/unsupported-and-missing` | PASS |
| `TestA15S1CatalogInvalidNegativeControls` | PASS |
| `TestA15S1CatalogInvalidNegativeControls/missing` | PASS |
| `TestA15S1CatalogInvalidNegativeControls/duplicate` | PASS |
| `TestA15S1CatalogInvalidNegativeControls/placeholder-shape` | PASS |
| `TestA15S1CatalogInvalidNegativeControls/empty` | PASS |
| `TestA15S1CatalogInvalidNegativeControls/invalid-utf8` | PASS |
| `TestA15S1InventoryMatchesSource` | PASS |
| `TestA15S1InventoryMatchesSource/operations` | PASS |
| `TestA15S1InventoryMatchesSource/completion` | PASS |
| `TestA15S1InventoryClassification` | PASS |
| `TestA15S1InventoryClassification/planned-unwired` | PASS |
| `TestA15S1InventoryClassification/raw-param` | PASS |
| `TestA15S1InventoryClassification/technical-id` | PASS |
| `TestA15S1InventoryDriftNegativeControls` | PASS |
| `TestA15S1InventoryDriftNegativeControls/missing-source` | PASS |
| `TestA15S1InventoryDriftNegativeControls/changed-literal` | PASS |
| `TestA15S1InventoryDriftNegativeControls/new-ui-literal` | PASS |
| `TestA15S1InventoryDriftNegativeControls/extra-enum` | PASS |
| `TestA15S1InventoryDriftNegativeControls/unclassified-label` | PASS |
| `TestA15S1InventoryDriftNegativeControls/missing-key` | PASS |
| `TestA15S1InventoryDriftNegativeControls/implicit-extra-enum` | PASS |
| `TestA15S1InventoryDriftNegativeControls/dynamic-workbench-label` | PASS |
| `TestA15S1MessageSnapshotsArgs` | PASS |
| `TestA15S1LocaleResolution` | PASS |
| `TestA15S1LocaleResolution/default` | PASS |
| `TestA15S1LocaleResolution/zh-CN` | PASS |
| `TestA15S1LocaleResolution/zh-alias` | PASS |
| `TestA15S1LocaleResolution/en` | PASS |
| `TestA15S1LocaleResolution/en-US` | PASS |
| `TestA15S1LocaleResolution/unsupported` | PASS |
| `TestA15S1LocaleResolution/malformed` | PASS |
| `TestA15S1NamedInterpolation` | PASS |
| `TestA15S1NamedInterpolation/counts` | PASS |
| `TestA15S1NamedInterpolation/reordered` | PASS |
| `TestA15S1NamedInterpolation/opaque` | PASS |
| `TestA15S1NamedInterpolation/unicode` | PASS |
| `TestA15S1NamedInterpolation/extreme-integers` | PASS |
| `TestA15S1MessageRejections` | PASS |
| `TestA15S1MessageRejections/unknown-key` | PASS |
| `TestA15S1MessageRejections/missing-arg` | PASS |
| `TestA15S1MessageRejections/extra-arg` | PASS |
| `TestA15S1MessageRejections/duplicate-arg` | PASS |
| `TestA15S1MessageRejections/wrong-kind` | PASS |
| `TestA15S1MessageRejections/invalid-utf8` | PASS |
| `TestA15S1BudgetBoundaries` | PASS |
| `TestA15S1BudgetBoundaries/locale` | PASS |
| `TestA15S1BudgetBoundaries/key` | PASS |
| `TestA15S1BudgetBoundaries/arg-count` | PASS |
| `TestA15S1BudgetBoundaries/arg-text` | PASS |
| `TestA15S1BudgetBoundaries/result` | PASS |
| `TestA15S1NoAmbientState` | PASS |

## 接手与外部落点

本轮修复和定向 test 已完成，工程文件继续停写；独立复审尚未执行。后续 vet/build 属于独立阶段，本轮不自行执行或代签。本证据不构成 A15/UI、A7/A17/L5、Windows 或发行接受；未修改 A17 总账，仅在本报告提供 0 增量与完整身份表。

用户指定 goals 落点为 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s383-result.md`。当前沙箱仅允许项目根与 `/tmp` 写入且审批策略 never，故未尝试越界写入，状态 **NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT**。实际副本为 `/home/hatch/workspace/projects/LevNote/tasks/s383-result.md`；需要具备 goals 写权的控制方将本报告连同 s383-evidence/ 按 manifest create-only 交接并回读。项目副本不等于已送达外部落点。
