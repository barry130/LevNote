# S437 · A9 运行器守卫第二轮修复交付

时间：2026-11-30T07:51:30.964388+00:00。承接 S436/S436b 与 X148f-F1；**作者控制检查通过，维持 TEST_HOLD，等待预先具名 X148 的 X148g 复审。** 本报告不是正式修复复审，也不是 test/vet/build 放行。S435b 继续 void，无产品成绩。

先通读了 goals 目录 `x148f-result.md` 的最小修正清单、`s437-brief.txt`、HANDOFF 及项目中的 S436 报告。goals 实测 **ST_RDONLY=true、W_OK=false**，报告依任务要求存为项目 `tasks/s437-result.md`；没有尝试绕过只读挂载。

## 交付位置与源码差异

- 新修复副本：`.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/s437-supervisor-source.py`，48265 bytes，SHA-256 `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`。
- 保留 S436 原件：`.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/supervisor-source.py`，46553 bytes，SHA-256 `3be3fa3f2803cf5b102f471e24794049308d61e093c7a908817974247de44734`。
- 精确补丁及每一新增/删除行的说明：`s436-runner-fix/s437-source.patch`、`s437-source-diff.md`、`s437-source-delta.json`。新增 39 行、删除 12 行。
- `proc_monitor` 在原扫描锁内先追加违规明细、再发布事件。主循环输入回读完成后，在原 Popen/登记锁内紧前再次检查；发现违规则抛 StopRun，Popen 与计数都不发生。锁将“发现/发布”和“最终检查/启动/登记”排成同一顺序。
- 输入校验器、离线审计器也加同一许可门。违规后的独立槽位竞争验证子进程不启动，收据明确 `independent_release_verified=false`，只记录本进程释放锁的结果；不把未执行的独立证明说成通过。
- 七个命名空间身份/扫描/信号相关函数 AST 原样保持，17 项 fail-closed 回归检查通过。作者源码回读另有 17 项，详见 `s437-source-review.json`，不冒充 X148g。

## attempt-04 收据与窗口对照

完整收据目录：`s436-control-evidence/attempt-04/`。`receipt-index.json` 逐件列出 **167 件**原始文件的 bytes/SHA-256；索引本身由本轮交付清单及 pins 覆盖。控制程序独立保存为 `s436-control-evidence/s437-control.py`，没有覆盖前三代控制源码或收据。

| 口径 | 修复前 | 修复后 | 原件 |
|---|---:|---:|---|
| X148f 同形内存复现：原调度循环前缀及完整启动锁 AST，文件/进程 I/O 全为内存桩 | launch_count=1 | launch_count=0 | window-before-memory.json / window-after-memory.json（含执行 AST、源码行号、逐事件轨迹） |
| 完整导入运行器原 `main()`，输入回读期间由真实 `proc_monitor` 发布桩违规；Popen 为内存观察桩 | commands_launched=1，观察调用=1 | commands_launched=0，观察调用=0 | window-before-main/ 与 window-after-main/ 原始 stdout、stop-receipt、command-status、trace |
| 完整原 `main()`，输入回读期间启动真实外部惰性进程，真实 /proc 扫描发布违规 | 历史反例已由上两项复现 | commands_launched=0，观察调用=0 | window-after-real-process.json 及同名子目录/trace |

三个修复后窗口证明均读取实际执行计数，不以常量赋值伪造“不续跑”。每份收据列出 28 条计划命令各自的观察 Popen 次数；修复后的窗口全部为 0，运行器原始 `command-status.json` 的 28 条均 NOT_RUN。完整 main 的修复前样本在 Popen 计数完成后的映射边界以明确的内存哨兵结束，避免将桩 PID 冒充真实 OS 子进程；该结束条件不充当“不续跑”通过依据。

**正控 PASS。** 调用完整原 main 调度第一个命令，观察到实际 Python 惰性替身的 exec 转换和同组后代；真实扫描等待登记锁最长 **209,575,765 ns**，随后看到已登记 owner。11 次扫描均无归属故障；未发任何信号，自有 wait=0，原 command-result 记录 cleanup_group_empty=true。第二命令回读处的明确控制哨兵结束本项；它只限制控制工作量，不是负控的不续跑证明。详见 `positive-control.json` 及原始 process-scans/command-result。

**负控 PASS。** 完整原 main 已启动并登记自有 API PID/PGID **21/21**（procfs **5589/5589**）后，控制侧启动同可执行文件、同脚本、同名 go 的外部 API PID/PGID **23/23**（procfs **5591/5591**）。真实扫描以 ownership 拒绝外部；runner 实际仅对自有 API PGID 21 发 SIGTERM，自有 wait=-15，外部在信号后仍存活并自然退出 0。第二至第二十八命令观察调用均为 0；原 main 随后走到审计启动门而被 StopRun 拒绝；从首次违规发布开始，**Popen 与 subprocess.run 后续观察调用总计均为 0**。详见 `negative-control.json`、`.trace.jsonl` 与同名子目录原件。原负控 command-result 按继承逻辑把被预期 SIGTERM 的替身记为 FAIL（exit=-15），该真实退出保留；负控 PASS 是正确拒绝/定向清理/不续跑的控制结果，不是产品 PASS。

其余收据：`fail-closed-selfcheck.json`（17 项，信号均为内存桩）、`auxiliary-launch-gate-check.json`（调用真实 run_guard 函数后观察 Popen=0）、`run-entry-check.json`、`window-comparison.json`、`control-program.json`、`environment.json`。作者逐件回读见 `s436-runner-fix/s437-control-evidence-readback.json`，其角色明确不是独立 X148g 复审。

## 新运行入口与计数订正

新源码不再有旧 runs/test-01 默认值，`--run-dir` 必填，只接受证据域 runs/ 下不存在的直接子目录，拒绝 test-01、旧目录及越界路径。入口控制共 5 项通过。预备路径 **`/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01`** 尚未创建；当前 runs/ 仍只有历史 test-01。待 X148g 修复复审通过、控制方重新具名安排唯一槽，并重新回读冻结输入与 pins 后，才可使用该入口从 test-01 开始完整 28 条 test 计划；vet/build 仍须分阶段授权。保留的 S435b 收据 schema/run_id 标签只是最小变更所留历史格式，attempt-04 中的原 main 输出都是控制夹具，不是正式新产品运行记录。

预备命令（本轮未执行）：

```bash
python3 -B .localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/s437-supervisor-source.py --run-dir .localtools/bodhi-continuation/a9-smallchain-20261130-01/runs/test-s437-01
```

明确订正 S436 报告笔误：旧 `source-review.json` 实际 **12 项**；旧 `attempt-03/independent-review.json` 才是 **22 项**。本轮从原文件 checks 数组直接计数；保留旧报告和原收据，不覆盖历史文字。前三代正/负控依次仍为 **FAIL/FAIL、PASS/FAIL、PASS/PASS**，第三代历史 PASS 的证明范围继续受 X148f 裁定约束；本轮没有回改成通过。

## 保护面与封存

读前/读后冻结校验均通过：**17,105 文件、267,809,094 字节、1,838 目录、34 件原证据**无差异。另对本轮开始前证据域 **713 个文件**逐件核对 bytes/SHA-256、mtime/ctime/inode/mode，无差异；包含 revision 原件 606 件、旧运行 45 件和前三代控制原件。旧 S436 交付清单 24 件再次逐一匹配，冻结 delivery/contract/tool pins 共 20 项全部匹配。末次真实 /proc 扫描无未归属 Go 相关进程或残留控制活进程。

全体新增文件（含本报告）由 `s436-runner-fix/s437-delivery-manifest.json` 逐件记录 bytes/SHA-256；终端 `s437-delivery-pins.json` 再覆盖清单及全部新增件，明确排除自身以避免循环哈希，其自身 bytes/SHA-256 由最终回读和交付消息记录。只新增指定两个证据目录内的新一代文件及本报告；产品树、冻结输入、s434-revision-01、runs/test-01、前三代控制和 S436 报告均未修改。

**未运行产品 Go 测试，未执行 Go、vet、build；未取得正式 test 槽、未重跑产品阶段。** 实际子进程只有 Python 惰性替身及控制域私有锁的 Python -c 证明助手。完整 main 收据内出现的冻结 go argv 是被观察器截获的请求文本，实际执行 argv 在对应 trace 中另行记录。正式评审仍唯一指向 **X148 / X148g**。
