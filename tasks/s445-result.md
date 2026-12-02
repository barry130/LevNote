# S445 · S445-A9-Base-Freeze-05

构建者：星驰（S445）。预先具名独立预检复审者：**X148，续审 X148o（PENDING）**。本报告为冻结准备交付，不构成 test/vet/build 放行。

证据域：`.localtools/bodhi-continuation/a9-smallchain-20261130-05/`。已先通读 goals 任务目录的 X148n PREFLIGHT_FAIL 全文。唯一实质修正为本代复审归档绑定，并增加单一编号派生与定稿前全域残留扫描。Freeze-01/02/03/04 原件不变；新域全部输出排他 create-only，一次写成，无覆盖、原地修补或回读后改版。

goals 任务目录实测 **ST_RDONLY=true、W_OK=false**，且在允许写域外；按任务要求报告保存至项目 **`tasks/s445-result.md`**。

## 输入计数与代间差异

- Freeze-02 路径集共同输入：**17,155 件 / 283,292,735 B**，与 Freeze-04 的共同输入完全一致。
- Freeze-04 全部 **17,243 件 / 320,744,652 B** 原样继承，其中既有准备输入 **88 件 / 37,451,917 B**；继承文件内容、八字段元数据、路径集零变化。
- 本代新增准备输入 **48 件 / 47,320,172 B**，含本代固定控制、消耗的来源证据及准备清单本身；逐项见 preparation-inputs.json / consumed-inputs.json。新增产品输入 **0**。
- 全部持续守卫输入 **17,291 件 / 368,064,824 B**；共同输入、继承准备与新增准备严格分账。递归根与 **1,838** 份目录记录的成员和 device/inode/mode 完全不变。
- 六产品根 **568 件 / 6,950,834 B**。其余为 vendor、工具链、fixture、来源和控制，均不称作新增产品源码。

相对 Freeze-02，内容与对应元数据变化仍恰为 `native/app/markdown_image_reference_app_test.go` 一件：108,070 B / `6eaf29eff095b3dd643a90f515c0ecaad8bb12e1c8fae031781909d8c0c52830` → **108,047 B / `b58271d46a714ecf35afdd0cb76c1bfe72267baab41787e4435af9e52b109e38`**，减少 23 B；与保存的 X148l 后像逐字节相同。其余 17,154 件共同输入内容与全部受检元数据一致。相对 Freeze-03 的 17,198 件以及 Freeze-04 的 17,243 件继承输入，内容/元数据/目录增删变化均为 **0**。

差异清单：`delta-from-freeze-02.json`、`delta-from-freeze-03.json`、`delta-from-freeze-04.json`、`initial-baseline-comparison.json`。新代域名、代号、候选运行名、来源 pin、创建时间与物理元数据随本代生成；计划命令、静态目录、审计器、核验器、S437 守卫、预算、锁、进程所有权与清理口径不变。

## 单一复审编号派生与旧编号扫描

权威来源仅为 prepare-freeze.py 的 `REVIEW_ID`（X148o）；文件名由 `REVIEW_ID.lower() + "-result.md"` 派生，再加 `preflight/`，得到 **`preflight/x148o-result.md`**。同一派生值生成 launcher、binding contract、两份计划和本报告。launcher 的比较与读取均使用动态 `REVIEW_REPORT`，报告内容门和 receipt review_id 同时绑定本代编号。合同 report_pin_fields 亦使用派生文件名。

| 扫描阶段 | 全域文件数 | 全域扫描 bytes | 绑定/计划/launcher/合同/生成器文件数 | 旧编号命中 | 未分类命中 |
|---|---:|---:|---:|---:|---:|
| BEFORE_FINALIZATION | 40 | 19,313,099 | 8 | 0 | 0 |
| POST_READBACK_PRE_TERMINAL_PINS | 46 | 33,240,808 | 8 | 0 | 0 |

扫描对整个当时存在的新证据域逐文件全文执行，大小写不敏感，扫描标识为 `x148m`、`x148n`；包括生成器和控制文件内的历史字符串，均不豁免。因此这些当前控制类文件的旧编号全文命中为 **0**。初次扫描完成于 contract-pins 后、finalization-record 前；定稿后未修补任何现有文件。末次扫描在两次回读后、artifact/delivery 生成前再次复验。

历史引用单列：初次 **7** 处，末次 **27** 处。它们只出现在以下来源/继承清单或扫描审计词汇中；不是当前复审绑定。原历史报告引用、历史失败与哈希保持原义，未为了清零而改写历史输入。

| 含历史编号的文件（末次扫描） | 命中数 | 分类 |
|---|---:|---|
| `consumed-inputs.json` | 2 | 历史报告来源/继承输入路径/扫描审计词汇 |
| `freeze-readback-01.json` | 2 | 历史报告来源/继承输入路径/扫描审计词汇 |
| `freeze-readback-02.json` | 2 | 历史报告来源/继承输入路径/扫描审计词汇 |
| `frozen-inputs.json` | 4 | 历史报告来源/继承输入路径/扫描审计词汇 |
| `legacy-review-scan.json` | 16 | 历史报告来源/继承输入路径/扫描审计词汇 |
| `preparation-inputs.json` | 1 | 历史报告来源/继承输入路径/扫描审计词汇 |

完整扫描文件列表、行号、匹配文本及分类见 `legacy-review-scan.json`、`legacy-review-scan-final.json`。扫描不含其自身尚未创建的输出，后续扫描显式检查前次输出；终端清单与 self-check 继承的历史路径仍属来源记录。最终报告中的旧编号仅用于本节扫描词汇和历史失败来源说明。

## 一次定稿与两次全量回读

固定控制与 launcher/binding → preparation-inputs → frozen-inputs → 两份相同计划 → contract-pins → 全域残留扫描 → finalization-record。上述每件只写一次。此后仅追加回读、稳定性与终端交付文件；不 chmod、不改元数据、不调用 launcher 或 supervisor。

| 回读 | 开始 UTC | 完成 UTC | 结果 |
|---|---|---|
| 01 | 2026-11-30T12:05:14.670459+00:00 | 2026-11-30T12:05:52.848374+00:00 | 全量匹配 |
| 02 | 2026-11-30T12:05:59.898753+00:00 | 2026-11-30T12:06:37.351836+00:00 | 全量匹配，零漂移 |

第一次完成至第二次开始实际间隔 **7.050379 秒**。两次均重新读取全部守卫输入的 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns；重新遍历全部目录成员和目录身份；逐字节原 revision-01 verify() 同时复验原始证据。两份回读的固定工件、core、contract、文件行、目录行和外部工具行完全一致，指向同一最终 manifest/plan；没有复用构建缓存 pin。

| 最终核心工件 | bytes | 两次共同 SHA-256 |
|---|---:|---|
| `frozen-inputs.json` | 6,929,718 | `46756756040a36f7694fc0fd9a7bd118de8d1b8f81cc956b82ca8d368a6b43fc` |
| `execution-plan-frozen.json` | 555,845 | `399889cc4b763db8a8ea1b3e30b26bbb0311dea0e0319af0a81650b6f0daea24` |
| `s434-revision-01/execution-plan-frozen.json` | 555,845 | `399889cc4b763db8a8ea1b3e30b26bbb0311dea0e0319af0a81650b6f0daea24` |
| `s445-launch-test.py` | 5,143 | `7aebb52bdf562332126031d78b63e2a47375f93f692e375010281c655ad062e0` |
| `runner-binding-contract.json` | 1,903 | `49755af07da54d5bd31ef7bb81781fff4d82c21b99757a5d5577f88339823520` |
| `s434-revision-01/contract-pins.json` | 12,914 | `80fe2d1b10bddbdbc65c3e6853f589507e829b8e2d2a90dd1116e3a5672b6937` |

两次文件行规范 JSON SHA-256 均为 `7085a3a6cb4b87aa4a0efd084513af4db0d39ee88286862eddcbb2d51b0d2951`；目录行 SHA-256 均为 `966c49c18a40c9e264d6780231fbb72b566470048455f4534341f70c45a239da`。稳定性摘要由最终两份回读生成。

旧 -01 至 -04 全域 **1,160 件文件 / 177 个目录** 全量保全。保全前像、两次回读、封存与最终 self-check 均确认内容、受检元数据、成员和目录身份零变化；详见 predecessor-preservation-before/after。

## 计划、工具与启动门

仍为 **28 test + 6 vet + 6 build**；顶层 **1,999** + 子例 **3,541** = **5,540**，零未决。三阶段完整 commands（包、顺序、argv、参数、白名单）与 Freeze-02/03/04 逐项相同。test 保留 -json/-vet=off/-p=1/-parallel=1/-count=1/-timeout=300s/-shuffle=off，无 -failfast，唯一 Go 入口仍为 `bash .localtools/native-go.sh`。A9 **33 项**都在白名单，保持 NOT_REGISTERED/NOT_RUN；A8 **九项**执行前按名排除。

原 revision-01 静态展开器只读重算结果与 Freeze-04 完全相同；身份键、字段、helper 绑定不变。相对原 expected-descendants，仅 PNG/JPEG 两个来源行号 49→47。审计器 **12,371 B / `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4`**，S437 守卫 **48,265 B / `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`**，与 Freeze-04 原件逐字节一致；静态展开器、输入核验器也原字节复制。预算、进程/组所有权、锁、监视、清理不变。external-tools 仅只读重录工具元数据并遵从原 S437 平台字段口径。

启动入口 `s445-launch-test.py` 绑定本域及候选名 `runs/test-s445-01`、`runs/test-s445-02`、`runs/test-s445-03`；**候选目录、runs、preflight 均未创建**。独立预检须先通过，将 X148o 报告按本节之前规定的派生路径归档，并由 `preflight/report-pins.json` 固定 bytes/SHA、X148/X148o/PREFLIGHT_PASS、本代 manifest/plan/delivery；再提供另行 SHA 钉存的具名 controller/executor 授权，绑定 exact run_dir。候选名不授权同代重试。未制作任何 PASS 报告或执行授权；vet/build 继续等待各自绑定复审与放行。

## 最终 pins 逐条自验

artifact-manifest 与 delivery-pins 在两次最终回读、稳定性摘要和末次残留扫描后创建，均取最终物理文件 pin。随后按八字段对每条 pin 实际重读，launcher 同时受 contract/artifact/delivery 三处钉存。

| Pin 集 | 检查 | 通过 | 不符 |
|---|---:|---:|---:|
| frozen-inputs | 17,291 | 17,291 | 0 |
| preparation-inputs | 47 | 47 | 0 |
| consumed-inputs | 23 | 23 | 0 |
| contract-pins | 39 | 39 | 0 |
| artifact-manifest | 47 | 47 | 0 |
| delivery-pins | 48 | 48 | 0 |
| external-tools | 3 | 3 | 0 |
| finalization-record | 41 | 41 | 0 |

合计 **17,539 次 pin 比对，0 不符、0 漏项**。完整 expected/actual 见 pin-self-check.json。为避免循环，artifact 不含自身和后置 delivery/self-check/外部报告；delivery 另钉 artifact，自身与后置 self-check/外部报告不自钉；未来 preflight/runs 均未创建。self-check 钉存两终端清单当前八字段，报告列出全部最终工件 bytes/SHA；终端清单、self-check 和本报告自身摘要由最终答复外部发布。比较证据的历史 before 像不构成当前文件承诺。

## 全部工件 bytes / SHA-256

| 新证据域相对路径 | bytes | SHA-256 |
|---|---:|---|
| `a8-forbidden-identities.json` | 2,640 | `9160559e50329168244a8713b42b8b567518c04ac951bc7e6294dec5f5cb2006` |
| `a8-nine-NOT_RUN.jsonl` | 2,138 | `62f4b9b06445860512fbb427da3ac00ede1edc8e1d52adfbc18df98d25e7b9ce` |
| `a9-required-identities.json` | 13,033 | `35b84850529270e77db2177a0afb3c0e8418b24b3efb8f6365dac1fb705848f5` |
| `a9-status.jsonl` | 7,837 | `5b8882f6d59f9606efc41787dd34d20314e00d604c1b3fa88b3620279401655e` |
| `artifact-manifest.json` | 18,574 | `87917654ca2dbb67c13273d82dcb99ec65e3371c8b1fa38d55acd0365cb6bc1d` |
| `catalogue-revalidation.json` | 794 | `e6b01b409a8eeca71fdc6a0882f6ee0c27de095951eb74aabe264c8cd20dc5bb` |
| `consumed-inputs.json` | 9,033 | `62c10cb2804510f46473963275c832bb9872562dc76fd2cf5d2081ec4cde92ff` |
| `delivery-pins.json` | 19,066 | `f7eb18249ec9546d6a9f04173f1fd2563dc362a040dc03e260d3358a29e8d54f` |
| `delta-from-freeze-02.json` | 1,317 | `a416b9b7421a0e75be5262ba930d9eb92afcaee8ef103a7bac7c70d2aa7dbf27` |
| `delta-from-freeze-03.json` | 464 | `758cb808cda6e1eca50ee4d66eea2ad8ead4c0b303d7a68a83f9dc38fe5eccf2` |
| `delta-from-freeze-04.json` | 464 | `3a4b0d9e6aa09d89f46cd41e4500f286ed12d30818989c95868ae26b83f51dd1` |
| `execution-plan-frozen.json` | 555,845 | `399889cc4b763db8a8ea1b3e30b26bbb0311dea0e0319af0a81650b6f0daea24` |
| `existing-skip-contracts.json` | 15,579 | `946d9f9f380b9ee86f87c49fe542567e227447f67fa10e035a37cce9a5bf8fdc` |
| `external-tools.json` | 1,298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` |
| `finalization-record.json` | 16,392 | `d612cff5a3f84aa9f035108ce9b1108107906b7bbf80234b76079413fc130a80` |
| `freeze-readback-01.json` | 6,945,047 | `1b1e212a2e1642c8bcb9e7030089d8106cfecaba0fa2207bdde86aa2d5e432a1` |
| `freeze-readback-02.json` | 6,945,301 | `a0b032e2d8ea728685fd0a272d9f262dd3b8062f3fc46655fb9fbfca13131185` |
| `freeze-stability-summary.json` | 5,090 | `81711f16340b316a01bc2e675699fadc5b865cf5ad85b6a8b612fd6af76be373` |
| `frozen-inputs.json` | 6,929,718 | `46756756040a36f7694fc0fd9a7bd118de8d1b8f81cc956b82ca8d368a6b43fc` |
| `initial-baseline-comparison.json` | 1,473 | `39799dfac0e45133c59d9242dbb54e978f749ddfe1a3ab74f8b13f1a78351a89` |
| `legacy-review-scan-final.json` | 21,036 | `6febdb2afdf9215336dac8e34426bf54497097b0b373bb3b5c0f8e77595ce10f` |
| `legacy-review-scan.json` | 15,220 | `c7aca5cf0d3b694ebeff2c6adccf67dc84140dd67a634a1a35a140a76911bff0` |
| `package-inventory.json` | 216,375 | `5d7ec2e47872cce7ec1be8595220c388d76574631cf71b45363f8b69dbe29f17` |
| `pin-self-check.json` | 14,729,686 | `08d86032f227e8be2bfe58fc41e24317aacdb5fca129b889f72ac5a7e6f2d7ab` |
| `platform-exclusions.json` | 3,288 | `9c5c6a909bc3480154ca09f13b248a5c0675ce47c1bcdecd58dbabc53d228f5b` |
| `predecessor-preservation-after.json` | 659 | `4133c09ee69e315c2fee70b349776c8fe670594004375103b2d08032731ae75e` |
| `predecessor-preservation-before.json` | 570,510 | `aa838a525c091007864f22de9746fcd208a88091eb5fdb36dabb321f72e61532` |
| `preparation-inputs.json` | 18,527 | `b6ed07ca9904f98f63a62bc1b66f01a1627932843b2bdb73180292c3c15dfc27` |
| `preparation-tool-checks.json` | 16,300 | `3ab81ef3fffb40684c657ec707369950ed00647537b7fd27b19d2203a2a039a8` |
| `prepare-freeze.py` | 46,578 | `3517db4b6ca27889d6623e72a842759fa2261745a6eadfdfd2e1e6c57764688c` |
| `runner-binding-contract.json` | 1,903 | `49755af07da54d5bd31ef7bb81781fff4d82c21b99757a5d5577f88339823520` |
| `s434-revision-01/audit-jsonl.py` | 12,371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |
| `s434-revision-01/benchmark-callsites-not-selected.json` | 5,056 | `3816046171dec348dbed567b53f9fff65edbe902db0903b00b09715fe1715b3b` |
| `s434-revision-01/catalog-static.py` | 32,507 | `0ec64b024f7f4bbcac5a1a81bd79750fe931a0363145b7a53f83ad723bf2420e` |
| `s434-revision-01/catalogue-expansion-current.json` | 2,673,483 | `0b7a862a15f00cd265a359cef475846d53e7cbf3e7ac66856b3fb24f15ac74b4` |
| `s434-revision-01/catalogue-expansion-s445.json` | 2,673,483 | `12fb594071ea054917985383d961b484200b4a77fbf20b85b0c346a8d38d7476` |
| `s434-revision-01/contract-pins.json` | 12,914 | `80fe2d1b10bddbdbc65c3e6853f589507e829b8e2d2a90dd1116e3a5672b6937` |
| `s434-revision-01/execution-plan-frozen.json` | 555,845 | `399889cc4b763db8a8ea1b3e30b26bbb0311dea0e0319af0a81650b6f0daea24` |
| `s434-revision-01/existing-descendant-callsites.json` | 643,991 | `21b612267075835b19804ce4f0ccda0c9e96bdc0bd318beff1831bbd1ede9720` |
| `s434-revision-01/expected-descendants.json` | 1,988,463 | `f104b51d686cc4458dc8d4e7d8c25a493d207b827df28d883830a3eaf10d71fe` |
| `s434-revision-01/name-expansion-recipes.json` | 1,243,405 | `ca9fcfa561560a6cd3077d0e78cda58d27770339993e47e7868b1531041c4f44` |
| `s434-revision-01/name-helper-models.json` | 2,225 | `ac404b95540660af9a76fd91f01bc7554730f295a41f9e0359a782e7d557d839` |
| `s434-revision-01/original-evidence-pins.json` | 14,251 | `384c65efb62938379e10ebf094866493e9dbf5c00c4922e42687c7a574dfd165` |
| `s434-revision-01/platform-callsite-coverage.json` | 17,735 | `9bd94597856a01e0b9160d8422ebed3211d21d3c31229c29f15f6239b535f8be` |
| `s434-revision-01/verify-inputs.py` | 3,423 | `396fd915a041d752be0efa0c3781c1aae7f4088178b1de07d2855f306e6398cb` |
| `s436-runner-fix/s437-supervisor-source.py` | 48,265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` |
| `s445-launch-test.py` | 5,143 | `7aebb52bdf562332126031d78b63e2a47375f93f692e375010281c655ad062e0` |
| `stage-status.json` | 275 | `4bff90901deb136060a9434e5587d846e69675ca796c7a6511917ae29236f5ae` |
| `static-plan-checks.json` | 529 | `a036f78dae4af3d767732c06dac9b9297b0a5b89831ca3072bc82576c70d8081` |
| `top-level-catalog.json` | 964,621 | `8e804bcca98f3e84372cd8b61a2ecbe9182bd1a4107bdada9c3961777ba131cf` |

## 未运行声明

**S445 未运行任何 Go 命令**，包括 version/list/gofmt/test/vet/build。未执行 native-go wrapper、Go 编译器、worker、产品进程、launcher/supervisor main；未启动运行监视器、未打开 Go 槽、未创建运行目录。Python 仅用于新证据 create-only 生成、哈希/元数据/目录只读核验、静态名称展开和 AST 语法解析。test/vet/build 全部 **NOT_RUN**；A9 **NOT_REGISTERED / NOT_RUN**；本代独立预检 **X148o_PENDING**。无测试通过或产品验收声明。
