# S448 · A16 文档与来源议程研究稿 · 2026-11-30

**本轮没有创建 `tasks/s448-a16-agenda-20261130/` 或 `s448-result.md` 文件；完整研究稿附在本回复中。** 只读检查了本地文件、Git 状态和许可证副本；未改产品源码、未运行 Go。下表是本轮对议程推进程度的判断，**不修改 S373 登记中的状态**：九项在 S373 中仍为 `OPEN_NOT_CLOSED_BY_S373`，X122 的 PASS 也只覆盖 S373 文档交付，不代表议程、许可或发行已接受。

## A16-01—09 逐项

**A16-01 — 权威入口与责任边界。** S373 要求 Root 选定实际权威入口，写明日期、范围与责任链接，并完成读回和独立复审；关闭标准见 [open-items.json:10](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:10)。S373 已交付 2026-11-29 的新入口，保留旧交接状态；X122 对该文档交付给出 PASS，但 S373 明言该入口不是 Root 接受或发行入口，见 [HANDOFF.md:1](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/HANDOFF.md:1) 与 [X122 复审结论](/home/hatch/workspace/goals/levnote/hidden_files/tasks/x122-result.md:1)。**结论草案：** Root 可裁定是否将 S373 入口指定为 A16 后继权威入口，并核定其引用范围。**状态：`READY_FOR_RULING`**；Root 指定及最终入口的接受仍未发生。

**A16-02 — 20 份文档的一致性。** 关闭要求是所选源码对应的文档变更符合已接受的子能力与历史边界，且链接和受影响文字完成读回；见 [open-items.json:24](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:24)。S373 已逐一登记 20 份历史文档的后继路由及不改写旧文件的边界，见 [CAPABILITY-CROSSWALK.md:59](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/CAPABILITY-CROSSWALK.md:59)；X122 复核了交付完整性。**结论草案：** Root 可先裁定采用这份路由和五维能力口径（历史接受、源码对应、当前整合、Windows、实际包），再由获授权写者对所选源码产出文档差异并复核。**状态：`READY_FOR_RULING`**；实际文档差异尚未产出或接受。

**A16-03 — 能力声明与当前整合映射。** 关闭要求将选定源码及依赖差异准确映射到确认态单元格捕获、列表、折叠、SelectionSet、语言阶段、主题/备注、Tag.Text、Scene 和 draw.io 子范围；见 [open-items.json:39](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:39)。可支撑的历史事实包括 run7 的 36 个具名 RUN/PASS 身份、Task130 的 3 个身份，以及历史能力对照的精确边界；这些不等于当前整合接受，见 [CAPABILITY-CROSSWALK.md:27](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/CAPABILITY-CROSSWALK.md:27) 和 [s373-result.md:31](/home/hatch/workspace/projects/LevNote/tasks/s373-result.md:31)。本机 `git status --short` 现仍显示多处相关源码和测试有修改或新增，例如 `native/app/search_navigation.go`、`native/app/source_language_rename.go`、`native/formats/drawio/parse.go`、`native/formats/drawio/svg.go`、`native/modules/graphview/draw.go`、`native/modules/graphview/scene_preview.go` 与 `native/ui/editor/editor.go`。**结论草案：** 历史能力可以继续按“有界子能力”表述；当前整合不得从历史 PASS 或局部同字节推导通过。**状态：`BLOCKED_EXTERNAL`**；缺 Root 选定的源码/依赖集合、各切片负责人对精确后像的接受，以及对应验证证据。

**A16-04 — 三个补丁、双 manifest 与消费者链。** 关闭要求第三补丁的 notice、README、复制、链接、required-check 和 worker-import 消费者与选定资产集同步，并独立检查缺、多、坏、重复；见 [open-items.json:54](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:54)。本机核得第三补丁 `mygo-v0.8.3-native-input.patch` 为 126,737 字节，SHA-256 `952a25eaf52b1aae8cb25e2210ff1de0f2af32cc95e2901dae5c79efcf8938cf`。当前便携包脚本登记 14 项复制资产，其中只有另外两份 MyGo 补丁；检查脚本的 required 列表也只有这两份，见 [PACKAGE-SOURCES.md:21](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/PACKAGE-SOURCES.md:21) 和 [PACKAGE-SOURCES.md:44](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/PACKAGE-SOURCES.md:44)。针对通知、补丁 README、便携脚本与检查脚本的本地搜索未找到第三补丁的对应消费记录。**结论草案：** Root 可裁定下一包的第三补丁归属及双 manifest 分发策略；裁定后须同步所有消费者并对实际候选包做独立集合检查。**状态：`READY_FOR_RULING`**（仅限策略裁定）；消费者与包闭合仍未完成。

**A16-05 — 依赖、派生数据与许可证充分性。** 关闭要求对选定 Unicode/Bidi/CLDR/PSL/Go 派生成员取得来源、版本适用条款、必要声明与审阅处置；MyGo CLDR 48.2.0 另须完成 M09-01—05，不能仅凭模块 LICENSE 推断充分；见 [open-items.json:70](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:70)。本机逐一 `cmp` 七份副本与对应原文，MyGo、purego、go-text/typesetting、x/image、x/net、x/text 和 Go 的七组均匹配。此结果证明的是**副本字节相同**。本地版本标记可定位 CLDR 32、CLDR 48.2.0、Unicode 17.0.0 与 PSL revision，但不证明外部原件或适用条款，见 [LICENSES-AND-SOURCES.md:27](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/LICENSES-AND-SOURCES.md:27) 与 [LICENSES-AND-SOURCES.md:38](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/LICENSES-AND-SOURCES.md:38)。**结论草案：** 模块许可文本副本身份可确认；派生来源许可充分性仍不能裁定。**状态：`BLOCKED_EXTERNAL`**；需取得上游原件、生成链、适用文本及逐成员审阅/Root 处置。

**A16-06 — 图标、主题令牌、样例与其他资产来源。** 关闭要求逐图标来源/作者证明、Flowix 令牌出处、fixture/example 来源，以及任何准入字体、stencil、Mermaid 或后端资产的精确成员与许可；见 [open-items.json:131](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:131)。本地登记了 18 个 SVG body、15 个 embed 展开及 29 个 fixture/example/capture，但登记和 hash 不能证明来源。`workbench_theme.go` 的 Flowix/text2future 线索、MingCute 搜索图标注释以及 Mindmap presentation 来源 README 均只能定位待核对象。按文件名/扩展名扫描未发现独立字体或 stencil 文件；这不证明系统字体或未来包无须核查。**结论草案：** 现有材料只支持资产盘点，不支持“全部原创”或充分归属结论。**状态：`BLOCKED_EXTERNAL`**；需作者或上游来源证明、相应许可文本及最终入包范围。

**A16-07 — CI 配置与激活决定。** 关闭要求审查配置、action/runner 信任、供应、凭据、保留/清理、精确范围及明确激活决定；实际运行另行取证，见 [open-items.json:145](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:145)。既有静审记录指出：GitHub `.disabled` 文件是旧前端/Rust 工作流；CNB 本地仍有 legacy 事件定义，但远端配置未知；Windows 原生草案含 `if: false` 和待配置 runner label，尚不能激活或宣称已通过，见 [NATIVE-CI-STATIC-REVIEW.md:3](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/agenda-prep-20261126/a16-static-audit-r1-20261126-02/NATIVE-CI-STATIC-REVIEW.md:3) 与 [NATIVE-CI-STATIC-REVIEW.md:17](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/agenda-prep-20261126/a16-static-audit-r1-20261126-02/NATIVE-CI-STATIC-REVIEW.md:17)。**结论草案：** Root 可就 legacy 去留、事件/runner/凭据边界及是否保持未激活作出明确政策裁定；启用、独立复核与真实运行必须另走后续门。**状态：`READY_FOR_RULING`**（仅限政策裁定）。

**A16-08 — 工具、环境与真实平台链。** 关闭要求一份获接受的工具/入口/env/33-member 合同、稳定与可变输入分类、干净检出，以及同源真实平台链、早期失败收据和身份/捕获 oracle；见 [open-items.json:162](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:162)。既有静审列出 Linux Node/env 分发、Windows vet 工具路径/guard、遥测、六根约束和 CI 早退证据等缺口。工具文件或历史运行材料本身不能证明工具资格或当前源码链。本轮没有运行 Go 或平台验证。**结论草案：** 不得把历史 Go 结果或工具存在性称作当前环境接受。**状态：`BLOCKED_EXTERNAL`**；需 A14 对具体合同资格裁定，及干净检出上的实际同源运行收据。

**A16-09 — 最终源码归档与发行包。** 关闭要求选定实际源码和归档成员、最终包版本/成员 hash、release manifest（排除自身）、源码至构建/签名映射、更新后的来源声明及相关门证据；见 [open-items.json:178](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/open-items.json:178)。S373 实读了七个历史 ZIP、182 个成员并核对各自 manifest；同时明确新包 `NOT_SELECTED`，历史 ZIP 不能代替新包，见 [PACKAGE-SOURCES.md:5](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/PACKAGE-SOURCES.md:5) 与 [PACKAGE-SOURCES.md:58](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/PACKAGE-SOURCES.md:58)。根交接也限定 `.29` 为历史正式接受包、Flowix `.6` 为历史体验包，见 [HANDOFF.md:36](/home/hatch/workspace/projects/LevNote/HANDOFF.md:36)。**结论草案：** 仅能继承各历史包自身的接受范围；不对当前源码或新包作接受。**状态：`BLOCKED_EXTERNAL`**；需 Root 选源和归档，随后生成实际包并取得成员、hash、构建链及独立核验收据。

## 状态汇总

| 议程 | 本轮建议状态 | 依据 |
|---|---|---|
| A16-01 | `READY_FOR_RULING` | 已有日期入口、文档链接与 X122 文档复审；待 Root 指定权威性及范围 |
| A16-02 | `READY_FOR_RULING` | 20 文档路由和能力口径已备；待 Root 裁定后形成并复核实际文档差异 |
| A16-03 | `BLOCKED_EXTERNAL` | 当前源码继续漂移，缺所选源码与切片负责人的精确接受后像 |
| A16-04 | `READY_FOR_RULING` | 第三补丁及消费者缺口已定位；待 Root 裁定归属和 manifest 策略 |
| A16-05 | `BLOCKED_EXTERNAL` | 缺派生数据原件、生成链、适用许可及审阅处置 |
| A16-06 | `BLOCKED_EXTERNAL` | 缺图标、主题和样例来源证明及最终资产范围 |
| A16-07 | `READY_FOR_RULING` | 静审和 15 项发现可供 Root 作政策裁定；激活与真实运行另行开放 |
| A16-08 | `BLOCKED_EXTERNAL` | 缺 A14 工具资格、精确环境合同和真实干净检出运行 |
| A16-09 | `BLOCKED_EXTERNAL` | 最终源码归档、新包及构建/签名映射均未选定或观察 |

## 许可证充分性总评草案

**总体仍为 `NOT_DETERMINED`；本轮没有法律充分性或侵权结论。** 可由本地证据支持的是身份和声明事实：六个模块及 Go 对应的七份许可证副本都与本地原文逐字节匹配；`go.mod`/vendor 清单与文件头提供模块版本和派生版本线索。项目第三方声明也说明项目 MIT 不替代第三方条件，见 [THIRD_PARTY_NOTICES.md:5](/home/hatch/workspace/projects/LevNote/native/THIRD_PARTY_NOTICES.md:5)。

这些事实不等于所有组件的许可处理已充分。L-D01—09 仍有逐项未决来源，S373 新增的 MingCute（L-D10）和 typesetting-utils 生成线索（L-D11）也仍开放；尤其 MyGo CLDR 48.2.0 的 M09-01—05 均未收齐。现有便携复制合同虽包含七份许可证文本，却只列两份 MyGo 补丁，且并非新包实测成员表，见 [PACKAGE-SOURCES.md:31](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/PACKAGE-SOURCES.md:31)。在最终源码、实际编译/链接成员和实际包材料选定之前，不能对整套分发物作“许可充分”结论。各来源的精确缺口见 [LICENSES-AND-SOURCES.md:50](/home/hatch/workspace/projects/LevNote/tasks/s373-a16-20261129/LICENSES-AND-SOURCES.md:50)。

本轮文件未落盘；产品源码未改，Go 未运行。