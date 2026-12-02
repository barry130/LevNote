# S430 · A9 基础片批次④实现交付

实现者：星驰，2026-11-30。预先具名复审者：**X141**。本轮已停写产品，交付两文件源码及 O27–O33 七个计划内顶层测试；**待 X141 复审，未宣称编译、测试或整片验收通过**。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 不在本会话允许写入的根目录内，因此报告存于项目 **`tasks/s430-result.md`**。没有向 goals 写入或冒称已归档；控制方可据本报告和证据清单另行归档。

## 开工核验和实际写域

已读根 `HANDOFF.md`、`native/AGENTS.md`、S381 报告、`tasks/s381-a9-refresh-20261129/batches.json` 批次④、该计划引用的原始 `oracle.json` / `policy.json`，以及 X141f 复审报告和 S429 五件后像清单。用户本轮 S430 明确授权覆盖历史暂停/准备 HOLD；没有恢复其它历史任务。

写入前独立核对：批次④两件字节及 SHA-256 与 S381 前像一致；批次①②五件保护后像、批次③ X141f 五件后像全部一致。前像保全于 `tasks/s430-evidence/before/native/formats/markdown/`，记录见 [before-manifest.json](s430-evidence/before-manifest.json)。没有前像冲突或漂移停点。

产品写域严格为以下两件。其余新增内容仅为本任务 `tasks/s430-*` 报告/证据；未改共享 Host、前三批实现/测试、身份账本、S381 旧计划、旧证据、生产导出路由或 worker。对六产品目录开工/收尾文件成员及摘要作比较，唯一变化为这两件。

| 文件 | 前 bytes | 前 SHA-256 | 后 bytes | 后 SHA-256 |
|---|---:|---|---:|---|
| `native/formats/markdown/export.go` | 14618 | `a22641f39d99de7daaf67e3b9ba4a20fe145172d56ba400a9f47b0f77b4622eb` | 42190 | `2af911bd02985a94d694c05a1acfd71b74553cf0464e6eaf82d9d57871122b0e` |
| `native/formats/markdown/export_bytes_test.go` | 10059 | `f39f5dd0a3b6053b9ed048f532b273814e7988e764aa3c47e79bcbcb36d2cfa5` | 42301 | `9da7384ad870dacfde123817dd857d3fa06d5ddc4abcdc17238352defacb73ed` |

## 实现合同

新增纯格式层 opt-in 入口 `CaptureHTMLResources`（`export.go:757`）：捕获自己的 source/AST、资源、完整警告、policy 和生产者身份；不接受调用方可变 AST。`HTMLIdentity` 同时核对 request、owner、source stamp/hash/version、block、byte/UTF16 range、syntax hash、file token/digest、provider 和 policy lease。非复用 lease 的退休由调用方生命周期所有者负责；缺席或已退休即拒绝，数据摘要不充当授权。Page scope 固定 `not-applicable`。

解析前先在同一 `ImageLedger` session 的 HTML 子预约中保留 `8*sourceBytes+1MiB` AST 模型，source clone 和实际持有的身份/警告字符串另计。HTML 子域上限 128MiB，同时服从父域更小的余额；压缩图片保留费用进入同一父账。复用 `ValidateImage` 进行 PNG/JPEG 实际 MIME、头、预算和完整解码验证，只保留原始压缩字节；RGBA 在完成验证后释放。没有文件获取或实际 Mermaid provider。

`HTMLSnapshot.Count/Export`（`export.go:1083` / `1092`）共用冻结 AST 和同一 renderer；不重新解析、获取资源或解码。输出先完整计数，再预约并分配 `len==cap` 的精确 HTML。结果状态仅 `ArtifactReady`，带长度、摘要、source digest、policy 和完整 warning JSON；不含发布动作。输出仍持有快照时，快照退休不提前释放其共享 source/AST/resources/warnings；实际输出释放后才结清。借用值不可越过其显式 Release 生命周期保留，额外副本由调用方先预约。

默认 strict。只有显式 `literal-with-warning` 且失败为 `missing-resource` / `unsupported-feature` 时，才输出完整块源码及可见警告；源码逐字转义，保留 CRLF/围栏，不截断。整块回落确保列表/段落中的 `<pre>` 结构有效。invalid-input、损坏流、取消、超时、身份/权限/安全/许可错误、任何限制和 partial 均拒绝。解析器已识别为无效的图片语法同样拒绝。无真实 Mermaid 实现时，即使提供受控“成功”字节也仍 unsupported。

警告保留原生产者字段，再追加资源和结构警告；按固定字段顺序输出紧凑 UTF-8 JSON，不做 ASCII/HTML 转义。完整数组的括号、逗号和所有字符串均计账，512 条/64KiB 任一超限即拒绝；旧解析器警告达到 256 时保守拒绝，8MiB 下层解析入口及 partial 守卫保留。计数/填充边界还复核取消控制和生命周期；捕获后取消/超时不能继续产出或兼容回落。

`HTMLResourceWork`（`export.go:1113`）仅为受控异步生命周期合同：取消/超时/退休不释放实际 running/model/result 费用；真实 stop 和最后结果释放是独立屏障；首因保留，迟到/重复交付只释放自身结果一次。此合同没有启动线程/worker、注册 renderer、绘制 Mermaid 或接入保存路由。

旧 `ExportHTML` / `ExportHTMLChecked` / `ExportHTMLBytes` 函数文本保持不变。原 renderer 仅增加 opt-in 分支及独立结构警告收集口，未 opt-in 时仍走原语义，包括图片源码、producer warning、partial 优先级；原 PNG/PDF/打印及 `ErrPNGUnsupported` 所在实现没有变化。

## O27–O33 逐身份对照

下表为源码实现对照，**不是运行结果或注册表**。每项均保持 **REFRESHED_RESERVED / NOT_REGISTERED / NOT_RUN**。未改 S381 材料中历史的 NOT_IMPLEMENTED 字段，也未以本报告替代登记。

| 身份及测试函数 | 位置 | 本轮实现和独立断言 |
|---|---|---|
| O27 `TestA9ExportResourceOptInPreservesLegacyLiteralBytes` | `export_bytes_test.go:246` | 三个旧入口逐字比对 F-EXPORT legacy HTML 和原图片警告；opt-in 固定真实 PNG 得到完整固定 data URI HTML，source 不变；JPEG 比对原始压缩数据的完整 HTML，不转 PNG。 |
| O28 `TestA9ExportTwoPassUsesOneImmutableSnapshot` | `export_bytes_test.go:272` | 捕获后更换调用方 source、资源/MIME/身份、policy 和 producer/resource warnings；独立解析的外部 AST 不进入 API；核对冻结字段、两遍完整输出、每次 Count 不改费用、Export 精确增加输出费用及释放恢复；按 source/AST/身份/PNG/警告字符串/JSON 逐项计算保留账。无字体依赖。 |
| O29 `TestA9ExportRejectsStaleAndMismatchedResourceIdentity` | `export_bytes_test.go:318` | 16 轴独立改变 stamp/hash/request/owner/block/双坐标/syntax/file token/digest/provider/policy/version，并覆盖两份身份同时换 owner、捕获后五类 lease 退休；每次拒绝且父账归零。SVG/script/其它 MIME、伪 PNG 和容器/CRC 正常但 IDAT 压缩流损坏的真实输入不能产出。 |
| O30 `TestA9ExportResourceOutputAndWarningBudgetBoundaries` | `export_bytes_test.go:383` | 完整固定 HTML L=202 B 与 L−1；固定 warning JSON L=125 B 与 L−1；512/513 条、parser warning 256、partial、8MiB−1/等值/+1、溢出；资源字节采用受控小界限验证同一加法守卫，未冒充生产 32MiB 图片实测；小父账分别卡 source/AST/JSON 与 surviving output，核对无截断/无泄漏及持有输出时父账不可提前释放。 |
| O31 `TestA9ExportStrictRefusesResourceAndMermaidFailures` | `export_bytes_test.go:479` | 缺失输入、无效图片语法和逐项 provider 故障的 strict 拒绝；保留原失败对象、cause、block/range。Mermaid 无 provider 和受控假成功两支均 unsupported；旧 partial 优先级不变；nil/已取消 context 不产出。PNG/PDF 旧路由保持由全产品前后像和直接静态核对证明，没有循环 import 模块来伪造格式层断言。 |
| O32 `TestA9ExportApprovedFallbackPreservesFullSourceAndVisibleWarning` | `export_bytes_test.go:531` | F-EXPORT Mermaid 完整固定回落 HTML 和原/新警告；两类允许回落的图片失败；script/引号/CRLF 完整转义；混合文档保留原 image-reference、新 missing-resource 和 unsafe-link 结构警告。兼容模式下禁止错误矩阵、partial、无效图片语法仍拒绝；捕获后真实 context cancel 及受控 logical deadline 均返回 nil artifact，并保持持有费用至显式释放。 |
| O33 `TestA9MermaidContractCancellationRejectsLateArtifact` | `export_bytes_test.go:602` | 受控 cancel/timeout/owner retirement 后交付两个 fake artifact，检查首因、重复投递、自身一次释放、running/holder 两屏障及 B 隔离。另在 32 B 小父账核对 A=17+12 B，取消不让 B 进入，结果释放后 running 仍挡住 B，实际 stop 后 B=16 B 可进入，A 重复交付不释放 B。未验证 Mermaid 语法/布局、F1–F7 或 PNG 行为。 |

只新增上述七个顶层 Test，顺序/包/函数名与批次④一致；没有新 `t.Run` 子身份。原有四个顶层测试及其 helper 函数文本均完整保留。

## 前三批十件保护后像

以下末次回读均与开工记录相同；批次③以前像 S429 / X141f 为准，未消费 S381 的旧未实现前像代替已闭合后像。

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

## 完整 diff、静态证据及未运行声明

完整双文件 unified diff 见 **[tasks/s430-evidence/full.diff](s430-evidence/full.diff)**：64358 B，SHA-256 `a032b7afd650d45e043ab45ab80efbb2dad565259af0cc2b7ab4c28524fc2b62`。它直接以前像副本和交付后像生成，不把其它任务既有工作树修改混进本次 diff。

- [after-manifest.json](s430-evidence/after-manifest.json)：两件后像及十件保护后像。
- [static-checks.json](s430-evidence/static-checks.json)：**35/35 非 Go 静态检查通过**，包括逐字 oracle、原函数保留、准确七身份、保护后像、词法括号/字符串及两件产品差异范围。
- [verify-static.py](s430-evidence/verify-static.py)：本任务非 Go 证据核验器；仅写本任务证据，不执行子进程/Go/产品。
- [product-before.json](s430-evidence/product-before.json)：六产品目录开工成员/摘要，用于确定本轮产品写域。
- [artifact-manifest.json](s430-evidence/artifact-manifest.json)：本报告及证据文件摘要索引（不含自身）。

`git diff --check -- native/formats/markdown/export.go native/formats/markdown/export_bytes_test.go` exit 0，输出为空。上述检查仅是文本、字节、摘要和词法核对；**不是 Go parser、类型检查、编译、产品测试、独审或验收 PASS**。

封包额外检查首轮有一次资料断言失败：diff 的真实字节数 64358 与报告采用千位逗号的 `64,358` 不能直接作字符串匹配。仅把本报告数字统一为不带逗号，产品和 diff 字节未变；原检查失败记录保留于 `s430-evidence/seal-attempt-01.json`。这不是 Go 或产品执行失败，亦未被计入前述 35 项静态检查结果。

**未运行 Go、gofmt、test、vet、build、Tester、worker、渲染器或 Windows 验收；未注册任何身份。O27–O33 全部 NOT_REGISTERED / NOT_RUN。** 没有实际二进制粘贴、生产 Mermaid 渲染、PNG/PDF/打印路由、发布/保存或 Root 签署的行为声明。后续由预先具名 X141 续审；整片独审、冻结、唯一 Go 令及分阶段执行仍按原流程另行处理。
