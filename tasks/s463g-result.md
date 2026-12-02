# S463g · Freeze-08 材料接续封存报告

复验时间：2026-11-30 20:16:10 UTC。修订：`S463g-final-01`。本报告范围仅为材料静态封存；X148x 独立预检裁可与 Bodhi 宿主执行仍待进行。

## 接续盘点

| 简报要求 | 中断时点状态 | 本次接续结果 |
|---|---|---|
| xattr 等值集与全面清扫 | 主体政策、`common.py` 与监督器守卫已改；但 `common.guard` 已要求每个复制文件收据包含原件 xattr 集，而 `prepare-copy.py` 生成的 `copy-pins.json.files[]` 尚未写入该字段，形成跨文件契约缺口。 | 补上逐复制文件的 `xattrs` 收据字段；静态审计钉住 preparer 与 guard 两侧契约，并完成全材料期望扫描。无剩余活动空集守卫。 |
| 新 base、派生路径和预检目录 | G base `/home/levnote-freeze08-s463g-01`、派生路径及 `runs/preflight-s463g-01` 已登记；base 未创建。S463f 状态已记录。 | 保留并复核全部路径登记；G base 和运行目录仍未创建。当前命名空间中 S463f base 路径不存在，不重建、不复用，物理保全不能在本次验证。 |
| 事故 05 入 basis | 事故 05 原文已在 basis，basis inventory 已含 13 件。 | 逐字节复核 13 件 basis，事故 05 的大小与 SHA-256 与原文一致；继续纳入最终全量 pin。 |
| 全量重钉、两次读回、自检及 S463f 差异 | 接续前已有一轮 S463g 静态封存与两次读回，但在确认 copy-pins 缺少 xattr 收据字段后，不再把它当最终版本。 | 先将旧封存输出和旧报告原样归档；修复后重新封存。最终 63 件目录 pin、58 项两次读回、自检零不符；S463f→S463g 差异表逐行更新。 |
| 执行边界 | 未运行制备器、探针或正式命令。 | 本次保持未运行。正式 test 仍为 `0/28`、未获授权；预检裁可待 X148x。 |

### 保留件

- S463f 材料目录 60 件原样保留；本次对 60 项完整八字段 pin 逐件复验，全部匹配。没有回写 S463f。清单见 [previous-revision-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/previous-revision-pins.json)。
- S463g 中与 S463f 字节相同的 34 件材料保持不变；完整差异见下文及 [revision-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/revision-diff.json)。此前差异文件把自身误列为 unchanged；本次按实际字节修正为 `MODIFIED_COPY`。
- 上一轮封存的 7 个输出文件与旧报告按原字节归档在 [s463g-intermediate-seal-20261201-01](s463g-intermediate-seal-20261201-01/)；清单 SHA-256 为 `a731d6fbf2612ae094ca0710905691c0451730c108355d7a5ecfe4fd7f2cd090`。它们保留为历史证据，不作为本版的最终读回。
- 既有来源清单、R56 裁定、事故 01–04、容量与已消费现场清单均保留；扩充后的 basis 及 363 项 preservation baseline 分别由 [basis-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/basis-inventory.json) 与 [preservation-baseline.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/preservation-baseline.json) 记录。

### 补完件

- `prepare-copy.py` 现在在 17,401 个复制文件收据中逐项记录复制后的完整 xattr 名值映射；写入后先与来源记录比对。`common.guard` 同时验证收据字段和副本实际集合都与 `source-attributes.json` 原件记录相等。
- 完成生成材料、目录、监督器输出、控制收据与持久作业日志的 xattr 期望清扫；机器可读映射见 [xattr-policy.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/xattr-policy.json)，逐类对照见下节。
- 重钉 63 件目录内容与物理字段，重新生成最终两次读回、pin 自检、交付核验和 63 行差异表；无 base 重制。

## xattr 政策对照表

比较的是完整属性名到值字节的映射（值以小写十六进制记录），不忽略、不清洗、不归一化任何属性。环境运行时记录到的生成类集合为三项：`user.hatch_tainted`、`user.hatch_tainted.n`、`user.hatch_tainted.u`，各自值为 ASCII `1`（hex `31`）。逐材料路径集合见 `xattr-policy.json`。

| 守卫 / 文件类别 | S463f 旧期望 | S463g 新期望 |
|---|---|---|
| 原始项目文件（制备及 common guard） | 与来源记录集相等 | 不变：与 `source-attributes.json` 对应完整名值集相等 |
| 原始项目目录 | 与目录来源记录集相等 | 不变：与目录记录完整名值集相等 |
| 17,401 个复制输入文件（`common.guard`） | 空集（`not listxattr`） | 按路径与 `source-attributes.json` 对应原件记录完整相等；新增、缺失或值变更即失败 |
| 1,838 个复制目录（`common.guard`） | 空集（`not listxattr`） | 按路径与来源目录记录完整相等；当前记录虽为空集，也不是全局零属性假设 |
| 材料源文件（`material_check`） | 只核内容和物理 pin | 与 `xattr-policy.json` 的逐路径集合相等 |
| 项目文件复制阶段 | 没有复制后 xattr 比较 | 复制后立即与原件记录比较，失败则不发收据 |
| 目录复制阶段 | 没有复制后 xattr 比较 | 复制后立即与来源目录记录比较 |
| 材料辅助副本 | 只核内容/物理 pin，没有 xattr policy | 逐材料路径冻结集合；来源、副本、每次 guard 都核对 |
| `telemetry/mode`（`off\n`） | 没有 xattr 断言 | 明确三项运行时集合；写后复核并记入 auxiliary receipt |
| `copy-pins.json` 与 `host-binding.json` | 只核内容/物理 pin | 明确三项运行时集合；每次 guard 复核 |
| `common.put` 生成的控制文件 | 写后无 xattr 断言 | 每次写后立即要求三项运行时集合 |
| 监督器 receipts、JSONL、identity/raw、stdout/stderr | 只核内容、pin 或捕获结果 | 写后核对三项集合，阶段退出时递归复核全部文件 |
| Bodhi 持久作业日志与记录 | 事故前无完整集合核验 | 宿主证据逐项记录三项精确集合，任何不符阻断交接 |
| 13 件 provenance 原件 | 与 provenance 清单相等 | 不变：原地逐件完整名值集；不复制 |
| 封存器生成的 pin/读回/交付输出 | 内容 pin；无独立 xattr 断言 | 写后要求三项运行时集合；最终 63 件本地材料均实测为同一集合 |

S463f 的复制文件空集规则在此环境恒不成立：运行时给经手文件打标，且事故 05 的预检在任何探针启动前即因此停止。按原件记录逐项相等仍是 fail-closed：任何新增、缺失或值变化都不相等并停机。该政策不授权去除属性，也不削弱本环境可执行的校验强度。当前 63 件材料文件的实际 xattr 集只有一个变体，正好是上述三项；各类生成目标在新运行时中的期望仍待 X148x 独立裁可。若超出 X148x 权限，须升级 Root，裁可前不得预检。静态扫描在活动代码中未发现残留空集 guard；只保留了对照表与事故原文中的历史性旧规则记述。

## 新路径、S463f 状态与参数差异

| 参数 | S463f | S463g |
|---|---|---|
| Base | `/home/levnote-freeze08-s463f-01` | `/home/levnote-freeze08-s463g-01`（只登记，未创建） |
| 修订 / 材料目录 | `S463f-final-01` / `.../s463f-materials-final-01` | `S463g-final-01` / `.../s463g-materials-final-01` |
| Copy / stage / slot | S463f base 派生路径 | `/home/levnote-freeze08-s463g-01/inputs`、`/home/levnote-freeze08-s463g-01/evidence-stage`、`/home/levnote-freeze08-s463g-01/slot/go.lock` |
| 预检运行目录 | `runs/preflight-s463f-01`（已消费） | `runs/preflight-s463g-01`（仅登记，未创建） |
| test / vet / build 运行目录 | `.../runs/{test,vet,build}-s463f-01` | `.../runs/{test,vet,build}-s463g-01` |
| S463f base 生命周期 | 已报告制备成功、预检被拦、原样保全待 X148x | 列为已消费，不删除、不修补、不复用；当前命名空间路径不存在，故本次不能独立核实其物理保全 |

`parameter-diff.json` 记录 23 个直接参数叶差异、9 个派生环境差异、72 个执行计划叶差异；pin 沉降参数无变化。28 条 argv/包/选择器/判据、R56 身份与边界、6.5 GiB 容量预算及至少 512 MiB 持久归档要求不变。完整对照见 [parameter-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/parameter-diff.json) 与 [parameters.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/parameters.json)。

S463f 材料登记状态为：制备成功，17,401 个输入副本及 copy-pins/host-binding 收据齐全；`runs/preflight-s463f-01` 在任何探针启动前被旧零 xattr 守卫拦下，`completed_commands=0`，待 X148x 处置。该状态保留在 runbook 中。当前 `/home/levnote-freeze08-s463f-01` 不存在；我们没有尝试重建或移动，因此不能把材料历史登记说成现场物理复验。S463g base 同样未创建。

## S463f → S463g 逐项差异表

全量 63 项：34 件逐字节不变、19 件修改、3 件新增、7 件最终封存重生。每一行均列旧 pin 与最终 S463g SHA-256；S463f 60 项八字段原 pin 全部复验匹配。

| 工件 | 状态 | S463f SHA-256 | S463g SHA-256 | 变化说明 |
|---|---|---|---|---|
| `BODHI-RUNBOOK.md` | `MODIFIED_COPY` | `a3932d9938abee89b7b8f9377e8ea1d6bc8a0877c287ebc003f5094a1cd590e6` | `a47b52a19ed8dfc2c5f923450a91f8965c6d998ac4db69587b9afaa2e8eed4ea` | Adds the S463g xattr review gate/crosswalk and new paths; records that the S463f base is absent in this namespace. |
| `INPUT-CLASSIFICATION.md` | `MODIFIED_COPY` | `700ed7c3ea7f6ab52fbe98ee5942b74dc59eeb09843d27935ffa993ebfdac1cd` | `373beb078f8b277318ffe9aef72763328f99789f2dcf847a5717cabdb47e4c17` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `PIN-STABILITY-SEMANTICS.md` | `MODIFIED_COPY` | `08acd658287b8b385e7e752767c7c6275803e7367d5cda96d84f2bc8a2b05de9` | `640504d76e2b4222c8e7db77d2d5d03afbc89ebb63f8c6bc8aba77c2d0e78a96` | Clarifies the exact-set xattr guard and consumed-base lineage; pin settling behavior remains unchanged from S463f. |
| `S437-DIFF.md` | `MODIFIED_COPY` | `c98292e1abf416f3c2ef2819c6edaa70a9eae22cb6d75d1c53dd200f37aaf210` | `6dc8f9462db72eceef99ceb14c75551de91a036058a2ed44f43b85c8c7589eef` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `XATTR-POLICY.md` | `ADDED` | `—` | `31869fbf9079e532da93700bd5ee334100349be187cd972a415e625fece54d45` | Documents the old-to-new guard crosswalk, evidence limits and required independent review. |
| `arrival-audit.json` | `UNCHANGED_COPY` | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | Byte-for-byte unchanged from S463f. |
| `artifact-inventory.md` | `REGENERATED_AT_FINAL_SEAL` | `12684a8bb897e595feba5356bb8dbeb16ab5111fa249156f19e283720ade651f` | `f5f0639e9070f09a0ea293210f0d28eb7e0900fd11e3fef5f05f9ce2c4bf52ac` | Regenerated S463g content-pin listing. |
| `basis/ctrl-freeze08-prepare-incident-01.md` | `UNCHANGED_COPY` | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-02.md` | `UNCHANGED_COPY` | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-03.md` | `UNCHANGED_COPY` | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-04.md` | `UNCHANGED_COPY` | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-freeze08-prepare-incident-05.md` | `ADDED` | `—` | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` | Adds the exact original incident 05 bytes. |
| `basis/ctrl-nonroot-probe-20261201.txt` | `UNCHANGED_COPY` | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-void-base3-manifest-20261201.txt` | `UNCHANGED_COPY` | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | Byte-for-byte unchanged from S463f. |
| `basis/ctrl-void-bases-manifest-20261201.txt` | `UNCHANGED_COPY` | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | Byte-for-byte unchanged from S463f. |
| `basis/r54-result.md` | `UNCHANGED_COPY` | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | Byte-for-byte unchanged from S463f. |
| `basis/r55-result.md` | `UNCHANGED_COPY` | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | Byte-for-byte unchanged from S463f. |
| `basis/root-ruling-r56-20261201.md` | `UNCHANGED_COPY` | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | Byte-for-byte unchanged from S463f. |
| `basis/s463-brief.txt` | `UNCHANGED_COPY` | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | Byte-for-byte unchanged from S463f. |
| `basis/s463b-brief.txt` | `UNCHANGED_COPY` | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | Byte-for-byte unchanged from S463f. |
| `basis-inventory.json` | `MODIFIED_COPY` | `ff2ec4e2f7c5e5f69203a257144157f424541f87db3ae52d3863e50f9e0a26ce` | `d899d60a8966ac5b30dca6fa0ee7e827b79414b6800d008788a5346cdd942695` | Adds and pins incident 05; records S463g revision and complete basis count. |
| `boundary-probe.py` | `UNCHANGED_COPY` | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | Byte-for-byte unchanged from S463f. |
| `command-comparison.json` | `MODIFIED_COPY` | `2925f23c277f79bf85476a34d8c09443f5389bcf78669d51a06ab1955fe7861f` | `610a8bf8300f48d4ad7bcb157eb73c6208f0b2a5bbf7aab3fa4d76769373825e` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `command-input-audit.json` | `MODIFIED_COPY` | `9ba801ac8cd68ac9162700339330142900c79148a9c4deabe222374e20d14b7d` | `b32dbca68ba23c20ae0191a84c549fc02cbc17c1683abab071f8b5aaa1bb3411` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `common.py` | `MODIFIED_COPY` | `e6360e36438945628ecfc6117f77fb21fc0ef1cb69c2c76b933200c386747e80` | `f2e4cbc13d41be06a7c3bcdc2139652b74128012aa806e9656898a4b92f0e38c` | Records each copied input’s exact xattr name/value set in the receipt for the source-record guard. |
| `consumed-base-preservation.json` | `UNCHANGED_COPY` | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | Byte-for-byte unchanged from S463f. |
| `consumed-base3-preservation.json` | `UNCHANGED_COPY` | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | Byte-for-byte unchanged from S463f. |
| `delivery-verification.json` | `REGENERATED_AT_FINAL_SEAL` | `11255d0296cc14d93f27c39d0a9d029935f12a9775f4c42d643645c08f8cfde3` | `cf10bf1b66a73aedcc1e3b0e0fa54e68244415a8c2dceb1008bfcb09207f3f1c` | Regenerated final delivery attestations and pending authorization state. |
| `drop-exec.py` | `UNCHANGED_COPY` | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | Byte-for-byte unchanged from S463f. |
| `execution-plan.json` | `MODIFIED_COPY` | `f03ff4e1b83e06502c1f2891871fa94920e6a593362fb561cf4765a26c73bd51` | `bacf9499de4296af1bc96b7a96339d911638a6b4d27c0f545809401ca84ecb6f` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `host-supervisor.py` | `MODIFIED_COPY` | `b29b3c5540d23c469a7c232f02576a2882f66eee1dd0db794bbe181e7c76e19c` | `502bc2b905973a342249cc2786a8a22bde63a3e43b9408cde38222329cf6df57` | Checks controller-generated files after writes and recursively checks supervisor outputs. |
| `input-classification.json` | `UNCHANGED_COPY` | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | Byte-for-byte unchanged from S463f. |
| `ledger-worker.py` | `UNCHANGED_COPY` | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | Byte-for-byte unchanged from S463f. |
| `material-pins.json` | `REGENERATED_AT_FINAL_SEAL` | `f267a8ae7f2955bdb940a1b30ab7e029b404b91c620b2da1cf79465191d2f322` | `457357dd61c1ab114121fe169c52fe776c0cd6d2e0c3762b966ed6ce3f1e0da4` | Regenerated over final S463g material inputs. |
| `parameter-diff.json` | `MODIFIED_COPY` | `8ff05086fe0475496fcda3bcc1396a8a5430a9d7f6de3208e1613cb3d0056787` | `3e9f2d2047daaab232bf7238d91101d75e712b25ca3085fc205106fdd716b776` | Rebuilds parameter/environment/execution-plan leaf changes from S463f to S463g. |
| `parameters.json` | `MODIFIED_COPY` | `162c82a2a354da794d204b7a7d6610143f410bd300b82bfae34e064c79e7777c` | `b63739a2e7a49517d2ffa1e845093c06c8372ed9bdbc54f477c46540e9b4e16b` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `pin-self-check.json` | `REGENERATED_AT_FINAL_SEAL` | `b68164ddd583c1563edc0f79bc83348820af7724065886e297124dc3829d5d29` | `aa3fac4a5d713a73535cacb70e8b9038410a84075e57f30841dc210a39627c10` | Reconstructs pins from the final physical S463g files. |
| `prepare-copy.py` | `MODIFIED_COPY` | `db8a0bbcf13c79862fa677a3eef925e9372cd55e0faf59f9f1220fc69c5e8231` | `80a6cfe1eaee4f603a7a80b2e26370ba3103ca6de3a6425096d12b6170d55d42` | Includes each copied input’s exact xattr set in its copy-pins file entry. |
| `preservation-baseline.json` | `MODIFIED_COPY` | `2b5bd6f3c8e37a03bc7c681b96ea02625d3dc1cbb87f30398ecf713cc8e1fb47` | `2d98b01a7cb718bc32f08db2c4402fca8fa9446b7048690c767fc90c4ff6e8e7` | Inherits S463f preserved baseline, adds its full 60-file material directory, and preserves the existing S463f capacity proof in the complete Freeze-08 file-set guard. |
| `previous-revision-pins.json` | `MODIFIED_COPY` | `e7c39e8d89f70671bd01864b71097d399e80dd90cffe021b577fdc3b31b9d559` | `852b00c7d00f758652c1906087d2af7345426a3cd267237edd2af636c8a98891` | Rebuilds immediate-predecessor pins to cover all 60 S463f files. |
| `prior-material-candidate-pins.json` | `UNCHANGED_COPY` | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | Byte-for-byte unchanged from S463f. |
| `probe-contract.json` | `MODIFIED_COPY` | `200ae01e5aed6d1884ed80b96df77294d720945fc2ce57e4ad90a75b3bb3166b` | `1689e185a794dbcb1b967cf857c857a0ce8ee19b3540f908df4708da32e1e0a2` | Adds xattr exact equality to expected outcomes and all name/value mismatches to stop conditions. |
| `probe-exit0.elf` | `UNCHANGED_COPY` | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | Byte-for-byte unchanged from S463f. |
| `provenance-attributes.json` | `UNCHANGED_COPY` | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | Byte-for-byte unchanged from S463f. |
| `readback-01.json` | `REGENERATED_AT_FINAL_SEAL` | `832e8f71c4c3dd9910d6241d8a8d8e595a43af7226f4dae905bbd42a39e7d139` | `0cd5b5021bee2036e477302aa90d3bcd3207ee508f0183fcb9da6b61987eadb8` | First complete S463g full-pin readback. |
| `readback-02.json` | `REGENERATED_AT_FINAL_SEAL` | `ba1cd316a7892a13bd91de0b843071cb06c061d33ef1671516db56518ddd3af1` | `1a5ef1b5ff4cab9bfce953e7bd5df4b3bf5dbfa482e447bcf102ff13b6247da4` | Second complete S463g full-pin readback after a delay. |
| `receipt-schema.json` | `UNCHANGED_COPY` | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | Byte-for-byte unchanged from S463f. |
| `reference/execution-plan-frozen.json` | `UNCHANGED_COPY` | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | Byte-for-byte unchanged from S463f. |
| `reference/external-tools.json` | `UNCHANGED_COPY` | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | Byte-for-byte unchanged from S463f. |
| `reference/frozen-inputs.json` | `UNCHANGED_COPY` | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | Byte-for-byte unchanged from S463f. |
| `reference/r53-limited-contract.json` | `UNCHANGED_COPY` | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | Byte-for-byte unchanged from S463f. |
| `reference/r53-limited-judge.py` | `UNCHANGED_COPY` | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | Byte-for-byte unchanged from S463f. |
| `reference/s434-revision-01/audit-jsonl.py` | `UNCHANGED_COPY` | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | Byte-for-byte unchanged from S463f. |
| `reference/s434-revision-01/expected-descendants.json` | `UNCHANGED_COPY` | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | Byte-for-byte unchanged from S463f. |
| `reference/s436-runner-fix/s437-supervisor-source.py` | `UNCHANGED_COPY` | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | Byte-for-byte unchanged from S463f. |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | `UNCHANGED_COPY` | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | Byte-for-byte unchanged from S463f. |
| `review-binding-contract.json` | `MODIFIED_COPY` | `36ebdaee82500f944f32eab906cba512cd45865fbea97adfa223a525dc8e8046` | `dcb550bd9540b27ba6994c0fee85f262fe6c9575c76fbca5ca628e718fd5f74b` | Authorized S463g base/revision-derived path or required xattr-policy change. |
| `revision-diff.json` | `MODIFIED_COPY` | `a34052ccc576c133f3a2b5a3452e3f59d93d1438f887abd814d8098b7bb2e5e4` | `40765d0527a57365254abfc68e890fd74418adc7ea0ddd66bd395aa4eda750fa` | Corrects S463f-to-S463g row classifications and current content pins after the receipt repair. |
| `seal-materials.py` | `MODIFIED_COPY` | `3e080a36aa923b6a6e8b9aaf7c77e000b66f8b7c062e7a89951816e31813522f` | `5f1a22c8f4fc0143b23e8bbe465769822715de76d5132db3311d57d2a1d860b9` | Validates the repaired receipt field and safely resumes only from the archived, internally consistent S463g seal before final resealing. |
| `slot-probe.py` | `UNCHANGED_COPY` | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | Byte-for-byte unchanged from S463f. |
| `source-attributes.json` | `UNCHANGED_COPY` | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | Byte-for-byte unchanged from S463f. |
| `static-audit.json` | `REGENERATED_AT_FINAL_SEAL` | `dcaab0fdffc80ba8d6cd8326a6277e8713ca51257600dfff6798c081bb42ba6e` | `e14e6b82a4e2777de29408ff7932208416de78c55eff5ea0b90a600aa87e1eb8` | Regenerated by the final S463g static material seal. |
| `xattr-policy.json` | `ADDED` | `—` | `8ba3abdeb5bb7e8627bfb383f71908991c7593a56644f1c8bb3e4197e826c265` | Adds exact per-path prepared-material mappings and explicit generated-class expectations. |

## Basis 清单

13 件原始来源逐字节匹配并纳入 pins；事故 05 原文 `basis/ctrl-freeze08-prepare-incident-05.md` 为 1,596 bytes，SHA-256 `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc`。

| Basis 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

## 两次读回与最终 pin 自检

两次读回均为 `S463g-final-01`，各覆盖材料及 manifest 共 58 项；第一次与第二次之间隔 2.06476996 秒。读回清单逐项等于最终八字段物理 pin，零漂移。自检从最终文件重建 58 项，`mismatch_count=0`。

| 证据 | 项数 | 结果 |
|---|---:|---|
| [readback-01.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/readback-01.json) | 58 | match=True, mismatch=0 |
| [readback-02.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/readback-02.json) | 58 | match=True, mismatch=0 |
| [pin-self-check.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/pin-self-check.json) | 58 | match=True, mismatch=0, same version=True |
| [delivery-verification.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/delivery-verification.json) | 63 件目录文件 | all_match=True, preflight_pass=False, formal_commands_run=0 |

## S463g 完整修订 pin 总表

材料输入及 manifest 的权威清单见 [material-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463g-materials-final-01/material-pins.json)（57 + manifest = 58 项）。下表覆盖目录全部 63 个文件；`mode` 为八进制。

| 工件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 20280 | `a47b52a19ed8dfc2c5f923450a91f8965c6d998ac4db69587b9afaa2e8eed4ea` | 97 | 1517267 | `0o100660` | 1 | 1796067311137876512 | 1796067311137876512 |
| `INPUT-CLASSIFICATION.md` | 7738 | `373beb078f8b277318ffe9aef72763328f99789f2dcf847a5717cabdb47e4c17` | 97 | 1517268 | `0o100660` | 1 | 1796065947879114964 | 1796065947879114964 |
| `PIN-STABILITY-SEMANTICS.md` | 3723 | `640504d76e2b4222c8e7db77d2d5d03afbc89ebb63f8c6bc8aba77c2d0e78a96` | 97 | 1517321 | `0o100660` | 1 | 1796067336719876411 | 1796067336719876411 |
| `S437-DIFF.md` | 5918 | `6dc8f9462db72eceef99ceb14c75551de91a036058a2ed44f43b85c8c7589eef` | 97 | 1517269 | `0o100660` | 1 | 1796065947881511514 | 1796065947881511514 |
| `XATTR-POLICY.md` | 4558 | `31869fbf9079e532da93700bd5ee334100349be187cd972a415e625fece54d45` | 97 | 1517332 | `0o100660` | 1 | 1796067297288876566 | 1796067297288876566 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1517270 | `0o100660` | 1 | 1796064842920206954 | 1796065848267631422 |
| `artifact-inventory.md` | 6623 | `f5f0639e9070f09a0ea293210f0d28eb7e0900fd11e3fef5f05f9ce2c4bf52ac` | 97 | 1517329 | `0o100660` | 1 | 1796069197773366555 | 1796069197773366555 |
| `basis-inventory.json` | 4730 | `d899d60a8966ac5b30dca6fa0ee7e827b79414b6800d008788a5346cdd942695` | 97 | 1517320 | `0o100660` | 1 | 1796067460759485814 | 1796067460759485814 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1517272 | `0o100660` | 1 | 1796064842933453251 | 1796065848267769379 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1517273 | `0o100660` | 1 | 1796064842942518567 | 1796065848268084553 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1517274 | `0o100660` | 1 | 1796064842951271374 | 1796065848268084553 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | 97 | 1517282 | `0o100660` | 1 | 1796064843556442857 | 1796065848269063042 |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` | 97 | 1517331 | `0o100660` | 1 | 1796066204288340968 | 1796066204288420067 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1517275 | `0o100660` | 1 | 1796064842963054523 | 1796065848268084553 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | 97 | 1517283 | `0o100660` | 1 | 1796064843565424578 | 1796065848269118926 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1517276 | `0o100660` | 1 | 1796064842972431988 | 1796065848268430743 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1517277 | `0o100660` | 1 | 1796064843002871219 | 1796065848268560608 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1517278 | `0o100660` | 1 | 1796064843015284925 | 1796065848268688179 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1517279 | `0o100660` | 1 | 1796064843027185731 | 1796065848268768109 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1517280 | `0o100660` | 1 | 1796064843039135640 | 1796065848268844234 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1517281 | `0o100660` | 1 | 1796064843052171550 | 1796065848268977083 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1517284 | `0o100660` | 1 | 1796064843061140192 | 1796065848269184114 |
| `command-comparison.json` | 228825 | `610a8bf8300f48d4ad7bcb157eb73c6208f0b2a5bbf7aab3fa4d76769373825e` | 97 | 1517285 | `0o100660` | 1 | 1796065947889452922 | 1796065947889452922 |
| `command-input-audit.json` | 267212 | `b32dbca68ba23c20ae0191a84c549fc02cbc17c1683abab071f8b5aaa1bb3411` | 97 | 1517286 | `0o100660` | 1 | 1796065947887815813 | 1796065947887815813 |
| `common.py` | 10944 | `f2e4cbc13d41be06a7c3bcdc2139652b74128012aa806e9656898a4b92f0e38c` | 97 | 1517287 | `0o100660` | 1 | 1796068427682872102 | 1796068427682872102 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1517288 | `0o100660` | 1 | 1796064843118859038 | 1796065848269576764 |
| `consumed-base3-preservation.json` | 2513 | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | 97 | 1517319 | `0o100660` | 1 | 1796064843574190986 | 1796065848273450112 |
| `delivery-verification.json` | 2154 | `cf10bf1b66a73aedcc1e3b0e0fa54e68244415a8c2dceb1008bfcb09207f3f1c` | 97 | 1517330 | `0o100660` | 1 | 1796069197786905771 | 1796069197786905771 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1517289 | `0o100660` | 1 | 1796064843161388920 | 1796065848269913219 |
| `execution-plan.json` | 550324 | `bacf9499de4296af1bc96b7a96339d911638a6b4d27c0f545809401ca84ecb6f` | 97 | 1517290 | `0o100660` | 1 | 1796065947884150037 | 1796065947884150037 |
| `host-supervisor.py` | 35011 | `502bc2b905973a342249cc2786a8a22bde63a3e43b9408cde38222329cf6df57` | 97 | 1517291 | `0o100660` | 1 | 1796066088075953029 | 1796066088075953029 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1517292 | `0o100660` | 1 | 1796065947891010932 | 1796065947891010932 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1517293 | `0o100660` | 1 | 1796064843211138195 | 1796065848270298368 |
| `material-pins.json` | 19105 | `457357dd61c1ab114121fe169c52fe776c0cd6d2e0c3762b966ed6ce3f1e0da4` | 97 | 1517325 | `0o100660` | 1 | 1796069195398061710 | 1796069195398061710 |
| `parameter-diff.json` | 35560 | `3e9f2d2047daaab232bf7238d91101d75e712b25ca3085fc205106fdd716b776` | 97 | 1517322 | `0o100660` | 1 | 1796067461039315040 | 1796067461039315040 |
| `parameters.json` | 4249 | `b63739a2e7a49517d2ffa1e845093c06c8372ed9bdbc54f477c46540e9b4e16b` | 97 | 1517294 | `0o100660` | 1 | 1796065947894532311 | 1796065947894532311 |
| `pin-self-check.json` | 19077 | `aa3fac4a5d713a73535cacb70e8b9038410a84075e57f30841dc210a39627c10` | 97 | 1517328 | `0o100660` | 1 | 1796069197758869061 | 1796069197758869061 |
| `prepare-copy.py` | 10028 | `80a6cfe1eaee4f603a7a80b2e26370ba3103ca6de3a6425096d12b6170d55d42` | 97 | 1517295 | `0o100660` | 1 | 1796068903903870222 | 1796068903903870222 |
| `preservation-baseline.json` | 145643 | `2d98b01a7cb718bc32f08db2c4402fca8fa9446b7048690c767fc90c4ff6e8e7` | 97 | 1517318 | `0o100660` | 1 | 1796067777931874668 | 1796067777931874668 |
| `previous-revision-pins.json` | 19706 | `852b00c7d00f758652c1906087d2af7345426a3cd267237edd2af636c8a98891` | 97 | 1517317 | `0o100660` | 1 | 1796067461006080054 | 1796067461006080054 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1517296 | `0o100660` | 1 | 1796064843245654079 | 1796065848270560772 |
| `probe-contract.json` | 4397 | `1689e185a794dbcb1b967cf857c857a0ce8ee19b3540f908df4708da32e1e0a2` | 97 | 1517297 | `0o100660` | 1 | 1796066057793951740 | 1796066057793951740 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1517298 | `0o100660` | 1 | 1796064843270094620 | 1796065848270752530 |
| `provenance-attributes.json` | 9834 | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | 97 | 1517299 | `0o100660` | 1 | 1796064843278649941 | 1796065848270842475 |
| `readback-01.json` | 18904 | `0cd5b5021bee2036e477302aa90d3bcd3207ee508f0183fcb9da6b61987eadb8` | 97 | 1517326 | `0o100660` | 1 | 1796069195504869070 | 1796069195504869070 |
| `readback-02.json` | 18904 | `1a5ef1b5ff4cab9bfce953e7bd5df4b3bf5dbfa482e447bcf102ff13b6247da4` | 97 | 1517327 | `0o100660` | 1 | 1796069197656869062 | 1796069197656869062 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1517300 | `0o100660` | 1 | 1796064843290639009 | 1796065848270922055 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1517302 | `0o100660` | 1 | 1796064843299788131 | 1796065848271041705 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1517303 | `0o100660` | 1 | 1796064843316395797 | 1796065848271151820 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1517304 | `0o100660` | 1 | 1796064843325895045 | 1796065848271227724 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1517305 | `0o100660` | 1 | 1796064843356505603 | 1796065848271616999 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1517306 | `0o100660` | 1 | 1796064843369076515 | 1796065848271690499 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1517308 | `0o100660` | 1 | 1796064843382130913 | 1796065848271805622 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1517309 | `0o100660` | 1 | 1796064843394552241 | 1796065848271895217 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1517311 | `0o100660` | 1 | 1796064843411532776 | 1796065848272100144 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1517312 | `0o100660` | 1 | 1796064843424760064 | 1796065848272190560 |
| `review-binding-contract.json` | 1444 | `dcb550bd9540b27ba6994c0fee85f262fe6c9575c76fbca5ca628e718fd5f74b` | 97 | 1517313 | `0o100660` | 1 | 1796065947890781027 | 1796065947890781027 |
| `revision-diff.json` | 40975 | `40765d0527a57365254abfc68e890fd74418adc7ea0ddd66bd395aa4eda750fa` | 97 | 1517323 | `0o100660` | 1 | 1796069120992967745 | 1796069120992967745 |
| `seal-materials.py` | 25153 | `5f1a22c8f4fc0143b23e8bbe465769822715de76d5132db3311d57d2a1d860b9` | 97 | 1517314 | `0o100660` | 1 | 1796069082240869517 | 1796069082240869517 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1517315 | `0o100660` | 1 | 1796064843459013134 | 1796065848272541457 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1517316 | `0o100660` | 1 | 1796064843470011904 | 1796065848272629139 |
| `static-audit.json` | 3361 | `e14e6b82a4e2777de29408ff7932208416de78c55eff5ea0b90a600aa87e1eb8` | 97 | 1517324 | `0o100660` | 1 | 1796069195239353837 | 1796069195239353837 |
| `xattr-policy.json` | 10811 | `8ba3abdeb5bb7e8627bfb383f71908991c7593a56644f1c8bb3e4197e826c265` | 97 | 1517364 | `0o100660` | 1 | 1796067523908875671 | 1796067523908875671 |

## 未运行与授权边界

- 未运行 `prepare-copy.py`、`host-supervisor.py`、`drop-exec.py`、任何 boundary/slot probe、ELF 或其他探针；未创建 S463g base、copy-pins、host-binding、预检运行结果或 `PREFLIGHT_PASS`。
- 未运行 Go version/list/test/vet/build 或正式命令；正式 test 仍为 `0/28`，未获授权，A9 未关闭。
- 本次执行范围仅为材料 AST/语法解析、来源与旧 pin 复核、xattr/文件集合审计、差异更新及材料封存器。X148x 独立审查 xattr 期望；若超出权限，升级 Root。Bodhi 承担实际宿主空间复测、现场保全、获授权后的制备与预检。

