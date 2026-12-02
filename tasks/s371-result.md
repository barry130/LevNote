八件资源核心文件已齐全（8/8）；静态检查确认 14 key、17 处 planned-unwired 用途、12 顶层＋71 直接子例的 83 个拟运行身份，八件编码/成员/后像检查及 13 个保护输入前后比对通过。Go test、vet、build、gofmt 和实际 AST 检查器均未运行，不能报 83 PASS 或编译通过；仍缺独立源码复审、实际输入/身份及环境冻结、唯一 Go 槽下的分阶段验证与 Root 接受。App/UI 接线、英文 UI、Tab 修复、AT/DPI/B6 及 A7/A17/L5 均不在本片完成声明内。

# S371 · A15-S1 资源核心实施交付

实现者：星驰。日期：2026-11-29 UTC。状态：IMPLEMENTED / STATIC_CHECKED / X_REVIEW_PENDING / PRODUCT_TEST_NOT_RUN / NOT_ACCEPTED。

报告位于项目工作区 `tasks/s371-result.md`。用户指定的 goals 任务目录实际为 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/`，不在本会话可写根（项目工作区与 `/tmp`）内；本报告未复制进该只读输出域，需由有该目录写权的接收方原字节归档。未为报告路径另开权限流程。

## 1. 实读依据与写域

指定短路径的实际材料均位于 `.localtools/bodhi-continuation/`。最初在根级 `a7-candidate/` 未找到，随后只读查找定位到原件；没有补造、复制改写或覆盖裁定。已读 HANDOFF.md、native/AGENTS.md、R35 槽位 4、R2-18、A15PRE 完整 §3/§4、S244 -02 及 COPY-REVIEW、S251 -03、X87 的 `a15-rereview-result.md`。X87 结论是准备包修订层 PASS，不是产品 PASS。

| 实读文件 | bytes | SHA-256 |
|---|---:|---|
| `.localtools/bodhi-continuation/a7-candidate/root-ruling-r35-20261129.md` | 6973 | `c7b0a68bc5eee8fa1866b197316fe26d6a92226bc79c75a369c7a4670d67254f` |
| `.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md` | 43885 | `16a5bf398cc4341818668b6a90509fc0b40e593c24cea4de42bebb6fdc9dfc51` |
| `.localtools/bodhi-continuation/a15-precond-draft-20261126.md`（A15PRE） | 33934 | `5e2749db815a440128c158624a20f81455edc70ba7b9c77e7172524f2fc79a0b` |
| `.localtools/bodhi-continuation/a15-contract-draft-20261126.md` | 26439 | `7e029078086f49bb25c04db171865f7c6fca6cde122473874643d39a6105df4b` |
| `a15-preparation-r1-20261126-02/README.md`（agenda-prep 下） | 7289 | `a59edc0d6396a5f93f99bcca270556a17a313eaf29c4dd44538014dd6c07cd1e` |
| `a15-preparation-r1-20261126-03/README.md`（同上） | 6514 | `bea1e95450dc54042ec7b4100ae1b18bf6a54b109f8b71ec99d5cc070b15b8a9` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/a15-rereview-result.md` | 3843 | `ede06dfbc45733c313632a2cc478da0f9b7fa6b630f891225747103ff8d7674f` |
| `native/AGENTS.md` | 44025 | `c4da04a4c0b035d7d9a378252e1dabcb853c2e3930314e4599a6584787627dac` |

开工前以 lstat/lexists 语义核查八目标全部缺席，前像均为 `exists=false, bytes=null, sha256=null`，不是空文件摘要。native/、native/core/ 为真实目录，i18n/ 尚不存在。逐文件创建、回读、修改；没有脚本批量改源码，也没有写候选树或从冻结树硬链接实施文件。八件后像的 st_nlink 均为 1。

产品写入限 R2-18 的八件。未改 App、Editor、A7 候选、validation6、go.mod、vendor、worker、协议或旧证据；未签生产件，未启动正式轮，未提交/推送。诊断性 JSON 和静态身份展开暂存 `/tmp/s371-before.json`、`/tmp/s371-identities.json`，不当作冻结或接受证据。

## 2. 八件后像登记

以下路径均相对项目工作区。八件全部 UTF-8、无 BOM、仅 LF、末尾 LF；没有既有目标字节被转码或规范化。以下为停写后的实际长度与 SHA-256。

| 文件 | bytes | SHA-256 | 内容 |
|---|---:|---|---|
| `native/core/i18n/message.go` | 5429 | `9f877f0452e7926b9e3cb4c267456f68926879a7b03a1a4e2479b31d60df8671` | Key/Locale/Arg/Message/Issue/Resolution、14 具名 key、结构校验及快照 |
| `native/core/i18n/catalog.go` | 8183 | `588e4002c341f0e5ffbbe50e6f5888777212c38fc31c396d3ebf38561f97b568` | locale、schema、模板/转义、预计算结果预算、fallback、私有原始条目检查器 |
| `native/core/i18n/resources_zh_cn.go` | 1523 | `134e554ee4345487813fd37dd0c729a56962a6262bfc8d6e4ea3514d38800866` | 权威 schema 与 14 条逐字中文资源 |
| `native/core/i18n/resources_en.go` | 970 | `d550189d32810bd92567ab28994d2c15a9ea7def2a0684f501f1c7617f816f9f` | 14 条逐字英文资源 |
| `native/core/i18n/message_test.go` | 12896 | `5c0714a1d90a1281c3eb7a986e126bdccd07f0a937b053f5b867b0c071221dd0` | 快照、locale、插值、拒绝优先级、预算、无环境状态 |
| `native/core/i18n/catalog_test.go` | 6100 | `57f9292b4c2999c9861295d8676f90f8f13a26d5f463922fc013c70ceb811dee` | 28 个独立逐字 oracle、回退、五类坏资源负控 |
| `native/core/i18n/inventory_test.go` | 13937 | `96a7da9871c80c46d09ddefba9afadf33a172396090f877456497a2512b88d43` | 真实读源 AST、ServiceOperation 集合、用途/分类检查及六类内存负控 |
| `native/core/i18n/testdata/a15s1-strings.json` | 9125 | `00adfb5fc694679a003294a1601631fce488bd23b1dff8f52644e90c7281dc6f` | schema=1、两函数、14 key/17 用途、原表达式/语义锚点与后续门 |

公开入口为 TextArg、IntArg、NewMessage、Resolve；不提供 string-only Resolve，不暴露可变参数容器。默认 zh-CN，仅允许合同列出的七个非空 alias。构造期与 schema 校验、资源选择及结果预算分别执行，参数原值不二次解释；无完整文本时返回固定诊断标记。生产仅依赖标准库，无全局可变语言、IO、环境、时钟、App/MyGo/Editor 依赖。私有 catalog 返回新 slice，不让测试修改全局资源。

清单内 17 用途全部 planned-unwired。正文/可访问 Label 分开；4 个 raw-param 表达式与 14 个 technical-id/sentinel/回退表达式另列，原始候选、计数来源及技术身份不翻译。这里覆盖的只是两个函数，不是全应用资源覆盖率。

## 3. 真实读依赖及保护输入

开工前从当前工作树逐件读取并钉住下表，停写时再次读回；13/13 bytes/hash 与本轮前像一致。全部普通文件、nlink=1、UTF-8 无 BOM、LF。S368 的两文件采用本轮实际前像，不将旧候选 pin 当成当前前像：rename 已为 28651 bytes，Editor 为 41493 bytes。三份 AST 输入仍与 A15PRE 的 pin 完全相同。

| 文件 | bytes | 本轮前像＝停写回读 SHA-256 |
|---|---:|---|
| `native/app/source_language.go` | 53290 | `b09cc0411c3d6405ca2cf1fc544a915036ca8cd4a61d3c11e93bb22d8b6c520b` |
| `native/app/source_language_ui.go` | 25818 | `187bec60c12ca903bff5ba1f94c7d0504c21d50209ba83a0aa5c7d62e3e344a1` |
| `native/app/source_language_completion.go` | 18538 | `3ec2624a688e4bf2dda12961fef154f628f434fc11d59ebba5183202157dc021` |
| `native/app/source_language_rename.go` | 28651 | `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` |
| `native/app/source_language_worker.go` | 3144 | `493f756baba77779561fc1e9cd7fad11f9cb2acfa618d5fc6dbc7bde5a751735` |
| `native/app/view.go` | 34028 | `6e491e16c8ea756a4f44dfe30faaf9be1e59f03c7f275a84c82af7250dfe07ab` |
| `native/app/reference.go` | 11307 | `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5` |
| `native/ui/editor/language.go` | 16611 | `09b0ebc0b501049380ed2dc425a743b24f37a30e87b464b27b9c25101449afc2` |
| `native/formats/code/service.go` | 9931 | `91074fc94049dc06658c816ea5238d1ec9ef53d16b59bff14f9798e585960054` |
| `native/app/source_language_completion_controls_test.go` | 34000 | `0506524dc5339c6cf2992123ab9100ebd3eb234a9e5e5066314dce0c5957a960` |
| `native/app/source_language_rename_controls_test.go` | 39840 | `08e2b40110c9236ddd225b01baef77900bcfef13cae27dc41ee09b18e20f8ab2` |
| `native/go.mod` | 309 | `376860538beff9e47dafbc110afd5e2c92513c206dfc6947a3061e0a0b0308c3` |
| `native/ui/editor/editor.go` | 41493 | `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb` |

这只证明所列文件在本轮观察窗口中保持前像，不声明整个移动工作树或 A7 全树已经冻结。未取得并发写者的停写回执，后续正式读源验证仍需另冻实际输入。

## 4. 验证逐项与执行槽

| 项 | 实际结果 |
|---|---|
| 八路径开工前不存在；父目录非链接 | 静态 PASS，8/8 缺席后创建 |
| 资源 JSON 可解码、14 key、17 uses、用途及分类 anchor 唯一 | 静态 PASS；4 raw-param、14 technical-id |
| 八文件 UTF-8/BOM/EOL/普通文件/硬链接数 | 静态 PASS；8/8 UTF-8、无 BOM、LF、nlink=1 |
| 13 个保护文件前后 bytes/hash | 静态 PASS，13/13 一致 |
| 测试顶层声明及固定 case 表展开 | 静态核对 12＋71＝83；不是 Go AST 独审或运行身份审计 |
| 七个 Go 文件引号/注释剥离后的括号配对扫描 | 静态 PASS；不是 Go parser、类型检查或编译 |
| `bash .localtools/native-go.sh version` | stdout `go version go1.27.3 linux/amd64`；非产品验证 |
| Go test（83 项及包终态） | NOT_RUN；实际 RUN/PASS/SKIP/FAIL 均未形成 |
| Go vet | NOT_RUN |
| Go build | NOT_RUN |
| gofmt | NOT_RUN |
| AST 清单检查器的真实执行、六类负控 | NOT_RUN；已写测试，尚无运行结论 |
| UI/Tester/worker/B6/Windows | NOT_RUN，且不属本片出口 |

未执行 test/vet/build，因为 R35 Q1/Q4 明定停写、独审、冻结实际输入后才按 test→review→vet→review→build 串行。本实现任务没有独立审阅者或已冻结执行 stage；没有自行代签或把 A15PRE 的旧预期数量当 PASS。R35 的此顺序优先于 A15PRE 草案里旧的失败后继续收集方案。

执行槽观察：`ps -eo ...` 在本环境两次返回 `fatal library error, lookup self`，不能凭该命令认定空槽。版本查询已通过唯一 wrapper 运行，但查询前没有成功的槽确认，故不当作受控验证证据。之后改为只读 `/proc/*/{comm,cmdline}` 盘点，没有发现 go/compile/link/asm/cgo 进程，无拒读项；命中探针自身 bash 的一条因命令文本包含 native-go.sh，非 Go 作业。未观察到需等待的真实 Go 冲突，也没有在槽状态不明时启动产品验证。后继执行必须重新盘点，不沿用此观察。

唯一 wrapper pin：4723 bytes，`069c4662603cb1ae5b45a87a1bebf79c69abe98d9c89c0bde928f9e3879153b4`；env.sh：1115 bytes，`baf08a691e73a828a59ecdae6b9971f814b223ce903033307827782a9c8d09cf`。没有直接调用系统 Go 或工具链 go/gofmt。后继只消费六产品根内明确包集合；本片 affected 包为 `./core/i18n/`，不需要运行 App，也绝不使用裸 `./...`，不夹带 A8 身份。

## 5. 逐项拟运行身份（全部 NOT_RUN）

包固定 `levnote.local/native/core/i18n`。下列每个顶层及每个明确后缀均单独为 NOT_RUN，未正式注册、未接受、未修改 validation6；顶层无后缀也不是包终态。Catalog 没有 locale 中间父节点，没有额外 t.Run 层级。

| 顶层名（本项 NOT_RUN） | 直接子后缀（各项均 NOT_RUN） |
|---|---|
| TestA15S1MessageSnapshotsArgs | 无 |
| TestA15S1CatalogExactResources | 下表 28 个直接后缀 |
| TestA15S1LocaleResolution | default；zh-CN；zh-alias；en；en-US；unsupported；malformed |
| TestA15S1NamedInterpolation | counts；reordered；opaque；unicode；extreme-integers |
| TestA15S1MessageRejections | unknown-key；missing-arg；extra-arg；duplicate-arg；wrong-kind；invalid-utf8 |
| TestA15S1FallbackDisclosure | missing-selected；missing-default；bad-template；unsupported-and-missing |
| TestA15S1BudgetBoundaries | locale；key；arg-count；arg-text；result |
| TestA15S1NoAmbientState | 无 |
| TestA15S1InventoryMatchesSource | operations；completion |
| TestA15S1InventoryClassification | planned-unwired；raw-param；technical-id |
| TestA15S1InventoryDriftNegativeControls | missing-source；changed-literal；new-ui-literal；extra-enum；unclassified-label；missing-key |
| TestA15S1CatalogInvalidNegativeControls | missing；duplicate；placeholder-shape；empty；invalid-utf8 |

| Catalog 直接后缀（NOT_RUN） | Catalog 直接后缀（NOT_RUN） |
|---|---|
| zh-CN__source.operation.diagnostics | en__source.operation.diagnostics |
| zh-CN__source.operation.symbols | en__source.operation.symbols |
| zh-CN__source.operation.definition | en__source.operation.definition |
| zh-CN__source.operation.references | en__source.operation.references |
| zh-CN__source.operation.info | en__source.operation.info |
| zh-CN__source.operation.completion | en__source.operation.completion |
| zh-CN__source.operation.rename | en__source.operation.rename |
| zh-CN__source.completion.title | en__source.completion.title |
| zh-CN__source.completion.scope | en__source.completion.scope |
| zh-CN__source.completion.empty | en__source.completion.empty |
| zh-CN__source.completion.shown | en__source.completion.shown |
| zh-CN__source.completion.confirm | en__source.completion.confirm |
| zh-CN__source.completion.cancel | en__source.completion.cancel |
| zh-CN__source.completion.row_label | en__source.completion.row_label |

实际接受仍要求独审从真实源码展开上述身份并双向核对，同冻结 83 PASS、零新增 SKIP、独立包终态，以及各阶段原始证据与前后守卫。当前只是实现交付，未形成受控小链。

## 6. 停写与接手条件

八件停止修改，可交独立 X 审阅者检查真实源码/API/负控/分配顺序/AST 完整性、83 身份与 oracle。独审通过后由协调者选定本轮实际后像、冻结三份读依赖和环境、取得单 Go 槽，建立新证据域，按 R35 分阶段执行；有真实失败保留原件并停后续阶段。gofmt/编译尚未验证也应在后继明确处理，不能根据本报告预填通过。

后续消费片才处理 UI 文案、错误披露、字号名称 K02、tabs/活动项 role、Details 及返回 opener、语言选择/持久化。Tab 属 S368，A15-K12-TAB-001 不由本片关闭。英文资源存在不构成 en-US UI、平台支持或无障碍接受。生产签署、X61 正式轮、A7/A17/L5、发行和 Git 资格均未被本片改变。
