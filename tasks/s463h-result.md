# S463h · A9 Freeze-08 材料微修订交付报告

执行者：星驰 / S463h。修订：`S463h-final-01`；直接基线：`S463g-final-01`。最终静态复核：2026-11-30T20:29:37.702926+00:00。

**材料微修订及全量重钉完成；Bodhi 宿主执行、X148x 预检复审待进行。正式 test 仍 `0/28`、未获授权，A9 未关闭。** 写域仅新 S463h Freeze-08 材料目录和本报告；goals 只读。

新材料入口：`/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/`。新 create-only base 仅登记为 `/home/levnote-freeze08-s463h-01`；本会话未创建。

## 沉降核验点位清单

[XATTR-SETTLING-SITES.md](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/XATTR-SETTLING-SITES.md) 是逐处清单，列最终源码行号、对象与原期望集：14 个代码点位，加 Bodhi 宿主托管/持久归档点位。

| 范围 | S463h 核验点 |
|---|---|
| 制备器 | copied-input 写后、材料辅助件写后、telemetry/mode；项目/材料/telemetry 三类收据取集；新建复制目录，共 7 处。 |
| 公共 JSON 写入 | common.put 写后经 check_runtime_stamp；包括 copy-pins、host-binding 和监督器全部 JSON 收据/归档清单。 |
| 监督器 | append_jsonl 每次追加后、identity.raw、stdout.raw/stderr.raw、最终递归 guard_run_outputs，共 4 处；自产 JSON 全经公共 put。 |
| 材料封存 | seal-materials.put 的所有新输出、静态检查新修订材料，共 2 处。 |
| Bodhi 宿主 | 后台原始流/状态、阶段后复制到持久工作区的收据与运行归档，按同一规则验证原期望集并记录 pin/相等性；本会话未执行。 |

统一规则：最多 5 次完整名值集合观测，第 2–5 次前各退避 0.05 秒，最多 4 次、累计 0.20 秒。只有相邻两次观测集一致才结束沉降，再与原期望集相等比较；稳定错误集立即停机，不继续等“终于匹配”。超限无一致对或 IO 错误均停机。xattr 没有 pin 的轮内稳定信号，因此第二次观测也等 0.05 秒；沉降式 pin 原代码逐字保持 S463g。

期望集合本身未变：项目/目录为逐路径 source-attributes 记录；材料为逐路径 xattr-policy；生成文件仍严格是 user.hatch_tainted{,.n,.u} 三项、值 ASCII 1（hex 31）。未忽略名称、未改值、未清洗或归一化。对早已沉降的文件（正式轮出入守卫面对的副本），沉降语义与即时检查等价、不放宽；现有原件/项目副本/辅助件/目录进出守卫保持原代码，收据固定集合检查通过公共封装沉降。连续一致不保证永久稳定，之后再变仍停机。

事故 07 的 60 次同构试验为控制器既有事实：即时完整 51、空 8、部分 1；事后已完成副本全部等于记录集。本会话没有复跑试验。

## 参数差异表

[parameter-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/parameter-diff.json) 完整列出 464 项逐叶参数/路径差异，覆盖 parameters、execution-plan、命令输入审计/比较、input-classification、probe-contract 和 review-binding-contract；另显式列沉降边界、预检名和宿主归档路径。

| 参数 | S463g | S463h |
|---|---|
| 修订 | S463g-final-01 | S463h-final-01 |
| base | /home/levnote-freeze08-s463g-01 | /home/levnote-freeze08-s463h-01 |
| 材料目录 | s463g-materials-final-01 | s463h-materials-final-01 |
| copy/material/stage/slot/六个 write_slots/环境/host-binding/copy-pins | s463g base 的全部派生引用 | s463h base 的对应派生引用 |
| 预检目录 | runs/preflight-s463g-01；未运行、无消耗 | runs/preflight-s463h-01；仅登记，未创建 |
| 正式/limited 运行目录 | test/vet/build-s463g-01、test-s463g-01-r53-limited | 对应 s463h-01；仅登记，未运行 |
| 宿主作业记录 | /var/lib/levnote/freeze08/s463g-01/ | /var/lib/levnote/freeze08/s463h-01/；持久性仍须证明 |
| 工作区持久归档 | 事故 06 新要求 | -08/s463h-host-archives-01/ 下按阶段 create-only；未创建，由 Bodhi 每阶段后立即归档 |
| 已消费 base | 4 个 | 5 个；新增 G：98 件，无收据，原样原位保全 |
| 新写 xattr 检查 | 即时相等 | 5 次上限/连续 2 次一致/0.05 秒间隔，然后精确比较相同的期望集 |
| 沉降 pin | 5 轮/连续 2 次完整相等；不稳后 0.05 秒退避 | 逐字不变，仍保留 ctime 和全部七字段+SHA-256 |
| basis | 13 件 | 15 件，新增事故 06/07 原文 |

R56 容量段除必然派生的修订路径字面映射外逐字一致：副本 1.0 GiB、阶段证据/控制日志 1.0 GiB、Go 缓存 2.0 GiB、临时文件 1.0 GiB、安全余量 1.5 GiB，总额 6.5 GiB；持久控制归档至少 512 MiB 条件不变。Bodhi 须在实际执行命名空间重新证明 /home 挂载、可用量和适用配额，不沿用旧容量证明，不以 /home/hatch 设备替代。

R56 原文未改。1000:1000、空附加组、五能力集全零、NNP=1、既定映射、逐命令降权、独立 inode/root 冻结、两侧独立进出守卫、原槽位、托管后台及真实 PID/起止/退出或信号和原始 stdout/stderr 留据条件全部保持。

## 已消费 base 与事故 06

[consumed-bases.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/consumed-bases.json) 汇总五个已消费 base；旧 consumed-base-preservation、consumed-base3-preservation 原件字节未动。

| base | 实际历史状态与处置 |
|---|---|
| /tmp/levnote-freeze08-s463 | 15,940 件，无收据；仅此及下一项享有 R56-Q2 先存清单后移除载荷的特例，永久禁用。 |
| /tmp/levnote-freeze08-s463c-01 | 91 个记录路径，90 件完整、末项部分；无收据，永久禁用，不补签。 |
| /home/levnote-freeze08-s463d-01 | 8 件，无收据；原位保全，不删除/修补/重建/复用/补签。 |
| /home/levnote-freeze08-s463f-01 | 制备完成 17,401 件、有 copy-pins/host-binding；预检零命令被守卫拦下。事故 06 确认重启后该载荷和 /var/lib/levnote 消失；不重建旧路径，不虚构物理保全。 |
| /home/levnote-freeze08-s463g-01 | 完成 98 件、无 copy-pins/host-binding；原样原位保全。预检未运行、运行名无消耗；base 已消费，禁止修补/重建/复用/补签。 |

/home/levnote-freeze08-s463e-01 仍是从未创建、仅登记后作废的路径，不计已消费载荷。

事故 06 要求一代（制备、预检、正式轮）在同一个 host generation 内完成；重启介入即该代作废，另择新修订/base 重制。Bodhi 每阶段后立即将 copy-pins、host-binding、完整 supervisor 归档、托管作业原始流与状态原字节归档到工作区持久 -08 域，记录来源/归档 pin、xattr 原期望相等性；不能把 /var/lib 的“持久”措辞当成实证。R56 持久性、权限、容量条件仍必须证明，不满足即环境阻断。该操作归 Bodhi，不令 uid 1000 遍历工作区、不改祖先权限。本会话未检查或操作宿主 base。

## basis 清单

[basis-inventory.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/basis-inventory.json)：15 件，全部与登记来源原字节相同；事故 04 包括末尾 CORRECTION，事故 06/07 原文新增并钉存。

| basis 文件 | bytes | SHA-256 |
|---|---:|---|
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` |

## 与 S463g 的逐项差异表

[revision-diff.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/revision-diff.json) 覆盖全部 67 项，附旧修订完整八字段 pin、当前内容摘要及变更理由；索引自身与重生成证明件由最终总表绑定，不递归自钉。35 件逐字节复用、21 件必要修改副本、4 件新增、7 件重生成证明。

| 文件 | 分类 | 变更理由 |
|---|---|
| `BODHI-RUNBOOK.md` | 必要修改副本 | Current lineage/paths; incident 07 settling and consumed G (98 files, no receipts, preflight unused); incident 06 same-host generation and immediate durable archival. Capacity section only revision-path mapping. |
| `INPUT-CLASSIFICATION.md` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `PIN-STABILITY-SEMANTICS.md` | 必要修改副本 | Only revision/base identifiers and consumed-base count; pin algorithm/limits unchanged. |
| `S437-DIFF.md` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `XATTR-POLICY.md` | 必要修改副本 | Timing-only amendment; exact inherited expected sets retained; stale immediate timing replaced. |
| `XATTR-SETTLING-SITES.md` | 新增 | Every fresh-output and supervisor receipt/archive check, unchanged mature-file guards and Bodhi archival obligation. |
| `arrival-audit.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `artifact-inventory.md` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `basis-inventory.json` | 必要修改副本 | Add two verbatim incidents, 06/07; 15 basis source hashes. |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 新增 | Verbatim incident 06/07 original added to basis. |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 新增 | Verbatim incident 06/07 original added to basis. |
| `basis/ctrl-nonroot-probe-20261201.txt` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/r54-result.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/r55-result.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/root-ruling-r56-20261201.md` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/s463-brief.txt` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `basis/s463b-brief.txt` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `boundary-probe.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `command-comparison.json` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `command-input-audit.json` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `common.py` | 必要修改副本 | Add bounded settling/compare helpers; check_runtime_stamp delegates. Every other existing function including pin/verify/guard unchanged. |
| `consumed-base-preservation.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `consumed-base3-preservation.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `consumed-bases.json` | 新增 | Five-base inventory; G has 98 files, no receipts, preflight unused; F lost on restart per incident 06. |
| `delivery-verification.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `drop-exec.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `execution-plan.json` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `host-supervisor.py` | 必要修改副本 | Current preflight/test path literals; final sweep uses settling wrapper; existing JSON/JSONL/raw/stream checks inherit wrapper timing. |
| `input-classification.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `ledger-worker.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `material-pins.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `parameter-diff.json` | 必要修改副本 | Leaf-level G to H parameter/path table; settling limits, consumed base and unused preflight declarations. |
| `parameters.json` | 必要修改副本 | Current path/revision mapping plus consumed G base appended; no other field changes. |
| `pin-self-check.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `prepare-copy.py` | 必要修改副本 | New base/revision and consumed G exclusion; fresh copy/auxiliary/telemetry/directory checks and receipt collection use settling against the same expected sets. |
| `preservation-baseline.json` | 必要修改副本 | Inherit G baseline and snapshot all preexisting Freeze-08 files, including controller artifacts and G. |
| `previous-revision-pins.json` | 必要修改副本 | Bind all 63 physical predecessor G files with full eight-field pins. |
| `prior-material-candidate-pins.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `probe-contract.json` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `probe-exit0.elf` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `provenance-attributes.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `readback-01.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `readback-02.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `receipt-schema.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/execution-plan-frozen.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/external-tools.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/frozen-inputs.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/r53-limited-contract.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/r53-limited-judge.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/s434-revision-01/audit-jsonl.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/s434-revision-01/expected-descendants.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `review-binding-contract.json` | 必要修改副本 | Only required current revision/base-derived path and identifier mapping S463g to S463h. |
| `revision-diff.json` | 必要修改副本 | Full per-file G to H table; self digest bound externally. |
| `seal-materials.py` | 必要修改副本 | Next-revision create-only static seal/prior G verification; settled xattr checks on fresh seal outputs and additional static invariance proofs; existing source/basis/process/command/R56 checks retained. |
| `slot-probe.py` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `source-attributes.json` | 逐字节相同 | Byte-for-byte S463g content retained. |
| `static-audit.json` | 最终封存重生成 | Same-version material readback, self-check and derived attestation regenerated; final physical pins in report. |
| `xattr-policy.json` | 必要修改副本 | Revision ID and exact fixed-trio expectations for four added material paths; all inherited sets unchanged. |

## 两次读回与最终 pin 自检

材料封存两次读回均为 S463h-final-01、各 62 项（61 件材料输入 + manifest），间隔 2.114799040 秒；逐项与最终八字段 pin 相等，零漂移。自最终物理文件重建 62 项，mismatch_count=0。证据：[readback-01.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/readback-01.json)、[readback-02.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/readback-02.json)、[pin-self-check.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/pin-self-check.json)。

封存后另对目录全部 67 文件（含所有证明件）进行两次同版本八字段读回，间隔 2.050162049 秒，集合与 pin 零漂移；再次从最终文件重建全部 67 项，零不符。两次共同的完整向量即下节总表，观测时间记录如下（monotonic_ns，纳秒）：

```json
{
  "material_revision": "S463h-final-01",
  "full_directory_readbacks": [
    {
      "readback": 1,
      "material_revision": "S463h-final-01",
      "started_ns": 4256729392145,
      "ended_ns": 4256817063608,
      "checked": 67,
      "match": true,
      "mismatch_count": 0,
      "files": "Exact common eight-field vector in the 67-file table below"
    },
    {
      "readback": 2,
      "material_revision": "S463h-final-01",
      "started_ns": 4258867225657,
      "ended_ns": 4258962587276,
      "checked": 67,
      "match": true,
      "mismatch_count": 0,
      "files": "Exact common eight-field vector in the 67-file table below"
    }
  ],
  "reconstructed_from_final_files": true,
  "final_checked": 67,
  "final_mismatch_count": 0,
  "two_readbacks_same_version": true
}
```

静态核验还覆盖 17,401 项项目原件、13 项树外 provenance、1,838 个目录、28 条 argv/判据；旧七域 1878 项、既有 Freeze-08 427 件及直接前修订 G 全部 63 件，零不符。12 份 Python 仅 AST/compile 审查；未导入执行运行时 helpers/载荷。S437 进程块、R53 outcome 块保持。静态证据见 [static-audit.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/static-audit.json) 和 [delivery-verification.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/delivery-verification.json)。

## 新修订 pin 总表（目录全部 67 件）

[material-pins.json](/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/a9-smallchain-20261201-08/s463h-materials-final-01/material-pins.json) 是材料输入八字段清单（61 件），自身由 delivery-verification 和本表绑定；下表另完整绑定所有读回、自检及归档清单。mode 为含文件类型位的八进制数。报告置于材料目录之外，避免自引用。

| 工件 | bytes | SHA-256 | device | inode | mode | nlink | mtime_ns | ctime_ns |
|---|---:|---|---:|---:|---|---:|---:|---:|
| `BODHI-RUNBOOK.md` | 22735 | `f442293a2ee2f558d01c6399cf38b4aef32b3a59de43757245cd96a586087a99` | 97 | 1517536 | `0o100660` | 1 | 1796070168974386439 | 1796070168974386439 |
| `INPUT-CLASSIFICATION.md` | 7738 | `17b766ce8861a30d03d8df4a4233fc5ab9c6b38c78cc84a3d90a07873765224c` | 97 | 1517537 | `0o100660` | 1 | 1796070168855968445 | 1796070168856008265 |
| `PIN-STABILITY-SEMANTICS.md` | 3723 | `fc5602092647e416b49450e17a7fad8ee23f5ec54cb1e8d590d4dd146af05400` | 97 | 1517538 | `0o100660` | 1 | 1796070168966928833 | 1796070168966928833 |
| `S437-DIFF.md` | 5918 | `07a6077f45fba6e33e5d2b36f251f186c32445cd80fd57caa3faeef2abcf80bd` | 97 | 1517539 | `0o100660` | 1 | 1796070168856391060 | 1796070168856442176 |
| `XATTR-POLICY.md` | 5609 | `a0de3c41ead8653ab89895800b33f82de8944615195a7c51e6ac123391cfa766` | 97 | 1517540 | `0o100660` | 1 | 1796070316440852229 | 1796070316440852229 |
| `XATTR-SETTLING-SITES.md` | 4616 | `9f00d0e0bceeee0173cd3f83db4fd3ed4f0d07ad7fbb219aa9ccc048f00bb5ea` | 97 | 1517600 | `0o100660` | 1 | 1796070316445309080 | 1796070316445389210 |
| `arrival-audit.json` | 20623 | `655422005449796e30bcf1d8e55ea69c5b9ad46fdeaff65ddb4b1cffd5bcbe37` | 97 | 1517541 | `0o100660` | 1 | 1796070168856770419 | 1796070168856770419 |
| `artifact-inventory.md` | 7082 | `0ad89e9e745517b415717a237c7247461c2e3d4cfb3f7d7550009cece23eb764` | 97 | 1517605 | `0o100660` | 1 | 1796070433883883884 | 1796070433883883884 |
| `basis-inventory.json` | 5296 | `2b3aa04f369a8fb7a2f717f2d388ba73b6fc95e6146880b25a17f2c8a372d668` | 97 | 1517556 | `0o100660` | 1 | 1796070168903796070 | 1796070168903796070 |
| `basis/ctrl-freeze08-prepare-incident-01.md` | 1493 | `01aa772052e8606136fe52625358543a2fcdc11137dbd931e07b908dc5639758` | 97 | 1517543 | `0o100660` | 1 | 1796070168857069238 | 1796070168857069238 |
| `basis/ctrl-freeze08-prepare-incident-02.md` | 1728 | `48de40d49b1f82c6492eed204921410c0572d5634c74ac50a2ecf14e835f2b96` | 97 | 1517544 | `0o100660` | 1 | 1796070168857255648 | 1796070168857263900 |
| `basis/ctrl-freeze08-prepare-incident-03.md` | 1773 | `b560c67e096af6fac121b1d006f13ef54c5438c431d2dcef8b7bf699a7995b48` | 97 | 1517545 | `0o100660` | 1 | 1796070168857411712 | 1796070168857411712 |
| `basis/ctrl-freeze08-prepare-incident-04.md` | 3001 | `ee7d5d4ed5a16819e598a121aa3afde8e1025c627740d9a9eb47d2d1fc62d711` | 97 | 1517546 | `0o100660` | 1 | 1796070168857577020 | 1796070168857585613 |
| `basis/ctrl-freeze08-prepare-incident-05.md` | 1596 | `5e8faba321d23e742c509fa80735c8e1210b79c1c1fe4d8d35069ec8c77d59fc` | 97 | 1517547 | `0o100660` | 1 | 1796070168857777171 | 1796070168857777171 |
| `basis/ctrl-freeze08-prepare-incident-06.md` | 1196 | `c73061c19749570a27c0786d5551cb36a4e6b7692709859a29f7824520d6381a` | 97 | 1517597 | `0o100660` | 1 | 1796070168903036199 | 1796070168903036199 |
| `basis/ctrl-freeze08-prepare-incident-07.md` | 1329 | `4e65e3fc4903a57c7103e55017adcdbda5e22d0ad461a4b26d03da71c0a9a659` | 97 | 1517598 | `0o100660` | 1 | 1796070168903265834 | 1796070168903265834 |
| `basis/ctrl-nonroot-probe-20261201.txt` | 891 | `dfa811d6cfd93be9804fdee459d28e31dca85873174ea3c93d3d699287ea2ca1` | 97 | 1517548 | `0o100660` | 1 | 1796070168857940796 | 1796070168857940796 |
| `basis/ctrl-void-base3-manifest-20261201.txt` | 1424 | `9e1d2a0804be7a01135b3fcc330fea3b963e449c5b9b7875ad1eba0759cce313` | 97 | 1517549 | `0o100660` | 1 | 1796070168858102739 | 1796070168858110982 |
| `basis/ctrl-void-bases-manifest-20261201.txt` | 2505419 | `e17bb9b8655dd005d312544b135532f1e1057242e5fd4e9e5b9cb0eea81a02d2` | 97 | 1517550 | `0o100660` | 1 | 1796070168859865226 | 1796070168859865226 |
| `basis/r54-result.md` | 4816 | `5a897b4a65da4eb814868bbb735591cb8f13a5e2efa08fa7be9d802d50b9ae6b` | 97 | 1517551 | `0o100660` | 1 | 1796070168861371827 | 1796070168861388923 |
| `basis/r55-result.md` | 3945 | `6250c09e2ef12a662a70bda6d0de4c310ee4d4887e70648a73b0b9d11fd46939` | 97 | 1517552 | `0o100660` | 1 | 1796070168861575553 | 1796070168861575553 |
| `basis/root-ruling-r56-20261201.md` | 3961 | `cfb8dc638088bd62e65874ef8f027239a3733e69e6a401fc2e5533ceb8244188` | 97 | 1517553 | `0o100660` | 1 | 1796070168861737366 | 1796070168861746550 |
| `basis/s463-brief.txt` | 3786 | `170084195dce421eb671527bb5ef29080060d25dbc7237bd39a3749e44e75d09` | 97 | 1517554 | `0o100660` | 1 | 1796070168861892980 | 1796070168861901813 |
| `basis/s463b-brief.txt` | 1873 | `bf5873be6607e68376eef8308a365cb35564e9e8e2aa0a9f30d81748f0bae6af` | 97 | 1517555 | `0o100660` | 1 | 1796070168862108623 | 1796070168862108623 |
| `boundary-probe.py` | 6707 | `1a2969415d19c02701b917e13209957e7269b71ddb10bef599a3b0d217ac866f` | 97 | 1517557 | `0o100660` | 1 | 1796070168862421353 | 1796070168862421353 |
| `command-comparison.json` | 228825 | `2d3b1d3cebc65e882b310a4b5db318282fe5e4cb843e3586d1320feace7078d6` | 97 | 1517558 | `0o100660` | 1 | 1796070168863063016 | 1796070168863063016 |
| `command-input-audit.json` | 267212 | `c835d5e3599a6b4c6d5af6df1295401a42c3ca3cd6624b5a2208192097346160` | 97 | 1517559 | `0o100660` | 1 | 1796070168863818200 | 1796070168863818200 |
| `common.py` | 11495 | `5d12976bf63070f81c71c1af559338c9e01c0715ef7f9a2faa43f5f49aad0b9a` | 97 | 1517560 | `0o100660` | 1 | 1796070168914807332 | 1796070168914807332 |
| `consumed-base-preservation.json` | 5745007 | `57e730df514c15dfc229028e8dcadb9b6fb114a92a3ed7c3d17242333bc907c5` | 97 | 1517561 | `0o100660` | 1 | 1796070168868865226 | 1796070168868865226 |
| `consumed-base3-preservation.json` | 2513 | `9d896216d2b112b22e1efda313e37b52b24a4dfeb28e4514ad2414e1987cafcf` | 97 | 1517562 | `0o100660` | 1 | 1796070168869695013 | 1796070168869753581 |
| `consumed-bases.json` | 1265 | `c7dcab8e45e322b555a24d7e01ba7bda580ac4d6828c1cee766eae25177e8ccf` | 97 | 1517599 | `0o100660` | 1 | 1796070168986238433 | 1796070168986338544 |
| `delivery-verification.json` | 2154 | `efb456aef69572d50db8c7a806f1703a568a4a8d3b40de47922465e53a03fe8f` | 97 | 1517606 | `0o100660` | 1 | 1796070433956770931 | 1796070433956770931 |
| `drop-exec.py` | 3357 | `6d87b332e4a2a604cfe8068570af943133a7226507013d46a03c8fca78a8cce7` | 97 | 1517563 | `0o100660` | 1 | 1796070168869901984 | 1796070168869912239 |
| `execution-plan.json` | 550324 | `7d17692f74e6689d19d104478596a52406ae93ff44aaf9eae7baddc3a692fce1` | 97 | 1517564 | `0o100660` | 1 | 1796070168871191870 | 1796070168871191870 |
| `host-supervisor.py` | 34983 | `e53fa460e0ddb056e313852d0679aff44e255f5bc3005de2495d9fc284027882` | 97 | 1517565 | `0o100660` | 1 | 1796070168945906392 | 1796070168945906392 |
| `input-classification.json` | 1715 | `b91a5cbc12b52051de5a00ea2b5516c0ce98363b4d5fa21833b3c9c5b47c15c7` | 97 | 1517566 | `0o100660` | 1 | 1796070168871963198 | 1796070168871963198 |
| `ledger-worker.py` | 7457 | `1940cb733ac35b24bec585def4652cffbc506566b8123b6abf89dbee5b701813` | 97 | 1517567 | `0o100660` | 1 | 1796070168872128366 | 1796070168872128366 |
| `material-pins.json` | 20416 | `a92c6d116c71e4950b9fe143469352b28ee31c38d2c4512c0f263cac27ebe9d7` | 97 | 1517601 | `0o100660` | 1 | 1796070431172864190 | 1796070431172864190 |
| `parameter-diff.json` | 183576 | `771012c351aaa409d85d57d8015b8051067ae11bc8ba84f0184b2ba802ed08c4` | 97 | 1517568 | `0o100660` | 1 | 1796070316483725636 | 1796070316483725636 |
| `parameters.json` | 4288 | `be6adb5f8d646482fa1b3987df5ca7d70381746846fe7b3eef0bcc677f46f449` | 97 | 1517569 | `0o100660` | 1 | 1796070168904271474 | 1796070168904271474 |
| `pin-self-check.json` | 20388 | `060ca342960572987f98ceee19a20b016ac6dda417baabe309f1a9ca2d9b89a0` | 97 | 1517604 | `0o100660` | 1 | 1796070433819864180 | 1796070433819864180 |
| `prepare-copy.py` | 10236 | `156ec9843b05d8bbce85acf6c7424f58b28768d935dd1186b980e90384606337` | 97 | 1517570 | `0o100660` | 1 | 1796070168945643897 | 1796070168945643897 |
| `preservation-baseline.json` | 171337 | `773442ea0ff717bbab8b3fa9615182a43ff3f64b0a61a843812d384c83733cbf` | 97 | 1517571 | `0o100660` | 1 | 1796070168901907314 | 1796070168901907314 |
| `previous-revision-pins.json` | 20510 | `5275f716890dd49520cb06dc444dbe98643360b7c3d644cb37b4eebf12c38563` | 97 | 1517572 | `0o100660` | 1 | 1796070168897593228 | 1796070168897593228 |
| `prior-material-candidate-pins.json` | 15905 | `880eed96f9255e39f5f3a161576c8e96546fffbd698ebfe63ccd141f70c85aa8` | 97 | 1517573 | `0o100660` | 1 | 1796070168873385774 | 1796070168873385774 |
| `probe-contract.json` | 4397 | `9bc4960460c569c39c095f7279958055e74c56618cc6be85ff3acc0c2dfa6c0c` | 97 | 1517574 | `0o100660` | 1 | 1796070168873558804 | 1796070168873569740 |
| `probe-exit0.elf` | 129 | `87858b6b4d11ebf4caff9c548fb26bd9da6dea051cc22b61006afb180c2793a3` | 97 | 1517575 | `0o100660` | 1 | 1796070168873709170 | 1796070168873709170 |
| `provenance-attributes.json` | 9834 | `462a3c40c1526a883e9afc7c408be144bfa246f2cfd16b4c2a7513d9b85a4f98` | 97 | 1517576 | `0o100660` | 1 | 1796070168873866185 | 1796070168873866185 |
| `readback-01.json` | 20215 | `45430bfd83c6592f7357d22fa0eca635485320bc1931320722df6d8d3ff1a870` | 97 | 1517602 | `0o100660` | 1 | 1796070431328864190 | 1796070431328864190 |
| `readback-02.json` | 20215 | `fbbd69e72a17cba109cc5ce59603f5c4eb5f4b9f36221ddbc563e36fea7315b3` | 97 | 1517603 | `0o100660` | 1 | 1796070433645864180 | 1796070433645864180 |
| `receipt-schema.json` | 2909 | `63c4b946884f3856ded07d2432da5594a1c6e9d967ed38ac762a565058d46be6` | 97 | 1517577 | `0o100660` | 1 | 1796070168874173076 | 1796070168874181489 |
| `reference/execution-plan-frozen.json` | 557201 | `f2efeae279d56d760bbf65fb3de94668bfbe76ae9ad800f690dde40ff8184d18` | 97 | 1517579 | `0o100660` | 1 | 1796070168874363853 | 1796070168874363853 |
| `reference/external-tools.json` | 1298 | `35efd715e9055982a859244af2723107354224d361f9daff872ea1c0120c647e` | 97 | 1517580 | `0o100660` | 1 | 1796070168874979106 | 1796070168874986818 |
| `reference/frozen-inputs.json` | 6985758 | `f75cf26031d1198a941b5ca1472d7a68a2b29f8a16ae05b900748dbd51ce269e` | 97 | 1517581 | `0o100660` | 1 | 1796070168879865226 | 1796070168879865226 |
| `reference/r53-limited-contract.json` | 4527 | `a5e8222b87f244714fd205541e5b70d54445dcd35107d01b4dfc135a45580e0a` | 97 | 1517582 | `0o100660` | 1 | 1796070168880926485 | 1796070168880946075 |
| `reference/r53-limited-judge.py` | 14385 | `92d25dca74782fb917edd2ddb647c549c44e6d80a0a96bd52d7bc6342b2a85fa` | 97 | 1517583 | `0o100660` | 1 | 1796070168881080857 | 1796070168881109450 |
| `reference/s434-revision-01/audit-jsonl.py` | 12371 | `c68919fb6a2963b6fd7fb260d6fe840482574ee64e4ea8f714d41a9e29324eb4` | 97 | 1517585 | `0o100660` | 1 | 1796070168881281268 | 1796070168881297512 |
| `reference/s434-revision-01/expected-descendants.json` | 1988463 | `5943d9d07889feb82216d12de1a5e1da59ed17bd48092315fe5bc85be8effc9b` | 97 | 1517586 | `0o100660` | 1 | 1796070168882865226 | 1796070168882865226 |
| `reference/s436-runner-fix/s437-supervisor-source.py` | 48265 | `a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541` | 97 | 1517588 | `0o100660` | 1 | 1796070168883363043 | 1796070168883400580 |
| `reference/s436-runner-fix/s460-supervisor-bound.py` | 48468 | `163038d6751ee31a30b447825c963630e4b637c5b2c176917cdc1a6dde7cd9c4` | 97 | 1517589 | `0o100660` | 1 | 1796070168883568251 | 1796070168883568251 |
| `review-binding-contract.json` | 1444 | `d29dea946b048ca924b6e91845ab1ddd0c87118d4e6fb5f9d75b16fc1c28e3ac` | 97 | 1517590 | `0o100660` | 1 | 1796070168883770585 | 1796070168883770585 |
| `revision-diff.json` | 44811 | `ee318f739bbb04b12134189e30514911f51fd9c0b8320c722c94586468a63e75` | 97 | 1517591 | `0o100660` | 1 | 1796070386330747072 | 1796070386330747072 |
| `seal-materials.py` | 28234 | `2d9754a626103c099525ab2a63b72d2a93c001a284f34943b062ce41b597395b` | 97 | 1517592 | `0o100660` | 1 | 1796070234298005539 | 1796070234298005539 |
| `slot-probe.py` | 1168 | `d4a611d55e3e8e086947f340775e269321399734a8af2ba80303b7b168e64ec3` | 97 | 1517593 | `0o100660` | 1 | 1796070168884377186 | 1796070168884377186 |
| `source-attributes.json` | 14276911 | `83fa9d69afcac61e03553e01795f2c01f8e0d08444af4c172b824bc965aebfbb` | 97 | 1517594 | `0o100660` | 1 | 1796070168895865226 | 1796070168895865226 |
| `static-audit.json` | 3753 | `08a2deb646deda6478500c139ad6e94f30ce26e0a2087b8f0662a74c35c61431` | 97 | 1517595 | `0o100660` | 1 | 1796070430902489859 | 1796070430902489859 |
| `xattr-policy.json` | 11425 | `690edfc02a0e67f989ed50e6a24bc35dade75ca664f0d1f182c3dd0b14efe949` | 97 | 1517596 | `0o100660` | 1 | 1796070316453970513 | 1796070316453970513 |

## 未运行声明与交接

- 本会话只运行材料静态 AST/compile、seal-materials.py、只读哈希/pin/xattr 核验与报告生成；未运行 prepare-copy.py、host-supervisor.py、drop-exec.py、boundary/slot/ELF 或任何探针，未重跑事故同构试验。
- 未运行 Go version/list/test/vet/build 或任何正式命令；正式 test 仍 **0/28、未获授权**。未创建新 base、copy-pins、host-binding、预检运行结果、正式运行目录、宿主归档或 PREFLIGHT_PASS；目录中的 material-pins 是静态材料清单，不能充当副本收据。
- Bodhi 负责宿主容量与持久性证明、托管制备、阶段后持久归档与非产品预检；X148x 负责独立预检复审、沉降修法及 13 件原地守卫候选处置裁可。超权按既有流程升级 Root；本件不自签预检通过或正式授权。
- 所有旧材料、旧收据、既有现场/事故记录均未改写；本会话仅新增 s463h-materials-final-01 及 tasks/s463h-result.md，goals 只读。
