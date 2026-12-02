**X141h 结论：PASS（只读静态复审）。X141g 唯一阻断 F1 已闭合；批次④可按静态续审闭合，A9 四批 33 身份具备进入整片独审的条件。**

当前会话的文件系统策略将 **goals 和项目 tasks 均设为只读**，因此未能落盘 `x141h-result.md`。以下为完整报告。

**1. 范围与基线：PASS。**

独立重算六产品目录 **568 件**的成员、字节数和 SHA-256：无新增、删除，变化恰为授权两文件。

| 文件 | S431 前像＝S430 后像 | 当前后像 |
|---|---|---|
| `export.go` | 42,190 B；`2af911bd02985a94d694c05a1acfd71b74553cf0464e6eaf82d9d57871122b0e` | 42,788 B；`4be0bce2147c525685e0bfc11a347e7347eda07238a7cd999d8f5244c946ba94` |
| `export_bytes_test.go` | 42,301 B；`9da7384ad870dacfde123817dd857d3fa06d5ddc4abcdc17238352defacb73ed` | 46,008 B；`479a38345ada26236f917b0c24daae48b9dd6f5899aa294ebfd1c002ea4506b5` |

前三批十件后像全部与 S430 保护清单相等；批次③五件另与 S429 后像清单核对一致。`parser.go` 保持 **18,246 B**，SHA-256 为 `9219d54bc40cc0813900b9e4e38c75cc39bd92c2cb6a6eb7d1992e0a7e7e963e`。

将[本轮完整 diff](/home/hatch/workspace/projects/LevNote/tasks/s431-evidence/full.diff)的两处 hunk 在内存中应用于保存前像，重建结果与当前两文件逐字节相等；批次④累计 diff 的十二处 hunk 亦重建一致。产品源码只有 `renderFallback` 函数改变。项目 S431 报告与 goals 的 `s431-result-full.md` 逐字节一致。

**2. F1 及回落边界：PASS。**

[实现:977](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:977)保留原 `block.Range`，仅计算输出切片的局部 `end`：普通段落末字节不是 CR/LF 时，补入紧邻终点的一组 LF、CRLF 或单 CR；没有后续扫描。每次读取后续字节前均检查 `end < len(raw)`。

X141g 反例逐字节核对：

```text
输入：![图](字%20.png)\r\n
字节：21 5b e5 9b be 5d 28 e5 ad 97 25 32 30 2e 70 6e 67 29 0d 0a
长度：20 B
parser 范围：[0,18)
现输出跨度：[0,20)
```

现 `<pre>` 内容完整包含末尾 `0d 0a`。按固定前后缀和原字面预期核算，`missing-resource` 完整 HTML 从旧实现 **191 B** 修正为预期 **193 B**；`unsupported-feature` 从 **194 B** 修正为 **196 B**，原来的 2 B 差额消失。

[Count:1097](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:1097)与 Export 填充共用同一 renderer 和该切片，均计入补回的行尾。[转义:105](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export.go:105)不改变 CR/LF。

script 混合段落为 **44 B**，输出终点由 42 补至 44，转义后完整 body 与原预期相等；多块样例图片段落只取 `[0,20)`，其后的空行与链接块保留在切片之外。资源匹配、warning range 和块身份仍使用原范围。

**3. 原断言、边界用例与身份：PASS。**

O32 三处 CRLF 字面预期逐字未改：[图片回落:546](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:546)、[script:560](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:560)、[多块文档:564](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:564)。

独立移除新增的 **3,707 B** 边界代码后，整份测试文件与 S430 后像逐字节相等。因此 O27–O31、O33、O32 原有断言及全部 helper 均未削弱。

[新增十一例:572](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:572)全部位于既有 O32 内。静态逐字节核对结果：

| 用例 | parser 原终点 → 回落终点 | 边界核验 |
|---|---:|---|
| LF 文档末尾 | 18 → 19 | 保留 LF |
| 文档末尾无行尾 | 18 → 18 | 无越界、不补字符 |
| CRLF 紧邻标题 | 18 → 20 | 标题独立输出 |
| LF 紧邻标题 | 18 → 19 | 标题独立输出 |
| CRLF 后末尾空行 | 18 → 20 | 不吞额外 CRLF |
| CRLF 两空行后下一段 | 18 → 20 | 不吞空行或尾段 |
| LF 两空行后下一段 | 18 → 19 | 同上 |
| CRLF 后空格/Tab 空白行 | 18 → 20 | 不吞空白行 |
| 多行 CRLF 段落 | 28 → 30 | 保留段内原文及最终行尾 |
| 已含 CRLF 的标题回落 | 22 → 22 | 不重复补行尾 |
| 单 CR 文档末尾 | 18 → 19 | 与 parser 行尾识别一致 |

十一例完整 body 字面预期均与静态推导相等；循环调用[真实导出断言 helper:233](/home/hatch/workspace/projects/LevNote/native/formats/markdown/export_bytes_test.go:233)，检查 Count、完整 HTML、len/cap、摘要及 source identity，并另检查原范围、块数和两类 warning。

批次④新增顶层身份仍为 **七个**，A9 段无新增 `t.Run` 或 Skip。独立枚举四批为 **4＋6＋16＋7＝33**，每个计划身份均有唯一顶层定义。

**4. 状态属实：PASS。**

[计划账本](/home/hatch/workspace/projects/LevNote/tasks/s381-a9-refresh-20261129/batches.json:1138)中 O27–O33 仍全部为 `registered=false / actual_terminal=NOT_RUN`，账本指纹未变。[S431 执行记录](/home/hatch/workspace/projects/LevNote/tasks/s431-evidence/execution-record.json:32)、报告和运行日志与未运行 Go 的声明一致。

本次仅执行读取、摘要比较和内存中的文本／字节核算；未运行 Go、gofmt、test、vet、build、产品或 worker，未修改任何文件。

**5. 放行判断：PASS。**

F1 已闭合，未发现本次修复引入的新阻断。批次④达到静态续审闭合条件；前三批后像保持不变，**A9 整片可进入整片独审**。本结论不改变任何身份的 NOT_REGISTERED / NOT_RUN 状态，也不代表整片验收或运行测试通过。X141g 历史 FAIL 原件保持不变。