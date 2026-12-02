**X148g（星驰）结论：PASS。X148f-F1 关闭，test 阶段重跑有条件放行。** S435b 继续 void，本次不产生产品成绩，也不分配执行槽。

1. **锁协议及最小差异：PASS。**  
   [S437 源码](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-runner-fix/s437-supervisor-source.py:240)在同一 `active_groups_lock` 内完成扫描、违规明细追加和事件发布；输入回读之后，Popen 紧前在该锁内复检，并将启动、计数和身份登记保持在锁内。输入校验器与审计器也有锁内启动门；违规后跳过槽释放竞争验证，明确记录 `independent_release_verified=false`。

   独立重算的 diff 与交付补丁逐字节一致：**新增39行、删除12行**，结构化差异的51条增删记录逐行吻合。改动限于守卫、辅助启动门及新目录入口。七个命名空间／归属／信号函数 AST 与 S436 完全相同；独立复验缺失映射、矛盾组号、错误 namespace、错误 API PGID、leader starttime 变化，均拒绝且未调用信号桩。X148e 已通过口径未回退。

2. **attempt-04 真实性：PASS。**  
   [控制程序](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-control-evidence/s437-control.py:161)直接调用导入的原 `main()`，没有重写调度循环。计数从原运行器 stdout、stop-receipt 和逐命令 Popen 观察记录交叉取得，未用常量赋值代替结果。

   | 窗口实验 | 修复前 | 修复后 |
   |---|---:|---:|
   | 原调度 AST | 1次 | 0次 |
   | 完整原 `main()` | 1次 | 0次 |
   | 回读期间真实外部进程触发 `/proc` 违规 | — | 0次，28条全 NOT_RUN |

   原始轨迹确认：真实外部进程启动 → 锁内发布违规 → 输入回读返回 → 启动门拒绝；发布后 Popen 与 `subprocess.run` 观察调用均为零。我另以独立内存夹具执行原调度 AST 和原监控函数，再次得到 **1→0**。

   证据边界明确：前两项包含内存 I/O／Popen 桩；真实进程项使用真实 Python 惰性替身及 `/proc`，输入校验仍为控制夹具。它们验证原调度路径，不构成 Go 产品测试。

   三项回归原件通过：

   - **正控：PASS。** 11次扫描无归属失败，观察到 exec 转换及存活后代；登记锁等待最长209,575,765 ns；wait=0、组清理为空、未发信号。
   - **外部拒绝：PASS。** 同可执行文件、同脚本、同名 `go` 的外部组被真实扫描以 ownership 拒绝。
   - **不误杀：PASS。** 只向自有 API PGID **21** 发 SIGTERM，自有 wait=-15；外部 API PGID **23** 在信号后仍存活并自然退出0。test-02至test-28均无启动调用。

   [收据索引](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261130-01/s436-control-evidence/attempt-04/receipt-index.json)的 **167件** bytes/SHA-256 全部复算一致，文件集合无漏项或多项。旧计数订正属实：source-review **12项**、independent-review **22项**。

3. **保护面：PASS。**  
   独立回读确认：

   - **713件既有证据**的 bytes/SHA-256、mtime、ctime、inode、mode均无差异；包含 revision原件606件、旧运行45件。
   - 前三代正／负控仍为 **FAIL/FAIL、PASS/FAIL、PASS/PASS**；第三代历史PASS继续受X148f证明范围限制。
   - **17,105项冻结文件、267,809,094字节、1,838个目录、34件原证据**均匹配，六个产品根及冻结目录成员无差异。
   - 旧S436交付24件、新交付183件、终端pins184件，以及冻结delivery／contract／tool pins共20项全部匹配；项目S437报告与goals全文副本逐字节相同。
   - `runs/`仍仅有历史`test-01`；预备`test-s437-01`未创建，旧运行原件未动。

4. **X148f最小修正清单销账及重跑条件：PASS。**  
   “同锁发布与紧前复检”“新代真实调度控制及保留旧证据”“准备全新运行入口”三项均已完成，无剩余修复阻断。

   允许控制方具名分配唯一槽后，使用全新运行目录，执行前重新回读冻结输入和pins，从命令 **test-01** 起完整执行28条计划并沿用原停跑规则。**不得续用旧目录、不得跳过前序命令；vet/build仍须分阶段放行。**

本次核验源码为48,265 bytes，SHA-256：`a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541`。全程未修改文件、未运行Go、未启动或向控制进程发送信号。

**报告未落盘：**goals任务目录及项目`tasks/`均实测`ST_RDONLY=true、W_OK=false`，无法创建`x148g-result.md`。以上为完整可归档报告。