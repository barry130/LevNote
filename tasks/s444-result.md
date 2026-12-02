# S444 · S444-A9-Base-Freeze-04

构建者：星驰（S444）。预先具名独立预检复审者：**X148，续审 X148n（PENDING）**。本报告只交付冻结准备，不构成 test/vet/build 放行。

证据域：`.localtools/bodhi-continuation/a9-smallchain-20261130-04/`。已先通读 X148m PREFLIGHT_FAIL 全文与四项修正清单。Freeze-01/02/03 原件均未改写；本代所有输出使用排他 create-only 写入，无覆盖、删除、原地修补或回读后改版。

goals 任务目录只读（运行上下文 W_OK=false，且在允许写域外）；按任务要求回退保存到项目 **`tasks/s444-result.md`**。

## 输入计数与代间差异

- Freeze-02 路径集共同输入：**17,155 件 / 283,292,735 B**，与 Freeze-03 逐项 bytes/SHA/元数据相同。
- Freeze-03 已有准备输入：**43 件 / 18,747,238 B**，原路径、内容与元数据完整保留；Freeze-03 全部 **17,198 件 / 302,039,973 B** 输入无一删除或变化。
- 本代新增准备输入：**45 件 / 18,704,679 B**，含固定新代控制、来源及准备清单本身，逐项列于 preparation-inputs.json / consumed-inputs.json；新增产品输入 **0**。
- 总持续守卫输入：**17,243 件 / 320,744,652 B**；共同输入与准备输入严格分账。递归根和 **1,838** 个目录的成员、device/inode/mode 与 Freeze-02/03 一致。
- 六产品根文件 **568 件 / 6,950,834 B**；其余为 vendor/工具链/fixture/来源/控制，不称作产品源码。

相对 Freeze-02，内容及对应元数据变化恰为 `native/app/markdown_image_reference_app_test.go` 一件：108,070 B / `6eaf29eff095b3dd643a90f515c0ecaad8bb12e1c8fae031781909d8c0c52830` → **108,047 B / `b58271d46a714ecf35afdd0cb76c1bfe72267baab41787e4435af9e52b109e38`**，减少 23 B。其余 17,154 件共同输入内容与全部受检元数据一致。相对 Freeze-03 的 17,198 件继承输入内容/元数据差异均为 **0**。完整差异：`delta-from-freeze-02.json`、`delta-from-freeze-03.json`、`initial-baseline-comparison.json`。S442 内嵌 hunk 转录错误不更改磁盘 diff 或 X148l 后像，也未修改历史报告。

## 一次定稿与两次最终回读

依赖顺序为：固定控制与 launcher/binding → preparation-inputs → frozen-inputs → 两份相同执行计划 → contract-pins → finalization-record。以上每件只写一次；finalization-record 完成后只追加回读和终端交付输出。未调用 launcher 或 supervisor，也未通过 chmod 等方式改变冻结后的元数据。

| 回读 | 开始 UTC | 完成 UTC | 结果 |
|---|---|---|---|
| 01 | 2026-11-30T11:48:24.245007+00:00 | 2026-11-30T11:48:49.106350+00:00 | 全量匹配 |
| 02 | 2026-11-30T11:49:04.100738+00:00 | 2026-11-30T11:49:37.951107+00:00 | 全量匹配、零漂移 |

第一次完成至第二次开始实际间隔 **14.994388 秒**。两次均对全量文件重新读取 bytes、SHA-256、device、inode、mode、nlink、mtime_ns、ctime_ns；重新遍历全部目录成员和目录 device/inode/mode；同时由逐字节原 revision-01 verify() 复验 34 件原始证据。两份回读保存全部实际文件行与目录行，并验证同一 finalization/core/contract/launcher/binding；未复用构建时缓存 pin。

| 最终工件 | bytes | 两次共同 SHA-256 |
|---|---:|---|
| `frozen-inputs.json` | 6,906,827 | `629584621b773c35f931af955c5ac527ee33a89463a9ff79afe4e5cebaeabfdc` |
| `execution-plan-frozen.json` | 555,404 | `180bfa9712becb47eba2fa0222afa5eeec31a37482f9cdd8194ee44134309e17` |
| `s444-launch-test.py` | 5,069 | `83b54e8c677661293bd5b56f48024585575eac70de5ba400b463954c7d6198ac` |
| `runner-binding-contract.json` | 1,903 | `696ee6b054e597e147cbf193a558e251b4287df2bf668c9bc6887b299c746c1b` |
| `s434-revision-01/contract-pins.json` | 12,639 | `f0cc328c5345a1c091aa16adc58b8467431d35fc77fad04bffbdd63f3f63aa8c` |

两次文件记录的规范 JSON 摘要均为 `992201aa2c1be8f00a8617ba40145e73e77c295ba768ffa7462cd34a2f438d07`；两次目录摘要均为 `966c49c18a40c9e264d6780231fbb72b566470048455f4534341f70c45a239da`。稳定性摘要在 readback-02 完成之后才从最终两份证据生成，没有旧版本摘要。

原证据域全域保全：**1,113 件文件 / 174 个目录**（-01/-02/-03），前后内容、受检元数据、成员和目录身份零变化。详见 predecessor-preservation-before/after 与两次回读。

## 计划、工具与启动门

计划口径保持 **28 test + 6 vet + 6 build**；顶层 **1,999** + 子例 **3,541** = **5,540**；三阶段 commands（包括包、顺序、argv、参数、白名单）与 Freeze-02、Freeze-03 完全相同。test 的 -json/-vet=off/-p=1/-parallel=1/-count=1/-timeout=300s/-shuffle=off 均保留，无 -failfast，唯一 Go 入口仍为 `bash .localtools/native-go.sh`。A9 33 项全部在白名单，保持 NOT_REGISTERED/NOT_RUN；A8 九项按名在执行前排除，非事后减项。

静态目录由原 revision-01 slicer 重算，与 Freeze-03 静态展开整体相同；相对原 expected-descendants，身份键/字段/helper 绑定不变、无 unresolved；目标文件两个既有子例仅来源定位 49 → 47 行。审计器 **12,371 B / `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4`**，S437 守卫 **48,265 B / `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`**，均与 Freeze-03/02 原件逐字节一致，守卫全部函数体及预算、进程/组所有权、锁、清理逻辑不变。新域 external-tools 只重新记录当前工具元数据，并按原 S437 所需的 os.uname().machine 字段约定记录 processor；不改变守卫或计划命令。

启动入口 `s444-launch-test.py` 绑定本新域及候选名 `runs/test-s444-01`、`runs/test-s444-02`、`runs/test-s444-03`；**三个候选目录均未创建，runs 和 preflight 目录也未创建**。候选名不授权同代重试。启动须先归档 `preflight/x148n-result.md` 并通过 `preflight/report-pins.json` 的 SHA 入口固定报告 bytes/SHA、X148/X148n/PREFLIGHT_PASS、本代 manifest/plan/delivery；再提供单独 SHA 钉存的具名 controller/executor 授权，绑定 exact run_dir。未生成任何预检 PASS 或执行授权；vet/build 继续分别等待执行绑定复审与放行。

## 最终 pins 全量自验

artifact-manifest 和 delivery-pins 都在两次最终回读及稳定性摘要完成之后创建，并从最终物理文件取 pin。随后再逐条重读最终文件进行以下实际自验；全部使用八个 bytes/SHA/元数据字段，launcher 本身同时位于 contract/artifact/delivery 三处且匹配。完整逐条 expected/actual 见 `pin-self-check.json`。

| Pin 集 | 已检查 | 通过 | 不符 |
|---|---:|---:|---:|
| frozen-inputs | 17,243 | 17,243 | 0 |
| preparation-inputs | 44 | 44 | 0 |
| consumed-inputs | 20 | 20 | 0 |
| contract-pins | 38 | 38 | 0 |
| artifact-manifest | 44 | 44 | 0 |
| delivery-pins | 45 | 45 | 0 |
| external-tools | 3 | 3 | 0 |
| finalization-record | 39 | 39 | 0 |

合计 **17,476 次 pin 比对，0 不符、0 漏项**。artifact-manifest 覆盖定稿、两次回读、稳定性及所有封存前文件；delivery-pins 另钉 artifact-manifest。为保持无环依赖，二者明确排除自身/后置 pin-self-check/本最终报告及未创建的未来 preflight/runs；self-check 记录两份终端 pins 的当前完整 pin。本最终报告在自验结束后一次写成，列出包括 delivery/self-check 在内的全部域内工件 bytes/SHA；报告自身 pin 由最终答复提供，避免循环钉存。比较清单里的历史 before 像是差异证据，不是当前文件承诺。

## 全部工件 bytes / SHA-256

| 新证据域相对路径 | bytes | SHA-256 |
|---|---:|---|
| `a8-forbidden-identities.json` | 2,640 | `9160559e50329168244a8713b42b8b567518c04ac951bc7e6294dec5f5cb2006` |
| `a8-nine-NOT_RUN.jsonl` | 2,138 | `9a86c1ecfbbe252cb3a50c42dc1ef98ba5bc7b3d22b40b31fd9d486a58ec3d0b` |
| `a9-required-identities.json` | 13,033 | `35b84850529270e77db2177a0afb3c0e8418b24b3efb8f6365dac1fb705848f5` |
| `a9-status.jsonl` | 7,837 | `8377e666675451a59a075e1c909528427e4337a70a8b6cb17350daf26d258c74` |
| `artifact-manifest.json` | 17,437 | `4846bcfc663786f22559fb365e3b2b89b12e3bfa2ce6033779a8d1e2cf5a3c37` |
| `catalogue-revalidation.json` | 797 | `2455f038beade4c1d6527a908eb1d13a143fe28646d64132b554c212f565b9ac` |
| `consumed-inputs.json` | 7,833 | `e5937f6c581eb4175a1a99d20c6d95ab5c75d024a452467d25eccd5cb5470eca` |
| `delivery-pins.json` | 17,929 | `1c6e11970cf7555d4af8d99cc7efffd1afedbec6c8327c0ad81793f0f399e015` |
| `delta-from-freeze-02.json` | 1,312 | `060c7b1e988997d6cf833ec0860ea2a25992329f7f0f54c8374395354db035eb` |
| `delta-from-freeze-03.json` | 484 | `7b5d608e7d9f11c4a7329bdf85fb38916e70e80bbc30aada0a229008c4c416ab` |
| `execution-plan-frozen.json` | 555,404 | `180bfa9712becb47eba2fa0222afa5eeec31a37482f9cdd8194ee44134309e17` |
| `existing-skip-contracts.json` | 15,579 | `946d9f9f380b9ee86f87c49fe542567e227447f67fa10e035a37cce9a5bf8fdc` |
| `external-tools.json` | 1,414 | `7e6dbda0516ad243e3db19f313a7749cdc66d68fe953fb7542ef70ad26683dbb` |
| `finalization-record.json` | 15,606 | `841d22e646a3da302d1fd0122a0e27cd3a9484e56dcb526b7e7c0dc9ba267273` |
| `freeze-readback-01.json` | 6,925,619 | `8a52085ff1d1927df2a4a094191fe3178a5068e3f862ca114d2ac1ccceb62b17` |
| `freeze-readback-02.json` | 6,925,874 | `2e01c8280c7dac1a44e16e17492e248a7fd3df3fbf100515521bd3dff73218e6` |
| `freeze-stability-summary.json` | 5,091 | `7ee5000fe1420d237414ef1fa5a40c4e25df3df0376f786e49acd2128b1031db` |
| `frozen-inputs.json` | 6,906,827 | `629584621b773c35f931af955c5ac527ee33a89463a9ff79afe4e5cebaeabfdc` |
| `initial-baseline-comparison.json` | 1,378 | `aa49552d000df7bfd47d5983dfb7f4d8bf69b54daf529fe9610a6a18c282169d` |
| `package-inventory.json` | 216,375 | `5d7ec2e47872cce7ec1be8595220c388d76574631cf71b45363f8b69dbe29f17` |
| `pin-self-check.json` | 14,673,612 | `0178c17e93f7c516efc348b91f035df2a69030cbfbfe49057c3a60c581f99087` |
| `platform-exclusions.json` | 3,288 | `9c5c6a909bc3480154ca09f13b248a5c0675ce47c1bcdecd58dbabc53d228f5b` |
| `predecessor-preservation-after.json` | 659 | `8cf51d86b15f0c6581ed4e2bb41cf95f6ffed02d097ebe853d7a3c0d7dc1a80d` |
| `predecessor-preservation-before.json` | 550,111 | `4a080d8bb481a8352f78467cebc34696b34088c67796f9937d97e25396cd375a` |
| `preparation-inputs.json` | 17,492 | `9a9016ed7b1d1dae67c27bba2701aad2472fa3dbc4ac732619fe1f1895c20b17` |
| `preparation-tool-checks.json` | 15,919 | `00d3fa04607a550b2ddaaadea190ba53c4874f4316d9e6aa9845f36605cf0d3a` |
| `prepare-freeze.py` | 38,061 | `4f594005dd53320084e1aa2641736d464a41817bab2c78de8560c3ea9380d915` |
| `runner-binding-contract.json` | 1,903 | `696ee6b054e597e147cbf193a558e251b4287df2bf668c9bc6887b299c746c1b` |
| `s434-revision-01/audit-jsonl.py` | 12,371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |
| `s434-revision-01/benchmark-callsites-not-selected.json` | 5,056 | `3816046171dec348dbed567b53f9fff65edbe902db0903b00b09715fe1715b3b` |
| `s434-revision-01/catalog-static.py` | 32,507 | `0ec64b024f7f4bbcac5a1a81bd79750fe931a0363145b7a53f83ad723bf2420e` |
| `s434-revision-01/catalogue-expansion-current.json` | 2,673,483 | `0b7a862a15f00cd265a359cef475846d53e7cbf3e7ac66856b3fb24f15ac74b4` |
| `s434-revision-01/catalogue-expansion-s444.json` | 2,673,483 | `12fb594071ea054917985383d961b484200b4a77fbf20b85b0c346a8d38d7476` |
| `s434-revision-01/contract-pins.json` | 12,639 | `f0cc328c5345a1c091aa16adc58b8467431d35fc77fad04bffbdd63f3f63aa8c` |
| `s434-revision-01/execution-plan-frozen.json` | 555,404 | `180bfa9712becb47eba2fa0222afa5eeec31a37482f9cdd8194ee44134309e17` |
| `s434-revision-01/existing-descendant-callsites.json` | 643,991 | `21b612267075835b19804ce4f0ccda0c9e96bdc0bd318beff1831bbd1ede9720` |
| `s434-revision-01/expected-descendants.json` | 1,988,463 | `f104b51d686cc4458dc8d4e7d8c25a493d207b827df28d883830a3eaf10d71fe` |
| `s434-revision-01/name-expansion-recipes.json` | 1,243,405 | `ca9fcfa561560a6cd3077d0e78cda58d27770339993e47e7868b1531041c4f44` |
| `s434-revision-01/name-helper-models.json` | 2,225 | `ac404b95540660af9a76fd91f01bc7554730f295a41f9e0359a782e7d557d839` |
| `s434-revision-01/original-evidence-pins.json` | 14,251 | `384c65efb62938379e10ebf094866493e9dbf5c00c4922e42687c7a574dfd165` |
| `s434-revision-01/platform-callsite-coverage.json` | 17,735 | `9bd94597856a01e0b9160d8422ebed3211d21d3c31229c29f15f6239b535f8be` |
| `s434-revision-01/verify-inputs.py` | 3,423 | `396fd915a041d752be0efa0c3781c1aae7f4088178b1de07d2855f306e6398cb` |
| `s436-runner-fix/s437-supervisor-source.py` | 48,265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` |
| `s444-launch-test.py` | 5,069 | `83b54e8c677661293bd5b56f48024585575eac70de5ba400b463954c7d6198ac` |
| `stage-status.json` | 275 | `5ff17c3306be376804b46aa33d0739c7fb5cb6072f6ce9579e983119c6cfd961` |
| `static-plan-checks.json` | 530 | `3c38480de443da4695ec9570f5cdae237bd42ccf85e1443fcf293f85cf2827f6` |
| `top-level-catalog.json` | 964,621 | `8e804bcca98f3e84372cd8b61a2ecbe9182bd1a4107bdada9c3961777ba131cf` |

## 未运行声明

**S444 未运行任何 Go 命令**，包括 version/list/gofmt/test/vet/build；未执行 native-go wrapper、Go 编译器、worker 或产品进程；未调用 launcher/supervisor main、未启动运行监视器、未打开 Go 槽、未创建任一运行目录。Python 仅用于新证据文件的 create-only 生成、哈希/元数据/目录只读核验、静态名称展开和 AST 语法解析。test/vet/build 全部 **NOT_RUN**；A9 **NOT_REGISTERED / NOT_RUN**；本代独立预检 **X148n_PENDING**，无测试通过或产品验收声明。
