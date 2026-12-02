# Freeze-04 → Freeze-05 全部差异

基线：`33b1e7574d2c687cbdf44a80cc29bb2839d4277578ee8a93a9ef91c1005c3f29`；当前冻结：待交付 pin。完整行见 `generation-delta.json`。

| 路径 | 类型 | Freeze-04 bytes / SHA-256 | Freeze-05 bytes / SHA-256 | 统计元数据差异 | 来源 |
|---|---|---|---|---|---|
| `native/app/source_language_rename_tab_a15_test.go` | MODIFIED | 25,304 / `7811d1f91b12e1176c6768d4b4563611b285b66e6805b67a51d783d16711cb7d` | 25,529 / `0587e46750f9e3698133c1d886c0c1b3698315fdb56b3a47f06388777514aa4a` | changed fields: bytes, sha256, mtime_ns, ctime_ns | S422 单一测试文件后像；X134 源码复审 PASS 按本次 caller 提供的事实登记。 |

目录成员集合变化：**0**（137 组完全一致）。新增 / 删除文件：**0 / 0**。其余 **1,540** 文件的完整字节、SHA-256 与 stat 字段逐项一致。

依赖期待值的精确刷新：仅 `caller-pins-check.json` 与 `four-stopped-check.json` 中 `native/app/source_language_rename_tab_a15_test.go` 各一项从前像改为本代后像；`inputs-28-check.json` 与 `s374-after-check.json` 没有该目标，所有其他行的 pins 与 stat 均未刷新。`unrelated_pin_refreshes = 0`。

