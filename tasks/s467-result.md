# S467 · resvg 真跑结果分解与许可证闭包盘点（R59-Q1 续）

日期：2026-12-01。复核对象：S466 隔离 POC `a12-resvg-qualification-20261201`；候选 resvg 0.45.1；本次审阅者 S467，独审者 X152（待审）。产品准入：**未授予**。

## 结论

Linux 真跑 14/14 PNG 均完整解码，尺寸 F7 为 14/14 PASS。逐项复核后，存在 resvg 候选的真实 F4 缺陷（透明 marker 被画出，以及半透明 `context-stroke` 丢 alpha）和真实 F6 alpha 超差（drawio-transparent 两档）；整体仍 **FAIL，不能准入**。F5 唯一失败是 `qualify.py` 的颜色判定缺陷，按冻结合同的可比像素重算后该 shape 的几何与颜色证据通过。drawio-prechange-96 的 F6 失败来自历史非法 paint 与参考渲染全画布 alpha 异常，分类为参考口径问题；该组不应独立用于否决候选，但必须保留记录并交 X152 判定如何处置，不得改样本或阈值。

Cargo `metadata --locked --offline` 独立解析锁文件闭包 52/52（含本地 POC 根包，51 个 registry crate），锁文件 SHA-256：`5bd7e17b557ccce370569bb8cf02ff7e598522c907f8a72615402810924873ef`。未发现 GPL/LGPL/AGPL/SSPL 或其他 copyleft 表达式；50 个第三方 crate 仅列宽松 OSI 许可选项，另有 `unicode-properties 0.1.5` 的 `(MIT OR Apache-2.0) AND Unicode-3.0`，其中 Unicode-3.0 是额外的宽松但非 OSI 批准条件。第三方 crate 的 SPDX、文本文件与摘要均在机器清单中，法律/再分发批准仍未作出。

## F4/F5/F6 逐项 FAIL 定性

合同阈值来自冻结合同 §4.5–4.7：marker 不透明内部 paint 精确一致、全透明 marker 零贡献；几何为 1 CSS px，容差外缺块/多块为零；F6 每像素 `Δα ≤ 16`，`count(Δα > 16)=0`。未更改阈值。参考 PNG 与 librsvg 2.58.0 重放 14/14 均逐 RGBA 相等（见 `s467-analysis/metrics.json` 的 `oracle_replays`）；这验证参考身份，不证明其对非法 SVG paint 的行为具有规范性。

| 组 × 门 | 定性 | 逐项数值证据与结论 |
|---|---|---|
| `mindmap-right-rich-96` × F4 / arrow 0（stroke `#00000000`） | **(a) 候选缺陷** | 参考去 marker 的可见贡献 **0 px**；候选额外 **110 px**，bbox `[201,71,216,83)`。合同要求 0，实际超 110。 |
| `mindmap-right-rich-192` × F4 / arrow 0（stroke `#00000000`） | **(a) 候选缺陷** | 参考 **0 px**，候选额外 **406 px**，bbox `[401,142,431,166)`；合同要求 0。 |
| `mindmap-right-rich-192` × F4 / arrow 1（stroke `#12345678`） | **(a) 候选缺陷** | 几何单项通过：bbox 边误差 1 px、容差外漏/多均 0；但 75 个共有平坦内部像素 RGB 不同，精确颜色条件要求 0 mismatch。参考像素主值 `(143,159,175)`，候选 `(18,52,86)`；参考是半透明 paint 合成色，候选是源色。候选源码中的 usvg `style.rs:165–169` 对 `ContextStroke` 只复制 `s.paint`/context，未复制 stroke opacity（定位依据是锁定 crate 源码；PNG 度量是实测）。 |
| `mindmap-right-rich-96` × F5 / shape 6（透明 fill、1.5 px stroke） | **(c) POC 判定缺陷** | 脚本 `qualify.py:363–366` 以 `alpha==255` 像素分别求 dominant RGB 后比较。参考该 shape `alpha_max=254`、不透明像素 0；候选因抗锯齿有 16 个 alpha=255 像素，于是脚本以“参考无不透明 RGB”对“候选有不透明 RGB”报错。合同几何实际 bbox 两侧均 `[215,115,309,157)`，容差外缺/多 0；共同 `alpha>240` 的 16 像素 RGB 全部精确相等 `(95,130,120)`。shape 本身透明填充，没有需比较的填充内部。故不能把此项算作候选 F5 缺陷；按可比描边像素结果为 PASS。脚本的独立 `alpha==255` 口径不能满足这里的抗锯齿形状。 |
| `drawio-prechange-96` × F6 | **(b) 参考口径问题** | 算法照合同算出 `Δα>16` **990 px**、最大差 26、alpha MAE 0.261538；全部位于整张画布，顶行 495/495、底行 495/495，去文字后仍为 990。输入根背景 paint 原字节为非法值 `#fff & "bg" <paint> 'x' 🙂`（XML 转义见 frozen SVG）；参考在整张 495×195 画布每个像素 alpha=217，候选为 191/192。这是 malformed paint 下 oracle 全画布不透明度/实现细节的系统性差异，不是透明结构或局部内容 alpha。合同 §4.7 与冻结合同明确标记该样本的历史非法 paint 必须保留；这份参考不适宜套用正常 alpha 保真数值门。样本与 FAIL 原件仍保留，不改为 PASS 或调阈值；由 X152/R59 决定该 gate 排除、改为专门负例，或要求候选复现 oracle 行为。 |
| `drawio-transparent-96` × F6 | **(a) 候选差异，超过合同** | `Δα>16` **387 px**（阈值 0），max 89，MAE 0.153803，bbox `[219,33,455,161)`；角 alpha 均 0，透明结构成立。参考/候选 alpha 计数：zero 111337/111491，partial 2820/2024，opaque 29267/29909。去文字后仍有 205 个超差像素；其余与文字像素变化有重叠，说明差异并非只由字形探针造成。 |
| `drawio-transparent-192` × F6 | **(a) 候选差异，超过合同** | `Δα>16` **1071 px**（阈值 0），max 70，MAE 0.092173，bbox `[46,46,951,529)`；角 alpha 均 0。参考/候选 zero 446953/447614，partial 4916/3940，opaque 121827/122142。去文字后仍有 688 个超差像素。 |

F6 的 alpha 超差像素逐个坐标、参考/候选 alpha 和 delta 已写入 `s467-analysis/drawio-*-alpha-over16.csv`；热图为同目录 `*-alpha-delta.png`。透明样本对照显示这是可定位的部分透明边缘/覆盖区域差异，而非全页铺底：合同绝对规则仍是 0 个超差像素，低 MAE 不能抵销这些局部失败。

真跑逐项结果与简报“失败集中于 drawio”不符：实际 F4 两个失败组均为 `mindmap-right-rich`，F5 唯一失败组也是 mindmap；drawio 只有上述 F6 三个失败组（其中 prechange-96 的参考异常待裁定）。`runs-real-01/RESULT.json` 原账总计 F4 FAIL 2 组、F5 FAIL 1 组、F6 FAIL 3 组。

## Cargo 许可证闭包

清单：[`closure-license-inventory.json`](../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/closure-license-inventory.json)。逐 crate 的名字、锁定版本、SPDX expression、license/copying/notice 文本文件存在性、文本 SHA-256、manifest SHA-256 均在其中；找到的 100 个许可证/版权文本文件副本保存在该隔离域 `licenses/crates/<name>-<version>/`。核验方式是调用隔离工具链 Cargo 1.100.1 的 `metadata --locked --offline --format-version=1`，从根节点遍历 normal/build 依赖边，与 `Cargo.lock` 52 个 package 对齐；未运行联网解析。工具链 rustc 1.100.1。分类：

- 本地 POC 根包 1 个，不是第三方闭包许可项，manifest 未声明 license。
- 第三方 registry crates 51 个：50 个表达式可选 MIT/Apache-2.0/BSD-2-Clause/BSD-3-Clause/0BSD/Zlib 宽松许可；1 个为 `unicode-properties 0.1.5`，表达式含额外 Unicode-3.0 条件。
- 51/51 第三方 crates 均有 SPDX expression 和至少一个上游许可/版权文本文件；缺失数为 0。**GPL/LGPL/AGPL/SSPL 及其他 copyleft 命中数为 0。** `resvg 0.45.1` 与 `usvg 0.45.1` 上游 manifest 均声明 `Apache-2.0 OR MIT`；此前草案称其 MPL-2.0 与该锁定版本 manifest 不符，应以本次留档 manifest/license 为准。

这是供应链材料盘点，不是法律意见或分发批准。Unicode-3.0 文本与通知要求需在发行审查中显式复核；字体是独立资产，不能并入 crate 许可结论。

## 资格状态建议

- **可记录通过：** 14/14 完整解码、F7 精确尺寸 14/14；Cargo 解析闭包及文本收集完成。F5 对应 shape 的候选度量可按合同判通过，但 `qualify.py` 当前 F5 FAIL 记录须保留并标成 POC oracle 缺陷，不能篡改原运行结果。
- **阻断：** F4 两个候选组（覆盖 3 个箭头失败）；F6 drawio-transparent 两档；drawio-prechange-96 的 F6 参考口径待 X152 裁定。F1/F2/F3 的 14 组仍全部 `REVIEW_REQUIRED`，须人工确认文字、逐字 glyph 与混排；不能仅凭探针记 PASS。
- **许可：** 没有发现 copyleft，但 Unicode-3.0 条件和字体材料仍需独立发行/法律审查；因此本次只完成 inventory，不签许可准入。
- **平台与产品：** 本次为 Linux 隔离 POC 真跑；Windows Job Object、Windows 渲染/字体行为、helper 与真实 LevNote 包的压缩/安装体积增量均 **NOT_RUN**。产品源文件、依赖、接口、worker 数和 `ErrPNGUnsupported` 均未改，本报告不授予产品后端准入。

## 证据索引与独审

- 原真跑逐组 JSON/渲染：`../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/runs-real-01/`（未修改）。
- 独立分析程序及输出：`../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/s467-analysis/`；程序只读调用 `qualify.py` 与冻结 oracle，写新证据文件。
- 闭包逐 crate 清单和许可证文本：`../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/closure-license-inventory.json` 与 `licenses/crates/`。
- 独审：X152（待审）；需重点裁定 F6 `drawio-prechange-96` 的 malformed-paint oracle 处理，并复核 F4 alpha 丢失与 Unicode-3.0 通知结论。
