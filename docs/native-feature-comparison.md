# LevNote 原生版功能对照与验收路径

2026 年 12 月 31 日更新至 LevNote 原生 Windows 版 R7。对标 Typora 1.14、MarkText、Obsidian、VS Code、Notepad++、Minder、draw.io 与 ImageGlass 等产品的具体操作。能力依据来自下方公开帮助、源代码和测试。实机与自动化复核对象为 LevNote。“待补”表示用户仍无法在当前原生应用中完成相应步骤。“本地边界”表示应用只处理本地内容。

## Markdown 写作

按 `Ctrl+N` 新建笔记后直接输入标题，在标题末尾按 Enter 写正文。打开空文件可点“开始书写”。双击已有段落即可编辑，在段首或段尾用方向键接着写，单击下方预览或按 `Ctrl+Enter` 结束。按 `Ctrl+/` 打开源码，可跨块选择文字或检查标记。分屏同时显示源码和阅读视图。快捷键以下按 Windows 表示。

| Typora 中的操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 即时排版与源码切换 | 阅读区方向键可在段落、标题、列表、引用和表格间移动。上下键按折行位置移动，Ctrl+↑/↓ 直达相邻段落或标题。Shift+方向键可跨相邻普通段落选择、替换和格式化 | 连续编辑范围合计限 32 KiB。混合拖选可从本节井号标题开始，跨到下节时可在源码中编辑 |
| 分屏跟随 | 左侧源码自动折行。滚动任一侧，另一侧跟到对应段落、表格记录或代码行。右侧阅读保持左侧光标和选区。点双向箭头可分别浏览，重新开启从源码位置跟随 | 跨屏普通正文与代码按折行定位。带交互链接的段落按块跟随。输入法组字、拖选及右侧草稿编辑期间暂停。超长源码行保留当前可编辑分段 |
| 阅读区拖选 | 在同一节的标题、正文、列表和普通引用之间拖选或用 Shift+单击扩选。Enter 编辑，Ctrl+B 加粗，Ctrl+V 用纯文本替换。Ctrl+X 先复制 Markdown 原文，成功后再删除。Delete 或 Backspace 删除，Ctrl+Z 还原。点“在源码中选中”定位原文 | 完整剪切或删除会带走成对标记和整行的任务框。直接替换保留起始行前缀和选区外格式。遇到表格、代码、隐藏行、提示块或不完整格式时，按可定位范围提供复制与源码入口 |
| 阅读区复制 | Ctrl+C 同时提供所见纯文本与 HTML，保留标题、局部强调、列表层级、任务状态、普通引用、代码和基础表格。工具栏复制按钮只复制纯文本。Ctrl+A 全选已展开内容 | 跨过折叠区、本地链接、图片、双链等内容或超出格式上限时提示仅提供纯文本。表格纯文本使用 TSV。任务在富文本中使用静态方框 |
| 编辑显示 | 拖动分屏中线调宽，双击均分。底部 Aa 可选加宽源码、加宽预览或均分，也可调整编辑字号、换行、行号与括号引号自动配对 | 分屏比例按打开的标签独立保留，重新打开恢复均分。编辑偏好全局保存，Markdown 分屏始终折行 |
| 浮动格式栏 | 在可编辑的 Markdown 源码或分屏左侧选中文字。跨行时显示粗体、斜体、下划线、删除线和高亮。可在设置里开关选区工具栏 | 空间不足或正在拖选时隐藏。快捷键和命令面板也能操作 |
| 段落、标题和水平线 | 双击正文后按 Enter 分段，Shift+Enter 换行。段首按 Backspace 或段尾按 Delete 合并相邻普通段落。标题末尾按 Enter 插入正文，输入首字时写入。源码用 Ctrl+1 至 Ctrl+6 和 Ctrl+0 | 合并会改变链接、标签或块结构时提示改用源码。“设置 → 常规 → 阅读区按 Enter 分段”可切回单行换行。井号标题和下划线式标题可进入大纲、目录与章节移动 |
| 引用与提示块 | Ctrl+Shift+Q 可设引用。行首引用用 Enter 续写，空行再按 Enter 退出一级。用 `> [!TIP]` 等创建 NOTE、TIP、IMPORTANT、WARNING、CAUTION | 多层嵌套引用按源码复核 |
| 有序、无序和任务列表 | Ctrl+Shift+7 或 8 切换列表样式。双击列表项定位到该项末尾。Enter 续写，空项退级，Tab 与 Shift+Tab 调整层级。点击复选框或用工作区汇总待办 | 单篇最多 4,096 项，嵌套最多 8 层 |
| 粗体、斜体、下划线、删除线 | Ctrl+B、Ctrl+I、Ctrl+U、Alt+Shift+5。跨行单选区可一次为多段正文添加格式，重复操作可取消。保留标题、列表、引用标记、完整链接、代码块及表格 | 每次最多处理 1,024 个文字片段，每行限 64 KiB。源码空光标 Ctrl+B 切换侧栏。用 F1 搜索“Markdown 粗体”可插入空标记 |
| 行内代码、高亮、上标、下标 | Ctrl+E、Ctrl+M、Ctrl+Shift+=、Ctrl+=。可输入 `==重点==`、`x^2^`、`H~2~O` | 高亮支持多行。行内代码和上下标限单行，上下标简写限单个无空格片段 |
| 换行、HTML 和键帽 | 支持换行标签以及无属性的 u、kbd、sup、sub 纯文本标签。HTML 输出对内容转义 | 原始 HTML、脚本、音视频和网页嵌入不作为可执行内容加载 |
| 代码围栏 | 点语言旁的箭头切换语言，点铅笔或双击编辑。支持行号、折叠、原文复制、自动换行和 Tab / Shift+Tab 缩进。显示 `title="标题"` 或 `[文件名]`，遇到正文里的结束围栏会自动加长外层标记 | 阅读区超过 16 KiB 或 1,024 行时停用行号。编辑时按单行高亮，多行注释可能有色差。复杂属性、缩进代码、公式与 Mermaid 可在源码中改类型 |
| 管道表格 | 双击单元格可编辑，长文本自动折行，表格同步预览已确认的输入。支持列对齐、增删和移动行列及稳定排序。窄窗切换到逐条记录 | 上限为 8 列、256 个数据行、每格 4,096 字节、全表 32 KiB。表格中的图片和链接保留源码 |
| 固定表头 | 含 6 行及以上数据的表格滚动时自动固定列名。表头可调宽、选区和双击编辑。原操作栏滚出后，选区的复制、粘贴和清空移至阅读区顶部 | 窄窗逐条记录会重复列名。阅读区低于 160 px 或表头高于可视区三分之一时，表头随内容滚动 |
| 表格阅读 | 拖动表头分隔线调整相邻两列，双击或点“恢复自动列宽”重置。Tab 选中表头后可按 ← / → 微调，Home 重置。长单元格可逐个点“展开全文”和“收起” | 只读与分屏都可用。列宽仅在当前视图生效，窄窗显示逐条记录。表头或列结构变更后重新计算 |
| 表格区域选择 | 跨格拖选，或单击起点后用 Shift+点击、Shift+方向键扩选。Ctrl+C 复制为 TSV，Ctrl+V 粘贴同尺寸数据或用单个值填满选区，Delete 清空内容。核对逐格变化后确认，Ctrl+Z 一次撤销。Esc 取消 | 可反向选择、包含表头。单格内拖动仍可选文字。只读时可复制。尺寸不符时提示重新选择，需扩表时双击起点格粘贴 |
| 表格键盘操作 | Tab 换格、Enter 下移，加 Shift 反向。末格按 Tab 或末行按 Enter 可增行。表头按 ↑ 返回上文，末行按 ↓ 进入下文，再按 ↑ 可回到原列。F6 进入操作区，Ctrl+Enter 完成编辑 | 参考 [Advanced Tables][advancedTables] 和 [Tiptap][tiptapGrid]。表后没有正文时，输入首字才创建段落。单元格编辑和增行可分别撤销 |
| 表格互换 | 双击目标格按 Ctrl+V 粘贴 Excel 矩形数据，核对覆盖内容及新增行列后点“应用粘贴”。一次撤销整片粘贴。表头旁的复制图标可复制整表为 TSV。源码区“表格与 TSV”支持从选区或剪贴板建表 | TSV 建表需要 2–8 列，首行作表头。粘入已有表格可只粘一列。含合并单元格或格内换行的表格可在源码区单独建表 |
| 从办公软件粘贴表格 | 在 Markdown 源码区或分屏左侧右键选“选择性粘贴 → 从办公软件粘贴表格…”。预览中可用首行作表头，或新增列名保留首行数据。Ctrl+Enter 确认，Esc 取消，Ctrl+Z 一次撤销。文首和文末可自动补空行 | 读取单张 HTML 表格，按显示值粘贴。合并内容放在左上格，列对齐冲突时提示。保留基本强调和格内换行。公式、列宽、配色不写入 Markdown。图片、嵌套表格和表外正文需单独处理 |
| CSV 与分隔文本 | 在源码区或分屏左侧按 F1 搜索“粘贴 CSV”或“选中 CSV”。预览可识别制表符、英文逗号和分号、竖线、中文逗号和分号、顿号。也可点“空格”或在“自定义”里输入单个字符。切换表头后按 Ctrl+Enter 确认，Esc 取消，Ctrl+Z 一次撤销 | 生成 2–8 列。编号和小数保留原文。双引号可包住分隔符和换行，连续两个双引号表示一个引号。首尾空格或制表符会在确认前提示移除数量。遇到空行或列数不齐时按原文行号提示 |
| 从宽报表挑列粘贴 | 用“粘贴 CSV”打开预览，点“选择列”，勾选要保留的列。超过 8 列时直接进入选列，可搜索列号或前两行的内容。点“预览表格”核对顺序和跳过的列数，再插入或替换选区 | 剪贴板原文最多 64 KiB、256 列。按原文顺序保留 2–8 列，搜索时保留已勾选的列。更换分隔符等操作改变列布局后需重新选择。直接转换已有选区时保留全部列 |
| 只粘贴报表中的一段 | 填写“起始行”和“结束行”，结束行留空时读到末尾。也可点“查看原文”，点击表头所在行，再点最后一条记录右侧的“到此行”，按“预览表格”核对。无法分列时会直接显示原文 | 首尾两行都包含在内。从 1 开始计数，空行和引号内的换行也计入行号。转换文档中的已有选区时始终处理整个选区 |
| 空格对齐的文本 | 点“空格”并勾选“合并连续分隔符” | 默认保留空列。勾选合并后仍保留首尾空列、双引号包住的空字段和引号内的连续分隔符 |
| 脚注 | `[^利息]` 与独立定义 `[^利息]: 按日计算。` 配合使用。悬停预览，点击前往，回链返回首处 | 编号按首次引用。缺失、空值、重复等会显式提示 |
| YAML 前言 | 文件开头的三条横线包围键值对。可折叠或双击编辑文档属性。平铺视图最多 24 项、正文 8 KiB、字段 1,024 字节 | 复杂值按源码呈现。属性不会执行标签或替用户修改应用配置 |
| 文内目录与大纲 | 独占一行输入 `[TOC]` 或 `[toc]`。Ctrl+Shift+L 打开可搜索、折叠的大纲。拖动同级标题手柄可移动整节及其子节 | 支持文档内定位。CSS 自动标题编号待补 |
| 阅读折叠 | 阅读或分屏时，悬停标题或嵌套列表，点击左侧箭头。Shift+点击会同时收起或展开子项。工具栏、更多文档操作和 F1 可操作全文。定位到隐藏内容时会展开对应上级 | 参考 [Obsidian][readerFold] 与 [VS Code][recursiveFold]。折叠状态仅限当前阅读面板，折叠后仍可搜索和导出完整正文 |
| 本地链接和引用定义 | 可写 `[说明](说明.md)`、`[查看][说明]`、`[说明][]` 或 `[说明]`。定义如 `[说明]: 手册.md`，可置于引用前后。阅读区可查看定义，导出隐藏可正常解析的定义 | 限单行定义。重复或不可用的目标保留原文并给出提示。网络地址遵循本地边界 |
| 插入和查看图片 | 文档先保存到本地。阅读区导入或粘贴 PNG、JPEG 到文档旁的同名 .assets 目录。独立图片段落可展开、缩放及平移。支持直接路径和引用定义 | 混排段落保留图片引用。批量移图、剪裁、任意图文混排和尺寸编辑待补。上传和外链下载属于本地边界 |
| 数学表达式 | 行内使用美元符号或 `\(…\)`，独立公式使用双美元、`\[…\]` 或 math 围栏。支持分数、根号、上下标及常用希腊字母。可随 HTML 导出 SVG | 自研语法子集。MathJax 4 的扩展包、化学式、自动编号与交叉引用待补 |
| 图表 | mermaid 围栏可写 TD、TB、LR 流程图与时序图。支持回路、参与者、消息、激活、注释、自动编号和有界分组，也支持带标题和数值的饼图。可放大、平移与查看源码 | 单图 16 KiB，48 个节点或参与者，96 条连线或事件。甘特图、类图、状态图、C4、时间线、桑基图、XY 图和 ZenUML 等待补 |
| Unicode、表情和输入法 | 可直接输入中文和 emoji。格式操作按文本坐标映射，组合输入期间会阻止可能丢失输入的切换 | emoji 短码词典、系统拼写检查和用户词典待补 |
| 智能标点和配对 | 设置 → 常规 → 自动配对。中英文引号、括号可成对输入、跳过已补的闭合符、成对退格。Markdown 选区还可用 `*`、`_`、`=` 等包裹 | 默认关闭。自动替换直引号、破折号等智能标点待补 |
| 复制与粘贴 | 源码区“更多文档操作 → 复制与粘贴”可复制富文本或 HTML 代码、将富文本粘贴为 Markdown。支持基础段落、标题、引用、单层列表、行内格式、代码、链接和基础表格 | 源码区 Ctrl+C/V 走纯文本。HTML 片段 256 KiB，Markdown 片段 128 KiB。复杂样式、图片、嵌套列表导入、按主题复制待补 |
| 语法兼容性 | 完整解析上限为 8 MiB、65,536 行、8,192 块。超限时可继续查看完整源码 | 自研 Markdown 子集。完整 CommonMark、GFM 一致性及严格模式切换待补 |

语法与阅读依据见 [Markdown 参考][md]、[快速上手][quick]、[严格模式][strict]、[换行][linebreak]、[表格][table]、[链接][links]、[图片][images]、[代码围栏][fences]、[文档属性][yaml]、[目录][toc]、[大纲][outline]、[自动编号][autoNumber]、[HTML][html]、[公式][math]、[图表][diagrams] 和 [1.13 更新][news13]。

编辑交互依据见 [1.14 更新][news]、[快捷键][keys]、[复制粘贴][clipboard]、[自动配对][autopair]、[智能标点][smart] 和 [拼写检查][spell]。

## 文档管理、阅读和交换

| Typora 中的操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 快速打开与文件树 | Ctrl+P 查文件名或相对路径。文件树可选择只显示 Markdown、隐藏点开头的文件和目录。右键标签能定位文件 | 筛选只影响树。自定义显示规则、固定文件夹、文件树内移动和撤销文件操作待补 |
| 标签与会话 | 拖动重排、切换和恢复标签。Ctrl+Shift+T 打开最近关闭的本地文件，最多保留 16 个路径 | 会话上限 100 个标签。跨窗口标签管理待补 |
| 单文件查找替换 | Ctrl+F 查找，Ctrl+H 输入替换内容。源码区显示匹配高亮与计数，查找栏打开时用 F3 或 Shift+F3 跳转。支持区分大小写、全词、正则与整批撤销，分屏定位保留预览。点击“预览替换”可查看每一处原文、新文和行列位置，按项勾选后一次应用 | 正则采用 Go 语义。超过 1 MiB 的文档、超过 1,024 字节的查询及阅读视图需按 Enter 查找。预览最多 1,024 处修改，文档和替换内容各限 4 MiB |
| 仅在选区查找 | 在源码区域选中一段文字，右键选“仅在选区中查找”，或在查找框按 Alt+L。统计、跳转、替换、添加行书签均限于所选范围。替换后范围随长度调整 | 支持单个连续选区。正则锚点以选区为边界，全词判断参考两侧原文。直接改动正文后需重新选择范围或取消“仅选区” |
| 工作区搜索 | Ctrl+Shift+F 按标题、待办、正文、标签、导图节点或图纸文字查找，含当前草稿。可选大小写、全词、正则及路径条件，如 `*.md,!**/归档/`。每个工作区可固定 4 组含条件的查询，可摘录结果生成新笔记 | 索引驻内存。单文件正文上限 4 MiB，最多展示 500 项，刷新会重新读取磁盘。组合查询语言待补 |
| 跨文件替换 | Ctrl+Shift+H 选择“工作区”或“已打开”。输入完整词句和替换值，按 Enter 预览。正则可用 `$1` 引用分组。按文件或逐处勾选，点差异展开，放大镜定位原文。Ctrl+Z 撤销当前文档。“更多文档操作”或 F1 可撤销、重做最近整批替换 | 仅文本源码。工作区限文件夹内，未命名草稿用“已打开”。跳过项可点开查看。每文件上限 4 MiB、1,024 处候选，整批预览限 500 个匹配文件、4,096 处修改、64 MiB 扫描及替换文本。整批撤销只作用于本次会话，所有相关标签均须保留对应的下一条撤销记录 |
| 批量保存 | Ctrl+Alt+S 或“更多文档操作 → 批量保存”。核对目录、编码和草稿，勾选后点“保存所选”或按 Ctrl+Enter。未命名文件会询问位置，Esc 停止后续保存 | 保存的是整份文件。本次替换中的原有草稿、未命名文件和其他文档默认留给用户勾选。开始前核对全部所选文件的磁盘版本和编码，随后逐个保存。途中失败保留已完成的保存和剩余草稿 |
| 阅读与写作 | F8 专注写作，F9 源码打字机模式，状态栏查看选区、全文和预计阅读时长。正文宽度可调至 360–1600 px 或全宽，字号 12–32 px，行距 120%–240%，段距 1–32 px | 按段落实时淡化和自定义阅读速度待补 |
| 主题和字体 | 界面与文档独立配色。设置 → 阅读 → 我的排版，可命名、预览、应用到本篇或全局、更新、删除、导入和导出 JSON。支持本地 TTF、OTF 或 TTC | 最多 32 套，名称 40 字符，方案文件限 32 KiB。任意 CSS、逐元素间距和从右到左排版待补 |
| 快捷操作 | F1 或 Ctrl+Shift+P 筛选命令。设置 → 快捷键，按名称搜索、录入额外按键、检查冲突及重置。悬停图标看说明 | 保留内置组合。可选空闲的 Ctrl 加字母、数字或功能键组合。多段和按文档分组绑定待补 |
| 恢复与版本 | 停止编辑约 900 毫秒后保存本地会话，重启用副本恢复未保存修改。F1 可创建本地版本，也可开启“保存时保留上一版”或“定时保存版本”。定时版本在首次确认修改后约 5 分钟归档，普通保存成功后的下一次编辑重新计时。版本历史支持筛选、比较和打开独立副本 | 恢复 v2 的独立草稿单份、草稿总量和清单各限 16 MiB，旧版内嵌草稿单份限 4 MiB。历史按路径保存，每版 2 MiB，最多 12 版、正文共 6 MiB。按日期保留、跨路径追溯与批量清理待补 |
| 差异与按行还原 | “与上次保存比较”使用本次打开或保存的基线。历史列表按 Ctrl+Enter 比较。宽窗自动并排，点“并排”切回单栏。可显示空白符、精简相同行，F7 或 Shift+F7 跳转。在可编辑源码中点“还原此处”，或开启“按行”后点行号、按住 Shift 连选，再点“还原所选行”。确认后可撤销，Ctrl+S 才保存到原文件 | 每份 2 MiB、65,536 行。高重复文本按段比较时可打开整份副本。长行或密集改动用行或片段着色。按行限同一处连续的对应行，若行尾会合并相邻行则提示扩大范围 |
| HTML | Ctrl+Shift+E 打开导出，选简洁、暖纸、夜读、原始样式或“随文档”。后者读取本篇颜色、字号、行距、段距、宽度与字体预设。可选嵌图 | 同名 .assets 直属的独立 PNG/JPEG 按出现次数累计最多 32 MiB。任意 CSS、页眉页脚和脚本待补 |
| EPUB | 导出面板选择 EPUB，或 F1 搜索“导出 EPUB”。支持“随文档”、多级目录、脚注和离线 SVG | 单篇电子书。阅读器可覆盖样式。自定义封面、分章和作者元数据待补 |
| Word DOCX | 在导出面板选择 DOCX，或在 F1 搜索“导出 DOCX”。保留标题层级、段落、列表、表格、引用和提示块。有效引用式链接可跳到文内锚点。可嵌入同名 `.assets` 目录的独立 PNG/JPEG | 公式、图表和不可用的引用定义等保留源码并提示。Word 导入待补 |
| PDF、图片与演示 | Windows 导出面板选择 PDF，可选 A4 或 Letter、按一级标题分页、页码和嵌入本篇图片。支持文本选择、书签、文内链接、跨页表头、引用与提示块。有效引用式链接可跳到文内标题 | 单篇 8 MiB、成品 64 MiB、最多 2,048 页。公式、图表、脚注和不可用的引用定义等保留源码并提示。页眉页脚模板、整篇长图和演示导出待补 |
| 文档互换 | 直接打开本地 Markdown 和文本。命令行可传入本地文件路径 | ODT、RTF、LaTeX、RST、Wiki 等导入导出待补 |
| 发布与连接 | HTML、EPUB、DOCX、PDF 和 SVG 可独立阅读，OPML 可交换大纲 | 账户、上传、遥测、在线协作和云端发布属于本地边界 |

依据见 [文件管理][files]、[搜索][search]、[专注与打字机模式][typewriter]、[字数][wordcount]、[主题][themes]、[行间距][lineheight]、[自动保存][autosave]、[草稿与版本][versions]、[导出][export] 和 [Pandoc][pandoc]。

### 编辑细节与桌面集成

| 操作 | LevNote 的入口和结果 | 范围或待补 |
| --- | --- | --- |
| 结构化删除 | 在源码编辑选区。表格编辑器可删除整行或整列，格式命令可取消选中的行内标记 | 按上下文删除句子、段落、样式范围待补 |
| 快速插入 | 斜杠菜单提供块模板。F1 可从 5 个内置模板或本地模板新建、插入、存为工作区模板。支持标题、选区、日期、时间与格式占位符 | 工作区只扫描模板目录直属的 .md，每份 128 KiB。通用脚本和任意变量待补 |
| 每日笔记 | 新建菜单 → 日记日历，按当前日记定位，圆点标出已有笔记。方向键选日期，PageUp / PageDown 翻月，Enter 打开或按模板新建。F1 搜索“前一天”“后一天”可跨日跳转，遇空白日期先确认。设置 → 笔记按工作区记住模板、目录、年月分组与日期格式 | 参考 [Obsidian Calendar](https://github.com/liamcain/obsidian-calendar-plugin) 的月历定位与 [NotePlan](https://github.com/NotePlan/plugins/tree/main/jgclark.Filer) 的日期笔记工作流。仅标记当前命名规则下的日记，周记和跨日搬移待办待补 |
| 代码、列表和图表的样式 | 提供围栏高亮、任务状态、内置图表配色和聚焦查看。任务可按待办与已完成分别筛选 | 自选代码块色板、列表标号体系、已完成样式、图表配置文件待补 |
| 目录层级与分页 | 大纲可折叠，文内目录按层级组织。网页提供打印样式，PDF 支持按一级标题分页 | 按层级过滤文内目录、任意位置插入分页符待补 |
| 视口和方向 | 图形、图片与公式有自己的查看控件。Markdown 可调整阅读栏宽度 | 整个窗口的缩放偏好、通用触控板捏合、从右向左书写的段落设置待补 |
| 主题、语言和设置 | 侧栏底部切换明暗主题，设置面板管理字体和显示偏好。界面以简体中文为主 | 跟随系统切换配色、界面语言切换、外部样式表与自定义菜单待补 |
| Windows 启动 | 直接启动便携程序，恢复上次会话。命令行可传入多个文件路径，窗口接收文件拖放 | 指定启动文件夹、任务栏跳转列表、窗口置顶及资源管理器新建菜单待补 |
| 重新格式化 Markdown | 源码操作按目标范围写回，支持的行尾与编码随文件保存 | 批量转换 Markdown 方言、统一换行与缩进、仅输出 ASCII 的导出选项待补 |

写作细节见 [按范围删除][delRange]、[文本片段][snippet]、[代码语言][fenceLanguages]、[任务][tasks]、[列表样式][listStyle]、[目录层级][tocLevels]、[图表配置][diagramOptions]、[媒体][media]、[图片尺寸][resize]、[分页][breaks] 和 [Markdown 转换][mdExport]。语法边界还参照了 [CommonMark 0.31.2][common]。

桌面行为见 [Windows][win]、[命令行][shell]、[启动偏好][launch]、[启动参数][args]、[高级设置][advanced]、[语言][locales]、[暗色主题][dark]、[书写区域][width]、[缩放][zoom]、[从右向左书写][rtl] 和 [排版设置][typeset]。

## GitHub 同类项目

| 对照项目 | 在 LevNote 中能直接完成的操作 | 差距与取舍 |
| --- | --- | --- |
| [MarkText][marktext] | 编辑和预览 Markdown，用方向键跨段写作与选择，在阅读区跨列表、引用和段落替换，使用前言、数学公式、专注与打字机模式、粘贴图片、导出 HTML 与 PDF | 跨章节键盘选择、KaTeX 兼容性和 emoji 短码待补 |
| [QOwnNotes][qown] | 用 Ctrl+K 或 `[[` 搜索笔记。`[[笔记#标题\|别名]]` 可按标题跳转，Alt+左右方向键回退和前进。关系面板可查看来链、去链和共同标签 | 全库重命名联动、拼写与语法检查待补。远端版本和同步属于本地边界 |
| [VNote][vnote] | 在同一窗口里打开 Markdown、代码、导图和图纸，用统一搜索进入不同格式 | AsciiDoc、Typst 和独立富文本文档待补 |
| [Logseq][logseq] | 按任务和分层标签检索，查看当前笔记周围的关系图。可把检索结果汇成带来源的草稿 | 以文件和标题为定位单位。持久化块数据库和动态查询语言待补 |

### 代码和纯文本

| Notepad++ 中的操作 | LevNote 目前可用 | 范围或待补 |
| --- | --- | --- |
| 选择、缩进、行编辑 | 源码区右键可剪贴、撤销、查找和执行行操作。Alt+上下方向键移动行，加 Shift 复制行，Tab 与 Shift+Tab 控制缩进。代码和纯文本可整理选中行，Markdown 可应用段落及行内格式 | 右键选区内保留选中文字，选区外定位到点击处。列编辑器、虚拟空格、宏录制待补 |
| 选中和删除整行 | 点行号选中整行，拖动或按住 Shift 点击另一行可连续选择。Ctrl+L 扩选到整行，再按可多选下一行。Ctrl+Shift+K 删除当前行或所选行。右键和 F1 也可操作 | 源码区和分屏左侧支持单选区。长行折行后仍算一行。只读时可以选择和复制。选区止于下一行行首时，删除保留该行 |
| 复制和剪切当前行 | 源码区或分屏左侧只有一个光标时，Ctrl+C 复制当前行，Ctrl+X 在复制成功后删除该行。右键也有“复制当前行”和“剪切当前行”。到另一个标签按 Ctrl+V 可插到当前行上方，光标留在原文同一位置 | 仅带 LevNote 整行标记的单行文本按行粘贴。手动选中文字后复制、从其他应用复制或粘贴时已有选区，按普通文本处理。末行缺少换行时复制会补上相邻换行符。空文档保留原剪贴板 |
| 上下插行 | Ctrl+Enter 在下方插入新行，Ctrl+Shift+Enter 在上方插入新行。右键“行操作”或 F1 搜索“插入新行”。新行沿用相邻行的空格、制表符和换行符 | 单个选区跨多行时，新行位于整组选中行之外。普通 Enter 仍可续写 Markdown 列表。阅读区内 Ctrl+Enter 用于结束编辑 |
| 行注释 | Go、JS、TS、Rust、Python 与有行注释配置的语法可按 Ctrl+/ 切换。Markdown 下该键切换阅读与源码 | JSON 没有统一行注释语法。块注释待补 |
| 高亮与折叠 | 内置 Go、JS/JSX、TS/TSX、Python、Rust、JSON、XML。F1 搜索“折叠”可操作当前位置、展开全部或重新分析 | 可装本地声明式语法配置。与完整语言服务的语法覆盖范围有差距 |
| 补全、导航和重命名 | F1 搜索“语言”。Go 和 JSON 有文档分析与符号入口，Go 提供本文件定义、引用、符号信息和重命名 | 工程级跨文件解析与重构待补 |
| 查找与视图 | Ctrl+G 定位行列。Ctrl+F2 切换行书签，查找栏的书签图标可给所有匹配行加书签。关闭查找后按 F4 或 Shift+F4 跳转，右键“行书签”可提取到新草稿 | 每次最多标记 4,096 行，已有书签会保留，书签在本次打开期间有效。并排克隆视图和跨会话书签待补 |
| 编码与恢复 | 支持 UTF-8、带 BOM 的 UTF-16、显式 GBK 或 GB18030 重开，保留原编码和行尾。可比较历史版本和当前版本的编码、BOM、行尾。关闭时若恢复记录写入受阻，可返回编辑或确认继续关闭 | 打开上限 128 MiB。编码往返校验失败时拒绝有损写入。跳过恢复记录更新后，重启可能恢复旧草稿 |

依据见 [编辑手册][nnedit]、[搜索][nnsearch]、[补全][nnauto]、[视图][nnviews]、[会话][nnsess] 和 [备份恢复][nnbak]。

### 思维导图、draw.io 与图片

| 对照能力 | LevNote 目前可用 | 范围或待补 |
| --- | --- | --- |
| 导图结构与布局 | .mindmap 保存树形结构，支持新增、删除、移动、展开全部、收起到一级、折叠分支。可选双向、向左、向右和组织结构布局，可拖动节点自由定位 | 时间轴、鱼骨图、关系线、演示及小地图待补 |
| 导图内容与主题 | 节点可编辑文本、备注、本地链接、标记、标签和颜色。有三套内置主题。保存保留未知 JSON 字段 | 富文本、公式节点和完整节点图片渲染待补。SVG 输出用占位表示图片 |
| 导图与文稿 | 按主题搜索，Markdown 标题和导图双向生成新草稿，支持 SVG。F1 导入 OPML 1.0、1.1、2.0 为新导图，或导出为 OPML，保留层级、备注与展开状态 | 导图源上限 16 MiB，OPML 交换限 4 MiB、2,048 个主题、64 层。布局、标记等另行提示。XMind、PNG 和 PDF 互换待补 |
| 图纸打开与编辑 | 解析 mxGraphModel 与多页 mxfile。未压缩基础页支持七种形状、连线、文字、拖动和吸附。压缩页可通过“创建可编辑的解压副本”生成新草稿 | 解压入口的输入与结果各限 4 MiB。完整图形库、复杂分组和样式继承待补 |
| 连线与改接 | 从图形边缘圆点拖到目标，或依次点圆点和目标，创建直角折线。工具栏可创建直线。选中连线后拖动任一端改接，双击连线或标签修改文字，Esc 取消连线 | 连接限基础图层的可连接独立图形。保留手工折点。每页图形和连线各不超过 512 个时，无手工折点的直角线会尝试绕开其他图形，密集图仍可能交叉 |
| 多页图纸 | 页菜单支持切换、新增、复制、重命名、前移、后移、按名称排序和确认删除。支持撤销重做，保护最后一页和已有页链接的目标 | 管理限 512 页的可编辑 mxfile，遇只读页、重复页 ID 等会提示。跨图纸搬移和可视化页链接编辑待补 |
| 图形排布 | Ctrl 点选多个图形，Shift 框选。支持整组移动、对齐、等距分布。在同一父级内可置顶、上移一层、下移一层或置底 | 保留不相关 XML。跨父级重排和通用图层管理待补 |
| 图纸输出 | 在阅读或分屏选择页面，再导出当前页 SVG。源上限为 32 MiB。含未知元素时检查图形视图提示 | PNG、PDF、嵌入可编辑原图的文件、多页批量输出待补 |
| 图片阅读 | PNG 和基线 JPEG 支持缩放、平移，0 适配、1 实际尺寸。R 顺时针、Shift+R 逆时针旋转。“按当前方向导出 PNG”按全图像素输出，“另存副本”保留原始字节 | 单图最大 16 MiB、边长 8,192、总像素 8,388,608。PNG 输出省略元数据和 ICC。动图、幻灯片和裁剪待补 |

依据见 [思绪思维导图开源库][simplelib]、[Markmap][mdmind]、[draw.io 源码][draw]、[桌面版][drawdesk]、[绘图功能][drawFeatures]、[导出格式][drawExport] 和 [ImageGlass][imageglass]。

## R7 对标任务与后续优先级

优先处理每天反复使用的写作、内容交换和修改恢复。下表用同一份文稿连续操作，检查结果能否进入下一步。优先级表示剩余差距对该任务的影响。

| 对照工作流与资料 | LevNote 可重复的验收步骤 | 仍需改进 |
| --- | --- | --- |
| VS Code 支持[拖选行号][vsGutter]、[逐行扩选][vsExpandLine]和[整行删除][vsDeleteLine] | 在分屏左侧从空行向上拖选两条清单，复制后确认包含换行。按 Ctrl+Shift+K，检查预览与剪贴板。撤销后右键下一行行首，删除该行并保存重开，核对相邻内容与行尾 | 中。多光标整行操作 |
| VS Code 的[空选区剪切][vsCutLine]、[向行首粘贴][vsPasteLine]和[上下插行][vsInsertLine] | 在只读清单中复制一行，切换到另一篇 Markdown 的分屏，在任务中间粘贴。检查行首插入、原光标和预览。反向选中多行后在上方插行，撤销检查方向 | 中。多光标和外部编辑器的整行标记 |
| VS Code 支持选区查找与替换差异预览，Notepad++ 可对匹配行加书签。[选区查找][vsSelection]、[匹配行][nnsearch] | 在分屏左侧选中一节，右键限定查找，给匹配行加书签后关闭查找。按 F4 复核并提取书签行。返回原文限定同一节，打开替换预览，取消其中一项后应用，核对右侧预览及节外原文，按 Ctrl+Z 撤销 | 中。多选区查找 |
| VS Code 从文档快照生成替换差异并按文件或命中应用。Zed 在替换前检查搜索和查询状态。[逐项替换][vsReplace]、[源文快照][vsReplaceSnapshot]、[搜索有效期][zedReplace] | 在两份文稿和未保存内容中搜同一词，排除归档，取消同一行第二项。应用后逐个撤销，检查旧草稿、编码和混合行尾。预览后从外部改一个勾选文件，再应用应整批拒绝 | 中。跨目录搜索结果分组 |
| VS Code 在跨文件撤销时检查每个文件的历史栈顶，可保存选中的编辑器。Zed 逐份提交更改。[历史检查][vsUndoGroup]、[选择性保存][vsSaveSelected]、[逐份保存][zedSave] | 替换两份文档，含一份旧草稿。Ctrl+Alt+S 仅保存另一份，整批撤销、重做，检查磁盘与草稿。追加一次编辑，确认整批撤销停止。模拟第二份写入失败后重试，核对第一份的保存状态 | 中。多批历史回溯 |
| MarkText 支持跨段选区设置格式，ProseMirror 在段落边界合并正文，Typora 支持正文分段和表格末格续行。[方向键][markArrows]、[跨段格式][markStyle]、[段落合并][pmJoin]、[换行][linebreak]、[表格][table] | 标题末尾按 Enter 写正文。按 Enter 分段、Shift+Enter 换行。Shift+↓ 选中两段的一部分，用 Ctrl+B 加粗，再点粗体取消。段首按 Backspace 合并后撤销，核对原始换行。双击表头，按 Tab 到新增行，保存重开 | 中。用键盘跨不同类型内容扩选 |
| ProseMirror 先复制再删除，Tiptap 按首尾范围截取各段。Lexical 一次提供多种剪贴板格式。[剪切][pmCut]、[选区方向][pmAnchor]、[首尾裁切][tiptapBetween]、[复制格式][lexClipboard]、[段间空行][pmClipboard] | 从引用向上拖选到标题，按 Ctrl+C 分别核对纯文本、富文本与任务列表。分屏右侧剪切、撤销、粘贴，保存再撤销，核对原始字节。模拟剪贴板拒写，确认所选内容保留。折叠一节后全选复制，核对隐藏内容 | 中。跨折叠内容保留富文本、图文组合复制 |
| MarkText 和 ProseMirror 支持用方向键出入表格，ProseMirror 支持拖动分隔线。[列间移动与上下文][markTableArrows]、[边界处理][pmTableInput]、[列宽][pmTableResize] | 从正文连续向下进入表格，改一格，回到正文再按 ↑。在分屏右侧调宽、展开长文本，检查左侧原文、撤销栈及保存字节。缩窄再放宽，双击恢复自动列宽 | 中。按文件记忆列宽 |
| Lexical 支持冻结首行，TanStack Table 在虚拟列表中固定列名并测量行高。[首行样式][lexSticky]、[虚拟行布局][tanSticky] | 跳到长表第 84 行，拖动列分隔线，按 Shift+↑ 连续扩选，确认列名和焦点行同时可见。向下滚动到正文，检查旧表头和选区操作消失，再返回长表 | 中。宽表冻结首列 |
| Lexical 可修改代码语言，Tiptap 支持多行缩进。Docusaurus 和 VitePress 在代码上方展示标题或文件名。[语言][lexLanguage]、[缩进][tipCodeIndent]、[标题][docuTitle]、[文件名][viteTitle] | 打开带标题的代码块，切到 SQL，连续输入并缩进。粘入含三反引号的示例，切回纯文本，保存后逐步撤销，核对标题、后文和换行 | 中。自定义语法和跨行着色 |
| Joplin 用文档位置换算两侧视口。VS Code 区分滚动方向并单独处理跨屏代码块。[同步规范][joplinSplit]、[预览带动源码][vsReader]、[代码块内定位][vsBlock] | 在右侧滚到长表中段，核对左侧首行。切到跨屏代码块，交替滚动两边、隐藏行号、拖动分屏中线，再关掉跟随分别浏览。检查原始选区、文档字节与撤销记录 | 中。含图片、交互链接的复合段落仍按块定位 |
| ProseMirror 以两角确定矩形，Lexical 按行列导出选区。[框选][pmTableArea]、[粘贴范围][pmTablePaste]、[选区文本][lexTableArea] | 反向选择两行两列复制到表格软件，改后粘回。确认前对照原值，取消后继续扩选。用单个值填充，再清空和撤销，保存核对 BOM 和行尾 | 中。带合并单元格的来源和富文本格式 |
| Typora 在源码中使用纯文本，提供复制 HTML 代码和表格导入。[复制粘贴][clipboard]、[TSV][typoTSV] | 把两列 TSV 粘贴成表格，复制回 TSV。选中整表复制为富文本，再粘贴到空段，核对列对齐和转义竖线，按 Ctrl+Z | 中。复制图片与链接组合 |
| CKEditor 5 分别识别 Google 表格包装和 Word 表格整体对齐。[Google 表格][ckSheets]、[Word 表格][ckWordTable] | 复制带合并标题、前导零编号和金额的 Excel 表格，预览时切换表头。再复制带多段文字的 Word 表格，核对换行、取消、撤销及保存重开。[转换用例](../native/formats/markdown/clipboard_office_test.go)、[原生界面用例](../native/app/markdown_clipboard_test.go) | 中。将 HTML 表格覆盖到已有表格的选区 |
| LibreOffice Calc 可设置起始行并合并分隔符。OpenRefine 可跳过前几行并限制导入行数。[文本导入][calcImport]、[选择记录范围][openRefineImport] | 复制含标题、跨行备注、合计和页尾说明的报表，指定起止行后核对预览。用 # 分列，切换表头和合并选项。反向选中空格对齐的正文，核对引号内空格、撤销与重做后的选区方向及保存字节。[解析用例](../native/formats/markdown/clipboard_delimited_test.go)、[原生界面用例](../native/app/markdown_clipboard_test.go) | 中。按固定字符宽度分列 |
| Calc 在文本导入时可隐藏列，Power Query 可勾选要保留的字段。[列类型][calcImport]、[选择或删除列][powerQueryColumns] | 从 9 列报表中选取编号、金额和跨行备注，核对撤销与保存重开。再从 256 列中搜索末列，核对筛选前勾选的首列仍在预览中。[原生界面用例](../native/app/markdown_clipboard_test.go) | 中。自定义列顺序 |
| Obsidian 模板展开变量，日记按日期复用路径。[模板][obsTemplates]、[每日笔记][obsDaily] | 将带日期与选区变量的文档存为模板，插入摘录。修改日记目录，连续两次打开今日笔记，检查编辑内容和标签数量 | 中。日期导航与前后日串联 |
| Obsidian 支持文件路径和大小写操作符，VS Code 支持包含及排除规则。[笔记搜索][obsSearch]、[跨文件搜索][vsSearch] | 在工作区新旧文档中搜索同一词，排除归档，固定查询。重启后复用条件，点击匹配定位，提取结果 | 高。笔记改名联动更新引用 |
| Obsidian 默认快照间隔至少 5 分钟、保留 7 天。VS Code 支持精简、定位和局部还原。[文件恢复][obsRecovery]、[差异编辑器][vsDiff] | 开启定时保存版本，对已保存文件改两段。约 5 分钟后在版本历史打开定时副本，核对内容、编码及 BOM。精简后点第二处行号，还原并撤销，检查磁盘字节 | 中。按日期保留和清理 |
| VS Code 随宽度切换布局并细化行内改动，CodeMirror Merge 对齐双栏，按块接受或撤销。[布局][vsDiffLayout]、[行内改动][vsDiffText]、[所选范围][vsDiffRange]、[对齐][cmMerge]、[还原][cmRevert] | 源码中给一段增一行、改日期和金额。打开比较检查两边对齐和变化字符。选“按行”，点行号并用 Shift+↑ 反向扩选，收窄窗口，核对选区后确认还原。检查前后行、行尾和撤销 | 中。跨处选择、行内局部还原和移动段落识别 |
| Typora 的 HTML 默认采用当前主题。VS Code 可导出配置文件，Obsidian Style Settings 可编辑颜色等变量。[导出][export]、[配置文件][vsProfiles]、[样式选项][obsStyle] | 为两篇笔记设不同纸色。保存和导入方案，按篇使用“随文档”导出 HTML 与 EPUB，比较标题色与行距 | 中。更细粒度的样式变量与排版预览 |
| Typora 和 MarkText 可直接输出 PDF。[导出选项][export]、[PDF 用例][markPDF] | 选择 A4 或 Letter，勾选图片、一级标题另起一页。导出后检查中文文本、书签、跨页表头、图片、提示块和引用式跳转。再导出 DOCX，确认不可用的引用定义可见并有提示 | 高。公式与图表的矢量排版、复杂字形和分页预览 |
| Notepad++ 支持自动补对、行书签导航和提取标记行。[自动补全][nnauto]、[书签][nnbm] | 开启自动配对，嵌套输入和退格。在不同代码行按 Ctrl+F2，循环定位，再提取为草稿 | 中。按搜索结果批量标记、按文件保留书签 |
| Minder 双向交换 OPML，draw.io 可选择压缩格式及管理多页。[Minder][minder]、[OPML 2.0][opml]、[图纸 XML][drawXML]、[页菜单][drawPages] | 导入带备注和折叠分支的大纲再导出。打开压缩图纸生成副本，复制、改名、调整顺序、撤销，保存后重开并导出当前页 | 中。导图图片、复杂图形和多页批量导出 |
| ImageGlass 支持旋转与另存转换。[方向][igRotate]、[另存][igSave] | 旋转有 EXIF 方向的 JPEG 或透明 PNG，按当前方向导出。核对像素方向、透明度与原图字节 | 中。裁剪、元数据选项、更多图片解码格式 |

## 复核入口

- [整行选择与删除](../native/ui/editor/line_commands_test.go)覆盖折行、空行、组合字符、拖选失效和撤销。[整行命令入口](../native/app/line_tools_test.go)核对右键、快捷键、分屏预览、只读复制及保存重开。
- [整行剪贴板](../native/ui/editor/line_clipboard_test.go)覆盖剪切确认、过期回调、撤销容量和普通文本粘贴。[跨标签与上下插行](../native/app/line_editing_test.go)核对快捷键、右键、命令面板、混合换行和分屏保存重开。

- [分屏双向跟随](../native/app/split_reader_follow_test.go)覆盖多选区、组合输入、长表、代码、正文、切换标签和调宽。[阅读视口](../native/modules/markdownview/split_follow_test.go)核对可选择的实际代码行、跨屏跳转和位置恢复。

- [长表滚动与焦点行](../native/modules/markdownview/table_pin_test.go)检查窄窗、分节、长表头和键盘操作。[长表应用测试](../native/app/markdown_table_pin_test.go)复核分屏滚动、区域编辑、保存与撤销。

- [跨段拖选与原文定位](../native/modules/markdownview/reading_selection_test.go)覆盖长文、引用、折叠和只读。[混合选区](../native/modules/markdownview/reading_mixed_test.go)覆盖剪切、格式复制、粘贴、剪贴板拒写与文档切换。[应用内选区](../native/app/markdown_reading_selection_test.go)检查分屏、窄窗、保存及撤销。
- [代码编辑](../native/modules/markdownview/code_edit_test.go)覆盖语言菜单、嵌套围栏、只读和输入冲突。[应用内代码块](../native/app/markdown_code_edit_test.go)检查分屏切换语言、原格式保存及撤销。

- 检查[定时版本](../native/app/timed_versions_test.go)、[版本对比与撤销](../native/app/version_compare_test.go)、[模板和日记](../native/app/note_templates_test.go)、[搜索条件](../native/app/library_filter_test.go)、[行书签](../native/app/line_bookmarks_test.go)与[快捷键](../native/app/shortcut_settings_test.go)。
- 检查[新建与连续编辑](../native/app/markdown_writing_app_test.go)、[跨段定位与实时预览](../native/modules/markdownview/writing_navigation_test.go)、[表格导航](../native/modules/markdownview/table_navigation_test.go)、[表格与正文切换](../native/app/markdown_table_flow_test.go)、[调宽与长文本](../native/modules/markdownview/table_resize_test.go)、[选区复制](../native/modules/markdownview/table_selection_test.go)、[粘贴与清空](../native/modules/markdownview/table_range_edit_test.go)、[表格交换](../native/app/table_exchange_test.go)与[富文本转换](../native/formats/markdown/clipboard_test.go)。
- 检查[阅读方案](../native/app/reading_presets_test.go)、[导出主题](../native/app/reading_export_test.go)、[PDF](../native/app/pdf_export_windows_test.go)、[PDF 与 DOCX 的引用和提示块](../native/app/quote_reference_export_windows_test.go)、[OPML](../native/app/opml_test.go)、[图纸页面](../native/app/drawio_pages_test.go)与[PNG](../native/app/image_export_png_test.go)。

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
[ckSheets]: https://github.com/ckeditor/ckeditor5/blob/3eed3ea83c3b13fc36cc67f330402a8908c0a0b3/packages/ckeditor5-paste-from-office/src/normalizers/googlesheetsnormalizer.ts#L42-L53
[ckWordTable]: https://github.com/ckeditor/ckeditor5/blob/3eed3ea83c3b13fc36cc67f330402a8908c0a0b3/packages/ckeditor5-paste-from-office/src/filters/table.ts#L38-L49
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
[markArrows]: https://github.com/marktext/marktext/blob/b35418715b83cc1f83b66014a1d12c52886966fb/packages/muya/src/block/base/__tests__/arrowNavigation.spec.ts#L115-L307
[markStyle]: https://github.com/marktext/marktext/blob/b35418715b83cc1f83b66014a1d12c52886966fb/packages/muya/src/block/base/__tests__/crossBlockFormat.spec.ts
[pmJoin]: https://github.com/ProseMirror/prosemirror-commands/blob/132151215a3b22d4459e61c4b712ac3bcd88d7b9/src/commands.ts#L736-L754
[pmCut]: https://github.com/ProseMirror/prosemirror-view/blob/f08e51d2b6ce27d28fd7d6ea11ee4c7f30db3014/src/input.ts#L595-L612
[pmAnchor]: https://github.com/ProseMirror/prosemirror-state/blob/400e561e65cac59968666b57087e3abae3185061/src/selection.ts#L287-L302
[lexClipboard]: https://github.com/facebook/lexical/blob/3fa44f4d7569de15402fa91dc00a95e388d3bc6f/packages/lexical-clipboard/src/clipboard.ts#L862-L914
[pmClipboard]: https://github.com/ProseMirror/prosemirror-view/blob/ad554442440ad451b64a7bac78b8859bffec7a8a/src/clipboard.ts#L36-L38
[tiptapBetween]: https://github.com/ueberdosis/tiptap/blob/6ff188df2628a53ccab908a0678ff3db286abc99/packages/core/src/helpers/getTextBetween.ts#L20-L50
[markTableArrows]: https://github.com/marktext/marktext/blob/b1906f16616206f0aac75edd4aad2cf551ff9fe0/packages/muya/src/block/content/tableCell/__tests__/arrowHandler.spec.ts#L69-L139
[pmTableInput]: https://github.com/ProseMirror/prosemirror-tables/blob/d1411689ef3cf5871e80ce641e916755b4c29e08/src/input.ts#L62-L93
[pmTableResize]: https://github.com/ProseMirror/prosemirror-tables/blob/15b3ff572a87544629ae9fb77628a90b9adfce06/src/columnresizing.ts
[lexSticky]: https://github.com/facebook/lexical/blob/a5536f24cd026114f9d5f3d79b13aa4b5ce692ae/packages/lexical-playground/src/themes/PlaygroundEditorTheme.css#L283-L307
[lexLanguage]: https://github.com/facebook/lexical/blob/5e423ec505c58bc75c165b7f6ec8a75e57971adf/packages/lexical-code-core/src/CodeNode.ts#L438-L447
[joplinSplit]: https://github.com/laurent22/joplin/blob/adab482fb19a5454debc3b0e177a35f0be549e42/readme/dev/spec/sync_scroll.md#L17-L65
[vsReader]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/extensions/markdown-language-features/src/preview/preview.ts#L387-L409
[vsBlock]: https://github.com/microsoft/vscode/blob/d1ae414e0aadcf01eedd318eff9f8f001bbf1d88/extensions/markdown-language-features/preview-src/scroll-sync.ts#L212-L265
[tipCodeIndent]: https://github.com/ueberdosis/tiptap/blob/f988c605362293abf96961a290852a95de79ad61/packages/extension-code-block/src/code-block.ts#L231-L278
[docuTitle]: https://github.com/facebook/docusaurus/blob/c4a39d6c0cfd7148b818e1ddc7454cdd646817ba/packages/docusaurus-theme-common/src/utils/codeBlockUtils.tsx#L154-L156
[viteTitle]: https://github.com/vuejs/vitepress/blob/d97abcd484c74fc05447a2d3f9604c99a8d20725/docs/en/guide/markdown.md#L831-L852
[tanSticky]: https://github.com/TanStack/table/blob/58b1e09dfb5c28f8a0b207fa39942fb37459b683/examples/react/virtualized-rows/src/main.tsx#L145-L224
[pmTableArea]: https://github.com/ProseMirror/prosemirror-tables/blob/15b3ff572a87544629ae9fb77628a90b9adfce06/src/cellselection.ts#L52-L85
[pmTablePaste]: https://github.com/ProseMirror/prosemirror-tables/blob/d1411689ef3cf5871e80ce641e916755b4c29e08/src/input.ts#L138-L161
[lexTableArea]: https://github.com/facebook/lexical/blob/88719a40b320c9d690b083b1daabdf3c3faa567c/packages/lexical-table/src/LexicalTableSelection.ts#L456-L485
[tiptapGrid]: https://github.com/ueberdosis/tiptap/blob/8bcdaa33a636bdbca0793d94ae60f6b8af589342/packages/extension-table/src/table/table.ts#L584-L595
[markPDF]: https://github.com/marktext/marktext/blob/b35418715b83cc1f83b66014a1d12c52886966fb/packages/desktop/test/e2e/export-pdf.spec.ts#L141
[typoTSV]: https://github.com/typora/support.typora.io/blob/c30f50a05d48395da86273764b78c517e2dcb94d/_posts/new/2021-04-20-What%27s%20New-0.10.md#L88
[calcImport]: https://help.libreoffice.org/latest/zh-CN/text/shared/00/00000208.html
[powerQueryColumns]: https://learn.microsoft.com/zh-cn/power-query/choose-remove-columns
[openRefineImport]: https://openrefine.org/docs/manual/starting
[advancedTables]: https://github.com/tgrosinger/advanced-tables-obsidian/blob/e09856cd6d8ee6707ce8fe08da8aa5fda07ace03/README.md#how-to-use
[readerFold]: https://github.com/obsidianmd/obsidian-help/blob/7a9dfff360b586f3741fd43d1e6f04597fcc92cd/en/Editing%20and%20formatting/Folding.md
[recursiveFold]: https://github.com/microsoft/vscode-docs/blob/fcf3d42f7eb8a9d5ff935256a3881dd97f456194/docs/editing/codebasics.md#L408-L421
[obsTemplates]: https://github.com/obsidianmd/obsidian-help/blob/746bc2a1b2e9cb329038b9b2805ebc1ddf412bd7/en/Plugins/Templates.md
[obsDaily]: https://github.com/obsidianmd/obsidian-help/blob/746bc2a1b2e9cb329038b9b2805ebc1ddf412bd7/en/Plugins/Daily%20notes.md
[obsSearch]: https://github.com/obsidianmd/obsidian-help/blob/746bc2a1b2e9cb329038b9b2805ebc1ddf412bd7/en/Plugins/Search.md
[obsRecovery]: https://github.com/obsidianmd/obsidian-help/blob/746bc2a1b2e9cb329038b9b2805ebc1ddf412bd7/en/Plugins/File%20recovery.md
[vsSearch]: https://github.com/microsoft/vscode-docs/blob/98fd20ed40dfda56a143a4f10fa7f244e70ad07a/docs/editing/codebasics.md#search-across-files
[vsSelection]: https://code.visualstudio.com/docs/editing/codebasics#_find-in-selection
[vsGutter]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/browser/controller/mouseHandler.ts#L315-L334
[vsExpandLine]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/contrib/lineSelection/browser/lineSelection.ts#L19-L46
[vsDeleteLine]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/contrib/linesOperations/browser/linesOperations.ts#L508-L581
[vsCutLine]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/common/cursor/cursorDeleteOperations.ts#L235-L275
[vsPasteLine]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/common/cursor/cursorTypeEditOperations.ts#L734-L755
[vsInsertLine]: https://github.com/microsoft/vscode/blob/4014fa0c874a1db8ba2661ff441a66a432ac5977/src/vs/editor/contrib/linesOperations/browser/linesOperations.ts#L657-L707
[vsReplace]: https://github.com/microsoft/vscode-docs/blob/fcf3d42f7eb8a9d5ff935256a3881dd97f456194/docs/editing/codebasics.md#L297-L303
[vsReplaceSnapshot]: https://github.com/microsoft/vscode/blob/b0240f60656fe37fc6167eee950b95d4a526a178/src/vs/workbench/contrib/search/browser/replaceService.ts#L75-L88
[zedReplace]: https://github.com/zed-industries/zed/blob/cb38974d3f5cce7decb41cb55cef34ee4ffad113/crates/search/src/project_search.rs#L1438-L1482
[vsUndoGroup]: https://github.com/microsoft/vscode/blob/9e0a4779d26b5ed2873186c4be169a3cc68d0c4d/src/vs/platform/undoRedo/common/undoRedoService.ts#L853-L900
[vsSaveSelected]: https://github.com/microsoft/vscode/blob/3679134f53290a63581c4aeb3ba9a18f47e8698b/src/vs/workbench/contrib/files/browser/fileCommands.ts#L417-L443
[zedSave]: https://github.com/zed-industries/zed/blob/329ef4875474f3074993e546f7f64034836ef073/crates/workspace/src/workspace.rs#L4103-L4201
[vsDiff]: https://code.visualstudio.com/docs/sourcecontrol/staging-commits#_review-changes-with-the-diff-editor
[vsDiffLayout]: https://github.com/microsoft/vscode/blob/d994de31431a21bfc5513c7691c35cc433998713/src/vs/editor/browser/widget/diffEditor/diffEditorOptions.ts#L33-L53
[vsDiffText]: https://github.com/microsoft/vscode/blob/d87ba7d428102e7d9ec9da041586452781aa8e56/src/vs/editor/common/diff/defaultLinesDiffComputer/defaultLinesDiffComputer.ts#L116-L158
[vsDiffRange]: https://github.com/microsoft/vscode/blob/11fe9df7788629c0da1f8619c7d37d37bebfa0bc/extensions/git/src/commands.ts#L2033-L2048
[cmMerge]: https://github.com/codemirror/merge/blob/c3e7939dc9aa35196329f5128459b187aeb0cb0b/src/mergeview.ts#L21-L55
[cmRevert]: https://github.com/codemirror/merge/blob/d259d74f2a6b7db6112343c08d84525875b46278/src/unified.ts#L239-L249
[vsProfiles]: https://github.com/microsoft/vscode-docs/blob/98fd20ed40dfda56a143a4f10fa7f244e70ad07a/docs/configure/profiles.md
[obsStyle]: https://github.com/mgmeyers/obsidian-style-settings
[nnbm]: https://npp-user-manual.org/docs/searching/#manipulating-bookmarks
[minder]: https://github.com/phase1geo/Minder
[opml]: https://opml.org/spec2.opml?format=opml
[drawXML]: https://www.drawio.com/docs/manual/export/export-to-xml/
[drawPages]: https://www.drawio.com/docs/manual/pages/
[igRotate]: https://github.com/d2phap/ImageGlass/blob/a16ab3cff1344c87c183ea4437375071706bb91d/source/ImageGlass.Lib/Common/ServiceProviders/AppAPIs/AppAPIProvider.cs#L1972-L1984
[igSave]: https://github.com/d2phap/ImageGlass/blob/a16ab3cff1344c87c183ea4437375071706bb91d/source/ImageGlass.Lib/Common/ServiceProviders/AppAPIs/AppAPIProvider.cs#L459-L509
