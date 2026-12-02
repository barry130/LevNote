# FIX21 宿主见证批次独立审计 · 星驰 X98

审计日期：2026-11-27。对象：`FIX21-W02-20261127T002349Z-f71b04bdaec0`。

**结论：不满足第十八审接线包出口。35 格中 16 PASS、2 FAIL、17 假命中。正向 exec 边界未被见证，34 个负控仅 16 个取得指定阶段、指定原因的执行前拒绝证据。**

“假命中”是指外层 exit 与计划相同、但没有命中指定控件；不是指控控制方伪造记录。`CONTROL-RESULTS.json.exit_ok` 本身只是退出码比较，不是语义验收。假命中在是否可接受的二元口径下全部计 FAIL，即总计 16 可接受 / 19 不可接受。

## 范围、证据与限制

- 原件：`.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts/controller-evidence/witness-batches-20261127/FIX21-W02-20261127T002349Z-f71b04bdaec0/`。
- 唯一逐格预期基线：`receipts/corrections/FIX21-ENTRY-WIRING-02/HOST-EXECUTION-PLAN-FINAL.json.host_witness_cells`，35 格身份集准确一致。补充判读依据为同目录 `CONTROLLER-WITNESS-CHECKLIST.md` §4–5。
- 逐格核对 `invocation-result.json`、controller 原始双流、H 接受与 native 返回、全部可读 PA 文件、roles 原始双流、event 文件集、实施件前后读回、mutation 前副本与变更后内容。没有导入或执行候选代码、见证格、Go、正式入口或正式链，没有修复或改动批次原件。
- [CELLS.json](CELLS.json) 是逐格机器账：包含完整预期字段、实际退出与返回、token 所在实际执行收据层、mutation 差异、闭包成员关系、raw pin 核对结果及证据路径。[CELL-TABLE.md](CELL-TABLE.md) 是可单独阅读的简表。
- 35 个 `m-evidence/` 均为归档 UID/GID 65534:65534、0700，当前审计进程直接读取 EACCES，已在账中保留错误。**不把不可读谎报为“亲自列目录确认不存在”**。F 未进入的判断来自格内 `F_entered=false`、A 在创建 P/M 前失败的原始栈，以及零 event 的相互印证；正控当然也不能借此取得肯定验收。
- 归档路径/inode/mode 与运行时 `/evidence/...` 原始 pin 分账。本报告不拿复制后的 inode 或批次目录 0770 反推运行时权限精确值。输入快照比较排除 atime，包含可读内容 SHA256、lstat 身份、mtime/ctime 与 symlink 目标；不可读子树不在完整字节覆盖承诺内。

基线 SHA256：`30373f92693661e8280f6ee5b0dd559b4913e081b3833315c5a4698808b974bf`。

控制汇总 SHA256：`f645e098e368db9c653b6f0d3a17b7a447b1c1b272224c46155752a5e329da1a`。

## 逐格裁定

表中 H exit 取格内 `invocation-result.real_exit`，不是重启后控制汇总的 null；M exit 只允许从真实嵌套进程/wait 取证。“未取得”不等于 120。`—` 表示 H 拒绝后本来就不应存在嵌套 M。

实际层记号：

- **H 拒绝**：token 在该格 `controller.stderr.raw` 的 `host witness rejected: ValueError:...`；H 接受收据与 PA 输出均未产生，桥在调用 native topology 之前拒绝。
- **A 配置失败**：该格 `pa-output/roles.stderr.raw` 是 A 读取 run-config 的权限栈；native H `UNKNOWN`、event_count=0；没有预期拒绝/见证 token 的实际执行收据。
- 所有格内记录均为 `F_entered=false`；正控应为 true，34 个负控应为 false。后者单独成立不足以算负控命中。

| 格 | 预期 H/M exit | 实际 H/M exit | 应出现的 token | 实际层 | 裁定 |
|---|---|---|---|---|---|
| M-positive | 0/0 | 2/未取得 | F_EXEC_BOUNDARY_WITNESSED | A 配置失败 | **FAIL** |
| H-missing-authority | 120/— | 120/— | EXACT_ROOT_RELEASE_AND_FRESH_CURRENT_CONTROL_REQUIRED | H 拒绝 | PASS |
| M-missing-authority | 2/120 | 2/未取得 | EXACT_ROOT_RELEASE_AND_FRESH_CURRENT_CONTROL_REQUIRED | A 配置失败 | **假命中** |
| H-expired-authority | 120/— | 120/— | CURRENT_CONTROL_EXPIRED_OR_NOT_LAUNCH_DAY | H 拒绝 | PASS |
| M-expired-authority | 2/120 | 2/未取得 | CURRENT_CONTROL_EXPIRED_OR_NOT_LAUNCH_DAY | A 配置失败 | **假命中** |
| H-wrong-call-authority | 120/— | 120/— | NAMED_SIGNER_OR_CALL_MISMATCH | H 拒绝 | PASS |
| M-wrong-call-authority | 2/120 | 2/未取得 | NAMED_SIGNER_OR_CALL_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-contract-authority | 120/— | 120/— | AUTHORIZATION_SELECTION_MISMATCH | H 拒绝 | PASS |
| M-wrong-contract-authority | 2/120 | 2/未取得 | AUTHORIZATION_SELECTION_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-static-authority | 120/— | 120/— | AUTHORIZATION_SELECTION_MISMATCH | H 拒绝 | PASS |
| M-wrong-static-authority | 2/120 | 2/未取得 | AUTHORIZATION_SELECTION_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-D-authority | 120/— | 120/— | AUTHORIZATION_SELECTION_MISMATCH | H 拒绝 | PASS |
| M-wrong-D-authority | 2/120 | 2/未取得 | AUTHORIZATION_SELECTION_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-signer | 120/— | 120/— | NAMED_SIGNER_OR_CALL_MISMATCH | H 拒绝 | PASS |
| M-wrong-signer | 2/120 | 2/未取得 | NAMED_SIGNER_OR_CALL_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-launch-day | 120/— | 120/— | CURRENT_CONTROL_EXPIRED_OR_NOT_LAUNCH_DAY | H 拒绝 | PASS |
| M-wrong-launch-day | 2/120 | 2/未取得 | CURRENT_CONTROL_EXPIRED_OR_NOT_LAUNCH_DAY | A 配置失败 | **假命中** |
| H-wrong-launcher | 120/— | 120/— | LAUNCHER_PIN_MISMATCH | H 拒绝 | PASS |
| M-wrong-launcher | 2/120 | 2/未取得 | LAUNCHER_PIN_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-dependency | 120/— | 2/未取得 | DEPENDENCY_PIN_MISMATCH | H 已接受，后为 A 配置失败 | **FAIL** |
| M-wrong-dependency | 2/120 | 2/未取得 | DEPENDENCY_PIN_MISMATCH | A 配置失败，且注入对象漏出闭包 | **假命中** |
| H-wrong-D | 120/— | 120/— | D_ORIGIN_RECEIPT_MISMATCH | H 拒绝 | PASS |
| M-wrong-D | 2/120 | 2/未取得 | D_ORIGIN_RECEIPT_MISMATCH | A 配置失败 | **假命中** |
| H-fixture-D | 120/— | 120/— | WRONG_D_ORIGIN | H 拒绝 | PASS |
| M-fixture-D | 2/120 | 2/未取得 | WRONG_D_ORIGIN | A 配置失败 | **假命中** |
| H-consumed-output | 120/— | 120/— | OUTPUT_ALREADY_CONSUMED | H 拒绝 | PASS |
| M-consumed-output | 2/120 | 2/未取得 | OUTPUT_ALREADY_CONSUMED | A 配置失败 | **假命中** |
| H-symlink-output | 120/— | 120/— | OUTPUT_ALREADY_CONSUMED | H 拒绝 | PASS |
| M-symlink-output | 2/120 | 2/未取得 | OUTPUT_ALREADY_CONSUMED | A 配置失败 | **假命中** |
| H-wrong-purpose | 120/— | 120/— | PURPOSE_DOMAIN_MISMATCH | H 拒绝 | PASS |
| M-wrong-purpose | 2/120 | 2/未取得 | PURPOSE_DOMAIN_MISMATCH | A 配置失败 | **假命中** |
| H-wrong-argv | 120/— | 120/— | EXACT_LAUNCHER_ARGV_REQUIRED | H 拒绝 | PASS |
| M-wrong-argv | 2/120 | 2/未取得 | EXACT_LAUNCHER_ARGV_REQUIRED | A 配置失败 | **假命中** |
| H-wrong-probe-pin | 120/— | 120/— | PROBE_REVERSE_PIN_MISMATCH | H 拒绝 | PASS |
| M-wrong-probe-pin | 2/120 | 2/未取得 | PROBE_REVERSE_PIN_MISMATCH | A 配置失败 | **假命中** |

16 个 PASS 的 mutation 均已对照变更前副本/实际对象核实：能力缺失、到期、call、contract/static/D pin、signer、launch-day、launcher 字节、D 数值/来源、已有目录/悬空 symlink、purpose、argv 与 probe 反向 pin；不存在只凭 token 字符串出现在源代码/计划中就判定命中的情况。M 侧 17 项 mutation 也真实构造，但未被 M 执行校验；“已注入”不能替代“已拒绝”。

## M-positive UNKNOWN 的根因与失败链

关键原件位于批次 `M-positive/`：

1. `H-accepted.json` 表明共同桥 H 检查和 native check-only 已过，记录 `dependency_files=40064`；它不是整个拓扑完成证明。
2. `pa-output/H-started.json`、`credential-bootstrap.json` 和 `H-created-A-bootstrap.json` 记录 native H 启动并经 setpriv 路径创建 A bootstrap。这里 H 保持 root 被明确记为 `H_BOOTSTRAP_UNTIL_A_EXEC`；bootstrap 的创建瞬间身份不是已完成降权的 A 身份。
3. `pa-output/roles.stderr.raw` 的原始调用链为 `/pa3/e6-external-adopter.py:223 main -> pa_common.py:308 load_config -> :129 read_file -> :118 directory/os.open`，抛出：

   ```text
   PermissionError: [Errno 13] Permission denied: 'FIX21-W02-20261127T002349Z-f71b04bdaec0'
   A FAILED/UNKNOWN: PermissionError(13, 'Permission denied')
   ```

   **直接首因是 A 无法按 dirfd + O_RDONLY|O_DIRECTORY|O_NOFOLLOW 读取/遍历批次祖先。** `/evidence` 是 tmpfs、只读发布与 procfs 对齐没有消除这个逐级目录访问要求。运行时完整祖先权限/ACL未在该格独立封存，不能指定其精确 mode；但原始错误明确否定“有效祖先访问条件已全部满足”。
4. `e6-external-adopter.py` 的顺序是 load_config(:223)、身份核验(:225)、subreaper(:247)、A_READY(:254)、CREATE_INTENT P(:259)、fork P(:261)。因此该次失败早于 A_READY、P 创建、P 创建 M、两次 L_READY/ACK，更早于 F 替身 exec。`pa-output/` 实际无 `event-*.json`，roles.stdout 为 0 bytes，与 `event_count=0` 一致。
5. `native-H-return.json` 原样为 `status/evidence_status=UNKNOWN`、`disposition=FAIL_CLOSED`、`failures=["RuntimeError('PEER_EOF_OR_TRUNCATED')"]`、`A_responsibilities=null`、`H_wait_A=null`。EOF 是 A 先失败后的通道症状，不是 M 的业务拒绝。
6. 首次终态样本另有对 A PID 2484 的两次 `PermissionError`，样本 `status=UNKNOWN`。H 原父 wait 也没有完成收据。`rows=[]`、`no_residuals_including_Z_X=true` **不能覆盖 scan_errors 或把未知空样本晋升为完整清场**。原代码 `e6-host-controller.py:182–186` 依赖可读进程表发现 Z/X 才 exact_wait；本格只能保留 UNKNOWN。
7. 原 D=6660.163937653；A bootstrap 观测=6522.864203313；首样本=6660.164074304；invocation 完成=6660.222398581。预算并非在创建 A 前已经耗尽。H 在原 D 附近结束，没有因此取得正向完成。

正控实际 exit=2、F_entered=false；没有 `F_EXEC_BOUNDARY_WITNESSED` 的实际执行收据，也没有同一 M PID/starttime/boot/namespace 跨 exec 的成对证明。必须判 FAIL。

17 个 M 负控及 H-wrong-dependency 的 roles 原始栈均是同一批次祖先权限失败：19 个 native 返回全部 UNKNOWN/event_count=0，均没有真实 P wait M 的 raw30720/exit120。它们不能凭外层2相同就算命中。

## H-wrong-dependency 的独立缺陷

该格不是“120 被控制方错误记录成2”。格内 `invocation-result.real_exit` 本身就是2；`controller.stderr.raw` 为空，`H-accepted.json` 实际存在，之后创建 A 并返回 UNKNOWN。预期的 `DEPENDENCY_PIN_MISMATCH` 未出现在执行收据层。

注入确实发生：`dependency.txt.before-negative-control` 为25字节 `FIX21 WITNESS DEPENDENCY\n`，变更后为 `WRONG DEPENDENCY\n`。

但 `entry/dependencies.json.before-host-setup` 的15项原闭包包含该文件，重建后的40064项 `entry/dependencies.json.files` 和 `entry/pa-contract.json.dependencies` 均不含它。两个当前数组一致，并非合同/清单互相不一致。`dependency.txt` 也不在当前任何 closed_tree 下。

代码定位：`host-witness.py:163–172` 重建 G.dependencies 时，extra_files 仅列 launcher、发布 helper、witness-run、entry_wiring，closed_roots 仅有 /pa3、case/control（再加解释器搜索树）；随后整体替换 inventory 与 contract.dependencies，漏掉 case 根部 sentinel。共同桥 `entry_wiring.py:271–288` 只检查所列成员与闭合目录，因此注入对象在该宿主构造中没有被检查。**这是宿主见证构造覆盖缺陷，不能据此推断所有正式依赖校验均失效。**

M-wrong-dependency 有同样漏项；只修祖先权限仍不足以让该控件按计划命中。即使之后碰巧在其他权限/预算门拒绝，也不算该格通过。

## 重启、原生 verdict 与字节读回

前6格控制汇总 exit/null 不作为失败或成功依据；格内真实结果依次为 `2,120,2,120,2,120`。因此重启前只有3个 H 负控可接受，正控和2个 M 负控不可接受。

原始预算与 H 身份显示两组 boot：重启前 `e89d459c-91dc-46a3-a290-7329b0527518`，重启后 `ef1765bb-0075-45c4-8d18-c38f7074ddf9`。本报告不跨 boot 比较 monotonic。19个 native 格中前者3格、后者16格；前6格中的另3格在 H 前拒绝，本来不会有 native H-started。

19个 `native-H-return.json` 与对应 `pa-output/pre-janitor-result.json` JSON值一致；原始 roles 双流的 bytes/SHA256 与 raw-stream-pins 全部相符。19格实施件读回 before==after、unchanged=true，且六件归档 raw 与记录/静态字节摘要一致。35格共455项程序/PA字节比较均匹配；wrong-launcher 用其注入前副本核源、注入后另核确定追加字节。M-wrong-D/M-fixture-D 的 native-original-budget 与未篡改 D 的原 raw 完全一致，native配置保留原D，不因此给PA续租。

这些结果说明 native 的 UNKNOWN 被保留，未在批次收据中换成 COMPLETE；它们不补足缺少的拓扑事件和原父 wait。native 返回中的 `formal_chain_run=true` 来自 native配置 `scenario='formal'` 的字段生成规则，不能脱离 WITNESS_ONLY adapter 语境解释为真实 F/Go 正式链已经执行或获准。

## 最小修复与补跑规格（仅规格，本审计未实施）

1. **先修宿主目录访问。** 在新批次创建前显式建立 root 所有、无组/其他写且低权主体可读取/遍历的祖先链，例如各级0755；覆盖 `/` 到 `/evidence/<新批次>/<新格>/pa-output/run-config.json` 的全链，不能只 chmod `/evidence`。在相同 namespace、真实65534、空组/零能力条件下记录逐级 lstat/open 的只读预检和实际有效 mount/proc 坐标。保留 H 私有0600事件，不以放宽私有证据换可读。该预检不能复用旧格，也不模拟/伪填拓扑事件。
2. **修错依赖注入的闭包漏项。** 最小代码规格是在新修订 adapter 的 `G.dependencies(extra_files, ...)` 中显式加入 `str(case / 'dependency.txt')`；保留完整解释器/ELF/Python/PA/control 闭包。重新生成 inventory、contract.dependencies、inventory pin/hash 及其合同/能力绑定；核实 sentinel 在真实闭包里且 expected pin 对应注入前原文。不得删除依赖检查、改预期 token 或给旧格补写一份“成功收据”。
3. **同时消除进程取证未知。** 在新宿主确认 H 对实际降权后 A 的身份/namespace/stat/status 和责任范围进程表具备所需读取条件，随后有真实 H exact_wait A 与无 scan_errors 的首次终态样本。本批不能用 UNKNOWN 的空 rows 当通过。根因细节须由新宿主预检给出；本报告不把原始权限失败擅自归为 PID namespace 不对齐，也不改 native 算法来压掉错误。
4. **补正控 M-positive 1格。** H真实返回0且 native COMPLETE；A/P/M/F 的真实65534身份、空组、零能力与NNP证据齐全；P创建M并登记，M的两阶段 HELLO/L_READY 经真实A/H ACK后到 F exec。`exec-boundary.json` 与 `F-witness-receipt.json` 证明同一PID/starttime/boot/namespaces，后者准确 `F_EXEC_BOUNDARY_WITNESSED`；argv/cwd/umask与输出根未消费匹配；P wait M raw0、A wait P、H wait A、完整首次终态与责任链齐全。保留native原生verdict，janitor不计功。
5. **补 M 阶段17格。** 本报告逐格表中所有 M-负控各取全新格；H应先接受未变更选择，然后在指定窗口注入。应在 M 实际执行校验处由匹配 mutation 的指定 token 拒绝，嵌套M exit120，P原父 exact_wait M raw30720，并保留可归属到该M身份的roles流/拓扑事件。F不得进入。外层H按计划2仍不构成单独验收；若native未知而无法归属M等待/拒绝，继续判未达控件。
6. **补 H-wrong-dependency 1格。** sentinel先被精确列入闭包再注入；H桥 exit120 且 controller.stderr 为 DEPENDENCY_PIN_MISMATCH；不得产生 H-accepted 或 A/P/M 创建。不能接受它在 M 层、更晚环境门或其他 token 上失败。

覆盖本次缺口的最小集合是 **19个新格 = 1正控 + 全部17个M负控 + H-wrong-dependency**。16个已通过 H负控可保留为**原发布字节/原实例**的有效证据；不能修改本批或把新结果覆盖进去。闭包修复若改变共享 adapter/helper 发布字节，修订发布件应有新的 manifest/pins、计划和独立差分审查；未经明确接受差分沿用，不得把旧16格自动移植成修订发布件35/35，完整同版验收须另做35格。

每次新格须全新输出域、独立登记实际 argv/env/cwd、boot/namespace/双时钟、原调用 issued/D 与来源；重启后重新测发布身份，不沿用旧boot的monotonic或runtime inode。不为旧格续租、延长原D或重写失败；本批与已有正式/fixture证据继续封存。

本审计仅裁定这35格宿主见证，**未验收另一账项的 affected_probe_cells 组合探针/缺授权格**，也不恢复或运行正式链。即使将来补齐上述宿主缺口，其他独立出口仍需各自证据。

## 审计产物

- [AUDIT-SCOPE.json](AUDIT-SCOPE.json)：数量、边界和输入前后相等结果。
- [CELLS.json](CELLS.json)：35格逐格实际收据、mutation差异及判断。
- [INPUTS-BEFORE.json](INPUTS-BEFORE.json)、[INPUTS-AFTER.json](INPUTS-AFTER.json)：可读原件的全批次快照；前后必须完全一致。
- [PROGRAM-BYTE-CHECKS.json](PROGRAM-BYTE-CHECKS.json)：455项程序/PA raw字节对照。
- [audit-readonly.py](audit-readonly.py)：仅标准库的收据读取器；不导入候选、不启动子进程、不写原件。报告输出采用新目录，已有输出不覆盖。
