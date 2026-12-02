## 接续盘点

S463i 会话日志停在“离线回放 19 项全过，正在补 scanner 清单、差异表、封存检查和最终读回”。接续检查确认：basis、事故 08 原文、21 件归档回放输入和原 `replay-result.json` 已在目录中；原来缺少的是最终 seal 输出以及直接对 S463h 的差异校准。现已补齐并通过材料封存断言。没有读取或重建 `/home/levnote-freeze08-s463h-01`；仅使用 -08 域的 `host-receipts-s463h-01` 归档。goals 下的原简报保持只读。

### 已完成且自洽的原件

- `basis-inventory.json` 收录 16 件 basis，逐件与源字节和 SHA-256 相等；其中事故 08 原文 pin 为 `6cc9edab83af93ecbfd6976e92cbe653e1b4e59bffa05d6acae85e2560fe6195`。
- `replay/archive-inventory.json` 收录 21 件事故 08 归档输入，均与 `host-receipts-s463h-01` 的源 pin 和字节相等。
- `replay/replay-result.json` 保留原结果：`S463i-final-01`、19 项、`all_match=true`、3 次原始扫描、live failure=true、降权收据状态有效；`processes_started=0`、`proc_reads=0`、`signals_sent=0`、`formal_commands_run=0`。
- 28 条正式命令的 argv、包、选择器和判据保持；静态审计检查了 1,838 个目录、17,401 项项目输入和 13 项树外 provenance 分列。
- `parameter-diff.json` 已重算为六张控制表从直接前修订 S463h 到 S463i 的 JSON leaf 比较，共 464 个差异；base、派生路径、修订标识、已消费 base、预检目录和事故 08 scanner amendment 均列明。`revision-diff.json` 直接列出 S463h 的 67 个 predecessor 文件与当前 95 个最终文件的逐工件状态。

### 半成品及补完

补入 `SCANNER-AMENDMENT.md`、`continuation-audit.py` 和接续审计结果；更新 runbook、S437 差异说明、沉降点位说明、xattr policy、consumed-base 状态和两张差异表。S463h 的直接继承内容仍按原 pin 保存，S463i 新增内容按固定三项 xattr 集登记。

封存脚本随后成功完成静态审计并生成：

- `material-pins.json`：89 件材料输入，manifest SHA-256 `e8d4c585c4dceda0b489ac4d4cdeaf0b94c8c563ac5ea449ae13532d919d3ed5`。
- `readback-01.json` 与 `readback-02.json`：各 90 件（含 material manifest），均 `match=true`、`mismatch_count=0`；两次之间 `2.115620547` 秒。
- `pin-self-check.json`：重建 90 件，零不符，`two_readbacks_same_version=true`。
- `delivery-verification.json`：`all_match=true`、`material_delivery_complete=true`，但 provenance 尚未获 X148x 批准，宿主执行仍 pending。

### Scanner 改动与不变量

仅 supervisor 自己经 drop-exec 启动、取得降权后 receipt、完成注册握手的 PID 才能进入已知子进程例外。receipt 与可读的 `/proc/stat` 子集共同核对 PID、PPID、进程组和 starttime；status/exe 的 EACCES 只有对该已绑定 PID、且 errno 恰为 13 时才记为预期。存在 PID namespace 映射层时仍强制 NSpid/NSpgid 的层数和值一致；宿主层没有新 PID namespace 时要求 stat/API 自洽，意外映射仍停机。

未知 Go 进程（即使伪装在已登记进程组内）、没有 supervisor registration/ACK 的 PID、receipt/stat 的 PID、PPID、PGRP 或 starttime 矛盾、namespace 矛盾、非 EACCES 或其他文件读错，均保持 STOP。未注册组成员不获得 stat-only 清理或发信号回退。完整逐项清单见 `SCANNER-AMENDMENT.md`。

### 离线回放可复算性

`continuation-audit.json` 对 21 件归档输入逐件复核，并在内存中保留原 `offline-replay.py` 的输入提取、7 个纯谓词和 19 项断言，只替换原脚本最后的写文件尾为现有结果比较；原脚本、原结果的 pin 未改变。复算得到 19/19，`all_match=true`，3 次归档扫描和 live failure 均保留。

回放结果有明确边界：归档没有历史 `identity.raw` 或 ACK，因为事故发生在 ACK 前。receipt envelope、stat 扩展和 ACK 是用归档 invocation、嵌入的 live stat/identity_status、父映射和 host binding 建模的；材料把它标成 model disclosure，没有把模型写成历史收据，也没有把回放写成宿主预检通过。

### S463h 关系与当前待办

`consumed-bases.json` 记录 S463h 已制备 17,401 项、收据已发、预检在事故 08 停止、completed_commands=0，并绑定 `host-receipts-s463h-01`。本接续接受用户关于事故 06 的说明：同一重启后 base 已清掉；报告和材料只保留归档，不检查、重建、补签或复验现场。新 base `/home/levnote-freeze08-s463i-01` 和 `runs/preflight-s463i-01` 仅登记，均未创建。

待 Bodhi 在实际宿主完成新代 copy、namespace binding、容量和归档收据，待 X148x 复审 provenance 和预检。`provenance_disposition_approved=false`、`preflight_pass=false`、`host_execution_pending=true` 保持原值。正式 test 仍为 **0/28**，没有获得授权。

### 未运行声明

本次没有运行制备器、host supervisor、drop-exec、boundary probe、slot probe、离线回放原执行命令、Go test/vet/build 或任何正式命令；没有启动进程、读取 `/proc` 或发送信号。仅运行了材料静态 seal 和无进程的接续复算，且 seal 输出明确标为 `STATIC_MATERIAL_REVIEW_ONLY_NOT_HOST_EXECUTION_OR_PREFLIGHT_PASS`。
