# S466 · A12 resvg 隔离资格验证准备（R59-Q1）

日期：2026-12-01。执行者：S466。独审者：X151（待审）。裁定依据：R59 Q1、A12 冻结合同 X126、S375 U04–U06、canvas POC RECEIPT-20261126-01/-02。**结论：隔离 POC 准备完成；resvg 实测 NOT_RUN；许可闭包未闭合；没有产品后端或产品准入。** `ErrPNGUnsupported`、产品依赖、协议、worker 数与包成员未修改。

## 载体与候选钉定

选择隔离外部子进程作为资格候选：resvg `0.45.1`，Rust 2021，Cargo 精确依赖；禁用默认 feature，只启用 `text`，直接日志门面固定 `log 0.4.27`。每个进程只读一份输入和显式三字体集合，写一份 PNG 后退出。监督器设计为单并发、15 秒墙钟超时，超时后 kill process group 并 join，避免把仍占用资源的任务当成已释放。CGO 需要 Rust→C ABI 和 Windows C 链接/运行时闭包，并且渲染故障与地址空间共存；WASM 还增加固定引擎、线性内存复制和燃料/中断约束。载体逐项比较见 [compare-carriers.md](../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/compare-carriers.md)。

固定工具链闭包**尚未钉完**：本机没有 `rustc`、`cargo` 或 resvg；crates.io 探测因离线代理不可达失败。隔离 POC 含 `Cargo.toml`、离线构建入口与 crate/许可库存脚本，但没有虚构 `Cargo.lock`、工具链版本或二进制摘要。获取应在有预置、可核验 archive/index 哈希的工具机完成；之后生成并独占保存 lockfile 和 toolchain manifest，再以 `CARGO_NET_OFFLINE=true cargo build --locked --offline` 构建。当前 `build-offline.sh` 明确在无 lock 时失败关闭。

实验资源上限：输入 SVG 1 MiB、边长 8192、8,388,608 像素、PNG 64 MiB、单进程、Linux address-space 512 MiB、CPU 10 秒、墙钟 15 秒。它们是 POC 限额，不是产品预算/RSS 证明。Windows Job Object、真实 RSS、超时/取消释放实测均未执行。字体以只读固定文件显式提供，禁用 OS 字体扫描和外部资源；任何未准入 href、`image`、`foreignObject`、脚本、样式/非本地 URL 会在实验监督器拒绝。仅支持合同样本无单位尺寸和 96/192 DPI，本版不声明 `pHYs`。

## 许可与 Windows 体积

完整 Rust 传递依赖许可闭包状态：**BLOCKED / 未验证**。resvg/usvg 的上游声明是 MPL-2.0（文件级 copyleft）；候选启用 text 会带入字体 shaping/font parsing 与 Unicode 支持依赖。许可不能从 crate 顶层推断。本机无 Cargo、lockfile 与 registry 源码，因而无法逐项给出解析版本、SPDX 许可表达式、许可原文摘要，也无法证明没有 LGPL/GPL。`inventory.py` 将在获准离线工具机上以锁定解析图输出每个编译依赖及其许可证文本；任何缺失项或 LGPL/GPL 均保持阻断并交 X151 审阅。本次不作再分发许可批准。

字体闭包单独 pin：原 Noto Sans CJK TTC、Noto Color Emoji TTF、Liberation Sans 总计 30,683,672 字节；三份原始字节及摘要和原字体版权材料均复制到隔离证据域。字体许可依据来源收据为各自 OFL/SIL OFL 1.1；字体资产许可与 renderer crate 许可分开审。没有系统 fallback，缺字不能算成功。

Windows 体积 **NOT_RUN**：没有 Windows 构建机/ Rust 工具链。应对同一 LevNote host、配置和资源，记录集成前后宿主、helper、字体、notice、staging、已安装目录，以及最终实际分发 ZIP/installer 的压缩字节与 SHA256；同时报告 installed-tree 和 shipped-archive 的净增量。不得以 helper 单文件大小代替整包净增量。字体 30,683,672 字节也不是压缩包增量的替代值。

## F1–F7 资格实测状态

原七份 SVG 及样本 SHA、参考图、原 warning（存在的三份）和原字体保留原字节；输出证据根为全新 `runs-notrun-01/`。参考的 14 张 PNG 均运行 Pillow `verify()`、再次完整 `load()`，尺寸和参考 SHA 对上。没有 candidate PNG，因此内容与 DPI 都不能声明实测通过。

| 门 | 状态 | 当前证据/未满足条件 |
|---|---|---|
| F1 `text/tspan` 整段、顺序与可见范围 | `NOT_RUN` | 14 组均无 candidate；运行器逐 run 消融，完整文字、顺序和截断范围须 X151 复核 |
| F2 CJK 逐字/缺字框 | `NOT_RUN` | 原字形字体在位但无 candidate 像素；脚本逐个汉字以 U+10FFFF 探针并输出局部图 |
| F3 emoji/星标/混排 | `NOT_RUN` | 🙂/⭐/✅ 逐出现删除探针与参考/候选局部对照尚未运行 |
| F4 marker paint/alpha/几何 | `NOT_RUN` | 14 组逐箭头去 marker；颜色内部、透明 marker 零贡献、1 CSS px 轮廓/朝向尚无候选数据 |
| F5 非文字图形 | `NOT_RUN` | path/rect/circle/ellipse/polygon 分别隔离；bbox、容差外块及不透明主色均未测 |
| F6 alpha | `NOT_RUN` | 透明角/全透明、部分透明、不透明结构与逐像素 `Δα ≤ 16`、超差数 0 无候选像素 |
| F7 精确尺寸 | `NOT_RUN` | 公式实现为 `ceil(cssPx*dpi/96)`；drawio-prechange 强制 495×195 与 989×389。公式代码未在 renderer 上实跑 |

F1–F7 状态是候选实测的逐项账，不等于 POC 脚本能力审查；**尺寸公式正确不能代替 F1–F6 像素证据**。全批通过之前不签 PNG 保真准入。原 canvas 的 14/14 内容失败仍由原 RECEIPT-02 记载，本候选没有继承或改写该结论。

## 交付与边界自证

隔离 POC、输入镜像、运行器、参考解码事实、carrier/许可说明及日志均在 [.localtools/bodhi-continuation/a12-resvg-qualification-20261201/](../.localtools/bodhi-continuation/a12-resvg-qualification-20261201/)；POC 命令、渲染 stderr/stdout、每组 F 门状态、局部面板、完整解码 RGBA 哈希均采用新输出根和 create-only 文件。镜像 manifest 保留每项 SHA256。根产品路径前后 Git status 与产品文件 SHA 快照的复核结果记在 `logs/product-boundary.json`；本地原有产品工作区脏状态按前像比较，不把它们计作本片修改。

静审自查不是 X151 独审。仍需 X151 检查 Rust API/build lock、完整许可证闭包、监督器限制与逐门 oracle，再由 Root 按 R59 单独决定依赖准入及产品写域。这里不请求/暗示产品集成授权。
