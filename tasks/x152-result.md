**X152 独立复审结论：整体 FAIL，不准入。** 报告已完整写在下方；当前文件系统为只读，因此无法写入 `tasks/x152-result.md`。复算只读 PNG、JSON、源码和许可证材料，未运行 Go。

| 核验项 | 判定 | 复核结论 |
|---|---|---|
| 1. F4：mindmap-right-rich 两档 | **PASS（缺陷定性成立）** | 独立消融复算确认，全透明 stroke 的 marker 参考贡献为 0 px，候选在 96 DPI 多出 110 px、192 DPI 多出 406 px。192 DPI 半透明 `context-stroke` 有 75 个共有平坦像素颜色不匹配：参考主值 `(143,159,175)`，候选 `(18,52,86)`。锁定的 usvg 源码 `style.rs:165–169` 对 `ContextStroke` 复制 paint 与 context，却未复制 stroke opacity；它与像素证据相符。F4 的 (a) 类候选缺陷成立。 |
| 2. F6：drawio-transparent 两档 | **PASS（FAIL 证据复算无误）** | 按 `Δα > 16` 逐像素复算并与逐坐标 CSV 对照：96 DPI 为 **387** 个超差像素，192 DPI 为 **1,071** 个。合同要求超差数为零；低 MAE 不能抵销局部超差，(a) 类候选差异定性成立。 |
| 3. F5：脚本误报 | **PASS（脚本缺陷及候选通过证据成立）** | `qualify.py:363–366` 的 `alpha==255` 主色口径会在参考无不透明像素、候选因抗锯齿出现不透明像素时造成颜色比较误报。shape 6 的 bbox 相同，容差外缺块/多块均为 0，共同可比描边像素 RGB 无差异；按合同该图形通过 F5。原始 `FAIL` 账本保留是正确做法，不应改写。 |
| 4. F6：drawio-prechange-96 | **FAIL（不同意 S467 的 (b) 类定性；裁定 iii）** | 复算确认参考和候选均为 495×195。**参考并非全画布 alpha=217**：95,535 个像素 alpha=255，只有顶、底两行共 990 个像素 alpha=217；候选相应边缘像素 alpha 为 191/192。超差数为 990、最大差 26、MAE 0.261538；超差集中在上下边缘，去文字后仍存在。非法 paint 的确存在，但在内存中将其替换为有效黑色 paint 后，librsvg 输出逐 RGBA 与原参考相同，因此当前证据没有证明非法 paint 导致这项差异。该冻结样本属于合同的原样本集合，合同明确要求保留历史非法 paint 样本，并未给它豁免 F6 的逐像素规则。故裁定 **(iii) 要求候选复现 oracle 行为**：保留 FAIL 原记录，不排除此组，也不把它改成专门负例。 |
| 5. 许可证闭包 | **PASS（inventory 完成；不构成许可准入）** | 独立核对锁文件 SHA-256 与 Cargo metadata：52 个包全部对齐，其中本地根包 1 个、第三方 registry crate 51 个；依赖图 normal/build 可达集合也为 52。核对了 100 份许可证/版权文本的摘要与副本；未发现 copyleft 表达式，51 个第三方 crate 均有 SPDX expression 和至少一份文本。`unicode-properties 0.1.5` 的 `(MIT OR Apache-2.0) AND Unicode-3.0` 额外条件记录如实，相关文本已留存，仍需发行审查。清单中的 `INVENTORIED_REVIEW_REQUIRED` 边界正确：盘点完成不等于法律审核或许可批准。 |
| 6. 总口径 | **PASS** | 14/14 PNG 完整解码，F7 尺寸 14/14 通过；F4、F5、F6 原始 FAIL 数与真跑账本相符；F1–F3 仍全部 `REVIEW_REQUIRED`；Windows 仍 `NOT_RUN`。按本复审对 prechange-96 的裁定，F6 三组 FAIL 均未获豁免。整体 **FAIL，不准入**，与 S467 的资格建议一致。 |

本次复核的关键修正是第 4 项：S467 报告称参考图“整张画布 alpha=217”与 PNG 证据不符；并且对非法 paint 的因果解释未获验证。修正这一定性不会改变整体 FAIL，也不改变“不授予产品准入”的结论。