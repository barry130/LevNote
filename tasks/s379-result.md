F1/F2 已针对 X125 所列两条漏检路径修复并补负控；停写后的最终 run02 实跑为 **12 顶层＋73 直接子例＝85 个身份，逐项全部 PASS，0 FAIL、0 SKIP，包终态 PASS、exit 0**。既有 83 身份保留，新增 implicit-extra-enum 与 dynamic-workbench-label 两项供 A17 增量记账。仍缺独立源码复审及复审后的分阶段 vet/build；本报告未构成 A15/UI、A7/A17/L5 或发行接受。goals 指定输出路径因沙箱写域限制尚未写入，当前为项目 tasks/ 内交接副本。

执行者：星驰，S379；2026-11-29 UTC。已读 X125 F1/F2 全段、A15PRE §3.5、目标文件与 S371 报告。最新用户任务授权本次修复、停写后定向 test；未恢复历史开发或其他验证阶段。

## 修复与写域

仅逐文件 read/edit/write 修改 `native/core/i18n/inventory_test.go`，没有脚本批量修改工程源码。没有修改任何生产文件、其余七件 i18n 文件或其他既有工作；其他工作树改动保留。辅助 Python 仅只读审计、创建本轮新证据/报告。

- F1：不再把 `Type == nil && len(Values) > 0` 当成跳过依据。先收集所有包级 const 声明、继承的类型/表达式，再解析 ServiceOperation 转换及带类型常量引用，支持前向/链式引用、括号及 typed string 拼接。识别到的成员均进入 operations map，与清单全集 DeepEqual；多出成员报 inventory-extra-enum。
- F1 负控：新子例 implicit-extra-enum 内四份独立内存 fixture 分别断言直接转换、ServiceDiagnostics 引用、前向引用＋括号/拼接、const 组隐式重复表达式全部被拒绝。每份单独调用正常 checkInventory，避免一个注入成员掩盖另一条漏检路径。
- F2：当前两个 scope 的展示入口为 ui.Text、workbenchButton、Label 调用及 List.Label 的返回表达式；workbenchButton 的 label 参数（index 1）已加入非字面量采集，无法分类仍报 inventory-unclassified-label。新子例 dynamic-workbench-label 只向内存副本注入 workbenchButton(c, a.Message)，不新增字符串字面量，正常检查器拒绝。
- 原有六个 drift 子例及其他测试身份不删、不改名、不增加中间父层；新两个身份直接追加，83→85（12 顶层不变，71→73 子例）。

最终目标文件：16,859 bytes，SHA-256 `6abf4e83490554032df0799c2d2249fcde5d6ea7a89de157bbd7bcc0e975d68c`；UTF-8、无 BOM、仅 LF、末尾 LF、普通文件 nlink=1。其余七件逐件重算同 S371 的 bytes/hash，结果见 [audit.json](s379-evidence/audit.json)。未进行编码/EOL 规范化，也未运行 gofmt。

## 定向实跑与证据

唯一入口命令（仓库根 cwd；wrapper 切入 native）：

```sh
bash .localtools/native-go.sh test -count=1 -timeout=300s -p=1 -v ./core/i18n/...
```

外层每轮先持 `/tmp/levnote-native-go.slot.lock` 排他 flock，再逐个读取 `/proc/[0-9]*/comm` 查 go/compile/link/asm/cgo/gofmt/gccgo。两轮持锁后的扫描均 clear，没有观察到需等待的工具冲突；锁由外层持续持有直到 wrapper 退出。request 文件是在取得锁后写入，未独立计量 flock 获取前等待时间；不据该文件推定等待耗时为零。读取时消失的 /proc 条目被略过。没有运行 vet/build、应用、UI、Tester、Windows 或 worker。

| 轮次 | 绑定后像 | 实际结果 | 采用口径 |
|---|---|---|---|
| run01 | 0c15a4e497535a96ecc37d695c3a88f89dd629a7817588718db9fda494da011e | 85 PASS，包 PASS，exit 0；stderr 0 B；持锁扫描 05:55:09Z clear | 随后加强独立 fixture 与引用解析，保留原件，不覆盖最终源码 |
| run02 | 6abf4e83490554032df0799c2d2249fcde5d6ea7a89de157bbd7bcc0e975d68c | 85 PASS，包 PASS，exit 0；stderr 0 B；持锁扫描 05:58:54Z clear | 最终停写后像；测试后未再改工程文件 |

run02 包输出：`ok levnote.local/native/core/i18n 0.071s`。85 RUN/终态集合完全相等、各自唯一。前后记录的目标文件、catalog_test、清单 JSON、三个真实 AST 输入、wrapper/env 共 8 项 hash 一致；其余七件还另对 S371 历史 pin 核验。此为观测窗口一致性检查，没有取得外部并发写者签署，不扩大为全移动工作树冻结。

新证据全部 create-only 位于 [s379-evidence](s379-evidence/)，各轮含 command、stdout/stderr、exit、锁/进程扫描、前后输入摘要和逐项终态；run01 未删除或替换。原始日志为 [run02/stdout.txt](s379-evidence/run02/stdout.txt)，逐项解析副本为 [run02/terminal-statuses.txt](s379-evidence/run02/terminal-statuses.txt)。所有新增文件排他创建，不覆盖旧证据。

run02 stdout：10,808 bytes，SHA-256 `278532cfe32b7fc31497ecdbde57130a9bd307740550b56b2260ab3b4e72dbcf`；stderr 0 bytes，SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855`。前后 input 摘要文件相同 SHA-256 `dd71d37b2edd2597f0f68146bc28c4f2c387df3e63e6dcb627363a20b4252af6`。全证据成员 pin 见 evidence-manifest.json。

## 逐项实跑终态（A17 增量身份登记）

包统一为 `levnote.local/native/core/i18n`。下表每行均有原始 RUN 及独立终态；顶层和子例分别记账。总数 85，包终态另计，不混入身份数。

| 身份 | 实跑终态 | 登记 |
|---|---|---|
| `TestA15S1CatalogExactResources` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.diagnostics` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.diagnostics` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.symbols` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.symbols` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.definition` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.definition` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.references` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.references` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.info` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.info` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.completion` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.completion` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.operation.rename` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.operation.rename` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.title` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.title` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.scope` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.scope` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.empty` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.empty` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.shown` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.shown` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.confirm` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.confirm` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.cancel` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.cancel` | PASS | 既有 |
| `TestA15S1CatalogExactResources/zh-CN__source.completion.row_label` | PASS | 既有 |
| `TestA15S1CatalogExactResources/en__source.completion.row_label` | PASS | 既有 |
| `TestA15S1FallbackDisclosure` | PASS | 既有 |
| `TestA15S1FallbackDisclosure/missing-selected` | PASS | 既有 |
| `TestA15S1FallbackDisclosure/missing-default` | PASS | 既有 |
| `TestA15S1FallbackDisclosure/bad-template` | PASS | 既有 |
| `TestA15S1FallbackDisclosure/unsupported-and-missing` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls/missing` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls/duplicate` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls/placeholder-shape` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls/empty` | PASS | 既有 |
| `TestA15S1CatalogInvalidNegativeControls/invalid-utf8` | PASS | 既有 |
| `TestA15S1InventoryMatchesSource` | PASS | 既有 |
| `TestA15S1InventoryMatchesSource/operations` | PASS | 既有 |
| `TestA15S1InventoryMatchesSource/completion` | PASS | 既有 |
| `TestA15S1InventoryClassification` | PASS | 既有 |
| `TestA15S1InventoryClassification/planned-unwired` | PASS | 既有 |
| `TestA15S1InventoryClassification/raw-param` | PASS | 既有 |
| `TestA15S1InventoryClassification/technical-id` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/missing-source` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/changed-literal` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/new-ui-literal` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/extra-enum` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/unclassified-label` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/missing-key` | PASS | 既有 |
| `TestA15S1InventoryDriftNegativeControls/implicit-extra-enum` | PASS | 新增 |
| `TestA15S1InventoryDriftNegativeControls/dynamic-workbench-label` | PASS | 新增 |
| `TestA15S1MessageSnapshotsArgs` | PASS | 既有 |
| `TestA15S1LocaleResolution` | PASS | 既有 |
| `TestA15S1LocaleResolution/default` | PASS | 既有 |
| `TestA15S1LocaleResolution/zh-CN` | PASS | 既有 |
| `TestA15S1LocaleResolution/zh-alias` | PASS | 既有 |
| `TestA15S1LocaleResolution/en` | PASS | 既有 |
| `TestA15S1LocaleResolution/en-US` | PASS | 既有 |
| `TestA15S1LocaleResolution/unsupported` | PASS | 既有 |
| `TestA15S1LocaleResolution/malformed` | PASS | 既有 |
| `TestA15S1NamedInterpolation` | PASS | 既有 |
| `TestA15S1NamedInterpolation/counts` | PASS | 既有 |
| `TestA15S1NamedInterpolation/reordered` | PASS | 既有 |
| `TestA15S1NamedInterpolation/opaque` | PASS | 既有 |
| `TestA15S1NamedInterpolation/unicode` | PASS | 既有 |
| `TestA15S1NamedInterpolation/extreme-integers` | PASS | 既有 |
| `TestA15S1MessageRejections` | PASS | 既有 |
| `TestA15S1MessageRejections/unknown-key` | PASS | 既有 |
| `TestA15S1MessageRejections/missing-arg` | PASS | 既有 |
| `TestA15S1MessageRejections/extra-arg` | PASS | 既有 |
| `TestA15S1MessageRejections/duplicate-arg` | PASS | 既有 |
| `TestA15S1MessageRejections/wrong-kind` | PASS | 既有 |
| `TestA15S1MessageRejections/invalid-utf8` | PASS | 既有 |
| `TestA15S1BudgetBoundaries` | PASS | 既有 |
| `TestA15S1BudgetBoundaries/locale` | PASS | 既有 |
| `TestA15S1BudgetBoundaries/key` | PASS | 既有 |
| `TestA15S1BudgetBoundaries/arg-count` | PASS | 既有 |
| `TestA15S1BudgetBoundaries/arg-text` | PASS | 既有 |
| `TestA15S1BudgetBoundaries/result` | PASS | 既有 |
| `TestA15S1NoAmbientState` | PASS | 既有 |

## 接手与剩余项

工程文件已停写。本轮 test 完成；等待独立复审真实枚举采集/展示入口、负控 oracle、85 身份与最终 pin。vet/build 均 NOT_RUN，按独审后的分阶段门继续；不自行代签。未修改 A17 总账，只在本报告与 audit.json 如实提供 +2 身份。

用户指定 goals 落点为 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s379-result.md`。当前可写根只有项目根与 `/tmp`，审批策略 never，因此没有对该外部目录尝试写入；状态 **NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT**。当前实际报告为 `/home/hatch/workspace/projects/LevNote/tasks/s379-result.md`，请有该目录写权的控制方按本报告 pin create-only 交接并回读。项目副本不表示 goals 已送达。
