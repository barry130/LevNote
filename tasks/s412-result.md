**S412（星驰）｜`S409-A15-Tab-Freeze-03` 第一阶段发生真实 FAIL，已停止并保全：22 个 A15 身份逐项汇总为 13 PASS / 1 FAIL / 0 SKIP / 8 NOT_RUN（下表逐名列出）；app 相关回归/T02/颜色 55 根 / 168 全深度全部 NOT_RUN，Editor 回归 166 根 / 525 全深度全部 NOT_RUN。supervisor 自身 fd 5 连续持锁，56 次独立试抢全部因 EAGAIN/EWOULDBLOCK 被拒；52 轮运行期全量守卫与全部边界守卫均为 1,540 文件 / 137 目录零漂移。全量守卫实测最长轮次 2.823101485 秒、最长启动间隔 2.894185384 秒；辅助 /proc 最长启动间隔 0.278055088 秒。仍缺失败独审与后续处置、满足冻结合同的完整同代三阶段实跑、X134 原始结果独审及 Root 片级接受；`A15-K12-TAB-001` 保持 OPEN，app 全包 DEFERRED。**

已读 HANDOFF、S409 报告及冻结 JSON/Markdown 计划、X134e 本轮前置核定、X141 批次①复审、S407 停止报告、R41/R39/R37。X134e 明确判定 PREFLIGHT_PASS 并将 S412 绑定为唯一执行席位；[核定副本](s409-evidence/run-01/x134e-preflight.read-only-copy.md)和[指派副本](s409-evidence/run-01/s412-assignment.read-only-copy.txt)保存在本代运行目录。S409 编制快照中的 PENDING 原文未改；本次授权以其后的核定和指派为准。未拼入 S407 的 12 PASS 或任何旧成绩。

首次全量复核于 **2026-11-29 08:56:00.136721–08:56:02.927913 UTC** 执行，检查 1,540 个文件 / 137 个目录、119,092,942 B，逐文件大小、SHA-256、inode、mode、mtime_ns、ctime_ns 及目录成员精确集合全部匹配，无不可读项。见[开工全量原件](s409-evidence/run-01/initial-full-recheck.json)。其中 S408 `native/formats/markdown/image.go` 为 31,147 B / `0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c`。清单 SHA-256 为 `ba2df77f80822496b3e16bf7747e7b273268d772f1cd761e6c66e98c4f7ccf77`，计划为 `d6066a6105eac2f61c74482e3c8e19c4fbfceba66dd126256ec1c1fc0e21045e`。

仅启动一次 `/usr/bin/python3 -u tasks/s409-evidence/run-01/s412-supervisor.py`；由它直接调用冻结 argv 的唯一 Go 入口 `bash .localtools/native-go.sh`。三阶段对象与 Freeze-02 深相等，包、参数顺序和完整锚定选择器未变。第 01 阶段完整 argv 见[命令原件](s409-evidence/run-01/01-full-twenty-two.command.json)，第 02/03 阶段未启动，未替换为窄跑。执行器脚本、静态合同、原始双流、JSONL、等待/锁/守卫/扫描收据均在 [run-01](s409-evidence/run-01/)；S406/run-01 原件保持不变。

| 顺序 | 包 | A15 身份 | 本代终态 | run / terminal |
|---:|---|---|---|---:|
| 01 | ui/editor | `TestA15TabfixIdleForwardAndBackward` | PASS | 1 / 1 |
| 02 | ui/editor | `TestA15TabfixSelectionDoesNotIndent` | PASS | 1 / 1 |
| 03 | ui/editor | `TestA15TabfixDefaultEditorStillIndents` | PASS | 1 / 1 |
| 04 | ui/editor | `TestA15TabfixModifiedTabDoesNotNavigate` | PASS | 1 / 1 |
| 05 | ui/editor | `TestA15TabfixMarkedInputRetainsOwner` | PASS | 1 / 1 |
| 06 | ui/editor | `TestA15TabfixMarklessRefusalRetainsOwner` | PASS | 1 / 1 |
| 07 | ui/editor | `TestA15TabfixForeignGroupRetainsOwner` | PASS | 1 / 1 |
| 08 | ui/editor | `TestA15TabfixPendingMultiRetainsOwner` | PASS | 1 / 1 |
| 09 | ui/editor | `TestA15TabfixNativeClientReplacementRejectsOldTab` | PASS | 1 / 1 |
| 10 | ui/editor | `TestA15TabfixNavigationGuardRejectsWithoutReplay` | PASS | 1 / 1 |
| 11 | ui/editor | `TestA15TabfixReadOnlyAndNoSuccessor` | PASS | 1 / 1 |
| 12 | ui/editor | `TestA15TabfixRepeatAndKeyUpDoNotEdit` | PASS | 1 / 1 |
| 13 | app | `TestA15TabfixPaletteToGenerateAndBack` | PASS | 1 / 1 |
| 14 | app | `TestA15TabfixReadyButtonsAndListSequence` | FAIL | 1 / 1 |
| 15 | app | `TestA15TabfixKeyboardConfirmExactlyOnce` | NOT_RUN | 0 / 0 |
| 16 | app | `TestA15TabfixKeyboardCancelWithoutSourceEdits` | NOT_RUN | 0 / 0 |
| 17 | app | `TestA15TabfixEscapeOwnershipUnchanged` | NOT_RUN | 0 / 0 |
| 18 | app | `TestA15TabfixForeignInputsBlockTraversal` | NOT_RUN | 0 / 0 |
| 19 | app | `TestA15TabfixStalePresentationCannotNavigate` | NOT_RUN | 0 / 0 |
| 20 | app | `TestA15TabfixPendingPreviewAndDisabledStops` | NOT_RUN | 0 / 0 |
| 21 | app | `TestA15TabfixFocusVisibilityLightDark760` | NOT_RUN | 0 / 0 |
| 22 | app | `TestA15TabfixNameBudgetAndPreviewSealUnchanged` | NOT_RUN | 0 / 0 |

实际执行的 14 个身份各恰有一次 run 和一次 terminal，无重复、无额外身份、无有 run 而缺 terminal 的身份。8 个后续身份没有 run/terminal，登记 NOT_RUN；尤其 `ForeignInputsBlockTraversal` 本代未运行，不能据 R41 静态核定预签 PASS。[逐项结果原件](s409-evidence/run-01/01-full-twenty-two.results.json)、[停止总账](s409-evidence/run-01/execution-result.json)及[停止后身份重解析](s409-evidence/run-01/post-stop-identity-accounting-correction.json)均可回读。最后一件为 create-only 自查更正：首份自查的 `duplicate_terminals` 字段混列了零终态项，现分列 NOT_RUN 与重复；原件保留，逐项成绩没有变化。这些均是 S412 自查，不替代 X134 独审。

失败身份为 `levnote.local/native/app::TestA15TabfixReadyButtonsAndListSequence`。[原始 JSONL](s409-evidence/run-01/01-full-twenty-two.jsonl:167) 第 155–164 行记录正向经“折叠当前块 → 展开当前块 → 展开全部 → 重新分析折叠 → 文档编辑区”逐站通过；第 165 行是第一次逆向 Shift+Tab（mods=1），期望“重新分析折叠”。第 166–167 行节点存在、Focusable:true、Disabled:false，但 **Focused:false**，在 `source_language_rename_tab_a15_test.go:150` 报 `unexpected focus stop`；第 169 行为该测试 FAIL，第 172 行为 app 包级 FAIL。这里仅登记观测，不将原因裁为产品或 oracle 缺陷，也未作额外诊断运行。

supervisor 于 **08:59:00.506968 UTC** 收到首个 FAIL 后触发停止，仅向本席位所属进程组发送 SIGTERM，未杀外部进程。[阶段收据](s409-evidence/run-01/01-full-twenty-two.receipt.json)的真实退出为 **-15（SIGTERM）**，不是伪写成 Go exit 1；耗时 41.919610743 秒，父级 900 秒预算未超时，双流读取线程完整 join、无读取错误。原始 stdout 与 JSONL 逐字节相等，均 85,242 B；stderr 为 0 B。独立 launcher 完整 wait 到 supervisor **exit 1**，运行总耗时 49.792566411 秒。阶段后及最终子孙等待均 complete=true、remaining=[]；辅助进程 exit 0 且已 join，输入守卫线程已 join。

| 阶段 | 根 / 全深度预期 | 本代结果 | S374 九禁跑 run / terminal 交集 |
|---|---:|---|---|
| 01 完整 A15 | 22 / 22 | 13 PASS、1 FAIL、8 NOT_RUN | 空 / 空 |
| 02 app 相关/T02/颜色 | 55 / 168 | 全部 NOT_RUN | 空 / 空（未启动） |
| 03 Editor 既有回归 | 166 / 525 | 全部 NOT_RUN | 空 / 空（未启动） |

逐阶段计划根/全深度集合均事前核对九禁跑零交集，原始 JSONL 的实际 run/terminal 亦零交集。Editor 唯一预先允许的 `TestRenderAcceptance` 本代同样 NOT_RUN，没有记为 SKIP。两组回归的全部预期身份分别列在[app 未运行原件](s409-evidence/run-01/02-app-related-t02-color.not-run.json)和[Editor 未运行原件](s409-evidence/run-01/03-editor-existing.not-run.json)。app 全包没有运行。

supervisor 于 **08:58:13.986409 UTC** 自行打开 `/tmp/levnote-native-go.slot.lock`，在自己的 fd 5 成功调用 `flock(LOCK_EX|LOCK_NB)`，全程保留至边界检查、子孙/监视器等待和封存完成后才关闭。设备 **88** / inode **1078** 始终相同，fd 和路径均为普通文件、设备/inode 一致。56 份[独立试抢收据](s409-evidence/run-01/lock-probes.jsonl)全部完整 wait、同 PID namespace、独立打开同一路径、不继承该 fd，并以 errno 11（EAGAIN/EWOULDBLOCK）被拒。未使用 `/proc/locks` PID 匹配。无重叠主证只覆盖遵守共享 flock 纪律的项目 Go 运行。

启动时 5 个本代调用方 pin、R37 的 28 项输入、4 个停写文件、S374 的 8 个后像全部匹配；使用 S409 的 image.go 新期待，未更改历史 S401 pin。每轮全量守卫还核对 S409 的 21 件编制文件 pin 和 67 件只读消费原件 hash/stat。开工、持锁启动、第一阶段前/后、最终子孙 wait 后、监视器 join 后的末次全量守卫以及 52 轮运行期守卫全部零漂移，无不可读冻结项，末次计划/清单与消费原件亦匹配。

运行期全量守卫没有固定等待，串行背靠背执行，边界全量检查与运行期全量检查经同一互斥区串行，避免并发完整轮次；周期试抢包含在相应运行轮次内。逐轮 UTC/单调时钟起止、耗时、实际启动间隔和完成至下轮启动空档见[全量守卫 JSONL](s409-evidence/run-01/input-monitor.jsonl)。52 轮耗时 **0.409825266–2.823101485 秒**，启动间隔 **0.424610462–2.894185384 秒**，完成至下轮启动空档 **0.005249791–0.742580630 秒**（包含记账、调度及边界全量检查的串行占用）。没有丢轮或将目标频率当作实测；这些是顺序扫描，不是原子快照或瞬时漂移检出证明。

辅助 [/proc 记录](s409-evidence/run-01/proc-monitor.jsonl)共 **181 轮**，扫描耗时 **0.006777221–0.109623507 秒**，实际启动间隔 **0.222047822–0.278055088 秒**；180 个可比较启动间隔中 **85 个超过 250ms 目标**。启动、运行及末次扫描共记录 **3,432 次不可见字段/条目观测**（重复观测计次，不是独立 PID 数），按原始权限错误标 not_visible；可见外部 Go/wrapper/test/compiler 违规为 0。未据此声称全系统无 Go，也未把 250ms 写为严格达成。

持锁封存见 [evidence-seal.json](s409-evidence/run-01/evidence-seal.json)：锁仍持有时登记 35 个文件的大小/SHA-256，停止后逐件回读全部匹配。该封存明示排除当时仍打开的 launcher 双流；完成后的 launcher wait/双流、自查原件、更正、本报告由另一个 create-only `post-run-artifact-manifest.json` 统一登记，不回填旧封存。完整实测汇总见[停止后自查](s409-evidence/run-01/post-stop-self-audit.json)。

**本代已按真实失败即停要求结束，无重试、补跑、断言或产品修改，无 vet/build/gofmt、提交、推送或片级接受。** 待控制方交 X134 审查原始失败与全部证据，并另定失败处置；若需修改输入，必须另立冻结代后按授权执行。本代不能补拼余下身份或旧 PASS 以宣称完整通过。
