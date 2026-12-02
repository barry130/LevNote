# S414 · NC1 r4 编制停点报告

日期：2026-11-29。编制者：星驰（S414）。依据：R46 裁定二；预先具名复审者：X146（拟按 X140 原八组范围）。

**结论：`STOPPED_BEFORE_R4_CREATION / ADDITIONAL_BASELINE_REQUIRED`。** 未创建 r4 目录，未更改 r3 或任何包文件，未建立清单、票据或封存根。依照“发现还须改动其他实质基线即停”的编制边界，不能在本轮继续。

## 停点依据

r3 的 `seal-preparer.py` 在 `preflight()` 中读取包内 `contract/observed-baseline.json`，并要求当前 `{BUNDLE, tasks}` 的 `parent_rows` 与 `baseline['parents']` 完全相等（源码第 291–305 行）；后续 `verify_external()` 再次作同样的精确比较（第 388–392 行）。r3 基线的 `parents` 键包括旧包绝对路径 `/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/git-nc1-seal-20261129-r3`，且记录了该目录的 device、inode、mode、owner、ACL 等元数据（目录节点 mode `0770`，inode `1482719`）。

r4 的 `BUNDLE` 必须改为新路径 `.localtools/bodhi-continuation/git-nc1-seal-20261129-r4`。因此活动比较映射的键和新包目录的实物元数据均不再是 r3 快照所记录的对象。沿用 r3 快照会使精确基线比较失败；要让新路径具备可执行条件，必须为 r4 路径重新采集并绑定 parent metadata 基线。这是 R46 明确允许的两项身份映射和所列换代路径绑定之外的额外实质基线，不能由 S414 擅自加入。

## 已只读核对的材料

- R46 原文已完整阅读；明确批准新一代静态编制和独立复审，不批准执行或新额度。
- r3 README、EXECUTION、X140 复审入口、MANIFEST、STATIC-VALIDATION、准备器与环境合同已检查；r3 保持原样。
- 控制方采样原件 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/ctrl-host-identity-sample-20261129.txt` 已读取：409 bytes，SHA-256 `88333215d48986f182f2cf5b29df5889d148742c270d2c9c8dc967211c3dd4e4`。文件中的 uid_map、gid_map 字节均为批准值 `         0     131072      65536\n`。因停点未建立 r4，未复制进包。

## 本轮未执行

未创建 r4、未复制或修改任何包成员、未改环境合同、未生成清单或静态验证报告；未导入、运行或试跑准备器；未建票据、封存根、receipt 或 failure；未调用 Git。故不存在 r4 编制清单 pin 或与 r3 的包级机械差异清单，不能宣称本包已提交 X146 复审。

继续前须另行明确是否允许对新 r4 包路径重新采集并绑定 `observed-baseline.json` 的 parent metadata。若授权仅限 R46 当前列明范围，则应维持此停点。

按请求的 goals 任务目录未能写入；本停点报告暂存于项目 `tasks/s414-result.md`，尚未投递到 goals 任务目录。
