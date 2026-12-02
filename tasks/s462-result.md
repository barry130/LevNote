# S462 · Freeze-08 构建阻断报告

执行者：星驰 / S462。申请生成名：`S462-A9-Base-Freeze-08`。证据域：`.localtools/bodhi-continuation/a9-smallchain-20261201-08`（沿用序号 08，日期 2026-12-01）。预检复审者：X148，续审编号 `X148x`。

**结论：BLOCKED_NO_MAPPED_NONZERO_IDENTITY。未完成可供独立预检的 Freeze-08；未签发 PREFLIGHT_PASS，正式 test/vet/build 均未启动。** 本域是新建的阻断取证快照，不能作为已冻结、可执行或已验收的 Freeze-08 使用。

goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks`：ST_RDONLY=True、W_OK=False，不尝试越界写入；按任务回退写至 `tasks/s462-result.md`。目录日期取任务指定的 2026-12-01；实际诊断/取证时间使用工具宿主的原始 UTC 时钟（本次返回 2026-11-30），未为凑日期改写日志时间。

## 1. 身份参数、原始取证与阻断点

当前构建进程实际/有效/保存 UID 均 0，GID 均 0；附加组为空。实际 user/mount/pid/net namespace ID、PID、NSpid、UID/GID 四字段、全部能力字段及映射见 `observed-builder-identity.json`。UID/GID map 均仅为 `0 0 1`，不存在任何可映射非零身份。CapInh/CapPrm/CapEff/CapBnd/CapAmb 均为 0，NoNewPrivs=1；这不能使 EUID 0 符合 R54。

以 1000/1000 作为**可行性诊断候选**，并未冻结为可用执行身份。独立子进程中 setresgid(1000,1000,1000) 与 setresuid(1000,1000,1000) 均实际失败，errno=22 / EINVAL，诊断进程 exit 77。`unshare --user --map-user=1000 --map-group=1000 --setuid=1000 --setgid=1000 -- /usr/bin/id` 实际 exit 1，stderr 为 `unshare: cannot open /proc/self/uid_map: Read-only file system`；目标 id 未执行。这里未声称用户命名空间创建本身一定失败，失败的已知位置是映射写入。

每次均新写 argv、cwd、PID、开始/结束时间、自然等待退出码及 stdout/stderr 原件 pin，位于 `identity-feasibility-raw/`，汇总为 `identity-feasibility.json`。不是 Freeze-07 收据回放，也不是正式命令身份收据。没有修改或重挂 `/proc`，没有临时提权，没有寻求绕过沙箱限制。

构建期间曾在新写 setresuid 原始 stdout 的 pin 稳定性检查处退出。原脚本、事件说明及不完整的 stdout/stderr 均保留，见 `construction-incident-01/`；该未提交 wait 的诊断不冒充完整收据。确认文件当前稳定后，构建写入增加 fsync，另以 `setresuid-recheck-01` 记录新的诊断；已完成的 setresgid 诊断和构建前守卫未重跑。未改变 pin 的八字段检查或忽略差异。

选定且验证的非零 UID/GID、映射：**未取得**；降权启动器文件及 pin：**未构建**。`identity-parameters-unresolved.json` 只保存目标约束（附加组空、五能力集全零、NoNewPrivs=1、相同 PID exec、子进程继承与禁止再提权），不把约束文字当成观测事实。尚无逐命令的合格身份收据。

## 2. 相对 Freeze-07 的差异与保留

| 项目 | 本次处理 | 状态 |
|---|---|---|
| 生成名/证据域/复审编号 | 新域、S462、X148x；各阶段路径仅登记 | 取证元数据已写 |
| 身份 | 新增实际映射/能力观测及三个失败的可行性诊断 | 阻断；非零身份未冻结 |
| 28 条 test 的序号、argv、cwd | 静态候选逐项照录 Freeze-07，完整 app 仍第 28 条 | 28/28 一致，参数/工作目录差异 0 |
| 环境 | 原环境照录；另列本代身份相关目录建议 | 原字段无改；新增目录未预置、未生效 |
| 产品/测试源码、R53 其余输入 | 只读核对冻结守卫；未编辑、未改权限 | 本次根身份保全核对见第 5 节 |
| 严格审计器、限定判定器、限定合同 | 新域 reference 副本逐字节复制，源件不动 | 内容一致；本代运行绑定未定版 |
| 启动器、最终探针、运行收据 | 无有效身份，未伪造可用工件 | 未完成 |

`command-preservation-comparison.json` 给出全部 28 行参数与工作目录；`execution-plan-candidate.json` 是 **BLOCKED_CANDIDATE_NOT_FROZEN_NOT_AUTHORIZED**，不是最终运行计划。`delta-from-freeze-07.json` 明列已写项与未实现项。未改测试、未加 Skip、未放宽断言，未改 R53 顺序、停跑规则、双账及关闭判据。

## 3. 读写边界与探针自跑

| 要求 | 结果 |
|---|---|
| 非零身份遍历/读取冻结输入、工具链、依赖、守卫；执行所需文件 | NOT_RUN：未取得身份 |
| 非零身份不能写入冻结输入/pin，实际写入被拒 | NOT_RUN；未以 root 写入尝试代替 |
| TMPDIR/GOTMPDIR/GOCACHE/HOME/证据暂存/槽位可写目录 | 只登记建议路径；未预置、未实测，不能宣称配置完成 |
| 只读模块缓存依赖齐备、无需下载/写回 | 未在选定身份下证明 |
| 创建/写入/关闭/清理、临时二进制执行、撤权 EACCES/恢复清理 | NOT_RUN |
| 独占槽位首持、竞争拒绝/不能误释、正常及失败只释放自持 | NOT_RUN；未触碰正式槽位 |
| 最终形态非产品探针包自跑 | 未构建/未运行；只完成身份可行性诊断，结果为前置阻断 |

`nonproduct-probe-requirements.json` 是供后续实现逐项核对的要求清单，**不是**已完成的可执行探针包。不能以根身份可读、能力为零或单独降权参数文本替代 R54-Q2 的实证。本次没有放宽冻结树权限，也没有让 root 代办缓存/槽位/清理成功后记成非 root 通过。

## 4. 复审绑定、目录与双账 pin

单点派生：`REVIEW_ID=X148x` → `preflight/x148x-result.md`。内容门的三字面串规范为 `X148x`、`PREFLIGHT_PASS`、`S462-A9-Base-Freeze-08`，见 `review-binding-contract.json`；**启动入口尚未构建，因此尚无入口内容门实证**。未创建复审报告、report-pins 或具名正式运行授权。每段必须先有本代最终预检归档 pin，再有另行具名授权；R54 只准构建与独立预检，未授权正式 test。

test/vet/build 及限定输出目录分别登记为 `runs/test-s462-01`、`runs/vet-s462-01`、`runs/build-s462-01`、`runs/test-s462-01-r53-limited`，均未创建。身份相关工作目录也只列入候选，均未创建。不存在可执行的最终 manifest/plan pin；本次取证目录与候选计划的 pin 见 `construction-artifact-pins.json`，不得替代最终冻结清单。

| Freeze-07 原样 reference 工件 | bytes | SHA-256 |
|---|---:|---|
| `r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` |
| `r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` |
| `s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` |

详见 `dual-accounting-artifact-pins.json`：源件和新副本各有独立 pin，bytes/SHA-256 相等；副本元数据不冒充旧源件。两判定器均未执行。本代严格账/限定账均 NOT_RUN。Freeze-07 仍按 R54 保留严格 FAIL / 限定 FAIL_OR_INCOMPLETE，213 PASS / 1 FAIL；不回写旧账。

## 5. 保全、两次读回与 pin 自检

构建前后重新以当前构建身份核对 Freeze-07 的 17414 个冻结文件（8 个 pin 字段）及 1838 个目录成员/元数据；前后 mismatch 分别 0 / 0，均 match=True。这是**根身份的保全核对**，不是非 root 的读写边界或探针通过证据。

七个旧 A9 证据域逐文件摘要/八字段与目录元数据前后核对，共 1878 项，差异 0。`predecessors-before.json` 保存起点，`predecessors-preservation-result.json` 保存终点比对与聚合摘要。旧域未写入、未 chmod/chown、未清理，旧运行/收据未复用。

本次**阻断取证快照**封存后，两次读回各 46 项，间隔至少 2 秒（实测 2.022 秒），零漂移=True；两次完成后再由最终物理文件重建 pin，mismatch=0，8 字段全量核对 match=True。见 `construction-readback-01/02.json`、`construction-stability-summary.json`、`construction-pin-self-check.json`。**这些结论仅覆盖阻断快照，不宣称完成了 Freeze-08 最终工件的定版读回或 pin 自检。** 最终冻结读回须在身份、启动器、边界和探针齐备后另行完成。

## 6. 正式命令未运行及后续必要条件

本次正式 Go test 命令 **0/28**；没有运行 Go、vet、build、go list/version、旧正式启动器或包构建。只有 Python 身份诊断、失败的 unshare 映射尝试及只读文件摘要；没有签发任何产品测试通过结论。A9 33、picker 四身份及 A8 完整流检查本代均未观测。

后续需要由执行环境提供可用且可映射的非零身份，以及无需放宽旧冻结树权限的只读输入/专用可写工作边界。此处无授权工具可提供该身份，不能在本会话中凭空补齐。随后仍须完成最终启动器和逐命令同 PID exec 收据、继承链验证、非 root 边界实测、完整探针自跑、最终 pin 两次读回及自检，再交 X148x 独立预检；正式 test 仍待另行具名授权。当前报告交付不等于用户要求的 Freeze-08 已构建成功。
