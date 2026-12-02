# X157 独立复审结果（R62-乙 / S472+S472b）

**无法写入 `tasks/x157-result.md`：当前沙箱只读。** 以下为该报告全文。本轮未运行 Go；只读检查了证据文件，并用域内 Python 复算参考重放、RGBA/F6 度量、renderer 收据及 ELF 闭包。

## 逐项结论

1. **PASS — 候选路径与变量纪律。** `render_candidate.py` 与 S470 绑定源码哈希一致，S470 candidate 与 wrapper pin 一致；实际 diff 与 `font-only-harness.diff`、`wrapper-path-only.diff` 逐字相符。差异限于 Fontconfig 配置、字体搜索目录与 HOME 等字体环境，以及 wrapper 指向本轮副本的路径；librsvg/Cairo 调用、surface、PNG 编码路径未变。S470 的原始 pin 文件未改写。

2. **PASS — 参考侧可核性与本机字体隔离。** 37 个 Fontconfig 配置文件的快照、当前文件与哈希相符；1,849 个字体文件的路径、大小、摘要均可核，均位于 `/usr/share/fonts`。参考默认环境与候选显式 `/etc/fonts` 环境的 Fc 查询链相同；我独立重放 14 组参考，全部与冻结参考 RGBA 相同。U+1F642 的查询首选与候选映射均指向 `/usr/share/fonts/truetype/noto/NotoColorEmoji.ttf`、index 0，10,788,068 B，SHA-256 `93cdc4ee…f48a477`；候选实际映射字体均有 pin。

   **限定：** `reference-actual-fonts.log` 中的 Pango trace 来自随后以 SIGSEGV 结束的 trace 进程；不能称为与失败记录无关的独立证据。该记录并不完整。本结论不把它作为必要依据：Fc 查询、候选映射、字体字节 pin 和参考 replay 可独立核验，但 reference 侧“实际加载字体”的 trace 仍只能算部分观察。

3. **PASS — RGBA 与 F6 独立复算。** 14 组候选与冻结参考均逐像素、逐通道相等；抽查范围包括此前失败的三组与 🙂 样本组。14 组候选 PNG 均完整解码、文件 SHA 与记录相符，且均非参考 PNG 的字节副本。PNG chunk 结构显示编码容器不同，例如候选含 `bKGD`、IDAT 分块不同；这与解码像素完全相等一致。

   我在旧 S470 字体配置与本轮对齐字体配置下重放三组 F6 样本。旧配置复现 `drawio-prechange-96` **3**、`drawio-transparent-96` **146**、`drawio-transparent-192` **420** 个 `Δα>16` 像素；对齐配置三组均为 **0**，且与冻结参考 RGBA 完全相等。因此残差变化可复现归因于字体环境条件变化，没有豁免旧门限、换样本或更新 oracle。

4. **PARTIAL — 收据复用口径准确，复用行为与恢复记录可核。** 184 条初始收据全部通过源文件、PNG、RGBA 摘要及解码复核；但报告对它们的分组描述不准确：其中 **140 条**来自六个完整组，另 **44 条**来自中断的 `mindmap-blank-long-96` 探针。S472b 将后 44 条作为已有收据复用，继续生成缺失项目；最终共有 668 条成功收据，对应 668 张输出 PNG。收据所列调用均绑定到本轮冻结输入及候选路径，版本为 2.58.0。

   `s472b-recovery.json` 与原件相符：被中断探针的原日志为零字节，没有原 PNG 或 JSON 收据；恢复结果另用 `-s472b-recover-01` 命名并成功完成，未覆盖旧片段。SIGSEGV trace 的失败事实确实保留；如第 2 项所述，报告仍把失败进程写出的部分 trace 内容作为参考侧 trace 引用，这项证据应明确标作不完整，不能描述为独立于失败记录。

5. **PASS — 闭包补列与算术。** `readelf` 确认 `librsvg` 的 `DT_NEEDED` 含 `ld-linux-x86-64.so.2`。新增项 236,616 B、SHA-256 `5fc09408…6952cc3f`；与原 48 个 ELF 相加为 **49 个、54,890,880 B**，包数仍为 42。S470 原始 `runtime-system-libraries.json` 与 S470 域内原文件逐字节相同。

6. **PASS（带范围说明）— 度量口径、产品边界及声明边界。** `mindmap-right-rich-96` 的 F4 `REVIEW_REQUIRED` 保留符合原规则：96 DPI 共同贡献各 117 像素，但没有可比较的平坦内部像素；192 DPI 有 77 个可比像素且颜色差为 0。未臆造 96 DPI 的颜色结论。Bodhi 的新核验将 F1–F3 判为 **14/14 PASS**：三组 96 DPI 样本本轮直接复看，其余组凭 RGBA 与曾人工查看的冻结参考逐点相同核验，并在记录中说明了覆盖方式。S472 报告开头的“F1–F3 待核验”已被这份具名核验更新；历史 R61 记录中的 U+263A 错误，在该历史记录的勘误中已有更正。

   S472b 前后 573 个产品文件的路径、大小和 SHA-256 一致；当前逐项复核也相符。HEAD 前后及当前 HEAD 均为 `43057c5b656b51edf882fd50694e49fdc81276e2`，Git status 前后字节一致。报告仍应收窄“184 条都属于六个完整组”的说法，并把 SIGSEGV trace 作为部分失败记录而非独立完整依据；这些是证据表述缺陷，不影响上述独立像素复算。

## 两层结论

**S472/S472b 工作合格性：有条件通过。** 核心变量对齐、完整参考 replay、14 组像素同一、F6 残差复现归零、ld-linux 补列及产品树零写入均通过复核。收据分组描述需要更正；reference Pango trace 需明确标为 SIGSEGV 前产生的部分输出，不能宣称完整或独立。

**本轮证据是否足以向 Root 重新请示 librsvg 准入：足以重新请示；不构成准入结论。** Bodhi 已完成 F1–F3 具名核验，F4 保留项符合原口径；14 组 RGBA 与冻结参考完全相同，旧 F6 三项在同样本、同门限下随字体环境对齐归零。请示材料应保留第 2、4 项的限制说明，并由 Root 决定是否准入。Windows DLL 闭包、Windows 实包增量与产品集成仍为 `NOT_RUN`，本轮不对此作通过判断。