# S431 · A9 基础片批次④ F1 修复交付

实现者：**星驰，S431，续 S430 写线**，2026-11-30。已通读 goals 中的 `x141g-result.md`；该件与项目 `tasks/x141g-result.md` 逐字节一致。按 X141g 唯一阻断 F1 修正实现，没有修改或降低原 oracle。产品已停写，提交 **X141 续审（X141h）**；本报告不宣称复审通过、批次闭合或 A9 整片验收通过。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本会话允许写入的根内，故报告按用户指定的后备位置保存为项目 **`tasks/s431-result.md`**，证据保存于 `tasks/s431-evidence/`；未向 goals 写入。

## 开工核验与写域

开工先独立重算 S430 两件后像及前三批十件保护后像的 bytes / SHA-256，**12/12 完全吻合，无漂移停点**，之后才保存前像、修改源码。核验依据为 S430 后像清单和用户给定的两件完整后像；不是 S381 中已过期的未实现前像。

产品写域仅 `native/formats/markdown/export.go` 和 `native/formats/markdown/export_bytes_test.go`。新增报告、前像和静态证据仅在本任务 `tasks/s431-*` 下。未修改 `parser.go`、前三批实现与测试、共享 Host、生产导出路由、身份账本、旧计划或历史证据；未启动代理或 worker。六产品目录的开工/收尾成员、bytes 和 SHA-256 对照均为 **568 件，恰两件变化**。

## 两文件前后像

| 文件 / 阶段 | bytes | SHA-256 |
|---|---:|---|
| `native/formats/markdown/export.go`，S430 后像 / S431 前像 | 42190 | `2af911bd02985a94d694c05a1acfd71b74553cf0464e6eaf82d9d57871122b0e` |
| 同件，S431 后像 | 42788 | `4be0bce2147c525685e0bfc11a347e7347eda07238a7cd999d8f5244c946ba94` |
| `native/formats/markdown/export_bytes_test.go`，S430 后像 / S431 前像 | 42301 | `9da7384ad870dacfde123817dd857d3fa06d5ddc4abcdc17238352defacb73ed` |
| 同件，S431 后像 | 46008 | `479a38345ada26236f917b0c24daae48b9dd6f5899aa294ebfd1c002ea4506b5` |

逐字节前像副本见 [export.go](s431-evidence/before/native/formats/markdown/export.go) 和 [export_bytes_test.go](s431-evidence/before/native/formats/markdown/export_bytes_test.go)；后像副本见 [export.go](s431-evidence/after/native/formats/markdown/export.go) 和 [export_bytes_test.go](s431-evidence/after/native/formats/markdown/export_bytes_test.go)。全部十二件开工与收尾指纹见 [before-manifest.json](s431-evidence/before-manifest.json) / [after-manifest.json](s431-evidence/after-manifest.json)。

## F1 修正与边界论证

根因接受 X141g 判断：普通段落的 `Block.Range.End` 来自 `lineContentEnd`，不含最后行尾，不能直接用作完整源码回落终点。原输入 `![图](字%20.png)\r\n` 为 20 B，parser 范围仍为 `[0,18)`；原实现漏掉末尾 2 B，是实现缺陷。

修正在 [export.go:977](../native/formats/markdown/export.go#L977) 的 `HTMLSnapshot.renderFallback` 内：保留原 `block.Range`，只为输出切片计算局部 `end`。仅当块为段落、范围非空且末字节不是 CR/LF，检查紧随原终点的字节：LF 补 1 B，CRLF 补 2 B，单 CR 补 1 B，与现有 `splitLines` 的行尾识别一致；EOF 无字节时补 0 B。修正后的原输入输出源码跨度为 `[0,20)`，同一 renderer 的 Count 和填充都包含原本遗漏的 2 B。

扩展只读取紧邻终点的一个原始行尾，最多两字节，没有向后扫描、跳过空白或查找下个块。因此相邻块的首字节不会被吞入；空行的第二组换行、空白行的空格/Tab 也不会被带入。多行段落的中间原文原本已在范围内，只补最后行尾。文档末尾无行尾时不补造字符。

标题、列表、引用、围栏等其它块保持原范围；已含行尾的 raw-table 段落也不再次扩展，避免重复行尾和吸入空行。回落资源匹配、warning range、block identity 和 parser 范围都仍使用原 `block.Range`，不会把资源身份或诊断范围扩成输出跨度。没有改 AST 或 source。扩展不分配额外源码副本，仍由原 `escaped` 执行逐字转义，并由已有计数/精确分配流程统一计入输出预算。

源码静态核对确认：`export.go` 只有 `renderFallback` 函数文本改变，其余函数逐字保留，包括三个旧导出入口及共享 renderer。旧入口的 sink 不携带 resources，不进入该回落分支，旧导出语义保持原样。本报告替代 S430 关于“完整块源码/保留 CRLF”尚未兑现的表述，不修改 S430 历史报告。

## O32 原预期与边界补充

O32 原有三处完整 CRLF 字面预期逐字保留：图片回落（两类允许错误共用的预期）、script/引号混合段落、多块混合文档图片段落。静态证据将新增边界代码整段移除后，与 S430 的**整份测试文件逐字节相等**，证明原断言及其它身份未改。

新增边界在 [export_bytes_test.go:569](../native/formats/markdown/export_bytes_test.go#L569) 的既有 O32 函数内，以普通数据循环表达；没有新增顶层 Test 或 `t.Run`。各行都有独立完整 HTML body 字面预期，并沿用原 helper 核对 Count、完整 HTML、len/cap、digest 和 source identity；同时钉住原 parser 首块范围、块数、原/新 warning。下面是字面预期和静态论证，**不是 Go 运行结果**。

| 场景 | 原首块范围 | 回落源码跨度 | 边界要求 |
|---|---|---|---|
| 既有 CRLF 图片原输入 | `[0,18)` | `[0,20)` | 完整保留 CRLF |
| LF 文档末尾 | `[0,18)` | `[0,19)` | 保留单 LF |
| 文档末尾无行尾 | `[0,18)` | `[0,18)` | 不补造行尾 |
| CRLF 后紧邻标题块 | `[0,18)` | `[0,20)` | 后续标题独立输出 |
| LF 后紧邻标题块 | `[0,18)` | `[0,19)` | 后续标题独立输出 |
| CRLF 后文档末尾空行 | `[0,18)` | `[0,20)` | 不吞第二组 CRLF |
| CRLF 两空行后下一段 | `[0,18)` | `[0,20)` | 不吞空行，尾段独立输出 |
| LF 两空行后下一段 | `[0,18)` | `[0,19)` | 同上，LF-only |
| CRLF 空格/Tab 空白行后下一段 | `[0,18)` | `[0,20)` | 不吞空白字符或行尾 |
| 多行 CRLF 段落后空行/分隔线 | `[0,28)` | `[0,30)` | 保留中间原文和最后 CRLF，分隔线独立输出 |
| 已含 CRLF 的标题回落后空行/分隔线 | `[0,22)` | `[0,22)` | 不重复扩展或吞空行 |
| 单 CR 文档末尾 | `[0,18)` | `[0,19)` | 与现有 parser 一致 |

十一条新增字面样例的 bytes / 范围见 [boundary-literals.json](s431-evidence/boundary-literals.json)。O27–O33 顶层函数的顺序和名字与计划一致，仍为七个；O27–O31、O33 及所有测试 helper 的函数文本均逐字保留。

## 前三批十件保护后像

以下十件开工、收尾均与 S430 / X141g 保护后像相同；完整指纹同时保存在前后清单中。

| 文件 | bytes | SHA-256 |
|---|---:|---|
| `native/ui/editor/contract.go` | 13981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |
| `native/modules/markdownview/image_reference.go` | 6112 | `9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33` |
| `native/modules/markdownview/image_reference_test.go` | 42132 | `5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b` |
| `native/app/assets.go` | 56152 | `dda619351ab73c832e38db978004d3e319677a7a98b89fde6a9bcfc0a8a0648c` |
| `native/app/reference.go` | 11656 | `369c3cbf8fbeeb66b260ab07e83705908f367e853fd3310622e20662a345c519` |
| `native/app/markdown_image_reference_app_test.go` | 106256 | `bd3094c0cbd0307413590aa46c48f89adb08e01210054c7dc90dccab59e7655e` |
| `native/modules/markdownview/source_mutation_readiness.go` | 596 | `e58126e75211e9f78dbaff14c25cd6ae26009a8641fd825125014e164d61e586` |
| `native/modules/markdownview/image_reference_controlled.go` | 444 | `42fa855cc7a7737d38ed01d73f41aaa58c366fca16fa55065fff7ad7ff3fbaa5` |

## 完整 diff、检查和未运行声明

- **本轮完整双文件 diff**：[full.diff](s431-evidence/full.diff)，5464 B，SHA-256 `746a9b304912338c8206fd0ddd10565b245fc620d56cb6967ba25a2bc20c9f2f`。基点为上述 S430 两件后像，恰两个 hunk。
- **批次④累计完整 diff**：[batch-04-full.diff](s431-evidence/batch-04-full.diff)，68750 B，SHA-256 `e80cd8a76e53fc9e99db8315ce01ad99c86781a541c03d6988ce40902dbbed27`。基点为 S430 保存的批次④原始前像，包含 S430 实现及本轮修正，便于 X141h 整体回读。
- [verify-static.py](s431-evidence/verify-static.py) / [static-checks.json](s431-evidence/static-checks.json)：42/42 非 Go 文本、字节、摘要、词法及写域检查通过。未执行产品代码；词法括号平衡不是 Go parser 或类型检查。
- [product-before.json](s431-evidence/product-before.json)：六产品目录 568 件开工清单；收尾比较仅两件变化。[controls-before.json](s431-evidence/controls-before.json) 保全 parser、原计划和 X141g 两份报告的指纹。
- [artifact-manifest.json](s431-evidence/artifact-manifest.json)：本报告、双文件前后像及证据的 bytes / SHA-256 索引（不含索引自身）。
- `git diff --check -- native/formats/markdown/export.go native/formats/markdown/export_bytes_test.go`、`git apply --reverse --check tasks/s431-evidence/full.diff`、`git apply --reverse --check tasks/s431-evidence/batch-04-full.diff` 均 exit 0、stdout/stderr 为空；后两项只检查适用性，没有应用或撤销任何改动。记录见 [execution-record.json](s431-evidence/execution-record.json)。

封包首轮链接检查把报告行内代码中的图片语法误当成文件链接，出现 `AssertionError: 字%20.png`（exit 1），已保留于执行记录。后续检查排除行内代码后，完成报告链接、双文件前后像、diff 摘要及证据索引校验；未因此修改产品或预期，详见 [packaging-check.json](s431-evidence/packaging-check.json)。这不是 Go 或产品测试失败。

**未运行 Go、gofmt、go test、go vet、go build、产品或 worker；未注册任何身份。O27、O28、O29、O30、O31、O32、O33 全部保持 NOT_REGISTERED / NOT_RUN。** 本轮静态检查通过不表示 Go 编译、测试、产品行为或独立复审通过；X141g 的历史 FAIL 保留，等待既定 X141 的 X141h 续审结论。
