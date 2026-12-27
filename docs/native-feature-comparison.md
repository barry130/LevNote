# LevNote 原生版功能对照与验收路径

2026 年 12 月 27 日更新 LevNote 原生 Windows 版 R6 的阅读和编辑体验。对照资料沿用 12 月 26 日核对的 Typora 1.14 公开帮助和下列开源项目的文档。各项目链接固定到核对时的仓库版本。其他软件的能力来自公开材料，实机回归范围为 LevNote。表中的“待补”指在当前原生应用中缺少完整操作入口。“本地边界”指产品选择只处理本地内容。本文未对其他应用做性能跑分。

## Markdown 写作

从 `Ctrl+N` 新建笔记。阅读视图中双击段落进入局部编辑，单击下方预览或按 `Ctrl+Enter` 结束。双击另一段可切换编辑目标。需要连续修改多个块、检查标记或处理未识别的语法时，按 `Ctrl+/` 打开源码。分屏让左侧源码与右侧渲染内容同时可见。快捷键以下按 Windows 表示。

| Typora 中的操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 即时排版与源码切换 | 阅读时编辑当前块，分屏按源码光标与滚动位置跟随，工具栏可关闭跟随 | 跨块连续所见即所得、跨块富文本选区待补 |
| 浮动格式栏 | 在可编辑的 Markdown 源码或分屏左侧选择单行文字。可在设置里开关选区工具栏 | 位置与可见区域相关，命令面板也能操作 |
| 段落、标题和水平线 | 支持井号标题、文字下方用等号或横线标记的两级标题、普通段落和分隔线。源码用 Ctrl+1 至 Ctrl+6 和 Ctrl+0 | 支持的标题会进入大纲、目录与章节移动 |
| 引用与提示块 | Ctrl+Shift+Q 可设引用。用 `> [!TIP]` 等创建 NOTE、TIP、IMPORTANT、WARNING、CAUTION | 多层嵌套引用按源码复核 |
| 有序、无序和任务列表 | Ctrl+Shift+7 或 8 切换列表样式。Enter 续写，空项退级，Tab 与 Shift+Tab 调整层级。点击复选框或用工作区汇总待办 | 单篇最多 4,096 项，嵌套最多 8 层 |
| 粗体、斜体、下划线、删除线 | Ctrl+B、Ctrl+I、Ctrl+U、Alt+Shift+5。重复操作可取消。段落、标题和引用草稿共用按钮 | 源码空光标 Ctrl+B 切换侧栏。用 F1 搜索“Markdown 粗体”可插入空标记 |
| 行内代码、高亮、上标、下标 | Ctrl+E、Ctrl+M、Ctrl+Shift+=、Ctrl+=。可输入 `==重点==`、`x^2^`、`H~2~O` | 上下标简写限单个无空格片段。行内格式命令拒绝跨行、歧义或受保护内容 |
| 换行、HTML 和键帽 | 支持换行标签以及无属性的 u、kbd、sup、sub 纯文本标签。HTML 输出对内容转义 | 原始 HTML、脚本、音视频和网页嵌入不作为可执行内容加载 |
| 代码围栏 | 支持反引号和波浪号围栏。阅读区提供折叠、行号与复制，复制保留原始行尾 | 代码块超过 16 KiB 或 1,024 行时停用行号。语言范围见下文 |
| 管道表格 | 双击单元格可编辑、设置列对齐、增删和移动行列。选列可稳定升降序排序。窄窗切换到逐条记录 | 上限为 8 列、256 个数据行、每格 4,096 字节、全表 32 KiB。表格中的图片和链接保留源码 |
| 表格键盘操作 | 在单元格中按 F6 进入操作区，Tab 切换，Enter 或空格执行。改列位置时对齐标记一起移动 | 表头固定。支持按内容分配列宽，手动拖动列宽待补 |
| 脚注 | `[^利息]` 与独立定义 `[^利息]: 按日计算。` 配合使用。悬停预览，点击前往，回链返回首处 | 编号按首次引用。缺失、空值、重复等会显式提示 |
| YAML 前言 | 文件开头的三条横线包围键值对。可折叠或双击编辑文档属性。平铺视图最多 24 项、正文 8 KiB、字段 1,024 字节 | 复杂值按源码呈现。属性不会执行标签或替用户修改应用配置 |
| 文内目录与大纲 | 独占一行输入 `[TOC]` 或 `[toc]`。Ctrl+Shift+L 打开可搜索、折叠的大纲。拖动同级标题手柄可移动整节及其子节 | 支持文档内定位。CSS 自动标题编号待补 |
| 本地链接和引用定义 | 可写 `[说明](说明.md)`、`[查看][说明]`、`[说明][]` 或 `[说明]`。定义如 `[说明]: 手册.md`，可置于引用前后。阅读区可查看定义，导出隐藏可正常解析的定义 | 限单行定义。重复或不可用的目标保留原文并给出提示。网络地址遵循本地边界 |
| 插入和查看图片 | 文档先保存到本地。阅读区导入或粘贴 PNG、JPEG 到文档旁的同名 .assets 目录。独立图片段落可展开、缩放及平移。支持直接路径和引用定义 | 混排段落保留图片引用。批量移图、剪裁、任意图文混排和尺寸编辑待补。上传和外链下载属于本地边界 |
| 数学表达式 | 行内使用美元符号或 `\(…\)`，独立公式使用双美元、`\[…\]` 或 math 围栏。支持分数、根号、上下标及常用希腊字母。可随 HTML 导出 SVG | 自研语法子集。MathJax 4 的扩展包、化学式、自动编号与交叉引用待补 |
| 图表 | mermaid 围栏可写 TD、TB、LR 流程图与时序图。支持回路、参与者、消息、激活、注释、自动编号和有界分组，也支持带标题和数值的饼图。可放大、平移与查看源码 | 单图 16 KiB，48 个节点或参与者，96 条连线或事件。甘特图、类图、状态图、C4、时间线、桑基图、XY 图和 ZenUML 等待补 |
| Unicode、表情和输入法 | 可直接输入中文和 emoji。格式操作按文本坐标映射，组合输入期间会阻止可能丢失输入的切换 | emoji 短码词典、系统拼写检查和用户词典待补 |
| 智能标点和配对 | 格式命令可环绕选区或在空光标处生成标记 | 可配置的引号、括号自动补对和 SmartyPants 待补 |
| 复制与粘贴 | 原生文本剪贴板、代码原文复制、PNG/JPEG 插图。插入双链时可复用选中文字为显示名 | 富文本剪贴板转 Markdown、按主题复制 HTML 和无样式富文本待补 |
| 语法兼容性 | 完整解析上限为 8 MiB、65,536 行、8,192 块。超限时可继续查看完整源码 | 自研 Markdown 子集。完整 CommonMark、GFM 一致性及严格模式切换待补 |

语法与阅读依据见 [Markdown 参考][md]、[快速上手][quick]、[严格模式][strict]、[换行][linebreak]、[表格][table]、[链接][links]、[图片][images]、[代码围栏][fences]、[文档属性][yaml]、[目录][toc]、[大纲][outline]、[自动编号][autoNumber]、[HTML][html]、[公式][math]、[图表][diagrams] 和 [1.13 更新][news13]。

编辑交互依据见 [1.14 更新][news]、[快捷键][keys]、[复制粘贴][clipboard]、[自动配对][autopair]、[智能标点][smart] 和 [拼写检查][spell]。

## 文档管理、阅读和交换

| Typora 中的操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 快速打开与文件树 | Ctrl+P 查文件名或相对路径。文件树可选择只显示 Markdown、隐藏点开头的文件和目录。右键标签能定位文件 | 筛选只影响树。自定义显示规则、固定文件夹、文件树内移动和撤销文件操作待补 |
| 标签与会话 | 拖动重排、切换和恢复标签。Ctrl+Shift+T 打开最近关闭的本地文件，最多保留 16 个路径 | 会话上限 100 个标签。跨窗口标签管理待补 |
| 单文件查找替换 | Ctrl+F 打开查找与替换，支持区分大小写、全词、正则、逐个替换与全部替换 | 正则采用 Go 语义。跨文件批量替换待补 |
| 工作区搜索 | Ctrl+Shift+F 按标题、待办、正文、标签、导图节点或图纸文字查找，包括当前未保存内容。每个工作区可固定 4 个查询，可摘录结果生成新笔记 | 索引仅驻内存。单文件正文上限 4 MiB，最多展示 500 项，刷新会重新读取磁盘 |
| 阅读与写作 | F8 专注写作，F9 源码打字机模式，状态栏查看选区、全文和预计阅读时长。正文宽度可调至 360–1600 px 或全宽，字号 12–32 px，行距 120%–240%，段距 1–32 px | 按段落实时淡化和自定义阅读速度待补 |
| 主题和字体 | 明暗界面独立于文档主题。可设全局默认和单篇排版，支持自定义纸张、正文、标题、链接配色及正文和代码字体。支持导入本地 TTF、OTF 或 TTC | 任意 CSS 主题、逐元素行距及段距、右到左排版专项支持待补 |
| 快捷操作 | F1 或 Ctrl+Shift+P 用中文、英文关键词或快捷键筛选命令。悬停图标看说明 | 自定义快捷键映射待补 |
| 恢复与版本 | 编辑静默约 900 毫秒后保存本地会话。启动时未保存的文档以副本恢复，支持旧版内嵌草稿 | 单份及总草稿上限 16 MiB。格式面板局部草稿需先写回。覆盖原件需明确保存，版本历史浏览待补 |
| HTML | Ctrl+Shift+E 打开导出，选简洁、暖纸、夜读或原始样式。前三种支持页面宽度、字号和勾选嵌图 | 同名 .assets 直属的独立 PNG/JPEG 按出现次数合计最多 32 MiB。自定义模板、页眉页脚和导出脚本待补 |
| EPUB | 在导出面板选择 EPUB，或在 F1 搜索“导出 EPUB”。按标题级别创建电子书目录，保留脚注和离线 SVG | 单篇电子书。跨文件目标只能保留显示文字。自定义封面、分章和作者元数据待补 |
| Word DOCX | 在导出面板选择 DOCX，或在 F1 搜索“导出 DOCX”。保留标题层级、段落、列表、表格及文内锚点，可嵌入同名 `.assets` 目录的独立 PNG/JPEG | 公式和图表使用源码文字，并在导出后提示。Word 导入待补 |
| PDF、图片与演示 | HTML 含打印样式。图纸与导图有独立 SVG 输出 | 一键 PDF、分页、整篇长图、演示文稿导出待补 |
| 文档互换 | 直接打开本地 Markdown 和文本。命令行可传入本地文件路径 | ODT、RTF、LaTeX、RST、Wiki 等导入导出待补 |
| 发布与连接 | HTML、EPUB、DOCX 与 SVG 可带离工作区独立阅读 | 账户、上传、遥测、在线协作和云端发布属于本地边界 |

依据见 [文件管理][files]、[搜索][search]、[专注与打字机模式][typewriter]、[字数][wordcount]、[主题][themes]、[行间距][lineheight]、[自动保存][autosave]、[草稿与版本][versions]、[导出][export] 和 [Pandoc][pandoc]。

### 编辑细节与桌面集成

| 操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 结构化删除 | 在源码编辑选区。表格编辑器可删除整行或整列，格式命令可取消选中的行内标记 | 按上下文删除句子、段落、样式范围待补 |
| 快速插入 | 阅读区底部的斜杠按钮和段落内的斜杠菜单提供块模板 | 自定义文本片段、动态日期和时间占位符待补。Typora 的 Windows 帮助也列出了第三方文本扩展工具 |
| 代码、列表和图表的样式 | 提供围栏高亮、任务状态、内置图表配色和聚焦查看。任务可按待办与已完成分别筛选 | 自选代码块色板、列表标号体系、已完成样式、图表配置文件待补 |
| 目录层级与分页 | 大纲可以折叠，文内目录按标题层级组织。网页提供打印样式 | 按层级过滤文内目录、用户设置打印分页位置待补 |
| 视口和方向 | 图形、图片与公式有自己的查看控件。Markdown 可调整阅读栏宽度 | 整个窗口的缩放偏好、通用触控板捏合、从右向左书写的段落设置待补 |
| 主题、语言和设置 | 侧栏底部切换明暗主题，设置面板管理字体和显示偏好。界面以简体中文为主 | 跟随系统切换配色、界面语言切换、外部样式表与自定义菜单待补 |
| Windows 启动 | 直接启动便携程序，恢复上次会话。命令行可传入多个文件路径，窗口接收文件拖放 | 指定启动文件夹、任务栏跳转列表、窗口置顶及资源管理器新建菜单待补 |
| 重新格式化 Markdown | 源码操作按目标范围写回，支持的行尾与编码随文件保存 | 批量转换 Markdown 方言、统一换行与缩进、仅输出 ASCII 的导出选项待补 |

写作细节见 [按范围删除][delRange]、[文本片段][snippet]、[代码语言][fenceLanguages]、[任务][tasks]、[列表样式][listStyle]、[目录层级][tocLevels]、[图表配置][diagramOptions]、[媒体][media]、[图片尺寸][resize]、[分页][breaks] 和 [Markdown 转换][mdExport]。语法边界还参照了 [CommonMark 0.31.2][common]。

桌面行为见 [Windows][win]、[命令行][shell]、[启动偏好][launch]、[启动参数][args]、[高级设置][advanced]、[语言][locales]、[暗色主题][dark]、[书写区域][width]、[缩放][zoom]、[从右向左书写][rtl] 和 [排版设置][typeset]。

## GitHub 同类项目

| 对照项目 | 在 LevNote 中能直接完成的操作 | 差距与取舍 |
| --- | --- | --- |
| [MarkText][marktext] | 编辑和预览 Markdown，使用前言、数学公式、专注与打字机模式、粘贴图片、导出 HTML | 连续所见即所得、KaTeX 兼容性、emoji 短码、PDF 待补 |
| [QOwnNotes][qown] | 用 Ctrl+K 或 `[[` 搜索笔记。`[[笔记#标题\|别名]]` 可按标题跳转，Alt+左右方向键回退和前进。关系面板可查看来链、去链和共同标签 | 全库重命名联动、拼写与语法检查待补。远端版本和同步属于本地边界 |
| [VNote][vnote] | 在同一窗口里打开 Markdown、代码、导图和图纸，用统一搜索进入不同格式 | AsciiDoc、Typst 和独立富文本文档待补 |
| [Logseq][logseq] | 按任务和分层标签检索，查看当前笔记周围的关系图。可把检索结果汇成带来源的草稿 | 以文件和标题为定位单位。持久化块数据库和动态查询语言待补 |

### 代码和纯文本

| Notepad++ 中的操作 | LevNote 目前可用 | 范围或待补 |
| --- | --- | --- |
| 选择、缩进、行编辑 | 源码用 Alt+上下方向键移动行，加 Shift 复制行，Tab 与 Shift+Tab 控制缩进。F1 可对选中行排序、去重或删除空白行。改动可撤销 | 列编辑器、虚拟空格、宏录制待补 |
| 行注释 | Go、JS、TS、Rust、Python 与有行注释配置的语法可按 Ctrl+/ 切换。Markdown 下该键切换阅读与源码 | JSON 没有统一行注释语法。块注释待补 |
| 高亮与折叠 | 内置 Go、JS/JSX、TS/TSX、Python、Rust、JSON、XML。F1 搜索“折叠”可操作当前位置、展开全部或重新分析 | 可装本地声明式语法配置。与完整语言服务的语法覆盖范围有差距 |
| 补全、导航和重命名 | F1 搜索“语言”。Go 和 JSON 有文档分析与符号入口，Go 提供本文件定义、引用、符号信息和重命名 | 工程级跨文件解析与重构待补 |
| 查找与视图 | 当前文件有正则和替换，Ctrl+G 转到行列。自动换行与行号可配置 | 两个任意文件的并排克隆视图、显示全部空白符、搜索标记待补 |
| 编码与恢复 | 支持 UTF-8、带 BOM 的 UTF-16、显式 GBK 或 GB18030 重开，保留原编码和行尾。打开上限为 128 MiB | 编码往返校验不通过时会拒绝有损写入。文件级历史快照管理待补 |

依据见 [编辑手册][nnedit]、[搜索][nnsearch]、[补全][nnauto]、[视图][nnviews]、[会话][nnsess] 和 [备份恢复][nnbak]。

### 思维导图、draw.io 与图片

| 对照能力 | LevNote 目前可用 | 范围或待补 |
| --- | --- | --- |
| 导图结构与布局 | .mindmap 保存树形结构，支持新增、删除、移动、展开全部、收起到一级、折叠分支。可选双向、向左、向右和组织结构布局，可拖动节点自由定位 | 时间轴、鱼骨图、关系线、演示及小地图待补 |
| 导图内容与主题 | 节点可编辑文本、备注、本地链接、标记、标签和颜色。有三套内置主题。保存保留未知 JSON 字段 | 富文本、公式节点和完整节点图片渲染待补。SVG 输出用占位表示图片 |
| 导图与文稿 | 搜索可直接定位主题。可在 Markdown 标题大纲和导图之间转换为新草稿，也可导出本地 SVG。导图源上限为 16 MiB | XMind、PNG 和 PDF 互换待补 |
| 图纸打开与编辑 | 解析 mxGraphModel 与多页 mxfile。未压缩基础页支持七种形状、连线、文字、拖动和吸附，按 Alt 暂停吸附 | 压缩页面只读。完整图形库、复杂分组、智能路由、样式继承和自定义模板待补 |
| 图形排布 | Ctrl 点选多个图形，Shift 框选。支持整组移动、对齐、等距分布。在同一父级内可置顶、上移一层、下移一层或置底 | 保留不相关 XML。跨父级重排和通用图层管理待补 |
| 图纸输出 | 在阅读或分屏选择页面，再导出当前页 SVG。源上限为 32 MiB。含未知元素时检查图形视图提示 | PNG、PDF、嵌入可编辑原图的文件、多页批量输出待补 |
| 图片阅读 | PNG 和基线 JPEG 可按指针缩放、平移、按 0 适配或 1 查看实际尺寸。R 顺时针、Shift+R 逆时针旋转视图。“另存副本”复制核验后的原始字节 | 单图最大 16 MiB、边长 8,192、总像素 8,388,608。动图、广格式解码、幻灯片和像素编辑待补 |

依据见 [思绪思维导图开源库][simplelib]、[Markmap][mdmind]、[draw.io 源码][draw]、[桌面版][drawdesk]、[绘图功能][drawFeatures]、[导出格式][drawExport] 和 [ImageGlass][imageglass]。

## 复核入口

- Markdown 语法、原文范围及链接见 [解析器](../native/formats/markdown/parser.go) 与 [阅读视图](../native/modules/markdownview/view.go)。使用 [源码格式测试](../native/app/r5_app_markdown_source_format_test.go) 复核快捷键、组合输入、换行和撤销。
- [阅读设置测试](../native/app/reading_settings_test.go) 检查分屏配色、窄窗、独立排版与重启恢复。[块编辑测试](../native/modules/markdownview/draft_preview_finish_test.go) 检查单击、双击、拖选与输入法组合。
- 导出面板、引擎及电子书文件可用 [应用层测试](../native/app/epub_test.go) 和 [随包引擎测试](../native/app/export_worker_bundle_test.go) 复核。每个导出文件上限为 64 MiB，写入已有目标时明确拒绝。
- 代码操作见 [语法识别](../native/formats/code/lexer.go) 和 [行注释](../native/app/line_comment.go)。文件树筛选和会话恢复见 [筛选测试](../native/app/tree_filter_test.go) 和 [恢复实现](../native/core/session/session.go)。
- 导图、图纸和图片的可见操作见 [图形工作台测试](../native/app/r5_graph_test.go)、[层叠顺序测试](../native/formats/drawio/z_order_test.go) 与 [图片旋转测试](../native/modules/imageview/rotate_test.go)。
- 安装、日常操作、完整资源限制与源码构建方式见 [随包说明](../native/portable/README.md) 和 [开发指南](../DEVELOPMENT.md)。

[md]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2016-01-01-Markdown%20Reference.md
[quick]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2016-01-01-Quick%20Start.md
[table]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2017-02-28-Table%20Editing.md
[links]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2018-03-18-Links.md
[export]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2021-04-20-Export.md
[files]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2022-09-05-File%20Management.md
[images]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2022-09-05-Images.md
[news]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/new/2026-07-19-What%27s%20New-1.14.md
[news13]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/new/2026-04-03-What%27s%20New-1.13.md
[keys]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2019-01-05-Shortcut%20Keys.md
[diagrams]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2022-09-05-Draw%20Diagrams%20With%20Markdown.md
[math]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2022-09-05-Math.md
[outline]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2023-04-17-Outline.md
[fences]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2023-05-16-Code%20Fences.md
[yaml]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2021-04-20-YAML.md
[search]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2022-05-28-Search.md
[clipboard]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2019-01-24-Copy%20and%20Paste.md
[lineheight]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2026-03-29-Line-Spacing.md
[html]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2018-08-18-HTML.md
[spell]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2018-10-22-Spellcheck.md
[nnedit]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/editing.md
[nnsearch]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/searching.md
[nnsess]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/session.md
[nnauto]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/auto-completion.md
[nnviews]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/views.md
[nnbak]: https://github.com/notepad-plus-plus/npp-usermanual/blob/9652b1bc1d2c5d8303c911a96df1ec9cf6f875cc/content/docs/backup-recovery.md
[simplelib]: https://github.com/wanglin2/mind-map/blob/5ee941de4aa135057383af47f08b4e1b7e172c26/README_MORE_ZH.md
[mdmind]: https://github.com/markmap/markmap/blob/3c6e223f2bc938069b572ea7c8dceab21e881ecc/README.md
[drawdesk]: https://github.com/jgraph/drawio-desktop/blob/c61b0cea1f5635d448ef00fed366068d71b90c51/README.md
[imageglass]: https://github.com/d2phap/ImageGlass/blob/a16ab3cff1344c87c183ea4437375071706bb91d/README.md
[pandoc]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2016-05-02-Install%20and%20Use%20Pandoc.md
[autoNumber]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2016-06-06-Auto%20Numbering.md
[autosave]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2016-10-26-Auto%20Save.md
[versions]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-02-28-Version%20Control.md
[autopair]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-08-24-Auto%20Pair.md
[strict]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-12-09-Strict%20Mode.md
[linebreak]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-04-03-Line%20Break.md
[smart]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-05-26-SmartyPants.md
[wordcount]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2019-01-01-Word%20Count.md
[typewriter]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2019-01-05-Focus%20and%20Typewriter%20Mode.md
[toc]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2023-05-09-TOC.md
[themes]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2016-09-26-About%20Themes.md
[marktext]: https://github.com/marktext/marktext/blob/b35418715b83cc1f83b66014a1d12c52886966fb/README.md
[qown]: https://github.com/pbek/QOwnNotes/blob/46e0c88e50a6c42fb0ae192362571f80fdc34422/README.md
[vnote]: https://github.com/vnotex/vnote/blob/bc78375f79ef35aab556429c2a56653bec88bc21/README.md
[logseq]: https://github.com/logseq/logseq/blob/637288608264a4dcbea33530b8094e57f721fcb7/README.md
[draw]: https://github.com/jgraph/drawio/blob/cdf72adce764bcc945fab900b1213df3013418ec/README.md
[drawFeatures]: https://www.drawio.com/docs/features/
[drawExport]: https://www.drawio.com/docs/manual/export/export-diagram/
[win]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/basic/2020-12-06-Typora%20on%20Windows.md
[fenceLanguages]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/reference/2016-06-26-Code%20Fences%20Language%20Support.md
[locales]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/reference/2018-02-10-Languages%20Support.md
[shell]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2016-06-26-Use%20Typora%20From%20Shell%20or%20cmd.md
[resize]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2016-10-19-Resize%20Image.md
[rtl]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-08-23-RTL.md
[tasks]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-08-23-Task%20List.md
[breaks]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2017-09-20-Page%20Breaks.md
[width]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-03-08-Width%20of%20Writing%20Area.md
[media]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-08-18-Media.md
[dark]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-12-30-Dark%20Mode.md
[launch]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2018-12-30-Launch%20Options.md
[zoom]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2019-07-26-Zoom.md
[args]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2020-07-18-Launch%20Arguments.md
[snippet]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2021-03-20-Text%20Snippet.md
[typeset]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2021-03-20-Typeset.md
[mdExport]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2021-04-20-Markdown%20Export.md
[delRange]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2022-02-09-Delete%20Range.md
[advanced]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2022-05-18-Advance%20Config.md
[listStyle]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/how-to/2022-07-03-List%20Style.md
[tocLevels]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/tips/2016-06-25-TOC%20levels.md
[diagramOptions]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/tips/2023-05-04-Diagram-Options.md
[pie]: https://github.com/mermaid-js/mermaid/blob/ef22d26f0e006097633e95145c004f625708b6da/packages/docs/syntax/pie.md
[sdk]: https://github.com/dotnet/Open-XML-SDK/blob/431ab05cf160248cc3885a4a766026d4f8243792/README.md
[pandocuser]: https://github.com/jgm/pandoc/blob/26e2f66c0d55546217e5278600dd9b6e482481a5/MANUAL.txt
[common]: https://github.com/commonmark/commonmark-spec/blob/8a5f7646e9f67c3004f023d262b3e6b596afc2ed/spec.txt
