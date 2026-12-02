# S472 / S472b · librsvg 字体隔离轮报告（R62-乙）

日期：2026-12-01。结论：字体变量对齐后，14/14 候选完整解码图与冻结参考图的 RGBA 像素逐点完全相等；原 F6 三组残差在此对齐条件下均归零。字体侧的字形分歧消失。F1–F3 仍标 `REVIEW_REQUIRED`，待 Bodhi 对 14 组做具名人工核验；本报告不代替该核验或 X157 独审，也不签发产品准入。Windows 闭包和 Windows 实包增量 `NOT_RUN`。

## 1. 接续盘点与补缺账

S472 停点的在制品盘点已先做字节与身份核验，清单为域内 `s472b-initial-inventory.json`。冻结输入 MANIFEST 的 38 项全部通过字节数/SHA-256 校验；S470 harness 的复制 pin 及候选 pin 可核。参考快照已有 37 份 Fontconfig 配置文件（配置文件本体及快照哈希核对一致）、1,849 个系统字体文件的路径/摘要、fallback 链、环境变量和 14/14 组 reference replay RGBA 与冻结参考相同。原参考侧 Pango trace 日志记录 U+1F642 使用 Noto Color Emoji。S472 原 `font-trace-run.log` 以 SIGSEGV 11 结束，原记录保留；它不是完整追踪证据。

渲染盘点按冻结清单 7 个样本 × 96/192 DPI 共 14 组逐组核对：

| 样本 | S472 已完整逐项判定、复用 | S472 停点部分/缺失 | S472b 处置 |
|---|---|---|---|
| mindmap-right-rich | 96、192 | — | 复用两组 JSON 和收据 |
| mindmap-left-plain | 96、192 | — | 复用两组 JSON 和收据 |
| mindmap-negative-unsafe | 96、192 | — | 复用两组 JSON 和收据 |
| mindmap-blank-long | — | 96 有 PNG 与探针碎片，未有逐组 JSON；192 尚未完成 | 保留旧片段；完成两组逐项审计 |
| drawio-prechange | — | 96、192 | 新做两组 |
| drawio-opaque | — | 96、192 | 新做两组 |
| drawio-transparent | — | 96、192 | 新做两组 |

六组已有 JSON 共含 184 个已完成的 renderer 调用收据。其命令、冻结 SVG 摘要、输出 PNG 摘要、尺寸和独立完整解码均逐项复核通过；这些组六组均未重新渲染。blank-long 96 的中断字符探针原日志为零字节且没有 PNG/JSON 收据，不能视为完成。为不覆盖在制品，恢复重做仅将该探针写到 `*-s472b-recover-01` 新名字，旧零字节日志留存并在 `s472b-recovery.json` 记明原因。其余缺项沿用同一个 `qualify.py` 的判定函数和同一个 candidate，仅通过 `resume-s472b.py` 跳过已核收据并继续生成；没有另起 harness。最终 14 组均有逐组 JSON 与完整渲染记录。

闭包补列此前尚未做。现已加入 `ld-linux-x86-64.so.2` 的独立补充条目并重算；S470 的原清单文件未改写。参考/字体比对和闭包证据分别见 `font-alignment-s472b.json`、`closure-s472b.json`。S472b 补缺后的 14 组逐点 RGBA 对照见 `rgba-reference-equivalence-s472b.json`。

## 2. 变量对齐与 U+1F642

| 变量 | 参考侧：S467 Reference 实际默认环境 | 候选侧：固定 S470 绑定/渲染/PNG 路径 | 核验结果 |
|---|---|---|---|
| Fontconfig 配置 | `FONTCONFIG_FILE/PATH` 未设置；FcConfig 实测加载 37 个文件。主入口 `/etc/fonts/fonts.conf`，快照及每个文件 pin 在域内。`HOME=/home/hatch`；`XDG_CACHE_HOME` 指向本资格域 cache | 显式 `/etc/fonts/fonts.conf`、`/etc/fonts`；相同 HOME 与资格域 cache | 输入候选渲染时显式设定的值与参考实测主配置相同；全链配置快照可核 |
| 字体目录/文件 | Fontconfig 实测 1,849 个文件，包含 `/usr/share/fonts` 及用户/系统目录 | renderer 收据确认仅从 `/usr/share/fonts` 映射字体；本次所有实际映射字体均属于参考侧系统字体域 | 候选字体搜索范围受限于参考系统字体目录；冻结字体逐文件 pin 可核 |
| fallback | `Arial,sans-serif` 与 SVG 中实际自定义 family 的 Fc 查询记录在 JSON；U+1F642 的字符查询首选 Noto Color Emoji | 同一 Fontconfig 文件/目录及当前系统文件；相同查询首选 Noto Color Emoji | 两侧 emoji 实际字体匹配一致 |
| U+1F642 实际字体 | `Noto Color Emoji`, index 0；`/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf`，10,788,068 B，SHA-256 `93cdc4ee9aa40e2afceecc63da0ca05ec7aab4bec991ece51a6b52389f48a477`。`reference-actual-fonts.log` 的原路径 Pango 追踪含 U+1F642 | 同一字体路径与 index；SHA-256 与左侧相同。候选实际加载字体路径见逐次候选映射收据；Fontconfig 字符查询亦指向该文件 | 字体身份和字节一致 |
| CJK / Arial 替代 | 实测 fallback 查询与加载记录显示 Noto Sans CJK JP（TTC）及 Liberation Sans；冻结 Noto CJK TTC 为 19,484,784 B，Liberation Sans 为 410,820 B | S472b renderer 日志中的实际映射字体落在相同 `/usr/share/fonts` 域；冻结字体字节 pin 未变 | 未引入候选专有字体副本或不同 font bytes |

原 `s470-fonts.conf` 把字体搜索限制到 S470 冻结的三字体目录，并显式设置 Arial/sans-serif 的 prefer 顺序；它与本轮确认的参考默认系统环境不同。本轮只改变此前这组字体环境变量，候选 ctypes 调用、librsvg 2.58.0、Cairo surface 与 PNG 编码均沿用 S470 pin。参考新配环境直接重放 14 组时，解码 RGBA 与冻结参考 14/14 完全相同。候选对齐环境独立生成 14 张新 PNG，再与冻结参考逐像素比较也为 14/14 完全相同；PNG 文件字节摘要不同是编码容器字节差异，解码像素相等，不是复制参考 PNG。由同一候选 renderer 的前后变量差异及 reference replay 闭环支持：此前字形分歧随字体配置/回退顺序对齐而消失。修复 trace 的尝试仍 SIGSEGV，故没有将失败的 LD_PRELOAD 日志当依据；结论依赖可核的原路径 U+1F642 trace、Fc 实测查询、字体字节 pin 和逐像素对照。

## 3. 14 组逐项结果

F1–F3 是探针，不是人工字形验收。每组各自保留 `REVIEW_REQUIRED`，等待 Bodhi 具名核验段落完整性、汉字字形/位置、emoji/符号顺序与混排；逐组 JSON 和裁切面板给出核验材料。不能将 14/14 像素相等误写成已经完成了合同要求的人工签核。F4–F7 按原合同逐组判定：

| 组 | F1 | F2 | F3 | F4 | F5 | F6 | F7 | F6 `Δα>16` 像素 / alpha MAE |
|---|---|---|---|---|---|---|---|---:|
| mindmap-right-rich-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | 0 / 0 |
| mindmap-right-rich-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-left-plain-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-left-plain-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-negative-unsafe-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-negative-unsafe-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-blank-long-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| mindmap-blank-long-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-prechange-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-prechange-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-opaque-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-opaque-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-transparent-96 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |
| drawio-transparent-192 | REVIEW_REQUIRED | REVIEW_REQUIRED | REVIEW_REQUIRED | PASS | PASS | PASS | PASS | 0 / 0 |

汇总：F4 13 PASS / 1 REVIEW_REQUIRED（right-rich-96 的 marker 无可比较平坦内部贡献像素，依原规则不臆造颜色结论）；F5 14/14 PASS；F6 14/14 PASS；F7 14/14 PASS。F6 逐组 alpha MAE 全为 0，超阈像素全为 0。S470 的历史 F6 残差 `drawio-prechange-96: 3`、`drawio-transparent-96: 146`、`drawio-transparent-192: 420` 是未对齐字体域的旧结果；本轮没有豁免旧门限、没有替换样本或 oracle，而是依据冻结参考执行字体对齐后的新独立对照。所有 14 组候选 RGBA 与冻结参考逐点相等，故这三项残差在对齐后消失。没有把“小像素数”用作解释。

## 4. 闭包更新

| 项 | 原 S470 | 补列后 |
|---|---:|---:|
| 已解析 ELF 文件 | 48 | 49 |
| Debian 二进制包 | 42 | 42（新增 loader 属于已计数的 `libc6:amd64`） |
| 文件字节总数 | 54,654,264 | **54,890,880** |

新增 `/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2`，236,616 B，SHA-256 `5fc0940888e9d2e1a00e66d6b1a559c36364ee867683652e1074fa576952cc3f`；包 `libc6:amd64 2.39-0ubuntu8.12`。这是 `librsvg` ELF 的 `DT_INTERP` 动态加载器，原 48 项 `ldd` 闭包没有列出；因此新总数增加 236,616 B。该数是 Ubuntu Noble x86_64 Linux 闭包，不能代表 Windows DLL 集或包体积；Windows 闭包、打包及净增量均 `NOT_RUN`。

## 5. 资格、产品边界与审查

在 R62-乙范围内，字形分歧消失；对齐后的 candidate 与冻结参考 14/14 RGBA 完全相等，F6 合同残差归零。故可把本轮证据交由 X157 独立复审，并在其完成后**重新请示资格准入**；本报告自身不签准入。F1–F3 具名人工核验尚未完成，不得宣称整套 14 组内容验收已关闭。

产品树零写入已核：S472b 开始/结束时六个 Go 产品根共 573 文件的路径、大小和 SHA-256 完全一致；Git HEAD 前后均为 `43057c5b656b51edf882fd50694e49fdc81276e2`，porcelain 状态字节数相同。报告及补充证据均在授权报告/隔离域；没有改产品源码、依赖或错误协议。原资格域、S470 原始闭包、参考图和冻结输入均未改写。


---

## 勘误（X157 复审后追加，2026-12-01，不回改上文）

1. **收据分组描述更正**：上文「六组已有 JSON 共含 184 个已完成的 renderer 调用收据」分组不准确——184 条中 **140 条**来自六个完整组，另 **44 条**来自被中断的 `mindmap-blank-long-96` 探针（S472b 作为已有收据复用续跑）。复用本身经 X157 逐条复核成立，最终 668 条成功收据对应 668 张输出 PNG。
2. **参考侧 Pango trace 证据等级更正**：`reference-actual-fonts.log` 的 trace 内容由随后以 SIGSEGV 结束的进程写出，属**失败进程的部分输出**，不得称独立或完整证据。本轮结论不依赖它：Fc 查询链、候选实际映射、字体文件字节 pin 与参考 replay 14/14 同一性可独立核验（X157 已复算）。
