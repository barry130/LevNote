# S447 · A9 vet/build 执行绑定设计准备结果

设计者：星驰 / S447。日期：2026-11-30。**DESIGN_ONLY / NOT_AUTHORIZATION：本件不构成 test、vet 或 build 放行。**

材料目录：[s447-vetbuild-binding-20261130](s447-vetbuild-binding-20261130/)。只读基线为 `.localtools/bodhi-continuation/a9-smallchain-20261130-05/` 的 Freeze-05 launcher、binding contract、两份执行计划及相关冻结输入。没有改动任何既有文件。

| 交付物 | 内容 |
|---|---|
| [binding-design.md](s447-vetbuild-binding-20261130/binding-design.md) | vet/build 各自入口、报告钉存门、前序结果门、具名授权门、运行目录、守卫复用边界、逐包覆盖、阶段终态、产物口径及换代迁移。 |
| [review-checklists.md](s447-vetbuild-binding-20261130/review-checklists.md) | X148 可直接采用的共同预检、vet 专项、build 专项、各阶段结果复审与开工前置条件；均未勾选、未宣告 PASS。 |
| [command-package-map.json](s447-vetbuild-binding-20261130/command-package-map.json) | 从冻结计划提取的 6 条 vet + 6 条 build 精确 argv/顺序/预算，以及六组 1/5/10/6/5/1、共 28 个 inventory 包的映射；明确 design_only、executable=false、authorization=false。 |
| [source-reference-pins.json](s447-vetbuild-binding-20261130/source-reference-pins.json) | 24 件只读来源的 bytes/SHA-256/物理元数据与稳定回读核对；不是全量冻结完整性复审。 |

关键设计结论：

1. **独立绑定。** 两阶段各需阶段固定 launcher/supervisor、独立复审号与报告 pins、独立具名授权。原 S437 main 写死 28 条 test 与 JSONL 身份审计，不能仅替换全局变量；test launcher 不能代跑。可审查复用锁、命名空间/进程组身份、连续全守卫、环境、预算、清理及封存机制，新增控制必须另受守卫。
2. **运行路径。** Freeze-05 的预留值是 `runs/vet-s445-01`、`runs/build-s445-01`，不是 S447。新入口只能允许经复审 PASS 的前序运行目录；自身必须未消费，任何失败或不完整清理阻止后续阶段及同代重试。
3. **vet 逐包口径。** 在冻结 28 包及适用 ptest/pxtest 源码范围上，逐包关联 exact 根命令成功、守卫、wait/exit 与工具链语义，标记为推导覆盖，不能伪造逐包实测事件或 test JSONL。若复审要求实际观察每包 action，现有六条命令不足，须另审观测/命令方案。vet 分析 A8 测试源码的范围仍须 X148/Bodhi 明确放行，不构成九个 A8 测试的执行或接受。
4. **build 产物口径。** 原六条命令无 -o：app 为非 main，cmd 组为五个 main，其余为非 main 组。按钉存 Go 1.27.3 语义是编译检查，预期持久交付产物为 0；核验编译覆盖、冻结目录零漂移及产物账本，不要求虚构 EXE/.a。native 根默认输出位置须补充守卫，不把 cache 当本次交付物。
5. **开工条件。** vet 要求 test 的独立结果 PASS；build 还要求 vet 的独立结果 PASS。各自绑定实现独立预检通过、真实报告归档钉存、另行具名执行授权、当前守卫与席位前置条件全部满足才能开始。机械 `PASS_MECHANICAL_REVIEW_PENDING` 不是阶段 PASS。
6. **换代。** 唯一描述派生基础域/代号/运行名；每阶段唯一 review_id 派生小写报告文件名，统一生成读取路径、比较条件、contract、计划视图、pins 与说明。吸取 Freeze-04 正文编号更新而小写文件名仍指旧号的教训；当前控制旧号零容忍，历史来源逐项分类。旧域不修补；新代一次定稿、同像双回读、重建 pins、重新独立复审及授权，前序结果跨代必须显式桥接复审或重跑。

校核仅用 Python 标准库只读解析 JSON、SHA/元数据回读与新增文档/JSON 的 create-only 写入：两份冻结计划逐字节相同；12 条命令的 argv、ID、顺序和每条 900 秒预算与原计划逐项一致；每阶段 7200 秒；28 包无重复或遗漏。完整 Linux-active 源码/约束与测试变体展开是后续执行绑定复审前置项，本件未冒充已完成该复审。

没有运行任何 Go 命令（含 version/list/gofmt/test/vet/build），没有 source env.sh，没有执行 wrapper、launcher、supervisor、守卫或审计器，没有启动 Go 槽/监视器，没有创建运行目录、PASS 报告或授权。本件未判定实际 test/vet/build 结果。

**报告存储回退：** goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 实测 `ST_RDONLY=true、W_OK=false`，且在允许写域外；因此本报告保存至项目 **`tasks/s447-result.md`**。项目 tasks 实测可写，所有新增材料限于本报告和上述 S447 任务目录。
