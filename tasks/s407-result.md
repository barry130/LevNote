**S407（星驰）｜`S406-A15-Tab-Freeze-02` 已在第一阶段真实构建失败后停止并保全：22 个 A15 身份逐项汇总为 12 PASS / 0 测试身份 FAIL / 0 SKIP / 10 NOT_RUN，另有 app 包级 FAIL（依赖 `formats/markdown` 构建失败）；app/T02/颜色回归 55 根 / 168 全深度身份全部 NOT_RUN，Editor 回归 166 根 / 525 全深度身份全部 NOT_RUN。supervisor 自有 fd 持锁成功，23 份独立试抢收据全部因 EAGAIN/EWOULDBLOCK 被拒；初始、启动前、阶段前、运行期及末次全量守卫均零漂移。不过运行期全量守卫实际最长启动间隔为 2.321404 秒，不能宣称严格逐秒守卫已达成；辅助 /proc 最长启动间隔为 0.304823 秒。仍缺构建问题另行处置、满足冻结合同的完整同代三阶段实跑、X134 原始结果独审及 Root 片级接受。`A15-K12-TAB-001` 保持 OPEN。**

本席位按控制指派执行 S406 唯一执行席位，先读 S406 报告、冻结 JSON/Markdown 计划、X134d 重新前置结论、S403 停止报告及 R41/R39/R37。X134d 明确为本代判定 `PREFLIGHT_PASS` 并绑定 S407；没有把 S406 准备时保留的 PENDING 状态改写为历史已通过，也没有改旧记录。所有本代运行原件位于 `tasks/s406-evidence/run-01/`，本报告为 `tasks/s407-result.md`。

首次全量复核于 2026-11-29 08:14:26.740597 UTC 完成：1,540/1,540 文件、137/137 目录、119,092,924 字节，大小、SHA-256、inode、mode、mtime_ns、ctime_ns 与目录成员集合全部匹配，才继续准备本代 supervisor。S406 清单 SHA-256 为 `9e0b50cfa06b9bd47ee35171650a37d571a1741008c083254301d9ebbd8ae4f0`，冻结计划为 `f2324f2700a26f9a3d99c728c4bc89b139ea45d5738e44b5300eb4fd4995e69c`。运行期间继续核对这两项 pin。调用方 pin 5/5、R37 输入 28/28、停写文件 4/4、S374 后像 8/8 启动重算全部匹配。

仅启动了一次 supervisor：`/usr/bin/python3 -u tasks/s406-evidence/run-01/s407-supervisor.py`。它于 08:16:44.121320 UTC 在自身 fd 5 上执行 `flock(LOCK_EX|LOCK_NB)` 成功，保留同一 fd 直到三阶段停止处理、子进程等待、末次守卫与证据封存结束。锁为 `/tmp/levnote-native-go.slot.lock`，设备 88、inode 1237；锁 fd 与路径始终匹配且为普通文件。没有使用 `/proc/locks` PID 匹配。

第一阶段启动 argv 从冻结 JSON 的 `planned_argv_only` 原样读取并保存于 `01-full-twenty-two.command.json`，完整 `^(...)$` 选择器在启动参数中；没有修改包、参数、顺序或选择器。唯一 Go 入口为 `bash .localtools/native-go.sh`，由上述持续持锁 supervisor 调用；wrapper 的版本核对及自身检查保留。第二、第三阶段因首阶段停止而没有启动，未将其换成更窄的补跑。

原始失败见 `01-full-twenty-two.jsonl` 的第 114–121 行。其中第 115–117 行为编译器原文：

```text
formats/markdown/image.go:877:15: cannot use int64(0) (constant 0 of type int64) as int value in argument to max
formats/markdown/image.go:877:25: cannot use asset.admission.DecodePayloadBytes - asset.admission.CompressedBytes (value of type int64) as int value in argument to max
formats/markdown/image.go:878:58: cannot use extra (variable of type int) as int64 value in struct literal
```

第 118 行为 `levnote.local/native/formats/markdown` 的 `build-fail`；第 121 行为 app 包级 `fail`，`FailedBuild=levnote.local/native/formats/markdown`，事件时刻为 **2026-11-29 08:17:02.797795677 UTC**（原 JSONL 保留 `16:17:02.797795677+08:00`）。这不是 10 个 app A15 身份各自的测试 FAIL：这 10 项均没有 `run` 或测试终态，所以逐项如实记 NOT_RUN。12 个 Editor A15 身份各有一次 run、一次 PASS，Editor 包终态 PASS；不以此替代第三阶段既有 Editor 回归。

supervisor 读到原始包级 FAIL 后按停止策略向自己启动的进程组发送 SIGTERM，第一阶段进程等待结果为 **-15**（SIGTERM），不是自然退出 1；该区别保留在 `01-full-twenty-two.receipt.json`。父级无超时、两条输出读取线程已 join，reader_errors 为空；子孙等待记录 remaining 为空。supervisor 最终 exit 1，launcher 已完整等待并关闭双流。编译诊断在 JSONL/stdout 中，第一阶段 stderr 原件为 0 字节。没有杀外部进程，没有重试。

22 个 A15 身份逐项结果以本代原始 JSONL 重解析为准：

| package::test | 本代结果 | run / terminal |
|---|---|---:|
| `levnote.local/native/ui/editor::TestA15TabfixIdleForwardAndBackward` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixSelectionDoesNotIndent` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixDefaultEditorStillIndents` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixModifiedTabDoesNotNavigate` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixMarkedInputRetainsOwner` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixMarklessRefusalRetainsOwner` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixForeignGroupRetainsOwner` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixPendingMultiRetainsOwner` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixNativeClientReplacementRejectsOldTab` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixNavigationGuardRejectsWithoutReplay` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixReadOnlyAndNoSuccessor` | PASS | 1 / 1 |
| `levnote.local/native/ui/editor::TestA15TabfixRepeatAndKeyUpDoNotEdit` | PASS | 1 / 1 |
| `levnote.local/native/app::TestA15TabfixPaletteToGenerateAndBack` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixReadyButtonsAndListSequence` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixKeyboardConfirmExactlyOnce` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixKeyboardCancelWithoutSourceEdits` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixEscapeOwnershipUnchanged` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixForeignInputsBlockTraversal` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixStalePresentationCannotNavigate` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixPendingPreviewAndDisabledStops` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixFocusVisibilityLightDark760` | NOT_RUN | 0 / 0 |
| `levnote.local/native/app::TestA15TabfixNameBudgetAndPreviewSealUnchanged` | NOT_RUN | 0 / 0 |

两组回归与禁跑核对：

| 阶段 | 冻结根 / 全深度身份 | 本代终态登记 |
|---|---:|---|
| 01 完整 A15 | 22 / 22 | 12 PASS，10 NOT_RUN；app 包级 FAIL，整体未通过 |
| 02 app 相关回归、T02、主题/颜色 | 55 / 168 | 未启动，168 NOT_RUN |
| 03 既有 Editor 回归 | 166 / 525 | 未启动，525 NOT_RUN |

T02 两项 `TestCommandPaletteStaleActionAndModalLifecycle`、`TestCommandPaletteKeyboardFilterExecuteAndEscape` 及颜色两项 `TestWorkbenchThemeReadableColors`、`TestSyntaxPalettesMeetContrastAndFollowTheme` 均未运行。唯一预先允许 SKIP 的 `TestRenderAcceptance` 本代为 NOT_RUN，没有新 SKIP。app 全包保持 **DEFERRED**。

S374 九身份在启动全局检查中与三阶段根/全深度清单交集均为空，第一阶段启动前再次按实际 argv/计划集合核对为空；原始第一阶段 JSONL 的 run、terminal 集合与九禁跑身份交集均为空。第二、第三阶段未到达启动前检查，也没有实际 JSONL，其空交集仅表示未执行，不写成阶段通过。没有运行 S374 三个 app 身份、六个 GraphView 身份、app 全包、vet 或 build 独立命令。

持锁、守卫与扫描的实测边界如下：

| 项目 | 本代实测 |
|---|---|
| supervisor 自有 fd 独占锁 | 非阻塞成功一次，fd 5 全程保留；未释放重抢 |
| 独立试抢 | 23 次，子进程不继承锁 fd、独立打开同路径，同 PID namespace、同设备/inode；23 次 errno 11（EAGAIN/EWOULDBLOCK），均未取得锁，逐次 exit 0 且等待完成 |
| 初始全量复核 | 1 次，1540/137 零漂移；发生于取得锁前，明确不冒充持锁守卫 |
| 持锁显式全量守卫 | startup、阶段 01 前、最终子进程等待后、监视器等待后共 4 次，全部 1540/137 零漂移 |
| 运行期全量守卫 | 19 次，全部 1540 文件、137 目录零漂移；按 1 秒目标调度，实际开始间隔 0.478540–2.321404 秒，单次耗时 0.311512–2.211322 秒；**严格每秒频率未证明** |
| 阶段间守卫 | 未到达第二阶段；不宣称阶段间守卫已实测通过 |
| /proc 辅助监视 | 独立监视进程记录 76 次，目标 250ms，实际开始间隔 0.195962–0.304823 秒；另有 startup/final/post-monitor 3 份显式扫描 |
| /proc 可见性 | 76 次运行期扫描均存在部分不可读身份，每次 12–18 项；字段 PermissionError 等原文逐项记为 not_visible，不能据此声称全系统无 Go |
| 可见相关进程 | 运行期 wrapper 2、Go 68、compiler/tool 38、test 11 次观察，均属于本 supervisor 树；可见外部相关身份数 0；这是观察次数，不是唯一进程数量 |
| 连续互斥的证明范围 | 同一 flock 纪律下的合规项目 Go 执行互斥；不扩张为对违规进程的全系统排除 |
| 子进程与监视器等待 | 第一阶段 wait 完成、双流线程 join；子孙 remaining=[]；proc monitor exit 0 且 join，input monitor join；launcher 完整等待 supervisor exit 1 |
| 证据封存 | 08:17:04.105494 UTC 仍持同一锁时形成 `evidence-seal.json`，列入 29 个原件，事后独立重算 29/29 匹配 |

上述频率超限是本代证据的实际限制，原始时戳保留；不得把“目标调度频率”写成“严格逐秒或每 250ms 已证明”。本代已经因真实构建失败终止，不通过修改监视器后同代重跑来消除这项缺口。独立事后全量回读另记于 `post-stop-independent-readback.json`，仍为 1540/137 零漂移；它在锁释放后执行，不能补作运行期证据。

主要证据索引：

- `s407-supervisor.py`、`launcher-command.json`：实际单次执行器及其 SHA-256/启动 argv。
- `01-full-twenty-two.command.json`、`.launch.json`、`.stdout.raw`、`.stderr.raw`、`.jsonl`、`.receipt.json`、`.results.json`：完整命令、原始双流、原始事件、真实退出及逐身份结果。stdout 与 JSONL 逐字节相同。
- `02-app-related-t02-color.not-run.json`、`03-editor-existing.not-run.json`、`execution-result.json`：后续阶段未启动及逐项 NOT_RUN；未伪造其命令启动、stdout/stderr 或 JSONL。
- `lock-acquired.json`、`lock-probes.jsonl`：自有 fd 持锁、同 inode 与独立子进程试抢收据。
- `initial-full-recheck.json`、`startup-full-guard.json`、`startup-pin-and-exclusion-check.json`、`01-full-twenty-two.inputs-before.json`、`input-monitor.jsonl`、`final-full-guard.json`、`post-monitor-final-guard.json`：冻结、pin、选择器与全量守卫。
- `proc-baseline.json`、`proc-monitor.jsonl`、`proc-final.json`、`post-monitor-final-proc.json`：可读身份及不可见字段的辅助记录。
- `descendant-waits.json`、`monitor-waits.json`、`launcher-exit-wait.json`：完整等待证据。
- `evidence-seal.json`：同锁封存清单；当时尚未关闭的 supervisor stdout/stderr 被明确排除，不冒充已封存双流。
- `post-stop-evidence-audit.json`、`post-stop-independent-readback.json`：停止后的独立 JSONL 重解析、频率测量、封存复核及输入回读；后续 `post-stop-artifact-inventory.json` 另外登记全部最终运行文件与本报告，明确不是持锁封存。

没有修改产品、测试断言、选择器、冻结清单、S406/S401 准备材料或 S403 旧停止原件；没有携入旧 PASS、没有继续开发、没有执行 Git。本报告只提交本代真实停止结果；待 X134 对原始结果独审，再由 Root 决定后续安排与片级接受。本席位停手。
