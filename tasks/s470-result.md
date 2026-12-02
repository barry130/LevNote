# S470 · librsvg 隔离资格验证（R61-Q3）

日期：2026-12-01。状态：Linux 隔离实测完成，候选**不通过准入**。不涉及产品集成；`ErrPNGUnsupported`、产品依赖、接口与协议均未修改。独审者 X155，待独审；本报告不构成自审。

## 结论

锁定的本机候选是 Ubuntu 24.04.5 x86_64 的 `librsvg 2.58.0`，与 S467 用于生成参考图的版本相同。S467 具体通过 `frozen/tooling/audit-original.py::Reference` 以 Python `ctypes` 打开 `librsvg-2.so.2`，设置 DPI 并将文档绘制到 Cairo image surface，再从 Cairo 像素缓冲读回图像；没有使用 `rsvg-convert`。本次候选仍使用系统 `librsvg-2.so.2`，但由独立的受限子进程调用 C ABI，并由 Cairo 编码新 PNG。候选 PNG 是从冻结原 SVG 新生成的文件，未复制或重建参考图。版本相同和参考同源均未作为通过证据。

14 组 PNG 均完整解码且尺寸正确。按冻结度量并更正已知判定缺陷后：F4 **14/14 PASS**、F5 **14/14 PASS**、F6 **11/14 PASS、3 FAIL**、F7 **14/14 PASS**；F1/F2/F3 各 14 组均为 **REVIEW_REQUIRED**，等 Bodhi 控制器人工核验。F6 三项失败分别是 `drawio-prechange-96` 的 3 个 `Δα > 16` 像素，以及 `drawio-transparent` 96/192 DPI 的 146/420 个超差像素。未豁免 drawio-prechange，也未因参考图是 librsvg 生成而改变阈值。资格结论为**FAIL，不能产品准入**。

## 候选钉定

| 项 | 实测身份 |
|---|---|
| OS / 架构 | Ubuntu 24.04.5 LTS Noble / x86_64 |
| librsvg | 2.58.0；SONAME `/usr/lib/x86_64-linux-gnu/librsvg-2.so.2`，实际文件 `librsvg-2.so.2.50.0`，6,703,488 bytes，SHA-256 `81b5db4db32c47697c7b6d7432e541544342c97bc88173df9f18bb0679279c51` |
| Cairo | SONAME `/usr/lib/x86_64-linux-gnu/libcairo.so.2`，实际文件 `libcairo.so.2.11800.0`，1,321,832 bytes，SHA-256 `3144bd5935aee427d6c191b6b6d0ebf9010fb6320295a7f73edd276bc6993f2d` |
| 绑定和调用 | Python 3.12.3 `ctypes`；`rsvg_handle_new_from_data`、`rsvg_handle_set_dpi`、`rsvg_handle_render_document`；Cairo ARGB32 image surface 与 `cairo_surface_write_to_png`。绑定脚本 SHA-256 `e72517035cbcb567131f96f0ff6df93bfa82f599caaf9181539d3c83dd6d0384` |
| 其他资格工具 | Pillow 10.2.0、NumPy 1.26.4。子进程沿用 15 秒超时和 CPU、地址空间、文件大小限制；不是产品 worker 实现 |
| 字体 | 冻结字体原字节：Noto Sans CJK TTC 19,484,784 bytes（`b76b0433…541690a`）、Noto Color Emoji TTF 10,788,068 bytes（`93cdc4ee…f48a477`）、Liberation Sans TTF 410,820 bytes（`4659bc0c…7b144`）。独立 Fontconfig 配置只搜索该冻结目录；子进程映射审计确认未映射目录外字体 |
| 参考及输入 | 从 resvg 资格域复制的 frozen 材料逐文件复核原字节数和 SHA-256；7 SVG、已有 warning、14 张参考图、字体均未改。candidate 只读取源 SVG，warning 原字节与摘要记入每组记录 |

本机版本与 S467 的 librsvg 2.58.0 **一致**；候选实现绑定/PNG 输出封装不同，并非对 S467 参考输出的拷贝。隔离候选路径、哈希、完整版本和依赖锁定信息见 `.localtools/bodhi-continuation/a12-librsvg-qualification-20261201/candidate-pin.json`。第一轮尝试因参考消融进程的 Fontconfig cache 配置不全而中止，保留于 `runs-librsvg-01/` 且不参与结果；有效第二轮在候选与诊断消融两侧均固定字体配置，记录于 `runs-librsvg-02/`。

## 14 组 F1–F7

下表按顺序列 F1、F2、F3、F4、F5、F6、F7。每组原始行、PNG hash、完整解码和探针在 `runs-librsvg-02/`；审定视图在 `runs-librsvg-02/RESULT-adjudicated.json` 与 `adjudicated-01/`。

| 组 | F1 | F2 | F3 | F4 | F5 | F6 | F7 |
|---|---|---|---|---|---|---|---|
| mindmap-right-rich-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-right-rich-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-left-plain-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-left-plain-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-negative-unsafe-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-negative-unsafe-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-blank-long-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| mindmap-blank-long-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| drawio-prechange-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | **FAIL** | PASS |
| drawio-prechange-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| drawio-opaque-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| drawio-opaque-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS |
| drawio-transparent-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | **FAIL** | PASS |
| drawio-transparent-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | **FAIL** | PASS |

F6 实测数值（冻结规则：逐像素 `Δα ≤ 16`，`count(Δα > 16)=0`）：

| 组 | alpha MAE | `Δα > 16` 像素 | 结果 |
|---|---:|---:|---|
| drawio-prechange-96 | 0.0007873608 | 3 | FAIL，仍按合同保留并计入失败 |
| drawio-transparent-96 | 0.0467843597 | 146 | FAIL |
| drawio-transparent-192 | 0.0509973923 | 420 | FAIL |

其余 11 组超差像素为 0；14 组透明结构/角点检查和尺寸分别记录在逐组 JSON。`drawio-prechange-96` 输入的历史非法 paint 保持原样，未刷新 oracle、替换样本或调整门槛。

F4 的 96-DPI 半透明细箭头在原“共有平坦内部像素”筛选中没有可比像素，初始状态是 REVIEW_REQUIRED。随后对其实际 marker 贡献重跑差分探针：参考与候选贡献各 117 像素，重叠 117，重叠贡献上的 RGB/RGBA 不匹配均为 0；因此按补充像素度量改判 PASS。96/192 两组数值在 `f4-translucent-arrow-review.json`。这是新增度量证据，不是放宽阈值。

F5 已按 S467 指出的脚本误报口径修正：旧 `alpha==255` 分别找 dominant RGB 会把抗锯齿跨过 alpha 255 阈值误作颜色不同。现在只在双方共有的平坦近不透明区域比较 RGB；没有不透明填充内区的透明填充形状不要求虚构填色，另以共有近不透明描边采样并由独立 F6 检查 alpha。修正使用原有几何 1 CSS px、零越界块、相同内部颜色约束，无阈值变更；14 组 F5 均过。每个图形的可比较像素数、RGB 差数与类别在逐组 `shapes[].color_probe`。空文字段也修正了同类判定错误：reference-side 消融有差异、但移除候选空段时 RGBA 未变，不能据此判候选漏绘；两组误报改为 REVIEW_REQUIRED，并保留原逐组行以供追溯。非空文字仍须人工检查。

PNG 全部 14/14 经渲染器内校验并再次用独立 Pillow `verify()` + `load()` 完整解码；结果与 sha256、RGBA sha256、像素尺寸在 `runs-librsvg-02/independent-decode.json`。

## LGPL 与系统运行库闭包

候选 librsvg 的安装包版权文件将主体列为 **LGPL-2+**（不是把它误记为 LGPL-2.1+）；许可证文本和发行包版本按实际文件记录。共享栈主要组件为：

| 组件 | 实测 Linux 依赖族 | 版权声明所见许可族 |
|---|---|---|
| librsvg | librsvg-2 | LGPL-2+ |
| 绘制 | Cairo、Cairo-GObject、Pixman | Cairo 为 LGPL-2.1 或 MPL-1.1 双许可；Pixman MIT/X11 类 |
| GObject/文件与图像 | GLib/GObject/GIO/GModule、GDK Pixbuf | GLib LGPL-2.1+；GDK Pixbuf LGPL-2+ / LGPL-2.1+（另含许可文件） |
| 排版与字体 | Pango/PangoCairo/PangoFT2、Fontconfig、FreeType、HarfBuzz、FriBidi、Graphite2、Thai/DatTrie | 以 LGPL-2.1+、MIT/BSD、FTL 为主；Graphite2 可选 LGPL-2.1+ / MPL-1.1 / GPL-2+，发行选用与保留其可用许可文本需核对 |
| XML/编码/支撑 | libxml2、libpng、libjpeg-turbo、zlib、expat、brotli、bzip2、xz、PCRE2、FFI、ICU | MIT/ISC、libpng、IJG/BSD、Zlib、Expat、BSD、Unicode/ICU、public domain 等 |
| 系统/GIO/X 链 | libc/libgcc/libstdc++、blkid、mount、selinux、X11/XCB 家族 | LGPL/BSD/X11/MIT/public domain 等；`libblkid` 与 `libmount` 的库源码段声明 LGPL（util-linux 包整体包含 GPL 工具，不能把工具的 GPL 标签错套到这两个共享库） |

`runtime-system-libraries.json` 是 `ldd` 对 librsvg ELF 的递归运行时闭包：48 个已解析 ELF 路径、42 个 Debian 二进制包；每项含 soname 实际文件、hash、包/源版本、Debian copyright 标识与 copyright 文件摘要。`runtime-license-texts.json` 和 `licenses/runtime/` 冻结了相关包 copyright 与常用许可证文本。包版权文件记录可能涵盖同一源码包中未进入该共享对象的工具或可选代码；交付前应以选定 Windows 构建的实际 DLL 和各组件源文件许可逐一复核，不把 Debian Linux 清单冒充 Windows 闭包。

对 LevNote Go + MyGo Windows 的具体影响：

- 若用 CGO 动态链接 librsvg，至少要把 librsvg 和目标 Windows 构建实际需要的 Cairo/GLib/GDK-Pixbuf/Pango/字体/XML/编码 DLL 作为同一组受控运行库分发，处理加载路径、版本锁定、字体发现、崩溃/取消隔离；Go CGO 从关闭转为开启还会改变交叉编译器、构建环境和发布验证面。单加一个 `.dll` 不足以闭合运行时。
- 动态链接通常可让应用继续按 MIT 分发，但必须随包提供 LGPL 文本/版权通知、精确二进制对应的 librsvg 源码或有效书面要约，披露/提供对库的修改，并允许用户替换兼容共享库且不以技术限制阻止其调试修改版。实际 DLL 名称/ABI、加载位置、签名与安装器行为须验证替换可行。
- 若静态链接 LGPL 库，LGPL-2.1 §6(a) 通常要求提供足以让接收者重链接应用的目标文件/源材料与构建材料。产品源码虽可获得，不等同于已备好能重链接本次发行二进制的材料。当前环境没有 librsvg 开发头文件、pkg-config 元数据或 Windows 工具链，因此**静态链接在本机/本资格范围内不可行且未运行**；这不表示原则上无法为 Windows 单独建立静态 GTK/librsvg 工具链。工程上不应按静态方案预算或宣称合规。动态 DLL 路线更现实，但仍未做 Windows 实证。

Linux 实测闭包 54,654,264 bytes（48 ELF 文件，含 ICU 数据约 29 MiB；包含 Linux 平台库），可作体积参照，不能直接作为 Windows 包体积。冻结字体另为 30,249,672 bytes。Windows 预计 DLL 家族包括 librsvg、Cairo/GObject、GLib/GObject/GIO/GModule、GDK Pixbuf、Pango 三库、libxml2、Fontconfig、FreeType/HarfBuzz/FriBidi/Graphite2、Pixman、PNG/JPEG/zlib/expat/brotli、intl/iconv/ffi/pcre2 与相应 mingw runtime；Windows 的 Cairo 后端可能去掉 X11 ELF 闭包，其他版本和依赖也不同。DLL 集、DLL 总体积、安装包和分发 ZIP 净增量均 **NOT_RUN**，不以 Linux 闭包数冒充结果。体积估算口径为“实际目标构建完整传递 DLL 集的未压缩文件大小 + 明确新增字体 + 安装器/资源文件”，压缩增量则对同一基线与相同压缩参数的实际包逐文件及整体比较。

同基线 Windows 测量方法：固定同一提交、Go 工具链、打包器、WebView2 策略、默认字体和资源；先打不含 rasterizer 的基线，再打候选，解包到两个干净目录。生成相对路径/长度/hash manifest，分列新增 DLL、字体、helper 和重复库；报告安装树文件字节总和及实际签名后安装程序/ZIP 字节差。再按相同压缩级别独立压缩两树，记录净增量；不得将缓存、符号或临时文件混入一边。

## REVIEW_REQUIRED / NOT_RUN

- **REVIEW_REQUIRED：** 所有 14 组 F1（文字段完整度）、F2（逐个汉字 glyph/位置）、F3（emoji/符号与混排）。具名人工核验由 Bodhi 控制器在交件后执行；F1–F3 原始文字/码点/探针在 `runs-librsvg-02/<group>.json` 的 `runs`、`characters`、`symbols`。逐段左右对照图和逐字裁图在 `runs-librsvg-02/review-panels/`；冻结原始参考在 `frozen/references/`，候选 PNG 在 `runs-librsvg-02/renders/`。按每组 JSON 的索引顺序核对，不以探针代替人工通过。
- **REVIEW_REQUIRED：** X155 独立审查；重点复核候选/参考同源隔离、F5 修正口径和输出，以及 F6 三项失败是否与冻结度量实现一致。X155 不由本会话替代。
- **NOT_RUN：** 原生 Windows 运行、Windows 字体与 DLL 发现、Go CGO 构建、DLL 替换测试、签名/安装器行为、静态链接、真实 Windows 安装目录和分发包体积增量。没有 Windows 环境或目标 DLL 闭包，故不填通过值。
- **NOT_RUN：** 产品接入、worker/CGO 生命周期、产品错误映射、取消/发布和 `ErrPNGUnsupported` 变化；这些不属于授权范围。
- **不准入原因：** F6 有 3 组实测超阈值；即使其余度量通过，且人工 F1–F3 尚待核验，也不能准入。

## 产品边界与哈希/Git 证据

本会话创建/写入路径限于 `.localtools/bodhi-continuation/a12-librsvg-qualification-20261201/` 和本报告；没有执行任何产品源码写操作。任务开始前已保存 `product-before.json`、`git-status-before.txt`、`git-head-before.txt`；结束检查保存 `product-after.json`、`git-status-after.txt`、`git-head-after.txt`。HEAD 起止相同：`43057c5b656b51edf882fd50694e49fdc81276e2`。但产品树**不能宣称相对任务开始零变更**：两次哈希清点间观察到 8 个 native mindmap tag/reorder 文件变化（新增 5 个、修改 3 个），逐路径前后摘要在 `product-after.json`；变化发生于此次受限写域之外，本报告无法归属其写入会话。初始工作区本来已有未提交/未跟踪内容，status 原件也保留。最终 Git 状态须按证据文件复核，不把这些外部变化混入 librsvg 交付。

## 证据导航

- 候选 pin：`.localtools/bodhi-continuation/a12-librsvg-qualification-20261201/candidate-pin.json`
- 冻结输入与参考：`.../frozen/MANIFEST.json`（逐文件 sha256）
- 有效运行与候选图：`.../runs-librsvg-02/`
- 审定逐组结果：`.../runs-librsvg-02/RESULT-adjudicated.json`、`.../runs-librsvg-02/adjudicated-01/`
- 原逐组运行行：`.../runs-librsvg-02/<sample>-<dpi>.json`；原摘要重建与改判账：`RESULT-raw-reconstructed.json`、`RESULT-adjudicated.json`
- 依赖闭包/许可：`.../runtime-system-libraries.json`、`runtime-license-texts.json`、`licenses/runtime/`
- 产品开始/结束摘要与 Git 状态：`.../product-before.json`、`product-after.json`、`git-status-before.txt`、`git-status-after.txt`
