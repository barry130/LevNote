# FIX21 宿主 READ_DRIFT 诊断交接 · X97

诊断人：星驰（X97）。日期：2026-11-27 UTC。

**结论状态：交接位置已收窄；历史失败的确切 stat 字段与改变者仍未证实。不能签署“overlay/ctime 根因已定位”或“tmpfs 已修好”。**

本次只读授权的两批 `/evidence/FIX21-W02-*`、`/pa3`、适配器发布件与对应仓库源；仅在新的诊断域及其临时子目录写入。没有运行见证格、Go、H/A/P/M/F、正式入口、挂载或降权，没有修改发布件、原件权限或时间。读取原件文件使用 `O_NOATIME`。临时测试文件均已删除。

## 1. 判据的准确字段

发布的 `entry_wiring.py` 与 FIX21-ENTRY-WIRING-02 仓库源逐字节相同：
`b402f1b205665168899a15f9e9fa882073859180650b88858a42408bf09bc772`。
适配器五个程序及静态选择均与选中源一致；`/pa3` 六件的 bytes/SHA256 全部符合静态选择。详见 `evidence-readback-02.json.sources`。

| 层次 | 实际比较/保存字段 | 失败形式 |
|---|---|---|
| `W.read()`，75–93 行 | 同一 fd 的读取前后 `dev, ino, st_mode, uid, gid, mtime_ns, ctime_ns, size`，再与路径 `lstat` 比较 | `ValueError:READ_DRIFT:<path>` |
| `W.pin()`，96–100 行 | `path, bytes=len(raw), sha256, mode=S_IMODE, uid, gid, mtime_ns, dev, ino` | 先调用 read；读失败时尚无这次新 pin |
| `W.checked()`，103–108 行 | read + 再 pin，与期望完整 pin 比较，再核最初读取 raw 的 SHA256 | `PIN_MISMATCH` / 指定原因 / `REREAD_DRIFT` |
| 原生 `/pa3/pa_common.py.read_file()`，127–149 行 | fd 前后 `dev, ino, size, mtime_ns` | `RuntimeError:READ_DRIFT:<path>` |

**atime 不在上述任何比较或持久 pin 中；ctime 在 W.read 的瞬时一致性检查中，但不在持久 pin 中。** SHA256 本身不会直接触发 W.read 的 READ_DRIFT；size 参与该检查，bytes/sha 在读成功后才形成。

因此不能把 READ_DRIFT 自动翻译成“之前 pin 的 SHA 或 mtime 被改了”。它首先表示一次读取内的 stat 一致性检查失败。原错误只保留路径，没有任何失败时的字段值。`sig(before) == sig(after) == sig(p.lstat())` 还会短路：如果前两份已不等，根本没有第三次 lstat。

## 2. 两个 M-positive 的准确停点

### A. FIX21-W02-20261126T235208Z-f367b407adaf

`invocation-result.json` 851 bytes，SHA256：
`be47fe40cce68ec2751d6caef9fe203e78e38b0f14fa95d59f28e6a2ed018322`。

它记的是**内层 H** `real_exit:2`，`F_entered:false`；时间为
2026-11-26 23:52:35.746770–23:55:15.095001 UTC。`native-H-return.json` 为 `UNKNOWN`，`event_count:0`、`A_responsibilities:null`、`PEER_EOF_OR_TRUNCATED`。不能把这些字段解释为拓扑完成。

决定性原始记录 `pa-output/roles.stderr.raw`（867 bytes，SHA256
`c845834e42a3c37be896ad44f04c80fe811c67a3452975c67a24c8ba7b1b8b21`）显示：

```text
e6-external-adopter.py:223 main -> load_config
pa_common.py:308 -> read_file
pa_common.py:129 -> directory(path.parent)
pa_common.py:118 -> os.open(... O_RDONLY | O_DIRECTORY | O_NOFOLLOW ...)
PermissionError: [Errno 13] Permission denied: 'evidence'
A FAILED/UNKNOWN: PermissionError(13, 'Permission denied')
```

即 A 尚未读到配置，不能据此认定 P/M 已创建或跨身份交接成功。当前 `/evidence` 也确为 root:root/0770。目录读取失败与低权 A 无法穿过该祖先相符；事件时的完整 ACL/挂载仍应由控制方原始快照补齐。

用户简报报告的外层 `READ_DRIFT:.../invocation-result.json` 可定位到
`host-witness.prepare():189–194 -> W.create():130/131`：内层 H 返回后，外层构造最终收据，在 create 的 readback 或返回 pin 的那次读取失败。该路径是 `O_EXCL` 新建；源码在该次读前已 flush/fsync/关闭写 fd，再 fsync 父目录，没有该函数自己的并行写任务，也没有之后重写该路径的语句。

**这是外层 root 适配器封存收据时的读取，不是 M 读 H 的 pin。** 内层 H 的 exit2 与外层适配器随后 exit120 可以同时成立。`controller.stderr.raw` 是内层 H 的流，此批为空，不能用它否定外层报错；外层报错原始流目前不在授权目录的这些文件中。

### B. FIX21-W02-20261126T235548Z-bfb41cda8b82

M-positive 只剩构造期文件：`entry/dependencies.json` 为 **5208 bytes**，SHA256：
`fe86aef19da676d52ee7c1cc5b6e997806f8eb732d93897ea965d15a0c3176da`。
没有 `entry/pa-contract.json`、`layout.json.before-host-setup`、`m-evidence`、`H-accepted.json`、`pa-output` 或 `invocation-result.json`。

结合 `witness-run.build_case()` 133–211 行，依赖清单已经创建，但尚未成功创建初始合同。READ_DRIFT 的可达调用点为：

- 189 行 `W.create(dependencies)` 内的 readback / 返回 pin；
- 或 203、204 行组装合同字段时的 `W.pin(dependencies)`。

仅凭文件名和遗留文件不能在这几次读取之间进一步选择；需要原始 traceback。可以确定的是：**尚在 build_case 内，未进入 host-witness 的 host setup、依赖大闭包、H 控制进程或任何身份交接。** 此文件还不是 host setup 重写后的 16.8 MB 完整依赖清单。

两处路径都没有证据支持“在 H/M 交接时被适配器重新写了”这一解释；跨身份不是产生这些故障的必要条件。但缺失的 stat 差值同样使我们不能据此认定改变者一定是内核。

## 3. 对简报账项的必要校正

第二批可见原件不能支持“H 17 格全部指定命中”：

- `H-wrong-contract-authority/controller.stderr.raw` 是
  `READ_DRIFT:.../authority/current-control.json.before-negative-control`，内层 exit120。
  按源码 `replace_fixture():57`，这是**保存故障前备份**时失败，早于 58 行真正改写 current-control。
  实际 current-control 与该备份逐字节相同，原合同 SHA 尚未被改成全零（见 `supplemental-readback.json.H_wrong_contract_backup`）。
- `H-wrong-launcher` 的原始 stderr 是 `READ_DRIFT:.../authority/current-control.json`。
- `H-wrong-purpose` 的原始 stderr 是 `READ_DRIFT:.../authority/root-release.json`。
- `M-wrong-launch-day` 已有 H-accepted，却在 `current-control.json.before-negative-control` 失败，尚未调用 native.run_topology。**M 是计划注入阶段的标签，不等于报错进程实际已经是 M。**

本地能读到的第二批内层 invocation 共 7 份：6 份 exit120、1 份 exit2；其余缺失，不能伪补外层退出状态。完整逐格存在性、原始 stderr 和收据在 `evidence-readback-02.json.batches`。这不是重跑，也不是新的验收矩阵；应与控制方外层账本对账后再修订总数。

## 4. 最小文件函数探针与实测边界

`minimal_read_probe.py` 只从发布源 AST 提取原样的
`require, encode, directory, read, pin, create` 六个函数；不执行模块顶层、不 import 见证模块。
观测 hook 在内存中记录 require 的布尔实参和已经返回的 Path.lstat 值，然后继续调用原 require；不改判据、不重试、不补造第三份 stat。每个新临时文件仅执行原 create，然后再 pin。文件大小覆盖 851、5208、16824485 bytes，每种 8 次。

| 当前诊断支撑 | 新建/复读操作 | 原判据 read 次数 | atime 变化读次数 | READ_DRIFT/异常 |
|---|---:|---:|---:|---:|
| `/tmp` tmpfs，dev88 | 24 | 72 | 72 | 0 / 0 |
| 工作区 btrfs，dev97（noatime） | 24 | 72 | 0 | 0 / 0 |

原始输出分别为 `probe-tmpfs.json`、`probe-workspace.json`，两条命令真实 exit 均为0。这证明原判据允许实际 atime 变化；**没有在这里复现历史 READ_DRIFT。**

对两批目标文件的当前 `O_NOATIME` 复读中，fd-before/fd-after/path-after 均无字段差异。两次只读采样共同覆盖的 37 个原件文件，其 raw SHA 和全部记录 stat 字段（含 atime/ctime）均保持一致，见 `supplemental-readback.json`。第一批现场合同内 10 个属于本格的依赖 pin 当前也全部匹配。这些是事后检查，不能还原已经丢失的瞬时值。

当前沙箱根 overlay 为只读，可写支撑只有工作区 btrfs 和 `/tmp` tmpfs，且进程 CapEff/CapBnd=0。因此没有擅自往原件所在 overlay 写复现文件、修改挂载或尝试绕过沙箱。这里的 tmpfs 正常也不能证明控制方换 tmpfs 后全链必过。

### 给控制方的文件系统最小复现命令（本轮未运行）

在控制方新建、获准写入且实测为原 overlay 的诊断父目录运行下式；不是旧 `/evidence` 批次，不运行任何见证格。父目录须已存在，脚本另建随机临时子目录并清理。先核程序 SHA，保留命令、退出码和输出；有异常不自动重试。

```bash
/usr/bin/python3.12 -B /home/hatch/workspace/projects/LevNote/runs/fix21-read-drift-x97-20261127/minimal_read_probe.py --scratch-parent /ABSOLUTE/FRESH/OVERLAY/DIAGNOSTIC/PARENT
```

用 `/tmp` 作另一份独立命令的 scratch-parent 可对比 tmpfs。输出记录支撑 mountinfo、dev、每次 fd 前后与真实 path stat、逐字段 diff、raw SHA/长度、PID/EUID/EGID及失败。若原判据短路，第三份 stat 明确为未执行。

要回答“谁改的”，还需控制方在该纯文件探针周围记录文件系统调用（至少 open/read/write、fstat/statx/newfstatat、fsync、chmod/chown/utime、rename/unlink），与 inode、PID、单调时钟对齐。仅凭前后字段不同不能识别外部写者；仅 trace 本进程也不能排除所有外部 root 写者。若只有 overlay 出现无对应写调用的差值，才能继续缩小到宿主文件系统/内核层，不能仅由 metacopy/xino/fsync 参数定责。

## 5. 可执行的后继修复规格（未实施、未激活）

### 必须先做：保留强判据，补诊断

1. 新代适配器在 read 拒绝时记录已取得的 fd-before / fd-after / path-after 原始八字段及 atime（atime仅诊断）、发生阶段、调用栈、PID/身份、双时钟、fdinfo.mnt_id 与该次 mountinfo。保存逐字段 diff；如果 path stat 尚未执行，明确写未执行。使用独立私有诊断流，不污染已规定的 stdout/收据。
2. 保持当前 bytes/SHA、mode/uid/gid、mtime_ns、dev/ino 全量 pin，以及 read 的 ctime/type/size 检查。不删 ctime、不用时间容差、不“忽略第一次漂移”、不把失败后的新 pin 当作通过，也不靠 O_NOATIME 才能通过。atime 原本就没进判据，无需为它改字段。
3. pin 基线必须在该对象的全部写入、flush/fsync、最终 chmod/chown 及目标挂载完成后取得。构造阶段允许重写，但每次重写之后必须重建所有引用该对象的 pin；最终 H/M 检查只核不修。**现有 host setup 已在 153/154、159/160、166/167 行成对重写并重 pin，最后才写合同；目前没有找到要纠正的实际漏 repin。**
4. `W.create` 失败时已落下的 O_EXCL 文件必须作为失败原件保留。不得“重新 pin 再继续”或删除原格重来。

### 可以优先验证：新批次使用 tmpfs 支撑的独立 /evidence 视图

1. 在**新的 private mount namespace** 中，以新建 tmpfs 目录作为 `/evidence` 的绑定源；绑定必须在创建新批次、生成合同或获取任何实际 pin 之前完成。不得移动旧批次、覆盖旧文件、在共享 namespace 遮盖原件或把旧 pin 迁移到新支撑。
2. 新的可见 `/evidence` 及 batch/case 祖先用 root:root/0755，保证实际 UID65534 能按现有 `directory()` 的 **O_RDONLY 目录打开**逐级读取。0711 只给穿越不足以满足该打开方式。仅修改新支撑的权限；不 chmod 原 `/evidence`。
3. 保持 `/pa3` 与适配器 ro/private、root:root/0644（目录0755）；顶层适配器仍以 root 启动，内部再真实降权。`m-evidence` 仍归65534且0700；原 H 私有0600事件不向 M 放开。独立 PID/mount namespace、对齐 procfs、零组/零能力/NNP以及原预算规则均不变。
4. 实际发布目标和新支撑的 dev/ino、fdinfo、挂载、祖先权限及 source/target raw pins 分开实测。复制品绝不继承源 inode pin。tmpfs 产物随后归档时另测归档对象 pin，保留 raw SHA/运行时元数据，不把归档 inode 冒充运行 inode。
5. 该环境修正**不削弱同一对象、同一字节、同一权限、同一命名空间的判据**：仍严格比较全部字段，只让被测实例从基线起就在同一个新支撑上。0755 修复已证实的低权目录访问问题；tmpfs 只是在当前微探针中稳定的候选支撑，并非已证明的 READ_DRIFT 根因修复。旧失败不改判；后续是否跑新见证矩阵由控制方另行调度，本任务不启动。

## 6. 权限与缺证清单

明确的 EACCES 共24个目录，均为 `<批次>/<格>/m-evidence`；未 chmod/chown 或绕过：

- 第一批：`M-positive`。
- 第二批 H：`H-missing-authority`、`H-symlink-output`、`H-wrong-D-authority`、`H-wrong-argv`、`H-wrong-call-authority`、`H-wrong-contract-authority`、`H-wrong-dependency`、`H-wrong-launch-day`、`H-wrong-launcher`、`H-wrong-purpose`、`H-wrong-signer`。
- 第二批 M：`M-expired-authority`、`M-missing-authority`、`M-wrong-D`、`M-wrong-D-authority`、`M-wrong-argv`、`M-wrong-call-authority`、`M-wrong-dependency`、`M-wrong-launch-day`、`M-wrong-probe-pin`、`M-wrong-purpose`、`M-wrong-signer`、`M-wrong-static-authority`。

完整绝对路径和 errno 在 `evidence-readback-02.json.access_errors`；其中 errno2 是不存在，与权限不足分开。第二批 M-positive 的 m-evidence/pa-output 为不存在，不是拒绝访问。

尚需控制方提供两批 M-positive 的**外层**原始 stdout/stderr、实际退出码、traceback及逐格核对账本；若当时没有采集 stat 三元组，事后提供日志也可能仍无法恢复确切字段，须用上述新诊断域文件探针采集。

在这些材料到位前，最后可签署的结论是：**atime 已排除；故障不要求 H/M 跨身份；第一批有独立祖先权限失败；确切漂移字段与内核/外部写者归因未定；不放宽判据，不宣告见证通过。**
