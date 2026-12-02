# S380 · Policy and historical evidence

All passages are local primary evidence. Pins refer to original full files; copied excerpts below do not replace originals.

## /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md

{"path": "/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 0, "device": 94, "inode": 1471816, "nlink": 1, "lstat_bytes": 2774, "mtime_ns": 1795931724050524947, "acl_xattrs": {}, "bytes": 2774, "sha256": "20e9d743b3e82644a4f38620daec86f23a19eb5c25cec88365e5c6eb352fd777"}
1: **R37｜待验源码检查点与 S368 接续裁定｜2026-11-29**
2: 
3: **Q1：当前执行（c），本地 `commit` 与远端 `push` 同为 `GIT_HOLD`。** 不放行环境包装器，也不改走 `git.real`。X123 的 PASS 确认了字节比对和缺口登记，不是工具资格 PASS。`43057c5` 的远端回读仍有效，但不为下一次调用授信；本次也不把包装器差异认定为篡改。
4: 
5: 解除条件按 [R2-23](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md:94) **按对象裁定，不要求整个 A14 先关闭**。Bodhi 可单独提交所选调用链的来源与许可、可执行文件及 runtime、参数、生效配置与消费者范围，经离线独审后由 Root 另签。结构 oracle 和 capture 继续分账。此前 A13（X121）、A16（X122）各保留 `X_REVIEW_PASS / GIT_HOLD`，未提交、未推送。放行后仍须逐片提交；只有快进推送且远端完整 SHA 与本地一致，才记已推送，结果不明记 `PUSH_UNCONFIRMED`。
6: 

## /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md

{"path": "/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 0, "device": 94, "inode": 907105, "nlink": 1, "lstat_bytes": 43885, "mtime_ns": 1795707147147667233, "acl_xattrs": {}, "bytes": 43885, "sha256": "16a5bf398cc4341818668b6a90509fc0b40e593c24cea4de42bebb6fdc9dfc51"}
94: ### R2-23 · Git 信任：选 A 为补证路线，资格前执行 C，附条件裁定
95: `A14TOOLS/A14PROV/A14OLD` 的盘点为 93 匹配、1 漂移。旧 `/usr/bin/git` 4066232 bytes、`eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`；观察到的是链接指向 `/usr/lib/git-core/hatch-git`，目标 9768 bytes、`41040e9fffe9eefc91874180433f8bded8e0324a20bf76d8969c64eb2bd75c27`。不能用包装目标摘要替底层 Git 资格。Bodhi 派来源写者交链接链与权限、发行来源/许可、底层可执行及 runtime、argv、版本来源、hooks/filters/EOL 与生效配置、消费者清单；独审离线核闭包，Root 另签。之前仅准静态来源检查，暂停依赖它的正式 Git 动作；不执行未知目标探版本、不查凭据、不改旧 INPUTS，不撤销历史检查点。此路线不能闭合就维持 HOLD；换另一绝对路径须按新对象全量重绑，不自动切换。
96: 

## /home/hatch/workspace/goals/levnote/hidden_files/tasks/s372-result-full.md

{"path": "/home/hatch/workspace/goals/levnote/hidden_files/tasks/s372-result-full.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 65534, "device": 94, "inode": 1470952, "nlink": 1, "lstat_bytes": 7000, "mtime_ns": 1795930764246788153, "acl_xattrs": {}, "bytes": 7000, "sha256": "c29e953ac15e87ee6b41d0a3fe0bc9251ddbd3724f0a21b05fdc2416280cf514"}
1: **S372 逐项资格结论：成立——两份磁盘 `git.real` 与 R2 旧 Git 字节一致、旧94项当前复核为93匹配/1漂移、本地HEAD loose commit摘要一致；不成立——当前 `/usr/bin/git` 等于旧INPUTS普通Git原件，以及2904项保护集合全体保持不变；NOT_DETERMINED——Git认证发行/包装器来源许可、完整实际执行身份与runtime/config/消费者闭包、最终平台身份结构和capture资格。继续 GIT_HOLD / QUALIFICATION_OPEN。** 当前证据域为 `.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-02/`，首批静态清单保存在相邻 `s372-20261129-01/`；仍缺上述闭包、最终独立结构oracle、capture required+allowed全集及完整解码/语义资格、独审和Root精确范围接受。首批保护自检30 PASS/1 FAIL原样保留。
2: 
3: 星驰，S372；2026-11-29。已消费R35槽位5/Q3、R2-22/23、S323收敛包和S243/X84材料；只在S323所定successor新证据域落笔。本报告是02当前版本，补充并收窄01报告的保护口径，不覆盖原报告。
4: 
5: ## Git与实际文件
6: 
7: |事项|实测及判断|
8: |---|---|
9: |当前入口|`/usr/bin/git` 是 symlink → `../lib/git-core/hatch-git`；目标9768 bytes，SHA-256 `41040e9fffe9eefc91874180433f8bded8e0324a20bf76d8969c64eb2bd75c27`。不是旧4,066,232-byte原件。|
10: |底层文件|`/usr/lib/git-core/git.real` 与 `/usr/bin/git.real` 均为4,066,232 bytes，SHA-256 `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201`。匹配R2旧pin成立；逐路径登记元数据，不把两个名字当独立发行来源。|
11: |静态链|包装器 `REAL=/usr/lib/git-core/git.real` 和 `exec` 路径有源行号；7个链节点/别名、父目录权限/ACL xattr逐项登记。没有实跑exec trace，也没有静默切换执行路径。|
12: |发行/runtime|本机dpkg自述Git `1:2.43.0-1ubuntu7.4`/amd64；版权与GPL-2原件已pin。163个git-core可执行候选、36个ELF runtime静态候选有路径/字节/hash；认证发行、包装器来源许可、全部解释器/helper和loader实际选择仍NOT_DETERMINED。|
13: |仓库对象|直接静读HEAD=`43057c5b656b51edf882fd50694e49fdc81276e2`，loose对象zlib解码并复核Git SHA-1/长度；非远端回读、非全树或行为接受。|
14: |配置与消费者|配置仅取非敏感白名单，global仅元数据；具名hooks/属性和7件历史消费者来源行号入账。include/filters/EOL/调用覆盖、当前最终X61工具选择及全消费边/重绑仍NOT_DETERMINED，所有政策消费者保留HOLD。|
15: 
16: 静读发现包装器在一般命令前可能迁移身份配置、隔离并重写config或移走hooks。因此本片没有调用任何Git子命令、Git版本命令、git.real、credential helper或ldd；无网络查询、提交、推送、远端回读或凭据值采集。身份等于旧文件不代替运行信任。
17: 
18: 详细原件：01的 `git/ASSESSMENT.md`、`git/objects-and-runtime.json`、`git/config-consumers.json` 与 `selection.json`。旧94项逐行有expected/actual；历史generation-02/revision-04/runtime-view-05仅作参考，未充任当前最终选择。X84 PASS只保留旧准备材料范围。
19: 
20: ## 身份和capture已整理
21: 
22: - `01/identity/inventory.json`：G1 73、G2 5369，共5442完整历史期待记录；303件源码锚/声明行和hash。533条前缀异常逐行无重漏，保留8条源码反例与525条待证；最终真实父子关系均NOT_DETERMINED，不按最后斜线补父，不从最终运行输出反造oracle。
23: - Windows 81声明分列80测试候选＋1 TestMain入口；4个历史SKIP名字/来源保留，Linux no-test不作为Windows豁免。没有增加原validation6的73/5369。
24: - `01/capture/inventory.json`：40键＝37目录＋3单文件，151条历史最低label→actual映射，46件生产者来源锚；三单文件Linux无.png与Windows候选显式区分。
25: - Windows draw.io两图、engine package四图与preview同包三图为独立阶段静态候选，未并入Linux151。最终required、allowed files/dirs尚未冻结；完整PNG/JSON解码、预算和独立语义oracle、文件系统负例仍缺；没有新capture或旧图播种。
26: 
27: 这些是可逐行核对的整理清单，不能写成5442测试通过、151图已验或工具资格成立。
28: 
29: ## 首批真实FAIL与02保全
30: 
31: 首批10件最终manifest生成后，**“全部2904保护成员不变”检查失败，30 PASS/1 FAIL，采集器exit1**。原manifest、报告、全部10件字节原样保留，不能将首批改报通过。
32: 
33: 02逐项回读仍观察到12项差异，均在活动 `native/`：
34: 
35: - App六件：`command_palette.go`、`find_keyboard_lifecycle_test.go`、`find_keyboard_test.go`、`search_navigation.go`、`search_navigation_test.go`、`workbench_chrome.go`。
36: - drawio：`parse.go`、`svg.go`及目录元数据；graphview：`draw.go`、`scene_preview.go`及目录元数据。
37: 
38: 共10个源码文件、2个目录，前后长度/hash/mtime见 `CHANGE-DISPOSITION.json`。**来源/写者NOT_DETERMINED，不从时间戳归因；没有回滚或触碰这些文件。** 本证据流程的写入调用只指向新证据域，但不能据此将整个活动产品树宣称为不变。
39: 
40: 分组观察：候选树1874项不变；具名Git仓库状态25项不变；其余具名保护376项不变；活动native629项中617不变、12变化。合计2892不变/12变化。首批工具及身份/capture源码锚字节复核无漂移，10件payload哈希均匹配；这些局部事实不抵消广域保护FAIL。完整validation6未递归核验，不宣称其全域稳定。
41: 
42: 02只封存失败、范围及当前报告；即使02材料校验通过，也不是独审、工具资格或对01广域FAIL的解除。源码/工具/环境变化仍要另冻最终选择。
43: 
44: ## 批次、未执行与交付余项
45: 
46: 01批10件；02批4件：`CHANGE-DISPOSITION.json`、`READ-FIRST.md`、本报告和`MANIFEST.json`。两批均≤10件，每件create-only并回读；manifest排除自身防自指。01另有一次selection采集器AttributeError，发生于输出创建前，确认无部分文件后修正，错误亦留账。
47: 
48: 本执行者未向产品、A7候选、validation6、旧工具、旧INPUTS或X61控制件发出写入；未跑Go/受审harness/正式轮、未签生产件、未提交推送。未改历史首次559项中的FAIL或02旧5442记录。活动native观察到的变化单列，未假装不存在。
49: 
50: 请求的 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s372-result.md` 不在本会话允许写根内，且不能升级权限。**未写该goals路径；实际完整报告为本02证据域 `tasks/s372-result.md`，有权限的任务收集方仍需收录。** 没有绕过权限或把替代路径谎报为指定路径。
51: 
52: 后继分别闭合S323 R23-01～06的可信来源/许可、完整runtime/argv、实际配置、全消费者重绑，再交独审和Root按确切对象/平台/配置/消费者接受；R22另交最终独立结构与capture资格。原Git HOLD、A7/A17/L5、Windows和D1门均不代签。

## /home/hatch/workspace/goals/levnote/hidden_files/tasks/x123-result.md

{"path": "/home/hatch/workspace/goals/levnote/hidden_files/tasks/x123-result.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 65534, "device": 94, "inode": 1471074, "nlink": 1, "lstat_bytes": 9043, "mtime_ns": 1795931073682509712, "acl_xattrs": {}, "bytes": 9043, "sha256": "2e0e72970c57c26600c1725baa64310756665ab62db2528bbf723f76f5023c59"}
1: **X123 总 verdict：PASS。** S372 的静态证据整理、失败保全及继续 HOLD 的处置成立。此 PASS 仅接受本片整理结果；Git、最终执行身份、最终平台结构和 capture 资格仍为 **NOT_DETERMINED／GIT_HOLD／QUALIFICATION_OPEN**。
2: 
3: 复审人：星驰，X123。日期：2026-11-29。本次仅做文件读取、元数据核对和内存计算，未改任何文件，未执行 Git、Go 或正式轮。
4: 
5: **1. 成立项核验：PASS。**
6: 
7: 独立读取并复算 SHA-256：
8: 
9: | 磁盘对象 | 实测字节数 | 实测 SHA-256 |
10: |---|---:|---|
11: | `/usr/lib/git-core/git.real` | 4,066,232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
12: | `/usr/bin/git.real` | 4,066,232 | `eb54b535467e0975c1284d4c4d08eea779aeb248a5d34b02e2ee171382e22201` |
13: 
14: 两者均与 R2-23 登记的旧 Git 字节数、哈希一致；两个路径不能据此算作两个独立发行来源。
15: 
16: 将 `selection.json` 的 expected 逐项与旧 `INPUTS.json` 原件对照，再重新计算全部 94 个对象，结果为 **93 MATCH／1 DRIFT**，与登记完全一致。唯一漂移项是 **`/usr/bin/git`**，没有漏报或错报。旧 INPUTS 原件也仍匹配其 18,946 bytes／`0e156a63905aec210d2bb68802254f58e1971f96c83068accaee5cf24e383f3d` 登记。
17: 
18: 依据：[selection.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/selection.json)、[R2-23 原裁定](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r2-20261126.md:94)。
19: 
20: **2. 不成立项核验：PASS，两条否定结论均有证据。**
21: 
22: 当前 `/usr/bin/git` 为符号链接，链接文本为 `../lib/git-core/hatch-git`。解析后读取目标，实测 **9,768 bytes**，SHA-256 为：
23: 
24: `41040e9fffe9eefc91874180433f8bded8e0324a20bf76d8969c64eb2bd75c27`
25: 
26: 因此，它不等于旧 4,066,232-byte Git 原件。登记正确区分了链接本体和目标，没有拿包装器摘要替代底层 Git 资格。
27: 
28: “全部保护对象保持不变”也确实不成立。按原采集器相同的字段口径重新核对全部 2,904 项，当前仍为：
29: 
30: | 分组 | 总数 | 不变 | 变化 |
31: |---|---:|---:|---:|
32: | candidate/tree | 1,874 | 1,874 | 0 |
33: | 具名 Git 仓库状态 | 25 | 25 | 0 |
34: | 其他具名保护对象 | 376 | 376 | 0 |
35: | 活动 native | 629 | 617 | 12 |
36: | **合计** | **2,904** | **2,892** | **12** |
37: 
38: 依据：[保护前像](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/PROTECTED-BASELINE.json)、[差异处置记录](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-02/CHANGE-DISPOSITION.json)。
39: 
40: **3. 登记完整性：PASS。**
41: 
42: 核对结果超过抽样范围，已对主要历史记录进行全量对应比较：
43: 
44: - **5,442 条身份**：G1 73 条、G2 5,369 条，完整名字、包名及历史期待状态均与原 expected list/map 一致；各阶段无重复。G2 的 4 条历史 SKIP 保留。全部最终结构关系仍为 `NOT_DETERMINED`，本片执行为 `NOT_RUN`。
45: - **533 条前缀异常**：与 S323 `ACTIONS.json` 逐项、逐序一致，533 个身份唯一，保留 **8 条源码反例＋525 条待证**，没有补造父身份。
46: - **40 键／151 条映射**：40 键唯一，37 目录＋3 单文件；151 条 label→actual 映射与历史来源逐项一致，actual target 无重复。最终 required、allowed files/dirs 仍未冻结，内容解码仍为 `NOT_RUN`。
47: 
48: 抽查覆盖含斜线的 `…PreserveUnicodeCRLFAndUndo/paste/host`、中文名称的 `…HeldDraftControlsCannotRetarget/放弃标签输入/scroll`，以及三条 Linux 无 `.png`、Windows 候选带 `.png` 的单文件映射。均未将名称前缀当真实结构，也未将历史最低集当允许全集。
49: 
50: 另复算 **303 件身份源码锚、46 件 capture 生产者源码锚**，均无字节漂移。Windows 81 个声明仍正确拆为 80 个测试候选＋1 个 TestMain。
51: 
52: 依据：[身份清单](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/identity/inventory.json)、[capture 清单](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/capture/inventory.json)。
53: 
54: **4. 失败保全：PASS，须保留采样时点限定。**
55: 
56: 01 原 manifest 仍为 **31 项检查、30 PASS／1 FAIL**；失败项确为 `all baseline members unchanged`。执行日志保留了 manifest 写入后的 `AssertionError` 和 exit 1。01 的全部 10 件原件与 02 绑定的原始哈希一致，没有覆盖或改报通过。
57: 
58: 登记的变化路径与当前工作区相符，仍是以下 **10 文件＋2 目录**：
59: 
60: - App 六件：`command_palette.go`、`find_keyboard_lifecycle_test.go`、`find_keyboard_test.go`、`search_navigation.go`、`search_navigation_test.go`、`workbench_chrome.go`。
61: - drawio：`parse.go`、`svg.go` 及该目录元数据。
62: - graphview：`draw.go`、`scene_preview.go` 及该目录元数据。
63: 
64: **时点补充：**复审时，其中 5 个文件已较 02 的 `current_baseline_recheck` 后像继续修改：`find_keyboard_lifecycle_test.go`、`find_keyboard_test.go`、`search_navigation.go`、`search_navigation_test.go`、`scene_preview.go`。因此，路径集合及“全部不变不成立”的结论仍成立，但 02 的具体后像只能按其采样时点使用。
65: 
66: “来源／写者 NOT_DETERMINED、不从时间戳归因、不回滚”的记录恰当。S372 调用记录未显示产品写入；这些观察也不足以单独归因其他写者。
67: 
68: 02 的 **18 PASS／0 FAIL** 如实限定为材料封存、差异披露和失败记录保全。其 purpose、qualification、limitations 均没有解除 01 FAIL 或宣告工具资格通过。
69: 
70: 依据：[01 manifest](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/MANIFEST.json)、[02 manifest](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-02/MANIFEST.json)。
71: 
72: **5. 处置正确性：PASS。**
73: 
74: R2-23 要求来源补证、独立离线闭包审查及 Root 另签；在此之前保持 C/HOLD。R35 Q3 同样不允许以源码独审通过绕过 Git 资格。因此，S372 维持 **NOT_DETERMINED／GIT_HOLD** 正确，不能因找到旧字节的 `git.real` 就自动换路径执行或提交推送。
75: 
76: 对本片 R2-22／23 范围，仍缺清单无实质遗漏或多报。消费时应将摘要展开理解为：
77: 
78: - 认证发行与实际字节绑定、包装器来源及许可；完整 runtime、解释器/helper、固定 argv 和最终执行身份。
79: - 生效配置、include、hooks、filters、属性/EOL、调用环境覆盖，以及当前最终消费者清单、隔离和重绑闭包。
80: - 最终 source/tool/platform/tags/env 冻结；动态 `t.Run`、转义/去重、真实父子关系、533 条处置、平台/no-test/精确 SKIP；原始 JSONL／双流守恒及校验器负例资格。
81: - capture required、allowed 文件及目录全集、生产者/阶段映射、完整有界解码、预算、独立内容语义和文件系统负例。
82: - 对上述确切范围的独立资格接受及 Root 另签。Windows 原生、真实跨卷和 A7/A17/L5 等门继续分账。
83: 
84: 这些缺口仍开着，不要求本片伪造未来运行来关闭。依据：[S372 处置与交接](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-02/tasks/s372-result.md:52)、[R35 Q3](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r35-20261129.md:32)。
85: 
86: **6. 写域合规：PASS，结论限可见执行记录及具名前后像。**
87: 
88: 检查 S372 执行日志的全部 **26 个命令调用**，并检查其中 Python 调用、输出目标及 heredoc 外的 shell 命令：
89: 
90: - **产品写入：PASS。** 写入目标仅为两批新后继证据；未见产品文件写入、回滚或恢复调用。
91: - **旧工具、旧 INPUTS、控制件：PASS。** 未见写入调用，具名保护核对一致。
92: - **Git／Go／正式轮：PASS。** 未调用 Git、`git.real`、Go、受审 harness 或正式入口；Git 对象检查采用静读与哈希/zlib 计算。
93: - **提交、推送、签署：PASS。** 未见相关调用或生产签署。
94: - **批次边界：PASS。** 实际为 10 件、4 件，成功输出均采用 create-only 并读回。首次 selection 组装错误发生在打开输出前，错误及后续缺席确认有记录。
95: 
96: 上述证据不扩张为内核级全域写审计。goals 的全文副本与 02 报告字节一致；不能据其后来存在反推 S372 曾越域写入。
97: 
98: **无必须修复项。** Bodhi 落盘本复审时，请一并保留第 4 项的时点补充：02 是历史观察与失败保全材料，活动 `native/` 尚非最终冻结。X123 的 PASS 不解除任何资格或执行 HOLD。

## /home/hatch/workspace/goals/levnote/hidden_files/session-ledger.md

{"path": "/home/hatch/workspace/goals/levnote/hidden_files/session-ledger.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 65534, "device": 94, "inode": 85548, "nlink": 1, "lstat_bytes": 236092, "mtime_ns": 1795931969868530705, "acl_xattrs": {}, "bytes": 236092, "sha256": "bb7a1c6c1afc14640b2cd273ab01e830b521b29873f486b9fb232c31ff495b1a"}
594: | V6C36 | 2026-11-26 22:29 | Bodhi（控制方） | A7 检查点提交与推送（按 R1 裁定） | 完成（22:31） | 提交 43057c5b656b51edf882fd50694e49fdc81276e2（父 f47fc6d），push exit 0，ls-remote 回读 origin/main == 43057c5。口径：待验源码检查点，非行为接受。注：.git/config 的 credential helper 会被运行时剥离，推送须用 -c credential.helper='store --file=~/.git-credentials-levnote' 单次传入 |

## /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/promotion-manifest-20261126.md

{"path": "/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/promotion-manifest-20261126.md", "type": "file", "mode": "0o660", "uid": 0, "gid": 0, "device": 94, "inode": 575313, "nlink": 1, "lstat_bytes": 15266, "mtime_ns": 1795623418645134025, "acl_xattrs": {}, "bytes": 15266, "sha256": "737ff307e85009714bff7bbce85eb83b4c8918190428232e704282f98a334df8"}
205: 
206: - [ ] 当前分支仍为 `main`；上游为 `origin / refs/heads/main`。基点或后续 HEAD 变化已由 Root 核对。
207: - [ ] 当前唯一 remote `origin` 的 fetch/push URL 均为 `https://github.com/barry130/LevNote.git`。HANDOFF 中 CNB origin／github 双远端是历史配置。
208: - [ ] credential.helper 来自 `.git/config`：`store --file=/home/hatch/.git-credentials-levnote`。本任务只核配置，没有读取凭据内容或进行认证探测；推送者沿用 helper，不输出 token。
209: - [ ] 推送前获取 GitHub main 当前 SHA，必要时正常 fetch，确认远端为待推 HEAD 的祖先。分叉或存在新提交时由 Root 处理，不强推、不改写历史。
210: - [ ] `.gitignore` 第 51 行 `.localtools/` 生效，目标 manifest 被忽略；`git ls-files .localtools/bodhi-continuation` 当前为 0。本次 staged／commit 中 `.localtools/` 路径为 0。
211: - [ ] `.localtools/` 已有 **494 个历史跟踪文件**，不能声称整个目录从未入库，也不删除旧证据。本次要求为不新增／修改该目录内容进入提交。
212: - [ ] index／提交严格为本表 17 项：16 M + 1 A、0 D；无凭据、构建产物、候选快照、vendor、配置或文档等额外改动。
213: - [ ] 提交信息绑定真实 validation6 与 Root A7 验收；记录新 commit SHA、父提交及 scope/hash 回读。
214: - [ ] 执行正常推送 `git push origin HEAD:refs/heads/main`，禁止 force。
215: - [ ] 推送后用 `git ls-remote origin refs/heads/main` 回读，远端 SHA 精确等于本地 HEAD；记录命令、exit 及回读结果。

## /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/git/objects-and-runtime.json

{"path": "/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/git/objects-and-runtime.json", "type": "file", "mode": "0o660", "uid": 0, "gid": 0, "device": 94, "inode": 1466992, "nlink": 1, "lstat_bytes": 189909, "mtime_ns": 1795930106113487047, "acl_xattrs": {}, "bytes": 189909, "sha256": "333e7dac3f5eac6cf3ef6d01c88169226976a7c55a944c2e2b1c8a2c4c688d29"}

## /home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/selection.json

{"path": "/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a14-convergence-20261127/successor/s372-20261129-01/selection.json", "type": "file", "mode": "0o660", "uid": 0, "gid": 0, "device": 94, "inode": 1468615, "nlink": 1, "lstat_bytes": 335044, "mtime_ns": 1795930181879488822, "acl_xattrs": {}, "bytes": 335044, "sha256": "3017b44aeddc85dbc269ce4f625ebbb31cc0fc61120190ae3f1cc8a764d7d4cf"}
