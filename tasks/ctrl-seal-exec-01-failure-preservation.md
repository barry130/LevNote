# CTRL-SEAL-EXEC-01 失败保全清单（域外，create-only）

执行会话：CTRL-SEAL-EXEC-01（Bodhi 控制方宿主会话）。授权链：R40(a) → X140 PASS（tasks/x140-pass-evidence.md，7,960 B / 1d35c971…）→ R45 裁定二书面批准（tasks/r45-execution-authority-evidence.md，7,974 B / 563ce4ae…）。票据：tasks/s398-r3-execution-01-permit.json（create-only 已建，绑定编制清单 74a39234…）。

启动形态：/usr/bin/python3.12 -I -B 以批准 pin 的 spawn-manager.py（358d5572…）--execute 唯一请求（request.json b0d0e211…）一次。管理器证据目录 tasks/s411-spawnmgr-execution-01/（execve-request.json 与 result.json，摘要见执行会话记录）。

## 结果

**FAILED_STOPPED / STATIC_SEAL_UNCONFIRMED / GIT_HOLD。未重试，额度记账待 Root 裁定（见下）。**

- 管理器全程按批准形态工作：唯一 fork、放行前参数记录落盘、子进程 os.execve(/usr/bin/env, argv, {})；同一 child 的 Python 映像被采样 16 次均为 PYTHON_THREE_EXACT（环境恰三变量 PATH=/usr/bin:/bin、LC_ALL=C、TZ=UTC），样本稳定、无粘性问题。首层零环境依 R45 接受的可信管理器因果证明，未直接观察（ENV_ZERO_OBSERVED 窗口未单独采到，不据此判败）。
- 准备器发出 ENVIRONMENT_MEASURED（2026-11-29T08:49:57.446535Z）后在 P0 环境合同核对自停：`environment contract mismatch: identity`（ValueError），child exit 1，管理器 exit 70，状态 FAILED_STOPPED_UNCONFIRMED，target_start = POSSIBLE_OR_OCCURRED_NO_RETRY。
- **根因（逐字段实测）**：冻结环境合同 contract/preparer-environment.json 要求 uid_map 与 gid_map 均为 `0 0 1`（编制探针在其作者沙箱命名空间实测的基线）；本次批准执行环境（控制方宿主 shell）的实际映射为 `0 131072 65536`（本运行时用户命名空间：内 root 映射宿主 131072、范围 65536）。resuid/resgid 均为 [0,0,0]、groups=[]、umask 0027 回读、Python 摘要等其余字段均与合同相符，唯一不符项为 identity 的映射原文。
- **零副作用（只读现场复核）**：sealed-generation-01/ 不存在；tasks/s398-r3-execution-01-receipt.json 不存在；tasks/s398-r3-execution-01-failure.json 不存在（P0/P1 失败按 LIFECYCLE 不落文件，原始 stderr 即失败记录来源，本清单即域外失败保全）。准备器 stderr 原文与管理器 stdout 原文已由执行会话按原样保全于本次工具记录，并随本清单呈复审。

## 待 Root 裁定

1. 额度记账：准备器确已启动并在 P0 自停（零副作用）。按 R44/R45 口径"只有能证明目标确未启动的前置停止才可记未消费"，本会话不自记未消费，呈 Root 确认本一次执行是否记为已消费 1/1。
2. 后续路径：冻结合同的 identity 基线测于编制沙箱命名空间，与批准执行环境（宿主 shell 的 0 131072 65536 映射）天然不符。可选：（甲）新一代编制包将 identity 基线按批准执行环境的实测映射重钉（其余合同不变），重新静态复审 + Root 批准 + 新票据，另行执行；（乙）换用映射为 0 0 1 的宿主环境执行；（丙）其他。请 Root 裁定。
