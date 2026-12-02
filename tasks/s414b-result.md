# S414 接续 · R47 后 r4 编制停点报告

编制者：星驰（S414 接续会话，报告标识 S414b）。预先具名独立复审者：X146；未取得其结论。依据：原 S414 简报、R46 裁定二及 R47 追加绑定。R46/R47 均不是执行授权，不签发新额度。

**结论：`STOPPED_BEFORE_R4_CREATION / UNAUTHORIZED_EXTERNAL_BASELINE_DRIFT`。** 只读核对发现 `observed-baseline.json.external` 有七项字段位置与实物不符，其中 CA 原始字节的 SHA-256 已变。R47 明确禁止刷新外部文件及 pin；故依“发现 R47 之外的新增实质基线需求即停并报告”停止。未创建 r4，不能交付可复审的 r4 编制清单、目录重采原件或新基线，也不宣称 X146 PASS/HOLD。

## 依据与宿主映射

已通读 HANDOFF、goals 任务目录 `s414-brief.txt`、R46、R47，以及 r3 准备器、合同、清单和复审入口。原简报位置为 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s414-brief.txt`。

| 原件 | bytes | SHA-256 |
|---|---:|---|
| `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r46-20261129.md` | 5055 | `cc9df401023f282d90dc2333adb102811f0949e0cafdbd09afde930f21238e98` |
| `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a7-candidate/root-ruling-r47-20261129.md` | 3657 | `29e54f3f33aeb99eef3d2483dd4115d9afe4fb97abc5cdfddcbb0eb3050f42fc` |
| `/home/hatch/workspace/goals/levnote/hidden_files/tasks/ctrl-host-identity-sample-20261129.txt` | 409 | `88333215d48986f182f2cf5b29df5889d148742c270d2c9c8dc967211c3dd4e4` |

宿主采样具名会话为 `CTRL-HOST-SAMPLE-20261129-01`，原件 UTC 为 `2026-11-29T08:53:17Z`，采样者为 Bodhi controller host shell。原件的空白和末尾换行已按字节核对。下表使用 JSON 转义展示末尾换行，不是以三列简写代替原文。

| 环境合同字段 | r3 原值 | R46 批准的新值 | 落实状态 |
|---|---|---|---|
| `required_observations.identity.uid_map` | `"         0          0          1\n"` | `"         0     131072      65536\n"` | 停点前未修改 |
| `required_observations.identity.gid_map` | `"         0          0          1\n"` | `"         0     131072      65536\n"` | 停点前未修改 |

`compilation_observation` 和其余环境合同保持原字节。由于 r4 尚不存在，采样原件尚未复制进包；不能把“已核对来源”记成“已完成包内收录”。

## 差异保全与停点原因

差异原件：`/home/hatch/workspace/projects/LevNote/tasks/s414b-baseline-drift.json`，**3815 bytes**，SHA-256 **`334cf6bbb6486a257cdb460f0a50a749c5326f3570e964ee7b6ebc54bb103707`**。其中保留七项差异、原始失败 stderr、退出码 1、检查方法、未到达步骤及停点响应。保全 UTC 为 `2026-11-29 09:21:26 UTC`，来自 clock 工具；这是保全时间，不冒充核对的起止时间或 R47 新目录采样时间。

只读核对由独立编制辅助读取代码完成，使用 lstat/getxattr、实读与摘要、严格路径解析；没有导入或调用任何准备器函数，没有执行 Git 文件。外部比较沿用 r3 的原字段，不增加时间戳。下列路径均位于 `baseline.external`，不是拟议的新包目录绑定。

| 外部记录绝对路径 | 字段 | 旧基线 | 本次只读发现 |
|---|---|---|---|
| `/etc/ssl/certs/ca-certificates.crt` | `metadata.inode` | `817` | `818` |
| `/etc/ssl/certs/ca-certificates.crt` | `path_nodes["/etc/ssl/certs/ca-certificates.crt"].inode` | `817` | `818` |
| `/etc/ssl/certs/ca-certificates.crt` | `sha256` | `da5a7e5f0b4d971a62c8d43a2b8e563134e5d2738da4a599e4b30dbe360c14c4` | `18fee4181d89f2483dc9f1a07a8300bc7bb87b3bd38832140210977e25e83923` |
| `/usr/bin/git` | `metadata.inode` | `562` | `558` |
| `/usr/bin/git` | `path_nodes["/usr/lib/git-core/hatch-git"].inode` | `562` | `558` |
| `/usr/lib/git-core/git` | `metadata.inode` | `562` | `558` |
| `/usr/lib/git-core/git` | `path_nodes["/usr/lib/git-core/hatch-git"].inode` | `562` | `558` |

这是七个字段位置，涉及三个外层记录；重复位置分别属于目标元数据与路径链，不能合并后遗漏。检查先完成两旧代 57 个节点的对照，结果匹配；更早的现存包父链和 tasks 父链检查亦无差异。外部比较失败后即停止，未继续同一调用中后续的输入源、r3 清单全成员检查或 r3 全树快照写入，因此不把这些未到达步骤记为通过。

CA 摘要变化已超出纯目录换代。即使把 Git 入口的 inode 差异视为文件视图身份问题，准备器仍要求精确外部基线匹配；不能通过忽略 inode、换 CA、接受现值、修改比较字段或刷新旧 pin 放行。本报告只保全读到的差异，不授权这些改动，也不将本次发现反写为合格基线。未重采追平、未调权限、未切换路径。

## 换代绑定全表（未实施）

原简报七项绑定及 R47 新增恰一行如下。新列中列出的路径均为已授权的目标位置，**不表示实物已创建或绑定已完成**；不预填新 inode、摘要或复审结论。

| 项目 | 旧值 | 新值／当前状态 | 理由 |
|---|---|---|---|
| 包路径 | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3` | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r4`；未创建 | 独立新代编制域，保留 r3 |
| 编制清单 | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/MANIFEST.json`；13818 B；SHA-256 `74a3923448711c4c5f59aaa508bd6c4754a23c94d8617cddbfb012930fa98644` | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r4/MANIFEST.json`；未产生 bytes/SHA-256 | 独立清单，沿用非自指外锚规则 |
| `RECEIPT` | `/home/hatch/workspace/projects/LevNote/tasks/s398-r3-execution-01-receipt.json` | `/home/hatch/workspace/projects/LevNote/tasks/s398-r4-execution-02-receipt.json`；常量未改、未建文件 | execution-02 域外记录隔离 |
| `FAILURE` | `/home/hatch/workspace/projects/LevNote/tasks/s398-r3-execution-01-failure.json` | `/home/hatch/workspace/projects/LevNote/tasks/s398-r4-execution-02-failure.json`；常量未改、未建文件 | execution-02 失败保全隔离 |
| 未来票据路径 | r3 EXECUTION.md 仅给出 `<项目tasks内票据绝对路径>` 占位，不在该说明中固定实际票据路径 | `/home/hatch/workspace/projects/LevNote/tasks/s398-r4-execution-02-permit.json`；未建票 | 新票另绑新清单、独审与另签，不继承旧额度 |
| 封存根及 E | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/sealed-generation-01` 及其 `/exec` | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r4/sealed-generation-01` 及其 `/exec`；均未创建 | 单次新代执行域隔离，七消费者合同仅随路径重绑 |
| EXECUTION.md 相应文字与具名绑定 | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/EXECUTION.md`；r3／X140／编制者 S398 | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r4/EXECUTION.md`；拟 r4／X146／编制者 S414；未产生 | 编制者不得执行；R46/R47 仅为编制依据，双 PASS 后仍须 Root 另签与新一次额度 |
| **R47 新增：observed-baseline** | `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3/contract/observed-baseline.json`；125739 B；SHA-256 `2c4e076b6307023141c874a91dfc960b6161058d0a5b0da630cc5c9e451e60d5`；包父链键及链末节点指向 r3 绝对路径 | 目标 `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r4/contract/observed-baseline.json`；因停点未采样，逐字段新差异、新基线 bytes/SHA-256 及重采原件路径／bytes／SHA-256 均未产生；实际基线零改动 | 独立新代目录须绑定自身实物 |

## R47 重采、清单与完整机械差异状态

未在最终路径创建目录，故尚未落定 r4 目录结构、属主、权限或 ACL；**没有进行 R47 的一次新目录采样**，没有消耗该采样步骤。不存在可填入新末节点的观察值、重采原件或新基线。也未进入冻结前实物回读、冻结清单或冻结后核对阶段。保全差异 JSON 是既有外部基线的停点证据，不能充当 R47 新目录重采原件。

r3 基线的历史 `observed_utc`、共同祖先、tasks 整条父链、旧代记录、外部文件与 pin 及其余内容均未刷新。没有改变任何已采节点；没有用“已实测”接受不同的属主、权限、ACL 或 capabilities。

本轮机械差异完整范围：

- r3 包文件：新增 0、修改 0、删除 0；没有向 r3 写入、chmod、改 ACL 或移动目录。
- r4 包：目录与全部成员均未创建；不存在可与 r3 比较的 r4 字节集合。不能提供虚构的 r4 diff、清单 pin 或 STATIC-VALIDATION 通过结果。
- 项目新增仅为本报告 `tasks/s414b-result.md` 与上述差异保全 `tasks/s414b-baseline-drift.json`；旧 `tasks/s414-result.md` 未覆盖。
- 辅助代码只新建于 `/tmp/s414b_readonly.py`，用于独立只读核对；没有复制、导入或启动准备器。`/tmp/s414b-r3-before.json` 的创建步骤未到达，未产生该文件。

r3 MANIFEST 的非自指体例保持原样：排除 MANIFEST 自身、外部编制报告及未来运行域／外部执行记录，由外部报告锚定清单。本轮未生成 r4 MANIFEST，因此只有旧清单对照 pin 和停点证据 pin，不存在“r4 清单已冻结”的结论。

## 未执行声明与投递限制

未创建 r4、未改两项环境映射、未运行或导入准备器、未试跑负例、未封存、未建票据／封存根／E／receipt／failure、未调用 Git、gateway、管理器或消费者。读取 Git 入口文件的元数据和字节不构成执行该文件。没有挪填 X140/X145 的旧 PASS，也未出具 X146 独审结论。r3 仍为 `FAILED_STOPPED / STATIC_SEAL_UNCONFIRMED / GIT_HOLD`；R45 余额仍为零，总资格仍为 `NOT_DETERMINED / GIT_HOLD`。

本会话文件系统可写域仅为项目根与 `/tmp`，审批策略为 never；请求的 goals 任务目录在可写域之外。因此报告保存于 `/home/hatch/workspace/projects/LevNote/tasks/s414b-result.md`，**尚未写入** `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s414b-result.md`。没有绕过限制、请求扩大权限或覆盖旧报告。

依用户与 R47 停点要求，将上述未授权的外部基线差异呈 Root；本会话不继续编制、不自行刷新环境、不自动换路。
