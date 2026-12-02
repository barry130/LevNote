**X141g 结论：FAIL（只读静态复审）。批次④尚未闭合，A9 整片暂不具备进入整片独审的条件。** 确认一项阻断：O32 的段落图片回落丢失末尾 CRLF，实现与既有独立断言不一致。

当前会话的文件系统策略同时将 goals 和项目 tasks 设为只读，**未能落盘 `x141g-result.md`**。以下为完整复审报告。未修改文件，未运行 Go、gofmt、test、vet、build 或 worker。

**1. 范围与基线：PASS。**

独立重算六产品目录全部 **568 件**文件的成员、字节数及 SHA-256，与 S430 开工清单比较，变化恰为计划内两件：

| 文件 | 前 bytes → 后 bytes | 当前后像 SHA-256 |
|---|---:|---|
| `native/formats/markdown/export.go` | 14618 → 42190 | `2af911bd02985a94d694c05a1acfd71b74553cf0464e6eaf82d9d57871122b0e` |
| `native/formats/markdown/export_bytes_test.go` | 10059 → 42301 | `9da7384ad870dacfde123817dd857d3fa06d5ddc4abcdc17238352defacb73ed` |

两件保存前像均与 `batches.json` 批次④计划的 bytes/SHA-256 一致。将完整 diff 的 **10＋2 个 hunk** 在内存中应用于前像，重建结果与当前两件文件逐字节相等。

前三批十件保护后像全部未漂移：批次①②五件与 X141f 引用的保护后像一致；批次③五件与 S429/X141f 闭合后像一致。证据见 [S429 保护表](/home/hatch/workspace/projects/LevNote/tasks/s429-result.md:84)、[S430 后像清单](/home/hatch/workspace/projects/LevNote/tasks/s430-evidence/after-manifest.json)。项目 S430 报告与 goals 中 `s430-result-full.md` 逐字节相等。

完整 diff 为 **64358 B**，SHA-256：

`a032b7afd650d45e043ab45ab80efbb2dad565259af0cc2b7ab4c28524fc2b62`

**2. O27–O33 逐身份核验如下。PASS 仅表示静态检查未见阻断，不表示测试运行通过。**

| 身份 | 结论 | 定位证据及判断 |
|---|---|---|
| O27 | **PASS** | [测试:246](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:246)逐字核对三个旧入口、固定 PNG 完整 HTML、原警告及 JPEG 原始压缩字节。固定字面量与原 oracle 一致；旧导出入口函数文本未变，未增加生产路由。 |
| O28 | **PASS** | [测试:272](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:272)修改调用方资源、身份描述、policy 和警告后，核对快照、完整输出及父账变化。[捕获:780](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:780)先预约 source/AST 模型再解析；Count/Export 共用冻结 AST，不重新获取或解码。 |
| O29 | **PASS** | [测试:318](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:318)覆盖 16 轴身份差异、捕获后五类 lease 退休，以及非法 MIME、伪 PNG、损坏压缩流。[身份比较:744](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:744)同时比较期望与结果，并与冻结源码推导的身份核对；载荷另验摘要并完整解码。 |
| O30 | **PASS** | [测试:383](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:383)使用固定 HTML/JSON 的 L、L−1，覆盖 512/513 警告、parser 256 保守拒绝、partial、8MiB 边界、算术溢出及存活输出费用。资源字节上限采用受控算术边界，报告已准确限定其证据范围。 |
| O31 | **PASS** | [测试:479](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:479)核对 strict 拒绝、原错误对象和 cause 链、block/range、Mermaid 缺席及假成功、旧 partial 优先级。[实现:866](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:866)默认拒绝资源失败，无替代格式保存路径。 |
| O32 | **FAIL** | Mermaid 固定回落、转义及禁止回落矩阵已实现，但段落图片回落丢失 CRLF；与[测试:546](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:546)、[测试:560](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:560)、[测试:564](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:564)的完整独立预期不一致。详见下一段。 |
| O33 | **PASS** | [测试:602](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:602)检查取消、超时、owner 退休后的迟到和重复交付、首因、两道释放屏障及 B 隔离；32 B 小父账还有独立数值预期。[实现:1138](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:1138)撤销资格不释放费用，stop 与结果释放分别结算。证据仅覆盖受控生命周期。 |

**阻断 F1：回落误将段落范围当作包含行尾的完整源码范围。**

[parser.go:310](/home/hatch/workspace/projects/LevNote/native/formats/markdown/parser.go:310)通过 `lineContentEnd` 取得段落终点，随后用该终点构造 `Block.Range`，因此范围不含末尾换行。[export.go:978](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:978)却直接输出：

```go
s.doc.Raw()[block.Range.Start:block.Range.End]
```

对于 O32 已有输入 `![图](字%20.png)\r\n`：

- 完整输入为 **20 B**，段落范围为 **[0,18)**。
- 实际 `<pre>` 内容为 `![图](字%20.png)`。
- 独立预期为 `![图](字%20.png)\r\n`。

因此该场景的 Count 会比预期少 **2 B**，在 [测试 helper:235](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:235)即发生不匹配。script 混合段落和多块文档中的图片段落具有同一问题。

这是静态可确定的实现缺陷，**不是已执行的测试 FAIL**。O32 的字面断言具有独立观察价值，应保留。[S430 报告:28](/home/hatch/workspace/projects/LevNote/tasks/s430-result.md:28)所述“保留 CRLF”“完整块源码”目前不成立。

**3. 与批次①合同衔接：PASS。**

[contract.go:163](/home/hatch/workspace/projects/LevNote/native/ui/editor/contract.go:163)的 policy ID 与格式层相同。新增 HTML 类型留在纯格式层，没有反向导入 editor/app，也没有替换中性 `ResourceRequest/Result/Error` 或增加第二个 source-mutation seam。

资源验证复用既有 `ValidateImage`，预算复用 `ImageLedger/ReserveChild`；取消不归还存活费用、迟到结果只释放自身、产物仅为 `ArtifactReady` 的语义与中性合同一致。未发现新增生产 provider、worker、PNG/PDF/打印接线。

**4. 身份与状态声明：PASS。**

独立枚举四批得到 **4＋6＋16＋7＝33** 个计划身份，名单与计划一致。批次④恰新增七个顶层 Test，没有新增 `t.Run`；原四个顶层测试及 helper 函数文本完整保留。

计划中 O27–O33 均为 `registered=false / actual_terminal=NOT_RUN`。S430 报告、静态证据及执行日志与未运行 Go 的声明一致。本次复审也未运行 Go。**上述静态 FAIL 不改变 NOT_REGISTERED / NOT_RUN。**

**5. 最小修复清单与放行判断。**

1. 在批次④写域内修正回落源码跨度，完整保留原段落行尾，并明确与相邻块、空行的边界；保留既有 parser 范围及旧导出语义。
2. 保留 O32 三处完整 CRLF 字面预期，不得删掉预期中的 CRLF 来适配实现；边界补充放在既有 O32 内，维持七个顶层身份。
3. 更新本次后像、完整 diff 和报告，继续保持未注册、未运行，停写后交回续审。

**批次④未闭合；A9 整片进入整片独审的条件尚未满足。** 前三批闭合后像未受影响。本轮确认的最小整改为 F1。