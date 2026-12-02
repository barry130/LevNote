**交付件：S373 报告及 `tasks/s373-a16-20261129/` 的 11 件新文件（4 件交接/声明说明、输入/来源/包成员/开放项 4 件登记、只读核验器/回执/交付索引 3 件），共 12 件，按 4＋5＋3 件分三批实施。未决项：独立 X 复审尚未具名，许可充分性仍为 `NOT_DETERMINED`，第三补丁消费者和最终源码/工具/链接/新包/平台/CI 接受未闭合。仍缺：M09-01—05 等版本原件/生成链/适用许可、逐图标及素材来源、实际分发映射与有依据处置，以及指定 goals 目录的宿主归档；本地报告已写，不宣称 goals 副本已交付。**

# S373 · A16 文档与来源实施结果 · 2026-11-29

写者：星驰（S373）。范围：用户 2026-11-29 具名派发、R35 第一波槽位 6。实施已交付，待独审；没有自行签 A16 关闭、`X_REVIEW_PASS` 或任何生产/发行接受。

## 交付入口与清单

| 批次 | 新文件（相对于本报告所在 tasks/） | 件数/状态 |
|---|---|---|
| B01 | [inputs.json](s373-a16-20261129/inputs.json)、[source-register.json](s373-a16-20261129/source-register.json)、[package-register.json](s373-a16-20261129/package-register.json)、[open-items.json](s373-a16-20261129/open-items.json) | 4；已写、逐件读回 |
| B02 | [新交接入口](s373-a16-20261129/HANDOFF.md)、[能力声明对照](s373-a16-20261129/CAPABILITY-CROSSWALK.md)、[许可/来源说明](s373-a16-20261129/LICENSES-AND-SOURCES.md)、[包成员来源说明](s373-a16-20261129/PACKAGE-SOURCES.md)、[只读核验器](s373-a16-20261129/verify.py) | 5；已写、逐件读回 |
| B03 | [verification.json](s373-a16-20261129/verification.json)、[artifact-manifest.json](s373-a16-20261129/artifact-manifest.json)、本报告 | 3；create-only 输出，全部落盘后执行默认只读核验 |

所有交付均为新路径，初始前像 ABSENT、普通文件 nlink=1；未将任何历史原件硬链接作实施副本。历史根 HANDOFF、native AGENTS、README/STATUS/VALIDATION、S245 -02、S253 -03、X88、S319 均只读引用。`artifact-manifest.json` 只登记本片文档交付，排除自身，不是产品 release manifest 或签名。

输入已读：真实 R35 路径为 `.localtools/bodhi-continuation/a7-candidate/root-ruling-r35-20261129.md`；两代 A16 静审包位于同树 `agenda-prep-20261126/`；S319 与 X88 原任务结果来自 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/`。逐文件物理路径与完整 bytes/hash 在 `inputs.json`。没有用同名摘要代替被要求的原文。

## 实施后可核事实

- **1422 个参考 native 成员**：逐项重算路径、bytes、SHA-256，全部匹配旧清单；每行保留来源登记 pointer、参考物理 pin、工作区观察、来源类别、尚未证明的编译/链接/分发边界。不是整表推定原创或许可充分。
- **四条显式本地版本链、18 个成员绑定**：CLDR 32、MyGo CLDR 48.2.0、Unicode 17.0.0、PSL revision 分列；MyGo 三成员在说明中逐件列版本出处及 bytes/hash。版本事实指本地文件声明，CLDR 48.2.0 外部发布/数据原件与生成链未取得。
- **许可及来源**：六模块与 Go 共七份许可副本逐件核对；继承 L-D01—09，新增 S319 的 MingCute L-D10 与 typesetting-utils 生成线索 L-D11。所有充分性维持 `NOT_DETERMINED`，L-D09 M09-01—05 逐条开放；新增两条不冒充已获 X88 审阅。
- **三补丁/双 manifest**：逐补丁 SHA、实际 diff 目标、26＋7 个 manifest 成员及 0 交集可核。第三补丁随包 notice/README/copy/link/check/import/CI 语义消费者仍缺；本片只登记，没有编辑消费者。
- **15 个 embed 指令展开、18 个 SVG body、29 个 fixture/example/capture**：逐件 pin/来源线索及未证项；不认证全部图标/素材原创，不将测试内字面量或最终归档范围称为已穷尽。
- **七历史 ZIP、182 个实读文件**：每个 ZIP 单独重读每成员，与各自 manifest 的路径/size/hash 比较；每包观察为26文件、25个manifest载荷，全部匹配，无缺/多/重复。容器身份不证明 exe 构建来源或许可闭包。另列14项当前复制合同和第三补丁/双manifest来源候选；未来包成员数/hash为 null。
- **能力声明**：20份历史文档逐一给后继路由、rev2十一项逐一给新口径。保留 run7 **36 个具名历史 RUN/PASS**、Task130 **3 个历史字段搜索身份**，以及25份源/测试中的24份与第一批同字节关系；不再将克隆/批删写成“App执行未证”。历史层与当前整合、Windows、实际包分栏，未新跑这些测试。

## 工作区观察与验收债

B01 观察时，1422 份参考对应路径中有 **6 份工作区字节不同**：`app/search_navigation.go`、`app/source_language_rename.go`、`formats/drawio/parse.go`、`formats/drawio/svg.go`、`modules/graphview/draw.go`、`ui/editor/editor.go`（均在 native/ 下）。双方完整 hash 在能力对照与来源表；当前25份能力指针相对参考另有 svg.go 一份差异。当前源码不会因其余局部同字节而获整合接受。

封存前再次观察，B01 后又有以下9个路径发生变化，原始回执逐件列名：`native/app/command_palette.go`、`native/app/find_keyboard_lifecycle_test.go`、`native/app/find_keyboard_test.go`、`native/app/search_navigation.go`、`native/app/search_navigation_test.go`、`native/app/workbench_chrome.go`、`native/formats/drawio/parse.go`、`native/modules/graphview/draw.go`、`native/modules/graphview/scene_preview.go`。它们不在本片写域；不回填或覆盖 B01 观察，也不替所属切片签来源/测试/接受。最终选定源码需要重新扫描新增/修改集合。

九议程 A16-01—09 均保留 `OPEN_NOT_CLOSED_BY_S373`。本片实现已成形的入口/对照/来源表，须由 Bodhi 具名指派独立 X 审阅；Root 另定最终范围和接受。后继还需：版本适用原始许可/NOTICE与生成链、图标/Flowix/素材证明、获审后像与工具资格、实际compile/link/source-archive/package映射、真实平台/CI/资源证据。R35要求的每片独审、源码检查点与Git资格/远端回读分栏，本片不写 `X_REVIEW_PASS`，Git 保持 `GIT_HOLD`。

## 已做核验、失败与范围

1. 首次只读文档核验 **exit 1，25/27**。真实原因：扫描正则把文件头 prose 结尾句点并入 CLDR `48.2.0.`；另3条链接指向尚未创建的 B03 文件。完整 stdout（原字节字符串、长度/hash）、exit、空stderr与诊断全部存入 `verification.json#/attempt1`；初版校验器未另存字节pin，明确披露。
2. 修正只涉及本片新核验器：版本按内部点分的数字组读取；新增显式 `--preseal`，只允许已列明的3个B03目标暂缺，逐条标 `NOT_YET_CREATED_NOT_CHECKED`。未改原数据、版本声明或历史输入。六个内存反例（删除L-D09、重复ID、借CLDR32、坏hash、缺成员、条目与索引同时删除）全部被拒。
3. 修正后封存前自检 **exit 0，27/27 PASS（PRESEAL）**，现存75条本地链接核对，3条未来目标明确待检查；1913份冻结参考/原件的身份和内容未变，A7参考树1836文件集合未增删。该自检不是独立复审，也不是产品测试。
4. 本报告与交付索引落盘后，默认命令还会检查实际78条本地链接和交付索引的成员hash；相对封存前多1项索引检查，计数应为28。为避免“回执哈希自身”的循环，封存前回执原样保留，封存后默认核验输出为新的只读stdout，不回填此前PASS或失败记录。最终结果以真实调用输出为准，本报告不提前签封存后结论。

复核命令（项目根或任意 cwd 下改为绝对路径）：

```bash
python3 -B tasks/s373-a16-20261129/verify.py
```

本片**未运行 Go/test/vet/build、产品/worker/生成器、PowerShell、CI 或正式轮**；未签 root-release/current-control/发行声明，未修改任何产品源码、A7候选、validation6或旧交接/旧ZIP，未做Git写操作/提交/推送。只读核验器不是生产控制程序，不占 Go 执行槽。

## 指定 goals 输出仍缺宿主归档

用户要求的完整输出位置是 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s373-result.md`。本轮允许写的根只有项目 `/home/hatch/workspace/projects/LevNote` 和 `/tmp`；该 goals 目录可读、不可在本轮授权范围内写。本报告实际写于项目 `tasks/s373-result.md`，全部附件位于同级 `s373-a16-20261129/`。**未尝试越权写入、未虚构EACCES、未声称已归档到goals。**

宿主控制器需复制报告及相邻附件目录（保持相对链接），保留原绝对来源引用；复制后按本片交付索引逐件回读 bytes/hash，并独立登记目标副本的路径/身份。这个宿主归档缺口不提升为许可或产品失败，也不在本轮自行解除。
