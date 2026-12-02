# S434 / S434b 接续交付 — X148c-F1、F2 工具链修订

**结论：修订与执行者自检完成，提交具名 X148 以 X148d 复审；维持 TEST_HOLD。**

本报告由星驰 S434b 续 S434 编制。沿用 `s434-revision-01`，没有另开修订代覆盖前任足迹。goals 任务目录不在本会话可写根内；按任务书回退，报告保存为项目 `tasks/s434-result.md`，证据域另存逐字节副本。

产品树零改动；原件钉存的 34 件文件原字节和元数据未变；`frozen-inputs.json` 的 17,105 项文件、267,809,094 B、1,838 个目录完整不变。未运行 Go，test/vet/build 全部 NOT_RUN；A9 33 项仍 NOT_REGISTERED，A8 仍禁运行。本报告不代 X148d 的独立审签，不构成冻结放行或切片接受。

## 1. 接续核验与原件保护

首先读取并核对前任原件钉存，34/34 的 bytes、SHA-256、device、inode、mode、nlink、mtime、ctime 全部一致，然后才开始修订。两次全量回读另核对全部冻结文件及递归目录成员集，均 match=true、差异为空。

| 对象 | bytes | SHA-256 |
|---|---:|---|
| `original-evidence-pins.json`（原件） | 10878 | `abaef6a688cb3f1a7f03790a49a63db550a55784d7f160f758956fc11eef9db4` |
| `frozen-inputs.json`（原件） | 6841548 | `ba5855502209c0131de0e91b85dd1e46a1bab044889395ddf1c818117a9b3edf` |
| `execution-plan-frozen.json`（原件） | 551225 | `b0bc51c739574a1bd188dd4cc9db576a959c1ea27655ddeac610ede506515761` |

回读记录：

- [input-readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/input-readback-01.json)：2026-11-30T04:14:28.205275+00:00 — 2026-11-30T04:14:41.938471+00:00；34 件原证据、17,105 项输入、1,838 个目录，零差异。
- [input-readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/input-readback-02.json)：2026-11-30T04:34:06.822360+00:00 — 2026-11-30T04:34:18.645976+00:00；34 件原证据、17,105 项输入、1,838 个目录，零差异。

原 `prepare-only.py`、目录、审计器、manifest 和 plan 均保留；没有重跑旧准备器、重新冻结或替换输入。修订关系是“原冻结输入 + revision-01 证据工具/计划覆盖层”，不是给 17,105 项输入改名或换代。原件钉存本身的 SHA 也仍与接续第一读相同。

## 2. F1 修复、完整计数与逐项增量

活跃测试源 296 件，全量扫描 839 个 `.Run`：824 个 `*testing.T.Run`、15 个明确排除的 `*testing.B.Run`。旧 823 个直接调用点全部保留，无删除；新增一个 helper 调用点，按三个实际源码调用者分别绑定。

19 件 Windows-only 冻结测试源另作显式平台清单：27 个 `t.Run` 均绑定其 Windows 父测试，1 个 `testing.M.Run` 为 harness；它们按原 Linux 计划排除，不混入 Linux 执行预期，也未静默忽略。

最终精确预期为 **1,999 个许可顶层 + 3,541 个子身份 = 5,540 个父子身份，28 个包流**。其中 3,538 个来自原 823 个直接调用点的首次显式名称展开，3 个来自新补的 helper 绑定。原目录只存调用点，不能倒称它已经提供过 3,538 个完整事前身份。

F1 恢复增量逐名如下，父测试均为 `levnote.local/native/core/session::TestSessionOutputRepresentativeBounds`：

| 完整子身份 | 调用者 | helper Run |
|---|---|---|
| `levnote.local/native/core/session::TestSessionOutputRepresentativeBounds/4MiB-draft` | `native/core/session/output_test.go:273` | `native/core/session/output_test.go:487` |
| `levnote.local/native/core/session::TestSessionOutputRepresentativeBounds/100-tabs` | `native/core/session/output_test.go:283` | `native/core/session/output_test.go:487` |
| `levnote.local/native/core/session::TestSessionOutputRepresentativeBounds/near-16MiB` | `native/core/session/output_test.go:302` | `native/core/session/output_test.go:487` |

目录绑定包括回调嵌套和 helper，不再用“实际观测到的子例”补成预期集合。名称展开只解释冻结源码内的有限循环/表格/常量、名称赋值与分支、continue 排除及三个纯名称 helper；保留精确 runtime_parent、完整键、原始子名和调用链。未知名称/父绑定进入不可判定清单并停止生成；最终不可判定清单为空。

静态检查包含独立词法扫描与递归名称展开的双向核对、每调用点名称多集比较、八组独立 literal golden。补充控制检查确认：没有包含 Run 的条件分支；三处 continue 有明确源码条件，排除四个不可达组合。七组小样例另验证未知 helper 函数值、未知父/名称/格式均会 fail-closed，以及同一行嵌套、空名、重名、空白重写和 continue。

相关材料：

- [f1-delta.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/f1-delta.json)
- [expected-descendants.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/expected-descendants.json)
- [existing-descendant-callsites.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/existing-descendant-callsites.json)
- [unresolved-callsite-bindings.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/unresolved-callsite-bindings.json)
- [catalogue-selfcheck.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/catalogue-selfcheck.json)
- [catalogue-control-selfcheck.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/catalogue-control-selfcheck.json)
- [name-expansion-recipes.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/name-expansion-recipes.json)
- [name-helper-models.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/name-helper-models.json)
- [platform-callsite-coverage.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/platform-callsite-coverage.json)

## 3. F2 判定逻辑前后对照

| 项目 | 原审计器 | 修订审计器 |
|---|---|---|
| 事前检查集合 | 许可父集 ∪ 实际观测身份 | 许可父集 ∪ 精确事前子集；额外身份亦报错 |
| 子例完全缺席 | 不进入检查集合，可能漏检 | 逐名报缺失；helper/嵌套同样适用 |
| complete 的时点 | 三类格式错误筛选后；缺父/包终态错误未纳入 | 全部身份、schema、run/终态、父子/包生命周期、Skip、A9 检查结束后 |
| complete 的条件 | 映射齐、文件数齐、无部分格式错误 | 命令/文件齐且可读、唯一、稳定；所有完整性/结果检查零错误 |
| 不完整流的 A8 九行 | 仍可能 true / ZERO_EVENTS | 全部 false / FAIL_OR_INCOMPLETE；总检查 exit 1 |
| 旧 Skip | 独审待核，机械层约束不足 | 必须匹配冻结源码位置与原因；只解释分支之后未启动的后代；不作通用缺子豁免 |

只有全结构匹配后才允许九行 ZERO_EVENTS；该标记仍仅是结果流机械证明，真实命令 exit/wait、输入前后守卫、唯一槽、进程/清理、原始双流和 X148 结果复审仍须另行提供。

## 4. 最终自检证据

最终合同下运行 **28 组合成流检查（2 正控、26 负控）及 7 组静态小样例**，全部符合预期。合成流、命令映射、Python 审计子进程 argv/exit/双流、逐身份账本和九行结果均保存；它们不是 Go 测试执行或产品成绩。

| 关键样例 | 原工具 exit / ZERO_EVENTS 行数 | 修订工具 exit / ZERO_EVENTS 行数 | 修订完整行数 |
|---|---|---|---:|
| `parents-only-F1` | 0 / 9 | 1 / 0 | 0 |
| `missing-required-parent-F2` | 1 / 9 | 1 / 0 | 0 |
| `missing-package-terminal-F2` | 1 / 9 | 1 / 0 | 0 |

全部 28 组逐项结果：

| 样例 | 预期 | exit | 九行结果 |
|---|---|---:|---|
| `complete-full-depth-positive` | 完整正控 | 0 | 9 × ZERO_EVENTS |
| `complete-with-source-frozen-skips-positive` | 完整正控 | 0 | 9 × ZERO_EVENTS |
| `parents-only-F1` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-required-parent-F2` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-helper-child-4MiB-draft` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-helper-child-100-tabs` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-helper-child-near-16MiB` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-nested-child` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-package-terminal-F2` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-package-start` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-helper-child-terminal` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `unexpected-extra-child` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `duplicate-child` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `child-failure` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-A9-parent` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `A8-forbidden-event` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `unexpected-package` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-command-map-entry` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `extra-command-map-entry` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `reused-command-file` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `unreadable-command-file` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `empty-stream` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `invalid-json` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `json-array-event` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `missing-final-newline` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `legal-jsonl-truncated-package-tail` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `unapproved-SKIP` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |
| `wrong-skip-reason-source` | 拒绝/不完整 | 1 | 9 × FAIL_OR_INCOMPLETE |

汇总：[/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/selftest/selfcheck-summary.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/selftest/selfcheck-summary.json)。原/修订输出分别位于 `selftest/original-auditor-results/` 和 `selftest/results/`，原始合成流位于 `selftest/fixtures/`，子进程收据位于 `selftest/process-receipts/`。

## 5. 修订件清单与前后像

以下“前→后”是证据修订关系；前像文件并未覆盖。每个原/修订路径、完整 bytes/SHA 对照另见 `before-after-manifest.json`；全部新增文档、工具、正负控及失败开发材料由 `revision-artifact-manifest.json` 逐件列出，最终交付钉存见 `delivery-receipt.json`。

| 修订件 | 前像 bytes / SHA-256 | 后像 bytes / SHA-256 |
|---|---|---|
| `existing-descendant-callsites.json` | 323531 / `73fee2b7c39c7c043d53be9a9c5387d953d96e816daeab38d6fa663f8d149ca0` | 643991 / `21b612267075835b19804ce4f0ccda0c9e96bdc0bd318beff1831bbd1ede9720` |
| `audit-jsonl.py` | 6929 / `c1c8d6bfcd54f13a1a1313aac7c7eb64c0e79ca0d0456f19c920dd566cc8af8e` | 12371 / `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |
| `execution-plan-frozen.json` | 551225 / `b0bc51c739574a1bd188dd4cc9db576a959c1ea27655ddeac610ede506515761` | 551729 / `8bea3bcfa95ddf6c96ee3cca72408ba9d8317e8ead9e6aa8a282d486423a1530` |
| `execution-plan.md` | 113364 / `f108b6cf1b5cac2f3eb59dbce2390776df0c86d9841a97f8d2edf5e76c767ba5` | 107978 / `a5b03e93fa78c9af40be6d3133aed8b79713822dc006ae6a439fb8b8051549b2` |
| `catalog-static.py` | 33040 / `e4f63c0da9cebdf11524f98bef1d7404e21362fcb7f82f77ab6d7bf116e0a290` | 32507 / `0ec64b024f7f4bbcac5a1a81bd79750fe931a0363145b7a53f83ad723bf2420e` |
| `expected-descendants.json` | 新增（无前像） | 1988463 / `f104b51d686cc4458dc8d4e7d8c25a493d207b827df28d883830a3eaf10d71fe` |
| `build-revision.py` | 新增（无前像） | 12441 / `742bbca6023ce6b139a56a575fb2108fb3a9849c77e766d7d8481bd30b63d991` |
| `name-expansion-recipes.json` | 新增（无前像） | 1243405 / `ca9fcfa561560a6cd3077d0e78cda58d27770339993e47e7868b1531041c4f44` |
| `name-helper-models.json` | 新增（无前像） | 2225 / `ac404b95540660af9a76fd91f01bc7554730f295a41f9e0359a782e7d557d839` |
| `selftest-auditor.py` | 新增（无前像） | 9413 / `b9ee5fdbca1c586568425117356b6caae626da6964562b15894b2045daa7620c` |
| `selfcheck-catalogue.py` | 新增（无前像） | 8583 / `fe206ca72856277ea82f7dc0820817c4652ca031b29599c5e81e2dc85c09843b` |
| `verify-inputs.py` | 新增（无前像） | 3423 / `396fd915a041d752be0efa0c3781c1aae7f4088178b1de07d2855f306e6398cb` |

修订计划保留原 test/vet/build argv、环境、六产品根、原 manifest pin、阶段独签和 `test→review→vet→review→build` 顺序；新增预期子例计数和完整性合同。完整修订入口：[/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/README.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s434-revision-01/README.md)。

## 6. 开发失败与被否决草案

没有擦除失败或用后来的结果覆盖它们：

- `build-attempt-01/`：证据构建器集合运算 TypeError，部分输出原样保留，随后修正。
- `build-attempt-02/`：双路自检拦下 `fmt.Sprint(text.Range)` 格式模型错误，保留失败材料，修正并加入独立 `{5 17}` / `{17 5}` golden。
- `rejected-control-profile-01/`：补充源控制检查发现三处 continue 排除四个组合、同一行嵌套探针也发现 token 定位问题；3,545 子例旧草案及其自检整体保留为否决材料。修正后的唯一交付合同是 3,541 子例 / 5,540 全深度身份。
- `catalog-probe-*` 为未封钉开发探查，不是运行预期合同或执行成绩。

被排除的四个不可达草案名是 `TestEncodingRoundTripAndUntouchedSave/UTF-16LE-plain`、`.../UTF-16BE-plain`、`TestMarkdownDraftActionNativeRefusalReporting/task/ui/cell-readonly`、`TestLanguageBudgetStaleRetainedBase/compatible/long-error`。它们不是对产品测试的删除；产品源码和原冻结证据均未修改。

## 7. 未运行声明及交回 X148d

未运行 Go、go version/list/gofmt/test/vet/build、wrapper、worker 或产品程序；未申请或占用执行槽，未创建真实阶段运行目录。只运行 Python 静态目录、JSONL 合成审计与哈希/目录核验工具。test、vet、build 全部 NOT_RUN；33 项 A9 的原始 NOT_REGISTERED/NOT_RUN 与 nested=[] 保留，九名 A8 未获得运行资格，合成 ZERO_EVENTS 不当成真实零执行证明。

本交付仅完成 F1/F2 修订和执行者自检。X148c FAIL 原结论保留；等待预先具名 X148 以 X148d 复审原件稳定、完整子例目录及新审计合同。任何实际阶段仍须控制方另行具名放行，不能据本报告启动。
