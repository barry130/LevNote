# S358 · valwork8 重建与核验工具

## 交付

- 工具：[rebuild_valwork8.py](../.localtools/bodhi-continuation/a7-candidate/x61-launch-tools-20261128/rebuild_valwork8.py)
- 冻结输入：`freeze/source-to-valwork8-map.json`（17,494 个文件）及配套 `freeze/union-directory-manifest.json`（目录 mode/mtime）。目录清单是恢复目录元数据所需的独立冻结输入。
- 使用：`python3 rebuild_valwork8.py rebuild CASE/valwork8-target`；完成后用 `python3 rebuild_valwork8.py verify CASE/valwork8-target`。
- `verify` 在目标根旁生成 `<name>.target-manifest.json` 与 `<name>.source-manifest.json`。target manifest 为每个映射文件、冻结目录及目标根记录 mode、mtime、dev、ino；source manifest 独立记录映射文件测值和 source `st_dev`。cache 不属于固定图，不进这两份 manifest。默认输出不写入被核验的目标树。

重建只接受不存在或空的目标根。文件使用排他创建；碰撞即失败，不覆盖。按图复制文件 bytes、目标 mode 与 `mtime_ns`；目录先以 0755 创建以保证遍历，再按目录清单回填 mode/mtime。目标根设为 0777 供 namespace 控制方遍历。`.localtools/linux-cache` 使用 `cp -a` 复制，随后清空目标 `tmp/`；cache 本身不纳入 17,494 个固定文件的哈希清单，核验会确认 cache 存在且 `tmp/` 为空。

核验对 source 与 target 分别实际读取并比较各自冻结的 bytes、mode、mtime_ns、SHA-256；source `st_dev` 仅记录，不作为预期值。目标侧另测每个文件/目录的 `st_dev`、`st_ino`。缺失、额外文件/目录、非普通文件、cache tmp 残留或固定字段不符都会逐项报告并返回非零状态。

## 自检

在本沙箱实际运行：

```text
python3 .localtools/bodhi-continuation/a7-candidate/x61-launch-tools-20261128/rebuild_valwork8.py --self-test
SELF-TEST: PASS files=7 directories=4 cache_tmp_removed=1
SELF-TEST: byte_tamper=DETECTED mode_tamper=DETECTED nonempty_root=REJECTED cache_kept=PASS cache_tmp_empty=PASS
SELF-TEST: fake-fixture rebuild+verify=0.007929s manifest_entries=12
```

假图包含 7 个无 symlink 文件、4 个目录和独立 cache fixture；正向核验全过。分别篡改文件内容与目标 mode，两次都由 `verify` 检出；非空目标根被拒绝。cache 的普通内容保留，`tmp/` 内容清空。每次自检数据都在 `/tmp` 临时目录中。

## 全量耗时估算

在同一沙箱对冻结图按排序位置均匀抽取 1,024 个文件（17,494 的 5.85%），并测了其 654 个关联目录；样本为 43,714,859 字节，冻结文件总量为 354,809,888 字节。实际一次重建加 source/target 双侧核验、目录核验和 manifest 写入用时 **1.326 秒**，抽样 4,096 个 source 固定字段全部匹配，目标文件 1,024/1,024 测得、目录 654/654 测得，零差异。按文件条目数线性外推为 **22.7 秒**；按样本字节量（含约 3.4 MB cache 传输量）外推为 **10.1 秒**。据此预计同等存储与负载下全量约 **10–23 秒**，启动日可留 **30–60 秒**。

这是单次小样本估算，不是全量实测。文件尺寸分布、目录元数据操作、manifest 写入、目标介质吞吐、冷/热缓存、namespace 调度和 cache 内部文件数量都会改变耗时；字节外推与条目外推结果差异较大，应以启动日实测为准。抽样使用约 3.4 MB 的 root-owned cache fixture，实际冻结 cache 的完整 `cp -a` 未在本次耗时样本执行。

## 沙箱限制

本沙箱的 root 缺少 `CAP_CHOWN`。尝试将项目完整 `.localtools/linux-cache` 直接 `cp -a` 到 `/tmp` 时，GNU `cp` 因无法保留源中 `0:65534` 的 owner/group 而退出 1；工具按要求将此视为重建失败，不静默忽略。小型 root-owned cache 的 `cp -a` 正向自检通过。启动日需在具备历史已验证条件的 namespace root 下运行，确保 `cp -a` 可保留 cache ownership；本次没有对真实 17,494 项目标运行 rebuild/verify。
