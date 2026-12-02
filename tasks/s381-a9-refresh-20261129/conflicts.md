# S381 · live 输入冲突与消费后像
观察时段：2026-11-29T06:12:18.588829+00:00 — 2026-11-29T06:12:19.060046+00:00。完整普通文件/缺席/inode/编码 pin 见 `live-pins.json`；这是现场观察，非运行冻结。
## 一、10 件 A9 写目标
本次逐项重算得到：**7 个现存目标内容与 S328 相同，3 个新目标 lstat 缺席；10/10 与旧记录内容/缺席恰相同**。相同是本轮新读结果，绝非沿用旧 pin。33 个拟新增名在 live 六产品根的静态顶层声明中碰撞为 0；此扫描不等于完整动态身份登记。
| 批 | 路径 | 操作 / 前像状态 | 当前 bytes | 当前 SHA-256 |
|---|---|---|---:|---|
| 1 | `native/ui/editor/contract.go` | modify / 普通文件、nlink=1 | 5877 | `643fe9e379a99cc1e064acee1f6e7e7101d5f1bfed8d033270c30b803e1d0da6` |
| 1 | `native/formats/markdown/image.go` | create-only / ABSENT（含符号链接检查） | —（缺席，不是0字节文件） | `None` |
| 1 | `native/formats/markdown/image_test.go` | modify / 普通文件、nlink=1 | 11686 | `ce11258b0a1e71bb2b7ea15ebdea26d298558ed63a9ff43bd492578e8b6a90f5` |
| 2 | `native/modules/markdownview/image_reference.go` | create-only / ABSENT（含符号链接检查） | —（缺席，不是0字节文件） | `None` |
| 2 | `native/modules/markdownview/image_reference_test.go` | modify / 普通文件、nlink=1 | 16963 | `9ef851fa5a414e0f0f26512822cc4e63ad62f128c9cc9e271a1c6c44e57000bc` |
| 3 | `native/app/assets.go` | create-only / ABSENT（含符号链接检查） | —（缺席，不是0字节文件） | `None` |
| 3 | `native/app/reference.go` | modify / 普通文件、nlink=1 | 11307 | `4ff2a6907089623fd3efb65cb11fee780d74e87fdf2567222a7a0ca06572f8f5` |
| 3 | `native/app/markdown_image_reference_app_test.go` | modify / 普通文件、nlink=1 | 7929 | `a5cba2e870aebbdfd3cd4f9f0c41e1d60962278bcc542de8c6973c944abbb0ac` |
| 4 | `native/formats/markdown/export.go` | modify / 普通文件、nlink=1 | 14618 | `a22641f39d99de7daaf67e3b9ba4a20fe145172d56ba400a9f47b0f77b4622eb` |
| 4 | `native/formats/markdown/export_bytes_test.go` | modify / 普通文件、nlink=1 | 10059 | `f39f5dd0a3b6053b9ed048f532b273814e7988e764aa3c47e79bcbcb36d2cfa5` |

## 二、原包直接只读依赖
scope.json 的 26 件只读依赖重新逐件取 pin，其中**唯一内容变化为 `native/ui/editor/editor.go`**：旧 40,743 B / `39fbe22feffc82ab0864999d80afc6f6b62480de1d2af890704de464f9ce46ef` → 当前 41,493 B / `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb`。改动者 S368；A9 只读消费其未来获选的 Tab 接续停写后像，不能覆盖或按旧 pin 拷回。其它 25 件当前内容相同；`view.go`、`app.go`、source_language、Patch/Selection/parser/raster 等仍仅为输入。
`contract.go` 5,877 B 与 `reference.go` 11,307 B 尚未实现 A9 seam。现有 `HostFindFocusGuard` 是 A8 的观察合同，不能冒充 `SourceMutationError`。reference 的 current(binding)/mount/terminalSeal → consumeSourceChange → mounted observer 链须保留。
## 三、六产品根相对 A9 原包 source-before 的 27 件内容差额
从原包 `source-before.json` 到本次 live 是 **12 处已有文件改变、15 件新增、0 删除，548→563 件产品文件**。这是该历史候选基线的内容差额，不是本执行者变更、运行总数或 Git 提交清单。每行列实际当前 pin，旧 pin/缺席保存在 live-pins 的 historical_delta。
| 路径 | 差额 | 当前 bytes / SHA-256 | 可归属写者 | 消费规则 |
|---|---|---|---|---|
| `native/app/command_palette.go` | changed | 17092 / `e2e951758b4e455f38cb85efed479074b20edfdd9d84307287dfa8f2d99ec890` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/app/find_keyboard_lifecycle_test.go` | changed | 23854 / `81f47540b6220dd2ddab583861df7faccd8fdbca1b17afc6e8380858fbf867c6` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/app/find_keyboard_test.go` | changed | 29118 / `cb21ca876a46d6cf98e6d9d1a8d9bab2148243c2a1508f49c475814dca6c1281` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/app/plugin_fixture_test.go` | new | 26173 / `1b63a6cc9bcb3383d96c6682748e8ee7570b057a6c2e24c33613815009f1f9d3` | S369 / A13 | live 两文件；S369 运行仅覆盖其独立副本，需 X121/后续 live 联合复验 |
| `native/app/search_navigation.go` | changed | 15187 / `aafde7c2f97b7feffc3401031a80fe977f53ef518ca5b07685af1163823dd676` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/app/search_navigation_test.go` | changed | 28370 / `db472e7d96783e1ad79218049a27fd4cf29cf4b0e35334076e8510b5ca4c14fb` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/app/source_language_rename.go` | changed | 28651 / `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` | S368 / A15 Tab | S368 停线 WIP 后像；接续写者停写、独审后用新后像重钉，不能假称已验收 |
| `native/app/source_language_rename_tab_a15_test.go` | new | 18242 / `ebb6b1f384cdc2bb0faf0d4f182cf865f40ce264c84900d45051ae5bc20e87a6` | S368 / A15 Tab | S368 停线 WIP 后像；接续写者停写、独审后用新后像重钉，不能假称已验收 |
| `native/app/workbench_chrome.go` | changed | 8521 / `f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec` | S374 / A8；S368 发现只读依赖漂移 | S374 after 后像 f7877e…；X127 静审 PASS，R37 允许 Tab 重签输入，A8 运行仍 HOLD |
| `native/core/i18n/catalog.go` | new | 8183 / `588e4002c341f0e5ffbbe50e6f5888777212c38fc31c396d3ebf38561f97b568` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/catalog_test.go` | new | 6100 / `57f9292b4c2999c9861295d8676f90f8f13a26d5f463922fc013c70ceb811dee` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/inventory_test.go` | new | 17316 / `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062` | S371 资源核心；inventory_test 后经 S379/S383 修复（本次观察已为 17,316 B） | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/message.go` | new | 5429 / `9f877f0452e7926b9e3cb4c267456f68926879a7b03a1a4e2479b31d60df8671` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/message_test.go` | new | 12896 / `5c0714a1d90a1281c3eb7a986e126bdccd07f0a937b053f5b867b0c071221dd0` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/resources_en.go` | new | 970 / `d550189d32810bd92567ab28994d2c15a9ea7def2a0684f501f1c7617f816f9f` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/resources_zh_cn.go` | new | 1523 / `134e554ee4345487813fd37dd0c729a56962a6262bfc8d6e4ea3514d38800866` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/i18n/testdata/a15s1-strings.json` | new | 9125 / `00adfb5fc694679a003294a1601631fce488bd23b1dff8f52644e90c7281dc6f` | S371 资源核心 | S371 实件；inventory_test 用 S383 停写获审后像再重钉，不能套 S378 冻结 |
| `native/core/plugins/fixture_test.go` | new | 7854 / `2c7ebbd7a0bc90810fa223d9a844983b746d49a92fa2465f694778cbc9446a78` | S369 / A13 | live 两文件；S369 运行仅覆盖其独立副本，需 X121/后续 live 联合复验 |
| `native/formats/drawio/complex_shapes_test.go` | new | 24539 / `3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e` | S370 初实现；S376 校准 complex；S378 F01 修复 | S378 精确后像 + X128 PASS；仍待 S382 阶段闭合/Root 顺序确认，不消费旧 S370 停线像 |
| `native/formats/drawio/parse.go` | changed | 44524 / `470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c` | S370 初实现；S378 F01 修复 | S378 精确后像 + X128 PASS；仍待 S382 阶段闭合/Root 顺序确认，不消费旧 S370 停线像 |
| `native/formats/drawio/svg.go` | changed | 16106 / `1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c` | S370 / A11-S1；S376/S378 保全 | S370 生产后像保持至 S378/X128；随 S382 整片选择冻结 |
| `native/modules/graphview/draw.go` | changed | 12366 / `8204dcc684231e0663ecdba054074d78b49ae6aaa3c820a059bfd35c7c45de8f` | S370 / A11-S1；S376/S378 保全 | S370 生产后像保持至 S378/X128；随 S382 整片选择冻结 |
| `native/modules/graphview/drawio_shapes_test.go` | new | 12626 / `4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da` | S370 初实现；S378 F01 修复 | S378 精确后像 + X128 PASS；仍待 S382 阶段闭合/Root 顺序确认，不消费旧 S370 停线像 |
| `native/modules/graphview/scene_find_focus_test.go` | new | 12084 / `57bcbbae1151f2feb90f88e40685b84353994d576efe71fb9aa69952e1bacc35` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/modules/graphview/scene_preview.go` | changed | 11844 / `f8bfc10256db769fe13f7fee86f06fb416353805dbc5e4829bd925139e15f205` | S374 / A8-S1 | S374 after/ + X127 静审 PASS；不得执行九个新身份，不借 A9 写权 |
| `native/ui/editor/editor.go` | changed | 41493 / `10e3cf316da4f9fd876c60b1312a9c346f7ffaf212e219f3ad8097ffb2000bbb` | S368 / A15 Tab | S368 停线 WIP 后像；接续写者停写、独审后用新后像重钉，不能假称已验收 |
| `native/ui/editor/tab_navigation_a15_test.go` | new | 11908 / `18d0e607da2ac0f72e72426c3927239116c0d705efdf2dc81a2e08c1882a6c01` | S368 / A15 Tab | S368 停线 WIP 后像；接续写者停写、独审后用新后像重钉，不能假称已验收 |

## 四、消费和冲突裁决
- **A11**：生产 parse=44,524 B / `470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c`；complex=24,539 B / `3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e`；drawio_shapes=12,626 B / `4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da`。与 S378/X128 三件实件逐字相同的核验由 verify.py 完成。svg/draw 的 pin 与本表同，不能退回 S370 attempt02 测试前像。X128 只审六项，未代签整片/四包/发行；S382 仍负责后续阶段。
- **A8 / A15**：写路径与 A9 十文件交集为 0，但输入/包/焦点链共享；S368 曾因 S374 workbench 漂移停线，不能以文件无交集推断可同时冻结。R37 已选 workbench f7877e…；A9、Tab 接续和 A8 不得在对方冻结/执行期间变更共同输入。
- **A13**：使用 live `plugin_fixture_test.go` 必须重新选联合 oracle，S369 的独立副本 142 PASS 不覆盖 live A11 几何或未来 A9 Host；不能复制原 PASS。真实 fixture `native/examples/plugins/diagram-notes.json` 仍只读，任何联合执行先冻完整 union。
- **i18n**：本次观察 inventory_test 已不同于 X128 文中 16,859 B 与 S378 run02 15,459 B；S383 正在补括号负控。若选六根运行，其停写后像须新钉，不把这一外围变化归给 A11 或 S381。资源核心不因 A9 消费而得到验收。
- **A12/A10**：A12 只准备合同、真实发布路线 HOLD；A9 不加 A12 DTO/PNG/PDF/打印。A10 后置，只有 A9 真实后像获审/受控验证/Root 接受并释放 Host 租约后才重钉，只读两共享文件；H9-10 两测试/八身份另片、不挡 A10。
- **未知后续漂移**：本报告不能授予未具名写者。开工时 lstat/内容/身份再比；任何目标、共享依赖、A11 选像漂移均先停，用新后继重绑，不能覆盖旧输入或在本包中回填。
## 五、输入编号歧义
本次实际账本将 A9 准备记为 **S241**（a9-prep-result/review），ready-03 为 **S250 / X85**（a10a11-rereview-result）。用户 brief 的“S246 A9 / S252 -03 / X86 PASS”与现场编号不符：S246 是 Windows 准备，S252 是 R2 裁定包，X86 是 r15 草案第④项 FAIL。已按实件路径、摘要和 R2/S328 引用读取正确 A9/ready-03/PASS，不将 X86 改写为 PASS；编号对应仍由 Bodhi 在派工记录确认。该歧义不构成重新设计政策的理由。

## 封包前状态刷新（晚于首轮采样；旧段保留为该时点观察）

- **S382 原轮确实在 Go 启动前停止**：1/1,419 冻结输入漂移正是 inventory_test.go 16,859→17,316 B（S383 域内修改），test/vet/build 全 NOT_RUN，0 身份执行。不能把它写成 test FAIL 或既有通过。现场账本已派 S382b 新代重冻/回归；截至本次回读未取得 S382b 阶段闭合结果，vet/build仍须逐阶段复审后另派。A9仍等其出口与Bodhi派工。
- **S383 已停写交付**：17,316 B / `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062`，恰为本包采样pin；报告85 PASS、0新增身份，独审仍待。先前段落所述“在跑”是观察时状态，此补记更新为停写后像，不把85 PASS计入本任务。
- **S368b 接续验证仍有两项FAIL**：同一新冻22身份20 PASS/2 FAIL，原22并未闭合；相关白名单和Editor回归分账。来源为控制方ledger及具名报告，不是S381实跑。Tab写者停线后像不变，S384归因仍在其新诊断域，不据此给A9正式后像接受；A9开工仍需具名选源/错窗。

晚读来源的精确pin如下（该补记只增材料，不更新旧输入清单或历史收据）：

| 路径 | bytes | SHA-256 |
|---|---:|---|
| `tasks/s382-result.md` | 9067 | `11951fa92c250f35a3f69dbcc6680325bef109b87d32a4d79b17adbf8f44746f` |
| `tasks/s382-result-supplement-01.md` | 1656 | `0b2ce516a7589285b8e76aaa02d6dfc27ba4b5aa3db4ba3c94dad1a3096766b2` |
| `tasks/s383-result.md` | 13852 | `08b3dcc5c3d4fb0823ba0224d9416dcd0929408642b80dc05496f5bad6db5a7a` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s368b-result-full.md` | 15744 | `7db7e9f81393426af2b9afdd4dd866c04f5431d4a3bd79126aec16cd51c7a6fc` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/x131-result.md` | 5212 | `4c2e498c628b8ca25537a46cf876d7797039588996a9b5907cb9e0dbd2292905` |

**X131 当前复审结论补钉：总 verdict=FAIL。** 已实读全文：逐项成绩/白名单/源pin保全PASS，但R37运行前独审者未具名的绑定缺口不闭合；ForeignInputs报告的失败时点亦须更正为“正反导航检查通过 → cleanup()/Frame → 第238行查询失败”。不把S368b原报告的错误时点当根因，不倒填原签发，也不据其局部PASS接受Tab；本包只读消费停线后像，继续等Bodhi选源/错窗。
