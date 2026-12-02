# S463ob · Freeze-08 换代字面量微修订交付报告

署名：星驰，S463o 续作。日期：2026-12-01。生成名：`S463-A9-Base-Freeze-08`；新材料修订：**`S463o-final-01`**。

**材料微修订、全量重钉和静态终检已完成。** 本报告落实控制方本轮 a/b/c/d 换代字面量授权；此前的 `tasks/s463o-result.md` 约束冲突报告和 `tasks/s463o-arrival-verification.json` 均原样保留。它们描述到达时的停点，不再作为本轮未生成新修订的状态。材料静态通过不签发宿主预检通过或正式授权。正式 test 保持 **0/28、未获授权**；vet/build 未启动，A9 未关闭。

先核读了上述冲突报告、到达证据、S463n-final-01 材料、X148x 的 s463n 报告及项目 HANDOFF；另只读核对 goals 中两代原简报。goals 没有写入。新材料根：`.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01`。

## 交付路径

| 交付项 | 路径 |
|---|---|
| 全部 125 件逐文件差异表 | [revision-diff.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/revision-diff.md)；机器原件 [revision-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/revision-diff.json) |
| 程序换代站点逐项表 | [literal-change-inventory.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/literal-change-inventory.md) / [literal-change-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/literal-change-inventory.json)；38 个精确登记跨度 |
| 最终程序独立原子字面量比较 | [tasks/s463ob-literal-changes.md](s463ob-literal-changes.md) / [JSON](s463ob-literal-changes.json)；47 项，含文件、原/新行、旧值、新值、类别 |
| 参数差异表 | [parameter-diff.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/parameter-diff.md) / [parameter-diff.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/parameter-diff.json)；618 条 |
| basis 清单 | [basis-inventory.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/basis-inventory.json)；24 件逐字原文 |
| 新修订权威八字段 manifest | [material-pins.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/material-pins.json)；119 个输入 |
| 新修订 pin 总表 | [artifact-inventory.md](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/artifact-inventory.md)；120 件输入与 manifest；另见 [tasks/s463ob-artifact-inventory.md](s463ob-artifact-inventory.md) 全部125件最终文件 |
| 双读回、自检与交付绑定 | [readback-01.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/readback-01.json)、[readback-02.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/readback-02.json)、[pin-self-check.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/pin-self-check.json)、[delivery-verification.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/delivery-verification.json) |
| 独立最终文件重建与全125件双读回 | [tasks/s463ob-final-verification.json](s463ob-final-verification.json) |
| 静态交叉检查、完整审计与写槽证明 | [static-cross-check.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/static-cross-check.json)、[static-audit.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/static-audit.json)、[slot-disjointness.json](../.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/slot-disjointness.json) |
| 未运行声明 | 本报告末节；独立终检中的 preparer_executed/probes_executed/formal_commands_run 等字段 |

## 授权站点与逐文件零额外差异证明

17 个 Python 程序全部逐文件比较；4 个有变化、13 个逐字节一致。全部差异可从 S463n 原字节按38个精确站点重放，站点外字节差异为0。独立 tokenize 对比把含多个字面量的登记跨度拆成47项原子变化；除了 prepare-copy.py 已明确授权的消费列表末追加及其逗号，非字面量 AST 骨架没有变化。

| 程序 | 登记跨度 | 授权类别与精确范围 |
|---|---:|---|
| prepare-copy.py | 2 | a：第18行 base 路径 n→o；第19行消费列表末尾只追加 s463n-01 |
| host-supervisor.py | 2 | b：第532行 preflight/test 运行目录名字面量 n→o |
| static-cross-check.py | 13 | c：本代路径、10→11消费计数、直接前代及消费历史/新basis审计锚点 |
| seal-materials.py | 21 | c/d：本代修订与派生报告/日志路径、前代审计锚点、10→11消费计数 |

c 类前代锚点逐项透明列示：前代目录/修订 m→n；m→n 的路径/精确修订比较滚动为 n→o；前代完整文件数113→120、manifest输入数107→114；新增basis后的数量锚点23→24；消费表追加后，历史S463m乙裁定索引-1→-2、历史S463j事故10索引-3→-4，继续指向同一旧记录，不滚写其事实；容量历史块的结束字符串锚点改为S463n已经存在的观测章节，使新旧比较同一段正文。这些均为静态审计字面量，不改运行期算法、权限、预算、拒绝条件或证据字段。每项原/新值与行号均在上述两份清单内。

运行期 IO、gzip、落盘计数、身份与进程扫描、守卫、pin/verify、drop-exec、边界/槽探针均保持原实现；八字段中的mtime_ns/ctime_ns没有删除，既有expected没有刷新。R57三项精确名称/0x31仅作观测，其余原名值严格比较；13件provenance与唯一telemetry排除的原登记字节未改。28条argv/包/选择器/判据、app最后一条及R53严格/限定双账不变。

契约字段、schema结构、手册正文没有新增或改写；仅按d替换精确修订字符串及必然派生路径。静态契约44条语义规则只变动对应base和消费列表两个锚点，AST目录/数量/内容pin属于已登记站点的必需派生证据。逐文件重建证明在literal-change-inventory.json的normative_file_proofs与additional_control_proofs中。

为遵守正文/非列明字节零改要求，裸S463n标题、程序docstring、schema title和手册原“十项／追加s463m”的历史叙述保留原字节；静态检查的历史ID（如FORM_BASIS_23、incident11_stale_eight_consumed）也未改名。本代实际身份以S463o-final-01和本代参数为准，消费数为11，basis为24；旧文字不能作为复用旧代目录的依据。新增状态与X148x裁定在本报告及consumed-bases.json明确，不通过改写手册叙述扩张授权。

125件差异分类：85件逐字节不变、27件变化、5件新增、8件按manifest/delivery/报告闭合的自证文件；无删除。5件新增为X148x原文basis和四件可读/机器差异证据。全部程序、手册、契约、schema和派生文件均纳入逐文件表。

## 参数、消费记录与历史事实

新base仅登记为`/home/levnote-freeze08-s463o-01`。copy_root、stage_root、home、slot/go.lock、六写槽、material_root、limited_output、预检及test/vet/build登记名一并派生到o代；控制归档为`/var/lib/levnote/freeze08/s463o-01`，capacity_proof_path为其`capacity-proof.json`；persistent_archive_root为项目`-08/s463o-host-archives-01`。这些是参数字符串，不是现场存在或执行成功声明。

consumed-bases.json原十项完整记录与参数清单前缀保持原样，末尾追加s463n-01，共11项：技术七项全过、13项provenance和唯一telemetry处置裁可保留；预检因控制方取证形式由X148x签PREFLIGHT_FAIL；容量实质探测、规定managed-job形式、关闭及持久归档计数/观测链未闭合；全部成功和失败原件保留，不复用、不续跑、不回填。s463k仍未创建/未消费，registered-only s463e状态不变。

预算按实际gzip落盘字节计，观测样本与审查并集存量低于960MiB停线和1GiB硬线；**完整运行、关闭及归档期历史峰值未证**。原简报“峰值均过”的概括不能替代X148x原文限定，本轮不把未证历史峰值写成已证，也不把解压长度超过1GiB改判为落盘越界。

X148x报告全文11428 B，SHA-256 `3da0f77e832a9c5abc258914ee21dd53fc41201211154ec7beca76822f5e80e9`，按原字节加入basis/x148x-s463n-result.md；包括其“未落盘”历史自述在内全部保留。本轮实际来源是项目中存在的tasks/x148x-s463n-result.md，不改写原报告。

参数差异按JSON pointer逐索引独立重建如下；0条的表也在核查范围内。

| 文件 | 条数 |
|---|---:|
| `parameters.json` | 26 |
| `execution-plan.json` | 72 |
| `command-input-audit.json` | 308 |
| `review-binding-contract.json` | 4 |
| `receipt-schema.json` | 0 |
| `input-classification.json` | 0 |
| `consumed-bases.json` | 3 |
| `xattr-policy.json` | 6 |
| `probe-contract.json` | 1 |
| `command-comparison.json` | 114 |
| `exclusion-attributes.json` | 0 |
| `preparer-change-operations.json` | 81 |
| `evidence-contract.json` | 1 |
| `capacity-proof-schema.json` | 1 |
| `managed-job-schema.json` | 1 |
| **总计** | **618** |

## 静态检查、双读回与最终自检

- static-cross-check：247个检查点、329个制备器字面量/容器位置，全PASS、零不符；n代为328，多出的一项正是追加消费路径。四个制备器静态反例与四个IO/形式静态反例全部被检出。
- slot-disjointness：19,421条保护路径、六写槽、零交集和零不符；两个静态反例均检出。只用词法路径集合，没有查询宿主base。
- 完整seal审计核对17,401个冻结项目文件、1,838个冻结目录、13个provenance、前代全部120件、preexisting Freeze-08全部1,617件及更早封存域1,878项；既有pin按原记录比较，不刷新。
- material-pins封存119个输入；输入加manifest共120件，第一次与第二次全八字段读回相同，间隔2,078,089,443 ns（2.078089443秒），零漂移。
- pin-self-check从最终文件重新枚举并重建上述120件，零不符。独立终检另从最终文件重建完整manifest，119个输入八字段及manifest对象全等，manifest/delivery绑定零不符。
- 独立终检覆盖全部125件最终文件（含delivery与全部证明件），两次全八字段读回间隔2,050,153,385 ns（2.050153385秒），同一版本、零漂移；逐件八字段在tasks/s463ob-final-verification.json/final_file_pins。
- 全部24件basis与所列source逐字相同；前代120件和预存Freeze-08的1,617件复核零不符；没有改写旧失败、历史目录或冻结来源。
- 静态封存原始stderr共19,738条R57_XATTR_OBSERVATION，从1连续编号，全部COMPLETE，零FAILED；完整流11,431,863 B保留并单独钉存。它是本轮静态文件审计流，不是Bodhi prepare/preflight运行证据。

## basis完整清单

原23项逐字继承，追加X148x s463n原文。source绝对路径、长度、摘要及逐字核验见basis-inventory.json。

| basis文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |
| `basis/ctrl-freeze08-preflight-incident-08.md` | 1734 | `6cc9edab83af93ecbfd6976e92cbe653e1b4e59bffa05d6acae85e2560fe6195` |
| `basis/ctrl-freeze08-prepare-incident-09.md` | 1831 | `55473330fb83d89d771035e7240027c68fec9124948cf45e4a9d9bfff0baa392` |
| `basis/root-ruling-r57-20261201.md` | 2592 | `61c1f3ebbde47240a65e5c0a4e813d638081637088099ea160fea2f189ea7122` |
| `basis/ctrl-freeze08-preflight-incident-10.md` | 1441 | `da03d897b025c0a886253ddd2b18345748ac60be78a06e6081da4e4dccccaafd` |
| `basis/ctrl-freeze08-prepare-incident-11.md` | 864 | `6a4f991367f084cea5a9d1241abcce8d7bc4ec4df188403a6ed67048d1ff7b51` |
| `basis/ctrl-freeze08-preflight-incident-12.md` | 2022 | `3f544adbf9b685c82fd5677dcd1d8728fa40022591685a4106e4a44ed550ddce` |
| `basis/x148x-result.md` | 13678 | `e33fb99c198ee9cd5fe1433384550e7532db25f5924f6a89248511eed3023d32` |
| `basis/x148x-supplement-result.md` | 6045 | `b71686faaadfe7c536d0f1888962c936d9405b2265278732e0cd2d011c5163e0` |
| `basis/x148x-s463n-result.md` | 11428 | `3da0f77e832a9c5abc258914ee21dd53fc41201211154ec7beca76822f5e80e9` |

## 关键交付绑定钉值

全部最终125件pin见外部总表；下表把自证链与外部原始日志绑定到本报告，避免自引用环。

| 工件 | bytes | SHA-256 |
|---|---:|---|
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/material-pins.json` | 39447 | `dc86abe587a03fe661691a2c2b4a105d6101d27f92aa0d28b48e4d17e921555c` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/delivery-verification.json` | 2511 | `2532c4b308562936c2734cc4a2ef337407727094ccd952c9322e7ea938081c19` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/static-audit.json` | 3471 | `3128cd9ca787cb6ae2fe1a515d7cc85a0200e11348cfd93a9739384e5a3de251` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/readback-01.json` | 39227 | `d6f64737aae334ceb3bc6009c740fe7cf3312939eb44b03759062861fe5f9706` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/readback-02.json` | 39227 | `ff4b7dcbf7d785649eb2d3d09753b5afa2e3ad7396c3d8d4105fb5f5568db76d` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/pin-self-check.json` | 39445 | `985020ed7d4c24555505f3796c6f302ac02a64c7ab9c12b6b16584416f1fc4ea` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/artifact-inventory.md` | 13736 | `b68da2b44adb2527d68d00264186da48bac7dbb180fb27cb5a6d4d6ccdf2ec97` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/revision-diff.json` | 71294 | `22f922a9304206a8a61789c2c28a989bc185dc535d4650d86ebd882ba7d7a9d6` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/literal-change-inventory.json` | 30372 | `253189146958a2e358ae04cb0c8aba82ec6f6dbfcd19671da2e6ef115f9af48e` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/parameter-diff.json` | 276329 | `da6e12812f759290fc990ebc30b77e52ca32c8df4395a980e28742c8da09340c` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/basis-inventory.json` | 8046 | `51d5e12ed3b9879d796fe50c8453acff58e515da1bf95918ec53112c85a47120` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/static-cross-check.json` | 305162 | `671cbbb7c4bdae0a4ec701dc0a5370d84beef87ee745c908087fa21c9ae28274` |
| `.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463o-materials-final-01/slot-disjointness.json` | 4626114 | `9a1b6d1b4c643084086da97574680e3aa7111c89713343a71f9707acb2e93fea` |
| `tasks/s463ob-final-verification.json` | 137541 | `ddcd73ee9d5d9b9f5584061968da4939e7d7e659db49a7c4e01d736d417227f8` |
| `tasks/s463ob-artifact-inventory.md` | 14272 | `67d3ad633cfe8e47550ef30b5d5abc7f6f9d560b6e00776a5efc9a38615c87e1` |
| `tasks/s463ob-literal-changes.json` | 18984 | `831ca52e5f0aa70e416ec60cda278eeaba49a23b71d45de81d3c9adc2027e210` |
| `tasks/s463ob-literal-changes.md` | 5912 | `87b6794d444110b7a5b99071c60046e53647c3ce315b178970fe3365c70e4c43` |
| `tasks/s463o-static-review-01.json` | 1342 | `5e49bd3aad223e2fbe1355cb40edcdb71c98a37c845ff2b87545f6ae20940902` |
| `tasks/s463o-seal-stderr.log` | 11431863 | `9af43b7607bae48025e48c63b5739fdf11054bb3e2dc10b88f1bd6045613eee8` |
| `tasks/s463o-seal-stdout.log` | 383 | `d2b45140e064ae4d5f46c3faf2e88a7e3b8cad2f060bd149522f3d3670ddf624` |

## 未运行声明与执行归属

本轮仅作材料副本编辑、文件读写、八字段/摘要复核、AST与JSON/路径集合静态计算、静态交叉检查和静态封存。实际运行了仅静态用途的static-cross-check.py/slot-disjointness.py审计及seal-materials.py，另以独立文件比较器完成全量终检；没有把静态程序执行伪装成宿主预检。

**未运行prepare-copy.py制备器、任何探针或正式命令；未执行Go version/list/test/vet/build；未导入或调用运行期helper；未重跑历史offline replay；未读/proc作宿主取证、未发信号、未改权限、ACL、xattr或旧基线；未查询、创建或重建任何新旧宿主base。goals只读。** 项目源代码与既有材料、原始日志、失败/成功原件均未改写。

宿主执行归Bodhi：按现行手册在首次制备尝试前完成同次capture的容量/配额/归档证明，分别提交并真实回收两个独立作业，按规定schema/path留存managed-job记录，闭合主管关闭后与归档新增量的外层计数、R57观测及源/归档pin。三项缺口由控制方在执行层闭合，本轮不新增证明、回收或归档程序。之后交X148x独立复审，不由材料修订者代签。

**正式test仍0/28、未获授权；vet/build未启动，A9未关闭。** 本轮新修订只完成可交付材料和静态封存。
