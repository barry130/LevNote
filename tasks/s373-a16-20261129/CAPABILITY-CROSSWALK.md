# A16 能力声明逐项对照 · S373

**范围：新入口采用的声明；历史 README/HANDOFF/STATUS 均不改。** 对照承接 -02 的 20 文档和 rev2 十一项，吸收 -02 已核实的历史接受；不沿用 rev2 中已被后继证据纠正的“App 克隆/批删未实际执行”等过期断言。[原历史接受对照](../../.localtools/bodhi-continuation/a7-candidate/agenda-prep-20261126/a16-static-audit-r1-20261126-02/HISTORICAL-ACCEPTANCE.md)；[25 文件与完整测试身份](source-register.json)。

声明分五栏：历史精确范围、参考源码、工作区观察、当前整合接受、Windows/实际包。源码存在或局部同字节，不代替依赖改变后的整合接受。历史失败不被覆盖；历史 PASS 也不移植到新字节。

## rev2 十一项的后继文案

| 项 | 原定位/问题 | 本入口采用的声明 | 可核依据 | 仍缺及适用范围 |
|---|---|---|---|---|
| C01 | README 当前摘要 | 原生 Go/MyGo 为当前任务主线；R35 第一波先实现。第一批有界 Linux 接受、`.29` 原正式接受、Flowix `.6` 体验接受各按原对象保留。 | R35；closure5；两份包接受记录；下列包索引 | 当前工作区整合、A7、A17/L5、Windows 与新包分别欠验。 |
| C02 | 会话恢复/格式草稿 | 确认态 Markdown 表格单元格草稿有历史有界捕获接受；恢复为无可写原路径的 `.txt` 副本。 | `app/draft_recovery.go`；`markdownview/draft_recovery.go` 与其测试；run7 6 个 `TestTableCellSessionDraftCapture*` | 不含所有格式、未确认 IME、图片字节；当前调度/owner 和真实重启另验。 |
| C03 | 四类文档概括 | 文本、Markdown、Mindmap、draw.io 的子能力各按源码/接受/实际包说明。 | 原历史能力账、具名源码与包接受原件 | 不将一种格式整行或四类文档整体标为已验；工作区、图片、配置等未在本片重审。 |
| C04 | 折叠/语言服务/SelectionSet | Go/严格 JSON 折叠与 SelectionSet 模型有历史有界接受；本地语言服务保留 Task109/第一批各自范围。 | run7 折叠 10、SelectionSet 5 个身份；`source_language.go` 与当前自动/重命名链分开 | 23 个原 rev2 指针中 22 个同第一批；语言源是例外。不是完整多光标 UX/IME、全语言或 IDE 接受。 |
| C05 | Markdown 单元格/嵌套列表 | 确认态捕获、嵌套列表格式与原生预览/任务的历史子集接受保留。 | run7 列表 formats 6、markdownview 4 身份；捕获 6 身份 | 不保证完整 CommonMark/GFM、公式/合并/嵌套表或现版整体富编辑。 |
| C06 | Mindmap/draw.io 字段搜索 | Mindmap 主题/纯文本备注；draw.io 当前页解码纯文本节点及边标签，已有历史具名回归。源码 JSON/XML 搜索与图形字段搜索分写。 | Task130 3 身份及第一批；4 份 field_search 源/测试 | Mindmap Tag.Text 后继扩展、跨页/页名、富 HTML/图片/stencil、独立 Scene worker 不能据此宣称已支持。只读页可找/定位、拒绝替换，不等于 Scene 字段能力。 |
| C07 | draw.io 克隆/批删 | 两项 App exact-disk/history/undo/reopen 回归在 run7 各有一次 RUN/PASS；Task20 源码前置、Task130 单包和 run7 App 链分层保留。 | `TestDrawioCloneAppExactDiskUndoRedoAndReopen`、`TestDrawioMultiDeleteAppExactDiskUndoAndReopen`，原始事件行见 JSON | 不能再写“App 实际执行未证”；App/Host 或几何后像变化后的当前整合另验；不据此接受所有复杂形状/图片/stencil/分组。 |
| C08 | 正式包标题 | `.29` 是原正式接受的历史包；其字节和能力只适用该包。Flowix `.6` 是另一对象的体验包。 | 包原接受记录、ZIP 整包及每成员 hash | 新源码未进入历史 ZIP；没有本片新发行。 |
| C09 | 能力表的单列状态 | 使用历史接受、源码对应、当前整合、Windows、包五个维度。 | 本表及 [逐源登记](source-register.json) | 不以单个“候选”抹去历史接受，也不以“同字节”抬升为现版通过。 |
| C10 | 11 月 19 日 HANDOFF/旧 owner | 新入口另立于本目录，旧暂停/失败和所有权记录保持原文。仅恢复本次具名 S373 范围。 | [本次入口](HANDOFF.md)、用户任务、R35、原 HANDOFF/native AGENTS | 独立 X 尚未具名；其他片写权、CI/正式轮/生产签署未由本入口授出。 |
| C11 | 环境与 CI | Go/Node/env、双 manifest、六产品根、A14 资格与实际平台链分开列欠验。GitHub legacy `.disabled`、CNB legacy 与 Windows 准备稿分写。 | [十五项原 CI 静审](../../.localtools/bodhi-continuation/a7-candidate/agenda-prep-20261126/a16-static-audit-r1-20261126-02/NATIVE-CI-STATIC-REVIEW.md)、R35 | 不声称全 CI 已停，也不声称原生 CI 已通过；本片不激活或执行。 |

## 可追踪的历史接受与源码对应

下表来自冻结 -02 对照，核验器逐事件读取原 raw，并逐文件重新计算参考 pin。36 只是所引用历史顶层身份，不是 run7 总数；Task130 的 3 身份是另一次历史执行，不与 36 相加成新 PASS 数。

| 历史子集 | 引用顶层身份数 | 接受与证明的界限 |
|---|---:|---|
| clone_app | 1 | historical App clone disk/dirty/history/encoding/reopen test; current App integration changed；bounded Linux source layer, first-batch final product contract |
| confirmed_cell_draft | 6 | confirmed table-cell text/UTF-16 selection captured as an independent .txt draft; not unconfirmed input or all format drafts；bounded Linux source layer, first-batch final product contract |
| delete_app | 1 | historical App multi-delete disk/dirty/history/encoding/reopen test; current App integration changed；bounded Linux source layer, first-batch final product contract |
| field_search | 3 | editable Mindmap topic/plain note; current draw.io page decoded plaintext nodes/edge labels; readonly page search vs replace refusal; not Tag.Text or separate scene-worker search；bounded Linux source layer, first-batch final product contract |
| folding | 10 | Go and strict JSON view-only folding and bounded refusal/navigation cases; not other languages/full IDE；bounded Linux source layer, first-batch final product contract |
| nested_list_format | 6 | nested-list source spans, HTML structure, type runs, depth/refusal; not complete CommonMark/GFM；bounded Linux source layer, first-batch final product contract |
| nested_list_view | 4 | nested task marker/history and preview numbering/identity; not all rich editing；bounded Linux source layer, first-batch final product contract |
| selection_set | 5 | SelectionSet normalization, direction, primary, limit, ownership and history model; not full multiple-caret UX or physical IME；bounded Linux source layer, first-batch final product contract |

25 份具名源/测试中，24 份参考字节与第一批最终对象一致；原 rev2 23 份中 22 份一致，唯一变化是 `native/app/source_language.go`。两份列表测试补充了原23表。当前 B01 工作区对这25份参考有一份 `native/formats/drawio/svg.go` 差异；即使其余24份参考相同，也不代签依赖闭包。25 行完整路径、参考/第一批/工作区 bytes/hash 在 `source-register.json#/historical_capability_sources`。

接受原件：[closure5](../../.localtools/bodhi-continuation/acceptance-batch1-closure5-20261122.md)；历史原始事件：[run7 test.json](../../.localtools/bodhi-continuation/validation-2-live/run7/test.json)、[Task130 raw](../../.localtools/full-delivery-20261121/task130-graphview-postcore/run-01/stdout.raw)。这些原件及其来源登记均已 pin；没有运行新 Go 测试。

## B01 工作区与历史参考的六个具名差异

以下为 `2026-11-29T05:27:55.771493+00:00` 的观察，不冻结其他切片，也不替它们签来源/测试/接受。1422 个参考成员之外的新增文件不在这个比较集合；下一次最终选择必须重扫实际新增集合。

| 路径 | 参考 bytes / SHA-256 | B01 工作区 bytes / SHA-256 |
|---|---|---|
| native/app/search_navigation.go | 9963 / `65fda195e3f532183c1bf980c29eac9e5e6fe30bb63ad7148b84797341b373fa` | 13649 / `7e657f2fb4910bae5cbaefce9bdfd8b90c0e6b8625105611300006fc2dbbe611` |
| native/app/source_language_rename.go | 28099 / `f6b83d664db3dc1d3057bbb2e0164ee1378a9835c1eab5a9c2a7adc24b3b23f4` | 28651 / `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` |
| native/formats/drawio/parse.go | 38435 / `dadda92d1d11ebb6264cf33f9400e5306c957c778f231af84aaf115b6f1669b0` | 43457 / `d1f4a9ccdca8cbc5998374dff648f6c9aefeb19c07ebc76972710f863338c816` |
| native/formats/drawio/svg.go | 15572 / `47f3e584eef6e2ad981fae539ee6e2eca3e93ddbd16f22b7dec3d5fa086944cf` | 16106 / `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c` |
| native/modules/graphview/draw.go | 11945 / `79fac34c621f309b755368bed700c432229c061f506babf0bd0dfbaae3cee0ee` | 12345 / `d2971d6ba4c4805a5f7e68f764737b7317a62ad7a087add22fd3892eb632ad04` |
| native/ui/editor/editor.go | 40743 / `39fbe22feffc82ab0864999d80afc6f6b62480de1d2af890704de464f9ce46ef` | 41493 / `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb` |

## 20 份历史文档的落点

本表是新交接路由，不赋予编辑下列历史文件的写权。原见证行、旧 pin、具体发现和建议保留于 `source-register.json#/document_findings`。

| ID | 历史路径 | 新入口中的处置 | 历史文件写入 |
|---|---|---|---|
| D01 | AGENTS.md | 由新 HANDOFF 接续；保留旧日期、暂停与 owner | 无 |
| D02 | HANDOFF.md | 由新 HANDOFF 接续；保留旧日期、暂停与 owner | 无 |
| D03 | README.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D04 | CHANGELOG.md | 仅记录原发现；待工具/安全/最终范围另片具名同步 | 无 |
| D05 | DEVELOPMENT.md | 仅记录原发现；待工具/安全/最终范围另片具名同步 | 无 |
| D06 | CONTRIBUTING.md | 仅记录原发现；待工具/安全/最终范围另片具名同步 | 无 |
| D07 | ROADMAP.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D08 | SECURITY.md | 仅记录原发现；待工具/安全/最终范围另片具名同步 | 无 |
| D09 | native/AGENTS.md | 由新 HANDOFF 接续；保留旧日期、暂停与 owner | 无 |
| D10 | native/README.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D11 | native/STATUS.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D12 | native/ARCHITECTURE.md | 仅记录原发现；待工具/安全/最终范围另片具名同步 | 无 |
| D13 | native/VALIDATION.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D14 | native/THIRD_PARTY_NOTICES.md | 由许可/包来源清单列缺口；不修改原 notice/模板/组包消费者 | 无 |
| D15 | native/dependency-patches/README.md | 由许可/包来源清单列缺口；不修改原 notice/模板/组包消费者 | 无 |
| D16 | native/portable/README.md | 由许可/包来源清单列缺口；不修改原 notice/模板/组包消费者 | 无 |
| D17 | native/portable/NOTICE-PREAMBLE.md | 由许可/包来源清单列缺口；不修改原 notice/模板/组包消费者 | 无 |
| D18 | native/formats/API.md | 由 C01–C09 分层声明；待实际后像/接受后另片同步 | 无 |
| D19 | native/examples/plugins/README.md | 来源待核或冻结 oracle 只读引用，不重造素材 | 无 |
| D20 | native/formats/mindmap/testdata/presentation/README.md | 来源待核或冻结 oracle 只读引用，不重造素材 | 无 |

后继解除条件：独审读取本片；相关切片交付获审真实后像；Root 逐项确认所消费的接受；实际平台与新包另取证。不得借本表修改 A7/validation6，不能把欠验工作写成没有实现，也不能把实现完成写成已验收。
