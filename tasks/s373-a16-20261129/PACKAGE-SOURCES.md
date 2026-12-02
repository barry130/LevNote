# A16 包成员来源清单 · S373

**交付为静态来源表，新发行包 `NOT_SELECTED`。** [package-register.json](package-register.json) 逐个 ZIP、逐成员记录路径/实际字节/SHA-256、原 manifest 条目、实际比较及可确认来源。未生成下个包、产品 release manifest、签名或发行声明。

## 七个历史容器：整包及每一成员分别实读

| 历史 ZIP 路径 | bytes | SHA-256 | 实读文件/manifest 载荷 |
|---|---:|---|---:|
| [native/downloads/LevNote-Drawio-preview-20261115.4-windows-x64.zip](../../native/downloads/LevNote-Drawio-preview-20261115.4-windows-x64.zip) | 11743909 | `a28aa504239b84f011e61d690615044b01c7566677f6b962e5a9f59130512b07` | 26/25 |
| [native/downloads/LevNote-Features-preview-20261115.3-windows-x64.zip](../../native/downloads/LevNote-Features-preview-20261115.3-windows-x64.zip) | 11699328 | `e52fcb9336142438bf81f2919bbf5bc6da2d259b2a965a1e44aa5997b6d6078a` | 26/25 |
| [native/downloads/LevNote-Flowix-preview-20261116.5-windows-x64.zip](../../native/downloads/LevNote-Flowix-preview-20261116.5-windows-x64.zip) | 11744105 | `c365e312858b5d8c6cff4318c515acee2789394dc52e9fb164665da33c4607a8` | 26/25 |
| [native/downloads/LevNote-Flowix-preview-20261116.6-windows-x64.zip](../../native/downloads/LevNote-Flowix-preview-20261116.6-windows-x64.zip) | 11746501 | `10d0cb6ea220831fd77a4a7e1d556a05db4ee7faf01a8e7491690386adc05171` | 26/25 |
| [native/downloads/LevNote-Modern-UI-preview-20261115.2-windows-x64.zip](../../native/downloads/LevNote-Modern-UI-preview-20261115.2-windows-x64.zip) | 11643907 | `fb0171d3947ad320b01c5da05deb2e18c1cb0f99999e4e4447a8a5f9d37b2d0f` | 26/25 |
| [native/downloads/LevNote-VSCode-UI-preview-20261115.1-windows-x64.zip](../../native/downloads/LevNote-VSCode-UI-preview-20261115.1-windows-x64.zip) | 11641997 | `93caaf6a7325811c3603ae86ef04e52b51b737f2a5a3a41b7a4449a6a2aaa8f1` | 26/25 |
| [native/downloads/LevNote-native-worker-20261110.29-windows-x64.zip](../../native/downloads/LevNote-native-worker-20261110.29-windows-x64.zip) | 11566820 | `016d4ce124b9e2425b586cfac82ba59df8f45f046e10011f8d2cd8e9d24b32c6` | 26/25 |

182 行成员不是只复用一个共同模板：每个压缩成员均独立读取实际未压缩字节并重算 hash，比较各包自己的 `release-manifest.json` 的路径/size/hash；manifest 自身另记 bytes/hash，不要求它自哈希。每包同时检查缺项、多项、重复路径和 manifest 重复。每行 `source` 为整包路径、整包 hash 和精确 archive member；对未取得的构建或上游来源标 `NOT_ESTABLISHED_BY_CONTAINER_IDENTITY`，不把容器成员身份冒充来源闭包。

ZIP 内 14 种复制资产另关联冻结参考和 B01 工作区源：相同/不同都逐行记录，不以新版 notice 或 patch README 去猜旧包当时版本。README、合成 notice 标出模板/变换候选而不重放历史构建；exe/worker 的源码到构建链本片没有重建。`.29` 与 Flowix `.6` 的历史接受只回到各自原件；其余预览包不在本片重新接受。

## 当前组包脚本的 14 项复制合同

该表仅描述当前源码中的 `Get-PortableAssetCopies`；每项有源 pin 与脚本具体见证行，**不是声明已生成下一个包**。机器表同时保留候选参考源与工作区源，方便识别未来 drift。

| 拟目的相对路径 | 实际源路径 | 源 bytes | 源 SHA-256 |
|---|---|---:|---|
| LICENSE | [LICENSE](../../LICENSE) | 1092 | `8fda1768825826229ba67b0708c8d5b6e5250411e039fce4549072c40a4bfb7b` |
| attribution/SOURCE_THIRD_PARTY_NOTICES.txt | [native/THIRD_PARTY_NOTICES.md](../../native/THIRD_PARTY_NOTICES.md) | 7018 | `e168a7d8d0235483dc43c908c2b8998a25a244f25a9814a3710fcf064e556d64` |
| attribution/mygo-README.md | [native/vendor/github.com/egoist/mygo/README.md](../../native/vendor/github.com/egoist/mygo/README.md) | 3812 | `f213ebbafa038865225762ff811db40ec8747a8a72968d3873ee22ab82bc6ac2` |
| attribution/purego-README.md | [native/vendor/github.com/ebitengine/purego/README.md](../../native/vendor/github.com/ebitengine/purego/README.md) | 5505 | `87af3eb64f293f458beafea09181676680a17e6b0ff4491cf4a07f97b5474b99` |
| attribution/mygo-v0.8.3-no-startup-cleanup.patch | [native/dependency-patches/mygo-v0.8.3-no-startup-cleanup.patch](../../native/dependency-patches/mygo-v0.8.3-no-startup-cleanup.patch) | 516 | `1dd7d35b0e6cfd66510f9cf0d82f703ad7656c740bc682ccf1d0c21e0f8b110a` |
| attribution/mygo-v0.8.3-bitmap-dispose.patch | [native/dependency-patches/mygo-v0.8.3-bitmap-dispose.patch](../../native/dependency-patches/mygo-v0.8.3-bitmap-dispose.patch) | 47176 | `995d5505c3b5b1bd869547df3f1ad5954c2dd57f1c9f32e53554851b5db0d4d1` |
| attribution/dependency-patches-README.md | [native/dependency-patches/README.md](../../native/dependency-patches/README.md) | 5883 | `1c80925aa016227990b0838831e22fd33bd787788fb3856f390014a6116c98f7` |
| licenses/Go-BSD-3-Clause.txt | [native/licenses/Go-BSD-3-Clause.txt](../../native/licenses/Go-BSD-3-Clause.txt) | 1453 | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| licenses/go-text-typesetting.txt | [native/licenses/go-text-typesetting.txt](../../native/licenses/go-text-typesetting.txt) | 3006 | `6b1bf94c77d7faa0ce94f8745595bfaf4c404f8b3873f5c2ce55ca15f8e44eca` |
| licenses/mygo-MIT.txt | [native/licenses/mygo-MIT.txt](../../native/licenses/mygo-MIT.txt) | 1074 | `f0b56f4ab53beb6e18c5e155219c2e2b6000b5475c0ae3ddb3af3894fd9349b4` |
| licenses/purego-Apache-2.0.txt | [native/licenses/purego-Apache-2.0.txt](../../native/licenses/purego-Apache-2.0.txt) | 11357 | `b40930bbcf80744c86c46a12bc9da056641d722716c378f5659b9e555ef833e1` |
| licenses/x-image-BSD-3-Clause.txt | [native/licenses/x-image-BSD-3-Clause.txt](../../native/licenses/x-image-BSD-3-Clause.txt) | 1453 | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| licenses/x-net-BSD-3-Clause.txt | [native/licenses/x-net-BSD-3-Clause.txt](../../native/licenses/x-net-BSD-3-Clause.txt) | 1453 | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |
| licenses/x-text-BSD-3-Clause.txt | [native/licenses/x-text-BSD-3-Clause.txt](../../native/licenses/x-text-BSD-3-Clause.txt) | 1453 | `911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad` |

映射依据：[portable-package-lib.ps1（只读）](../../native/scripts/portable-package-lib.ps1)；现有检查器的 14/25 合同见 [check-portable-package.ps1（只读）](../../native/scripts/check-portable-package.ps1)。本片没有执行 PowerShell，也没有修改复制/链接重写/检查逻辑。

## 第三补丁和后继材料的逐件缺口

| 来源候选 | 实际源 bytes | 实际源 SHA-256 | 拟目的/状态 |
|---|---:|---|---|
| [native/dependency-patches/mygo-v0.8.3-native-input.patch](../../native/dependency-patches/mygo-v0.8.3-native-input.patch) | 126737 | `952a25eaf52b1aae8cb25e2210ff1de0f2af32cc95e2901dae5c79efcf8938cf` | attribution/mygo-v0.8.3-native-input.patch / REQUIRED_ATTRIBUTION_GAP |
| [native/dependency-patches/mygo-v0.8.3-patch-files.json](../../native/dependency-patches/mygo-v0.8.3-patch-files.json) | 4463 | `9113120bd2ebcd9a86842153239cddff84d1f1bd3f46f5d4f0f152eb4560e16a` | attribution/mygo-v0.8.3-patch-files.json / ROOT_SELECTION_PENDING_MANIFEST_MATERIAL |
| [native/dependency-patches/mygo-v0.8.3-native-input-files.json](../../native/dependency-patches/mygo-v0.8.3-native-input-files.json) | 1263 | `12553bf8918bf9a56a2c8384e324633145eceb41685a0c982666d59b80327fe5` | attribution/mygo-v0.8.3-native-input-files.json / ROOT_SELECTION_PENDING_MANIFEST_MATERIAL |

第三补丁需要补归属链，双 manifest 是否随包仍待 Root 明确；上述都是来源候选，未设置 selected，不给未来目的文件伪造 bytes/hash。未来必要的 Unicode/CLDR、PSL、MingCute、Flowix 等许可/归属原件尚未收集或作适用裁断：包表逐来源留 null，目的路径未选定，不预写发版文本。新包总成员数和 release manifest hash 均为 null，不沿用历史 26/25 常数。

## native 参考成员、素材与分发边界

[source-register.json](source-register.json) 的 `/reference_native_members` 给出 1422 个历史 native 成员的逐项来源、旧表 pointer、参考 pin、工作区观察和差异；其来源是审计快照而非“作者已证明”。15 个 embed 指令展开逐项绑定，18 个内联 SVG body 逐字节 hash，29 个素材/fixture/capture 独立列出；它们不自动成为运行包载荷。最终源码归档若选入测试、历史交接/截图、旧 ZIP、legacy Tauri、POC 或新工具，须对所选成员另建清单，不能套本表的 native 参考边界。

## 后继必须交的来源链

1. Root 实际选择的源码/提交/归档和相对参考全部增删改；工具与环境精确身份及资格另列。
2. 目标平台的真实编译输入、实际链接/保留成员、宿主与四 worker 的构建来源；源码存在不代表链接保留。
3. 实际包所有成员、必要的 LICENSE/NOTICE/署名与每来源处置；同步复制、链接重写、required-check、worker-import 和 CI 消费者。
4. 若另获准签名，保留签名前到签名后再到 ZIP 的字节映射；实际未签写明未签，不把本表当生产件。
5. 实测包的缺/多/重/坏项核验、实际平台/CI/资源证据及独审/Root 各门裁定。没有真实记录的项继续开放。

已接受的旧 ZIP、原审计和 A7/validation6 材料不因后继收口而改写。本片没有启动正式轮，也没有对任何生产件签署。
