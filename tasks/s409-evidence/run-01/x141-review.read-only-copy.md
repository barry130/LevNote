**X141（星驰）独立复审结论：PASS，可进入批次②。** 本结论仅为批次①三件源码及 S408 修复的静态复审，不构成 A9 片级接受。

已读 S381 批次计划、S397/S408 报告、S408 `image.diff`，并直接核对 S407 原始 JSONL 第 114–121 行。三件当前后像经独立重算均匹配：

| 文件 | 字节数 | SHA-256 |
|---|---:|---|
| `native/ui/editor/contract.go` | 13,981 | `ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914` |
| `native/formats/markdown/image.go` | 31,147 | `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c` |
| `native/formats/markdown/image_test.go` | 34,735 | `eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83` |

三件均非符号链接，nlink=1。

1. **合同面：PASS。**

   [contract.go](/home/hatch/workspace/projects/LevNote/native/ui/editor/contract.go:115) 的资源合同没有依赖 `formats/markdown`、Markdown AST 或图片引用语法。请求、结果、范围、身份与诊断均为中性表示；RGBA 产物也未绑定具体文档格式。

   `SourceMutationError` 只声明一处，没有 `CheckDocumentAction` 别名或第二条 source guard。注释完整保留 UI 线程纯观察、当前 owner/mount/attachment/binding/lease 核验、原 `InputActionError` 对象、检查后再次核权、nil seam 拒绝新写，以及 readonly 检查与写方拒绝分开的要求；没有把检查当作写许可。

   中性错误类型只有 `ResourceError`，30 个稳定错误码与 policy 对应。字段覆盖 schema/policy/operation、阶段、双坐标范围、预算、发布/验证/耐久/提交/清理/通知事实，以及 detail 截断长度和摘要；`Unwrap` 保留原 cause。格式层 `ImageError` 用于后续映射，不构成第二套宿主资源错误合同。

   `ResourceRequest` 拥有字符串及完整定向 SelectionSet，保留 primary；身份包含真实 Buffer、完整 ChangeStamp、版本、选择代次和生命周期 lease。`ResourceResult.Release` 先完成一次性 claim，再调用外部释放回调，避免回调重入重复释放或卡在 `sync.Once` 内。

   已搜索当前产品源码，`BeginResource` 仅有合同声明，没有生产赋值或安装点，生产保持 nil，与基础片设计一致。新增导出面均服务于已登记资源合同；未发现多余 guard、共享 CommitReceipt 或 Markdown 专用导出接口。

2. **S408 修复正确性：PASS。**

   根因属实：[parser.go:562](/home/hatch/workspace/projects/LevNote/native/formats/markdown/parser.go:562) 的包级 `func max(a, b int) int` 遮蔽内建 `max`。`raster.Admission` 两个预算字段及 `ImageCharge.Memory` 均为 `int64`，与 S407 原始三条编译诊断完全吻合。

   [修复处](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image.go:877) 先以 `int64` 相减，再将负值钳制为零，等价于设计公式：

   ```text
   max(0, DecodePayloadBytes - CompressedBytes)
   ```

   实际 admission 字段为非负、有界预算，相减不会溢出；零常量按 `int64` 使用，没有向 `int` 收窄。Reserve 仍为 `ImageCharge{Memory: extra, Decoders: 1}`，admission、预算常量、取消检查、Reserve 失败返回、解码失败释放、几何复核和保留像素的原子 charge 转移均未改变。

   独立在内存中反向替换该唯一区块，得到 **31,129 B / `92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd`**，恰为 S397 原像，确认 diff 仅限缺陷区域。

   已读 S408 单包 build 原始收据：exit 0、wait 完成、双流各 0 B。这里只消费既有证据，没有重跑，也不据此宣称测试通过。

3. **同类隐患排查：PASS。**

   已搜索 `formats/markdown` 全部 Go 文件中的 `max/min` 引用，未发现函数值别名或遗漏的其他 `max` 调用。S408 后剩余三个 `max` 调用逐项如下：

   | 调用点 | 操作数类型及结论 |
   |---|---|
   | `parser.go:506` | `[]int` 的列位置与整数常量，均为 `int`，正确 |
   | `inline_edit.go:109` | `longest/run` 均由整数零初始化，为 `int`，正确 |
   | `outline.go:63` | 常量 2 与 `map[string]int` 值，为 `int`，正确 |

   同时检查包内 `min`：`parser.go:482`、`outline.go:26`、`export.go:344`、`inline.go:124/388/389/495/534`，均处理 `int` 长度、位置、容量或扫描预算；未发现 `int64` 误传，也没有依赖内建浮点、异型或变参语义的调用。

   `image.go` 其余转换亦已逐项检查：

   - 长度转 `int64`：属于拓宽转换；候选字符串的 `int` 加法先受 8 MiB source、4096-byte href 等上限约束。
   - PNG chunk 的 `uint32 → int64 → int`：收窄前已证明长度不超过剩余 payload；生产 payload 上限 16 MiB。
   - JPEG segment 的 `uint16 → int`：最大 65535，并在推进 offset 前检查剩余长度。
   - raster 宽高、像素长度转 `int64`：均为拓宽；几何预算乘加使用 checked `int64`。

   未发现与本次遮蔽缺陷同类的类型不一致。

4. **测试件静态质量：PASS。**

   [image_test.go](/home/hatch/workspace/projects/LevNote/native/formats/markdown/image_test.go:332) 新增身份与 S381 批次①逐名、顺序、包归属一致，恰为四个顶层身份：

   | Oracle | 身份 | 已写断言覆盖 |
   |---|---|---|
   | O01 | `TestA9ImageReferenceRoundTripExactBytesAndRanges` | 字面 30/20 长度、双坐标范围、CRLF/%20、完整 before/after、非法端点、上下文/no-op 拒绝、parser 较低限制与释放余额 |
   | O02 | `TestA9ImageReferencePathRepresentationRefusesAmbiguity` | 固定 UTC/盐/文件名/89-byte 语法、设备及歧义 stem、父目录空格、Windows 分隔符、4096/4097 边界 |
   | O03 | `TestA9ImageAdmissionFormatAndBudgetBoundaries` | 固定 PNG/JPEG 摘要、完整解码、原字节、损坏流、格式白名单、累计元数据、几何/预算/溢出、EXIF6 与取消 cause |
   | O04 | `TestA9ImageAdmissionAggregateReservations` | 六步预约账、取消不释放、父子/decoder/session 限制、原子转移、各维度边界、重复释放与遗留磁盘占用 |

   新增部分没有 `t.Run` 或 SKIP；原有 helper/测试正文与 HEAD 原件逐字节一致，仅扩展 imports 并追加新内容。

   want 来自固定输入、字面范围/路径/像素及独立容器长度/CRC 构造，没有调用新生产 planner 或预算函数反算预期。测试区分 header admission 与完整 decode、测试小额度与生产默认、纯路径表示与真实 IO 安全；没有假定本批已实现生产 provider、真实粘贴、异步生命周期或平台文件事务。未发现越界断言或对未实现行为的成功假定。宿主接线和生命周期行为仍由后续批次验证。

5. **总 verdict：PASS，可进入批次②；最小修复清单：无。**

   本次没有修改任何文件，没有运行 Go、测试、vet、gofmt 或 build。**批次① O01–O04 及测试件既有身份仍为 NOT_RUN。** A9 后续批次、完整十文件片级复审、实际后像冻结与身份登记、`test → review → vet → review → build` 及 Root 接受仍待完成。本结论全文仅经本消息交付，由 Bodhi 落盘。