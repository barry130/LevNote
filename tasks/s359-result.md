# S359 · X61 root-release / current-control 签署材料核对

核对人：星驰，S359。日期：2026-11-28（UTC）。性质：**只读源码及既有接受件核对；本报告不是签件、授权或启动结果。** 本次仅新建本报告，不签 Root/Bodhi 的任何件，不运行 launcher、正式链、探针、Go 或挂载操作。

## 0. 结论与证据定位

1. **Root 的生产 root-release 是 JSON 授权对象，必须绑定启动日实际发布的原生 FORMAL 合同九字段 pin。** 生产桥直接要求 8 项顶层字段，见 §3；治理 RELEASE 文书、X61 启动授权文书、模板、投影、旧调用合同均不能代替。Root 第二十二审关闭的是未签生产授权的合同消费证明；启动日另立新调用、新 D、新 inode。来源：`R22:3–15,29–37`、`X61:12,19,25–27`、`W20/entry_wiring.py:1259–1289`。
2. **Bodhi 的生产 current-control 直接必需 16 项顶层字段，见 §5。** 必须在现场门全过、正式 child 创建前签，`root_release_pin` 必须由正式发布路径实读得到。机器检查为同 UTC 启动日、`issued_monotonic <= now < expires_monotonic <= D`，另核同 boot/namespace/maps、存活 H 身份和祖先关系。来源：`X61:27`、`R22:35–37`、`W20/entry_wiring.py:1274–1311`。
3. **没有查到题述 `FIX2x_CURRENT_CONTROL` 系 schema/版本常量。** 已读接受生产桥与其选中的 e6lib/launcher：两件均不读取 `version` 或 `schema`，也没有它们的版本常量。不能臆填 `FIX21_CURRENT_CONTROL_V1`、`FIX20_ROOT_RELEASE_V1`。准确口径是“生产代码以字段/语义校验，无件级 version 校验”；若控制方另持有已接受的格式规范，其准确版本目前为 **UNKNOWN**，现场办法见 §9。来源：`W20/entry_wiring.py:20,1259–1311`、`W21/e6lib.py:1–410`、`W21/launch-runtime.py:54–109`。
4. **未找到可认定为已接受的生产 FORMAL root-release.json 实例。** 找到已接受见证批次中的 root/current 实物，但两件明确为 `WITNESS_ONLY` / `*_NOT_AUTHORITY`，不能当生产签件。历史旧 current-control Markdown 也不是本机器格式，见 §4。
5. **三份外部 wait 是 supervisor / chain / watchdog 的运行后证据，不是这两件生产授权，也不是 PA 的三笔原父 wait。** 最后的具名 launch-after/wait 控制收据引用 current-control；不得反填启动前签件。见 §8。

### 0.1 路径缩写（下文“文件:行”的解析表）

以下均以本工作区实际文件为依据，不能误用项目根另一个 `a7-candidate/` 骨架替代证据根。

| 缩写 | 实际路径 |
| --- | --- |
| REPO | `/home/hatch/workspace/projects/LevNote` |
| E | `REPO/.localtools/bodhi-continuation` |
| R | `E/a7-validation6-fix6-20261125-02/receipts` |
| W20 | `R/corrections/FIX21-ENTRY-WIRING-20` |
| W21 | `R/corrections/FIX21-ENTRY-WIRING-21` |
| PA | `R/corrections/FIX20-FORMAL-PA-02` |
| W19 | `R/corrections/FIX21-ENTRY-WIRING-19` |
| R20 / R22 | `E/a7-candidate/fix6-validation6-attempt2-rereview20.md` / `fix6-validation6-attempt2-rereview22.md` |
| X61 | `E/a7-candidate/x61-launch-authorization-20261128.md` |
| RUNBOOK | `REPO/a7-candidate/x61-launch-control-runbook-20261128-rev1.md` |
| WB | `R/controller-evidence/witness-batches-20261127/FIX21-W02-20261127T154700Z-d38b233414bc` |
| OLD-CONTROL | `E/a7-candidate/fix6-validation6-control-receipt.md` |
| FROZEN-WAIT | `R/revision06-rebinding-02/runtime-view-09/freeze/external_wait_record.py`（所读冻结样本；启动日仍以本调用实际选择的工具 pin 为准） |

### 0.2 已接受源码身份与实际读到的常量

| 对象 | 本次实读字节 / SHA-256 | 版本或职责 |
| --- | --- | --- |
| `W20/entry_wiring.py` | 75,713 / `54cf8d195dd9a8641ec77f45b0d46069e34fca65ba598a0f6f34d73b657c6eb2` | `VERSION='FIX21_ENTRY_WIRING_V5'`，不是 root/current 件级版本。`:20` |
| `W21/launch-runtime.py` | 5,990 / `19345b4d741de0bf729e5809934bb2db663f2efede4e836f30cefd0e5e7c8d23` | 正式 launcher。`R20:7` 接受此字节。 |
| `W21/e6lib.py` | 19,638 / `9c2b98c514881b811bdf2588ec3a47d267c1a223dc5cbb7c6bad1eeb9075f81e` | `GEN='R18_E6_REVISION06_REBINDING07'`，`:14`；通用 pin、身份及挂载核验，不定义 root/current schema。 |
| 原生 PA 合同 | `version='FIX20_PA_CONTRACT_V1'`，`mode='host-65534'` | `W20/entry_wiring.py:1099–1105`；不是 root-release 的 version。 |
| 原始 D 文档 | `version='FIX21_ORIGINAL_D_V1'` | `W20/entry_wiring.py:1035–1067`。 |
| static selection | `version='FIX21_STATIC_SELECTION_V1'` | `W20/entry_wiring.py:1106–1110`。 |

本次另比对 W21 `host-run-01/{e6lib.py,launch-runtime.py}` 与 R22 成功调用回收的 `recovered/w21/instances/formal-contract-01/control/` 同名件，长度和 raw hash 全同上述值。R22 成功调用的原生合同实际也是 `FIX21_ENTRY_WIRING_V5` / FORMAL / 固定 layout。R22 成功调用路径：`R/controller-evidence/formal-contract-consumption-FIX21-20261127T203306Z-8905e8c45892/`；接受出处：`R22:7–15,23,27`。**本报告引用该调用以核形态，不继承其过期 D 或 inode。**

## 1. pin 的准确形态、来源与信任边界

### 1.1 生产授权使用原生九字段 pin

`W20/entry_wiring.py:395–411`：

| 字段 | 类型/含义 | 核对方式 |
| --- | --- | --- |
| `path` | 字符串，消费者实际固定路径 | 不换为归档路径、源路径或“能读到的相同文件”。 |
| `bytes` | 整数，raw 字节数 | 从稳定读取的原始字节重算。 |
| `sha256` | raw SHA-256 十六进制串 | 不是 canonical hash。空白、尾 LF、键序变化也会改变它。 |
| `mode` | 四位八进制字符串，例如 `"0644"` | 来自 `stat.S_IMODE`，不写整数 644。 |
| `uid` / `gid` | 整数 | 实际对象 owner。 |
| `mtime_ns` | 整数 | 纳秒，不换算为秒/字符串。 |
| `dev` / `ino` | 整数 | 实际对象身份；同内容副本不能冒充同一 inode。 |

`checked()` 要求 key 集合**恰为这九项**，逐字段完整相等，并复核 raw hash，失败见 §7。root/current 中引用的 pin 与代码构造的九字段字典直接比较，因此不要塞进 `type`、`canonical_bytes`、`canonical_sha256` 或 ctime。E6 的 `pin()` 则另有 `type`，JSON 可另有 canonical 两项；其 `check()` 按完整 expected 核验，不能擅自用 E6 扩展 pin 替代上述九字段。来源：`W21/e6lib.py:39–101`；PA 自身 pin 也为同九字段：`PA/pa_common.py:89–104`。

### 1.2 引用图与实际读取规则

```text
Root root-release
  contract_pin ───────────────→ 本调用 BASE/pa-contract.json（CP）
  static_selection_pin ──────→ CP.entry_wiring.static_selection_pin（SP）
  deadline_source_pin ────────→ CP.deadline_source（DP）→ original D / origin

Bodhi current-control
  contract_pin / static_selection_pin / deadline_source_pin → 同 CP / SP / DP
  root_release_pin ──────────→ pin(正式 AUTH/root-release.json)

H run-config.grant = {release: pin(正式 root), current_control: pin(正式 current)}
  → M 在 verify_pa_handoff 再与当下正式路径 pin 全等核对
  → 运行后 launch-after/wait 控制收据引用启动前 current-control pin
```

出处：`W20/entry_wiring.py:1281–1285,1311,1323–1324`、`PA/e6-host-controller.py:309–324,44–55`、`RUNBOOK:85–89,261–267`。两件无自引用 pin；root 也不应预填尚未签出的 current-control pin。后来的文件不能反写进旧 root/合同来闭环。

**信任不是一个 JSON status 或任意 signature 字符串。** 生产代码的说明是 protected-source attestation：由生成器写域之外的具名控制方发布，固定 root-owned、不可组/其他人写、只读私有挂载来源。没有密码学签名算法、证书或公钥验证；额外写 `signature` 不能代替 Root/Bodhi 实际具名签发及受保护发布。`W20/entry_wiring.py:1259–1273`。

## 2. 固定发布路径、原件与别名

`W20/entry_wiring.py:123–137`、`X61:9–17,27`：

| 名称 | 准确路径/要求 |
| --- | --- |
| BASE | `/run/levnote-e6/FIX21-ENTRY-WIRING-01` |
| 合同消费者路径 | `BASE/pa-contract.json` |
| AUTH | `/run/levnote-e6-authority/FIX21-ENTRY-WIRING-01` |
| root-release 正式发布路径 | `AUTH/root-release.json` |
| current-control 正式发布路径 | `AUTH/current-control.json` |
| D 正式发布路径 | `AUTH/original-deadline.json` |
| E6 实例控制别名 | `/run/levnote-e6/FIX19-E6-ENTRY-01/control`；launcher 在该处。 |
| CASE | `/var/lib/levnote-controller/FIX21-ENTRY-WIRING-20/<call-id>/`，本调用 material/合同生成域。 |
| X61 签件原件归档 CONTROL | `EPI/control/`，其中 `EPI=E/a7-validation6-x61-20261128-01`；**该 CONTROL 不挂载**，与上行 E6 实例控制别名不同。 |

`entry_wiring.layout.release/current` 是准确键名，不是 `root_release_path` / `current_control_path`。原生合同 `main_argv` 精确含 `--root-release AUTH/root-release.json --current-control AUTH/current-control.json`；生产 launcher 的 CLI 不允许换源。`W20/generate-instance.py:221–243`、`W20/entry_wiring.py:1111–1116`、`W21/launch-runtime.py:61–65`。

别名指 **bind 发布所见的固定逻辑路径**，不是 symlink。发布须满足：

- 叶文件及全部祖先无 symlink，`st_uid==0`，`mode & 0022 == 0`；叶是稳定可读常规文件。`W20/entry_wiring.py:324–392,547–552`。
- 文件系统观察为 read-only；用打开对象的 fdinfo `mnt_id` 定位实际 mountinfo 行，该行含 `ro`、无 `shared:` / `master:`，取样前后 mountinfo 不变。`W20/entry_wiring.py:553–570`。
- 两件、D、合同引用的 deadline source 和 origin receipt 都要满足 protected。不是只把 AUTH 目录 chmod 就够。`:1269–1273`。
- **发布副本推荐 `root:root / 0644`，保护祖先通常 `0755`**，以便真实 M=65534 读取。区分：`protected()` 本身只强制 uid=0、无 0022，不单独强制 gid=0 或 mode=0644；“0644/0:0”是与现有发布方式一致的可读部署选择。实际 mode/uid/gid 仍进入发布 pin，不能用推荐值代替实测。
- X61 已指定签件原文先入 CONTROL、按合同路径发布；**没有从已读接受件找到这两件的唯一物理 backing 文件名、逐条挂载脚本或 CONTROL→AUTH 必须同 inode 的规定**。不要宣称它们属于 PA 八件发布收据或 E6 十三挂载行。具体落地及碰撞策略见 §6、§9。

## 3. root-release 字段级清单、Root 请求模板及收到后的核验

### 3.1 Root 签件原文必须包含的 8 项

下表既是准确形态，也是控制方收件后逐字段核对表。CP 必须是**本调用实际发布合同**的完整九字段 pin；SP、DP 从该 CP 所指合同实读取得，不能由待验 root 自报反推。

| 字段 | 必须值/绑定对象 | 收件后核验 | 源码 |
| --- | --- | --- | --- |
| `status` | `"RELEASE"` | 精确字符串；不能是准备状态或 witness/proof 状态。 | W20 `entry_wiring.py:1276–1279` |
| `purpose` | `"FORMAL"` | 与固定 layout.purpose 一致。 | 同上 |
| `authorize_pa_topology` | JSON 布尔 `true` | 代码用 `is True`；不能用 1 或字符串。 | `:1281` |
| `contract_pin` | CP，完整九字段对象 | 先稳定回读 BASE 合同，逐字段核 CP，再与 Root 对象比较；检查实际原生 version/mode/purpose/call/layout。 | `:1090–1105,1281` |
| `static_selection_pin` | 合同 `entry_wiring.static_selection_pin`（SP） | 与合同逐字段全等，再按 SP 路径实读查 pin。不是只看静态表 hash。 | `:1093,1283` |
| `deadline_source_pin` | 合同 `deadline_source`（DP） | 与合同逐字段全等，再按 §5.2 核原始 D。 | `:1035–1067,1284` |
| `signer` | `"LevNote Root"` | 精确字符串；Root 本人签发的可核来源另留原文及交付链。不能以客户端名/未知模型名替代。 | `:1286–1289`；X61 `:27,29` |
| `call_id` | 合同 `entry_wiring.call_id` | 与本调用记录、合同和后续 current-control 完全相同。正式生成器格式为 `FIX21-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{12}`。 | `:1289`；`generate-instance.py:327` |

**root-release 无代码必需的 `schema/version`、`issued_monotonic`、`expires_monotonic`、`launch_date_utc`、root boot 或独立 D 数值字段。** 不可把它描述成有固定 TTL 的票据；它通过 CP/SP/DP 绑定本调用，D 的有效性由消费者另查，current 的过期上界也必须不晚于 D。额外审计字段如需加入，应由 Root 明确确认并签入原字节；不能由发布者在签后补字段或重排版。`W20/entry_wiring.py:1259–1311`。

### 3.2 致 Root 的 root-release 签发请求（未发送模板）

控制方只填下面三处输入：call-id、合同完整 pin、root-release 发布路径。其余 pin 由 Root 从该实际合同实读提取，不要求控制方手抄，不填未来结果。

```text
致 LevNote Root：请为 X61 启动日正式轮签发本调用的机器消费 root-release。

call-id：<填本调用 call-id>
实际 FORMAL 合同完整 pin（原样嵌入九字段 JSON 对象）：
<填 {path,bytes,sha256,mode,uid,gid,mtime_ns,dev,ino}，不得缩写>
root-release 正式发布路径：<填完整绝对路径>

依据：X61 启动授权原文
.localtools/bodhi-continuation/a7-candidate/x61-launch-authorization-20261128.md
的签署分工；第二十二审接受的 W20/W21/S354 规则保持。

请先独立回读上述实际 pin 所指合同并逐字段核对；合同应为
FIX20_PA_CONTRACT_V1 / host-65534，entry_wiring.purpose=FORMAL，
entry_wiring.version=FIX21_ENTRY_WIRING_V5；call_id 与本请求一致，
layout 精确为接受版固定 FORMAL。合同 path 必须是
/run/levnote-e6/FIX21-ENTRY-WIRING-01/pa-contract.json。
请从此合同实读其 static_selection_pin、deadline_source，核同调用
发布/封印闭包与原始 D 当前仍有效；不能批准模板、投影或旧调用。
请求的 root-release 发布路径须精确等于合同 entry_wiring.layout.release，
即 /run/levnote-e6-authority/FIX21-ENTRY-WIRING-01/root-release.json；
任一字段/现场前提无法核实时请拒绝或明确 UNKNOWN，不猜填、不延 D。

请返回由您具名签发、可作为文件原文保存的单一 JSON 对象，包含：
status="RELEASE"，purpose="FORMAL"，authorize_pa_topology=true，
contract_pin=上述实际完整 CP，
static_selection_pin=该合同 entry_wiring.static_selection_pin 的完整对象，
deadline_source_pin=该合同 deadline_source 的完整对象，
signer="LevNote Root"，call_id=本调用 call-id。
接受生产代码未定义/检查这两件的 schema/version，不请您猜造版本标签。

签件原文字节将 create-only 留在本调用 CONTROL，按合同固定路径只读私有发布。
控制方会另测发布对象 pin，并仅由 Bodhi 在现场门全过、正式 child 创建前
签 fresh current-control，引用从正式发布路径实读的 root-release pin。
双方不代签；本请求不请您代签 current-control，也不声明链已启动或 PASS。
如返回拒绝、未知、D 已到或签件与实际合同不符，控制方停止并封存。
```

Root 收件前的合同核验不能以“生成器 stdout 的 hash 相同”代替发布 pin 和闭包核验。生成规则明确 `native_contract_authority="NONE_UNTIL_INDEPENDENT_ROOT_AND_BODHI_SIGN"`，不能把该值改成某个 admitted=true 来通行。来源：`W20/generate-instance.py:210–246,326–370`、`R22:9–15`。

### 3.3 控制方收到 Root 原文后的步骤

1. 核交付来源确为 LevNote Root 的本调用签件，保存原文及交付上下文；核 §3.1 八字段，不把治理裁定/X61 授权文书转抄成生产 JSON。`signer` 字符串本身不足以证明实际签发者。
2. 原样、create-only 存入 X61 CONTROL 的具名新文件，例如 `CONTROL/root-release.json`。这个文件名是本报告建议，不冒充源码规定；遇已存在保留并停止，不覆盖。原文存储可用私有 `0600`；不要让低权限 M 直接读 CONTROL 来绕过固定发布。
3. 核 raw JSON：重复键拒绝、NaN/Infinity 拒绝、raw bytes/hash 保留；再核合同 CP/SP/DP 的稳定读取和本调用 D。表中值相等仅完成内容检查，尚不代表已正确发布。来源：`W20/entry_wiring.py:308–321,340–411`。
4. 由获准发布方将**相同原文字节**按 §2/§6 发布到合同 `layout.release`，保存原件 pin、发布 backing pin、正式路径 pin 及映射关系。复制件可以有不同 dev/ino/mode；不得把 CONTROL 副本的完整 pin 写进 current-control。
5. 从正式路径重新稳定读取 root-release，核 raw bytes/hash 与 Root 原件相同，重新逐字段核 §3.1；核 protected、真实 M 可读、mountinfo 稳定。签前或发布后任何改变均重核；签后不得“修 JSON”。
6. 将**正式路径此刻九字段 pin**交给 Bodhi 用作 `root_release_pin`。root 生成、复制、chmod、chown、挂载、回读都应在 fresh current 签发前完成，避免签完后才改变其所引用的对象。

## 4. 历史实例：哪些能参考、哪些不能继承

### 4.1 未找到已接受的生产 FORMAL root-release.json

本次在可读的 `E` 证据树检索了 root-release/current-control 命名的 JSON/文本及 corrections Python，读到了大量见证件；未发现可认定为已接受生产授权的 FORMAL root-release 实物。检索有不可遍历的旧运行输出/pycache，故“仓库外、不可读域是否另有正式签件”为 **UNKNOWN**，不能从检索无命中证明全局不存在。R22 明确“未签生产授权”；X61 又要求启动日实际合同生成后才请 Root 签，足以说明不能拿 R22 的合同或治理 RELEASE 当现成生产签件。来源：`R22:3,29,33–36`、`X61:3,12,27`。

### 4.2 已接受见证批次内的 root-release / current-control 实物

`R20:25` 接受 X107 的 `FIX21-W02-20261127T154700Z-d38b233414bc` 35/35 及批次 PASS。其正格样本：

- root：`WB/M-positive/authority/root-release.json:1–40`。
- current：`WB/M-positive/authority/current-control.json:1–100`。

root 顶层字段清单正是：`authorize_pa_topology, call_id, contract_pin, deadline_source_pin, purpose, signer, static_selection_pin, status`，无 version/schema。实际 `purpose="WITNESS_ONLY"`、`status="FIX21_WITNESS_RELEASE_NOT_AUTHORITY"`、`signer="WITNESS_ROLE_ROOT"`，call 为 `WITNESS-M-positive`；三个 pin 各为九字段。current 的 16 项与 §5.1 相同，但 status 是 `FIX21_WITNESS_CURRENT_NOT_AUTHORITY`、signer 是 `WITNESS_ROLE_CONTROLLER`，namespace、boot、PID 等均为该历史见证现场值。**接受的是见证机制和该批证据，不是生产 RELEASE 效力；不能仅替换 status/signer 就复用。**

生成形态来源：`W19/witness-run.py:231–263`。它在 witness mint 中采用 `expires=min(D,now+120)`；这 **120 秒只属于见证生成策略，不是 FORMAL 验证器的固定 TTL**。

### 4.3 既有 controller 具名记法

`OLD-CONTROL:1–13` 是 2026-11-24 19:47 CST 的 Markdown 收据，标题“控制方 Bodhi”，末行“签署：控制方 Bodhi”。这是历史署名写法参考，**不是 §5.1 的 JSON schema，也不能作为 2026-11-28 新调用 fresh 收据**。生产 JSON 要求 `signer` 精确为 `"Bodhi"`；`controller_identity` 是进程身份对象，不是 `"Bodhi"` 字符串。来源：`W20/entry_wiring.py:1286–1301`。

## 5. current-control 签署规程

### 5.1 必需的 16 项顶层字段与回读核对表

| 字段 | 内容组装与回读核对 | 源码 |
| --- | --- | --- |
| `status` | 精确 `"CURRENT_CONTROL_SIGNED"`。 | W20 `entry_wiring.py:1276–1279` |
| `purpose` | 精确 `"FORMAL"`。 | 同上 |
| `contract_pin` | 与 Root 及实际 BASE 合同九字段 CP 全等。 | `:1281–1282` |
| `root_release_pin` | 从 **AUTH/root-release.json** 稳定实读的九字段 pin，path 也必须是该固定路径；不是签件原文归档 pin、proof grant pin 或治理文书 hash。 | `:1282` |
| `static_selection_pin` | 与 root 同字段及合同 SP 完全相等。 | `:1283` |
| `deadline_source_pin` | 与 root 同字段及合同 DP 完全相等。 | `:1284` |
| `signer` | 精确 `"Bodhi"`，由 Bodhi 实际签发。 | `:1286–1289` |
| `call_id` | 与 root、合同 entry_wiring.call_id、本调用记录一致。 | `:1289` |
| `boot_id` | 实际 `/proc/sys/kernel/random/boot_id`。 | `:1290–1293` |
| `namespaces` | 实际 `{user,pid,mnt}` 三条 namespace symlink 字符串，完整字典应与消费时 context 全等。 | `:483–505,1291` |
| `uid_map` | 实际 `/proc/self/uid_map` 原字符串，保留空白/换行。 | `:499,1292` |
| `gid_map` | 实际 `/proc/self/gid_map` 原字符串，保留空白/换行。 | 同上 |
| `launch_date_utc` | 签发/消费所在 UTC 日 `YYYY-MM-DD`；不是 CST 日期。临跨 UTC 午夜时须特别复核。 | `:1294–1296` |
| `issued_monotonic` | 现场门全过后签发瞬间的 CLOCK_MONOTONIC 秒，有限 JSON 数字；消费时 `issued <= now`。 | `:1295`；时机见 X61 `:27` |
| `expires_monotonic` | 本调用原 D 内的明确有限数值；消费时 `now < expires <= D`。不得通过重签延长 D。 | `:1296` |
| `controller_identity` | 已存在、随后 exec 为 H 的真实控制进程身份。至少有整数 `pid,starttime` 与 `boot_id`；存活坐标一致，并为消费进程自身或其最多八次循环核到的祖先。优先记录下面的完整 context。 | `:1297–1310`；`entry-controller.py:37–43` |

完整 context 既有写法（W19 见证与 WB current 采用它，值一律现场实读）：`pid,ppid,pgid,sid,starttime,boot_id,namespaces,uid_map,gid_map,uid,gid,groups,caps,nspid,no_new_privs`。其中 `uid/gid` 是 `/proc/status` 四数数组，`caps` 有 `CapInh,CapPrm,CapEff,CapAmb,CapBnd`，`nspid` 为数组。来源：`W20/entry_wiring.py:483–505`、`W19/witness-run.py:237–249`。另有本地模型只记录 `pid/starttime/boot_id`：`W19/local-controls.py:145–153`。这说明三坐标是本生产函数的最低消费要求，完整 context 更利于审计；不是让现场省略治理要求。

**不要预填未来 child 的 PID，不要把宿主 Bodhi 的进程、M 的 PID 或 supervisor 的 PID 随意混为 H。** 生产入口有意通过 exec 保留已签 H 的 PID/starttime；另起不相关 H 会在祖先核对失败。FORMAL 的 `layered(layout)` 为 false；`LAYER_AUTHORITY_H_MISMATCH` 是 witness layered 附加分支，不是 FORMAL 新必填字段要求。来源：`W20/entry-controller.py:37–43`、`W20/entry_wiring.py:828–829,1028–1032,1297–1310`。

### 5.2 fresh、D 与现场时机：代码要求和治理要求分别核

**机器强制：**

- D 来自合同 DP 固定路径，版本 `FIX21_ORIGINAL_D_V1`、FORMAL、同 call、`clock="CLOCK_MONOTONIC_SECONDS"`、同 boot；budget_source_pin/rules 与 static 相符。bounds 非空、每项 D 有限数字、kind 精确 `CONTROLLER_INVOCATION_OUTER`、origin 一致。`D=min(bounds[].D)`。
- `origin="X61_NAMED_CONTROLLER_ORIGINAL_CALL_RECEIPT"`；origin_receipt_pin 与合同 deadline_origin_receipt_pin 全等；origin call/boot/purpose/original_D/issued/budget_pin 与 deadline 一致。deadline `issued_monotonic` 为有限数字且 `<D`，消费时 `deadline.issued <= monotonic_now < D`。
- current 同 UTC 日、同实际 boot/namespaces/maps、已签 H 坐标存活/祖先，且 `current.issued <= now < current.expires <= D`。来源：`W20/entry_wiring.py:1035–1077,1290–1310`。

**代码没有单独检查的项目：** current 的最大年龄、固定 120 秒 TTL、`current.issued >= deadline.issued`、root 的签发时间/过期字段、件级 schema/version，以及具名签署者是否真正握有锁/已核全部现场门。不能把“代码没挡住”解释为可忽略治理条件。`current.issued` 源码也没有独立有限数/严格类型谓词，因此签署规程明确要求有限数字，不利用 bool 或不合业务的数值绕比较。

**治理必须：** `R22:35–37`、`X61:25–27` 与 `RUNBOOK:62–89,93–102` 共同要求现场门全过，固定获准对象及原始 D，在同控制调用内完成 bind→复核→签发→启动；重启、输入变化、槽移交、新排队或无法维持归属时原 fresh 不能沿用。现场门材料至少包括：

- 治理 RELEASE 原件及独立 X61 启动授权的路径/raw pin，最终 seal raw/canonical，实际 input/freeze/tool/env 消费闭包。
- 源/目标分账的 17,494 项映射核验及目标独立 dev/ino/封印，最终支持树、现场探针和真实权限准入。
- UTC/CST（CST=UTC+08:00）、VM/hostname/boot、monotonic 及单位、身份/groups/session 创建配置。
- 写者/formatter/排队关闭 ACK、Go/validator 唯一串行槽和持有者坐标、同调用 mountinfo/bind 归属。
- 容量/inode、未消费输出、首次排他创建条件、监督/接管/外部 wait 与收尾责任链。

这些治理字段的统一 JSON 键名/完整件级 schema **UNKNOWN**；现有手册规定的是内容和证据绑定要求。可另立具名、带 pin 的签署附件/索引并由 Bodhi 确认绑定，不能把本报告自拟的键冒充已接受常量。生产必需 16 项仍须直接放在机器消费对象顶层。

### 5.3 Bodhi 组装、写入与回读顺序

1. 核 §5.2 现场门全过，所有者和原 H 坐标已固定；缺项、FAIL、UNKNOWN 立即停。此时不得声称未来 child 身份或 PASS。
2. 从本调用固定 BASE 合同实读 CP，提取 SP/DP，核 D 尚有效；从正式 AUTH/root-release.json 实读原字节及发布 pin，逐项核 §3.1，先完成全部发布/哈希/闭包工作。
3. 按 §5.1 组装 16 项和具名现场附件；`signer="Bodhi"` 与进程身份对象分开。签发时才取 UTC 日、`issued_monotonic` 和不晚于原 D 的 expires；生产 TTL 未规定，须由本调用控制依据确定，不能照抄 witness 的 now+120，也不能重新计 D。
4. Bodhi 具名确认原文后，create-only 写入 X61 CONTROL 的新原件，例如 `CONTROL/current-control.json`（建议文件名，不是源码常量）。保留字节、raw pin、签署时间与来源；无覆盖，无签后补字段。
5. 原样按 §2/§6 发布到合同 layout.current；从该**正式路径**回读 raw 字节、九字段 pin、全部 16 项及附件绑定，再核 root 发布 pin 未变、protected、D 与 freshness、H 身份、namespace/maps、未消费输出及 bind/mountinfo。
6. 现有 `entry-controller.py` 默认检查是 `authority=False`，**它的默认“CHECKED”不证明两件授权已验证**。实际授权门由原 H 的 `validate_contract(FORMAL,authority=True,phase='H')` 核；它返回后才由正式入口 exec 不变的 PA H。需要单独核授权时只能调用既有校验函数并停止于返回，不能把 CLI 的 `--execute` 当成“只校验授权”的开关。`W20/entry-controller.py:33–43`。
7. 从签发至实际创建 child 维持同调用归属、对象不变和剩余预算；启动事实及后续 wait 另建后继收据引用发布 current pin。默认不修改旧签件、不续原 D、不在已消费域重试。`RUNBOOK:85–102,269–279`。

## 6. 发布实施规程及未规定部分

**源码规定的终态已经明确：** 原文在 CONTROL；两件分别在 §2 固定 AUTH 路径，常规文件、稳定读取、root-owned、不可组/其他人写、消费者可读、私有只读 mount；root 发布稳定后再取其正式 pin 并签 current。`X61:15,27`、`W20/entry_wiring.py:547–570,1267–1285`。

以下是控制方可审阅的落地规程，**不是已接受的新发布脚本**：

1. CONTROL 不挂载。为发布准备独立新 backing 副本（可选择本调用 CASE 下独立 authority 发布子域，准确名称由现场发布计划明确），保留 Root/Bodhi 原文字节；设置最终可读权限/owner 后记录 pin。
2. 在获准私有 namespace 中，将新 backing 发布到合同规定 AUTH 文件路径；按既有 bind 发布纪律确认 private、ro，回读实际对象而非仅信任 mount 命令退出。保留每条 argv/exit/双流和 mountinfo/fdinfo。**不要求使用 symlink，且 symlink 会被拒绝。**
3. 若 AUTH 因原始 D 发布已是只读目录，不得临时 remount rw 或叠盖以“加两个文件”。须在正式调用构建计划中预先安排 root/current 的后续排他发布、D/origin 的保护与可达；精确挂载拓扑需现场审阅。若现状无获准安全路径，记 UNKNOWN/BLOCKED，不能发明绕过方案。
4. 原件→发布 backing→正式路径分栏记账。若 bind 同物，除 path 外 pin 元数据应一致；若复制，新 dev/ino 是新副本身份，独立记录，不能以源替目标。签发前可把已知 backing→目标映射列入控制记录，但 current.root_release_pin 只能由最终正式路径实读取得。
5. 发布之后不得改内容、chmod/chown/mtime、替换 inode、切 mount 或重写 JSON。正式 current 被 H 记入 run-config.grant 后，其 pin 也成为 M handoff 的比较值；即便改后仍“语义相同”也不是原签件/原 grant。

**重要边界：** PA 八件的 `FIX21_PUBLICATION_RECEIPT_V1` 只列 PA 六件及 entry_wiring/entry-controller；`ENTRY_MEMBERS` 也不含两件授权。E6 的十三挂载表是实例 control 及 backing/alias 的运行结构，不自动覆盖 AUTH。把 root/current 放进 BASE/pa 会破坏闭包。来源：`W20/entry_wiring.py:120–137,575–586,1193–1206,1225`、`W21/e6lib.py:382–388`。

## 7. 消费顺序、失败 token 与失败含义

### 7.1 从 H 到 launcher/M：不是只在启动前查一次

| 顺序 | 消费点及动作 | 出处 |
| --- | --- | --- |
| 1 | 固定 entry-controller 自身/桥 protected bootstrap；H 调桥 `validate_contract(FORMAL,authority=True,phase='H')`。先读 CP/static，核版本/域/layout/argv/PA/依赖/probe逆向 pin/正式发布与只读闭包，再在函数尾核原 D→两件 authority。 | W20 `entry-controller.py:19–43`；`entry_wiring.py:1080–1132,1176–1256` |
| 2 | H 保持同 PID exec `/pa/e6-host-controller.py`；PA 原生 validator 再读两件、CP、D，产出 grant 两个正式路径 pin，保存到 run-config；之后才创建拓扑。 | W20 `entry-controller.py:37–43`；PA `e6-host-controller.py:280–346,28–68` |
| 3 | 被 P 创建的 M 执行正式 launcher。先核 CLI 的两件路径，再核固定入口、seal/e6lib、身份、十一件 control pin、真实 mounts 与 verifier；此时尚未由 JSON 字段给执行权。 | W21 `launch-runtime.py:54–109` |
| 4 | launcher 调 `authorized_exec` → `validate_contract(...authority=True,phase='M')`。早期有一次 D→authority preflight；通过后仍核依赖与发布全闭包，尾部**再次** D→authority 最终复核，不用早期 PASS 替最后一次。 | W21 `launch-runtime.py:42–50`；W20 `entry_wiring.py:1133–1172,1176–1244` |
| 5 | M 核未消费输出/cwd/身份；`verify_pa_handoff` 核 PA 配置及 grant root/current pin 与当下正式路径全等；经原生 enrollment ACK 后 `exec_finalizer` 再查身份/cwd/输出，以同 M PID exec F。 | W20 `entry_wiring.py:1245–1256,1314–1348,1351–1368` |

`M_AUTHORITY_PREFLIGHT_RESULT` / `M_AUTHORITY_FINAL_RECHECK_RESULT` 是观察事件，不是签件 status。M 的首次 PASS 可能在耗时闭包检查后过期，末次仍会拒绝；预算必须覆盖全过程。默认 launcher 不带 `--execute` 只做 prepared inspection，不核两件，也不授予运行权。`W21/launch-runtime.py:92–109`。

### 7.2 两件 authority 的全部直接语义失败 token（按代码顺序）

两件是**联合校验**，不是“完整查 root 后才打开 current”。先确认两件存在，protected 顺序为 release→current→deadline→DP→origin，接着 decode root 和 current，再依次核下表。任意读取/保护错误可更早退出。

| 顺序 | 精确 token | 触发条件/字段 | 文件:行 |
| --- | --- | --- | --- |
| A1 | `NONSTART_INSTANCE_CANNOT_EXECUTE` | purpose 不是 FORMAL/WITNESS_ONLY；review 不能执行。 | W20 `entry_wiring.py:1266` |
| A2 | `EXACT_ROOT_RELEASE_AND_FRESH_CURRENT_CONTROL_REQUIRED` | 任一正式 root/current 路径不存在。 | `:1267–1268` |
| A3 | `AUTHORITY_DOMAIN_MISMATCH` | root/current status 组合不对，或两件 purpose 与 layout 不符。 | `:1274–1279` |
| A4 | `AUTHORIZATION_SELECTION_MISMATCH` | root authorize 不为 true；任一 contract_pin 不为 CP；current.root_release_pin 不等于实际正式 pin；root/current SP 或 DP 与合同不符。 | `:1281–1285` |
| A5 | `NAMED_SIGNER_OR_CALL_MISMATCH` | root signer 非 LevNote Root、current signer 非 Bodhi、任一 call_id 不等于合同。 | `:1286–1289` |
| A6 | `CURRENT_CONTROL_CONTEXT_MISMATCH` | current boot、namespaces、uid_map、gid_map 与消费现场不一致。 | `:1290–1293` |
| A7 | `CURRENT_CONTROL_EXPIRED_OR_NOT_LAUNCH_DAY` | UTC 日不等，issued 在未来，expires 已到/缺失，或 expires>D。 | `:1294–1296` |
| A8 | `CONTROLLER_IDENTITY_NO_LONGER_LIVE` | 可读的实际 H pid/starttime/boot 与签入坐标不一致。 | `:1297–1301` |
| A9 | `CONTROLLER_ANCESTRY_MISMATCH` | 不是同 H，也不能在代码限定祖先循环中找到 H；或链提前到 ppid<=0。 | `:1302–1310` |

若 controller PID 已消失、不可读，或字段类型不合导致 Python 异常，可能先抛 `FileNotFoundError/PermissionError/KeyError/TypeError`，不保证总被归一成 A8。不可改写原错为预期 token。`LAYER_AUTHORITY_H_MISMATCH` 只在 witness layered 附加检查使用，`W20/entry_wiring.py:828–829,1030–1032`。

### 7.3 每次 authority 之前的原 D 失败 token（逐项）

`W20/entry_wiring.py:1035–1077`：

| token | 含义 |
| --- | --- |
| `DEADLINE_PATH_MISMATCH` | 合同 DP.path 不是 layout.deadline。 |
| `DEADLINE_PIN_MISMATCH:<path>` | D 文件实际九字段不符；其通用 pin/读取错误另见 §7.4。 |
| `DEADLINE_PROVENANCE_MISMATCH` | D 文档 version/purpose/call/clock/boot 不符。 |
| `WRONG_D_BUDGET_SOURCE` | budget pin/rules 与 static 不符。 |
| `DEADLINE_UNKNOWN` | bounds 空、D 非有限数字、kind/origin 不符。 |
| `WRONG_D_ORIGIN` | 非规定原始 receipt origin，或 origin pin 与合同不符。 |
| `D_ORIGIN_RECEIPT_MISMATCH` | 原 receipt call/boot/purpose/original_D/issued/budget pin 不一致。 |
| `D_ISSUANCE_MISMATCH` | deadline issued 非有限数字或不早于 D。 |
| `ORIGINAL_D_EXPIRED` | now 不在 deadline.issued<=now<D；不是只有“到期后”这一种触发。 |

origin receipt 的 `checked()` 使用默认 `PIN_MISMATCH:<path>`，不是把所有来源错误都叫 DEADLINE_PIN_MISMATCH。

### 7.4 两件读取、pin 与受保护发布失败 token（逐项）

| token/异常 | 对应检查 | 文件:行 |
| --- | --- | --- |
| `ABSOLUTE_CANONICAL_PATH_REQUIRED` | 目录路径必须绝对、无 `..` 且符合规范表示。 | W20 `entry_wiring.py:324–327` |
| `REGULAR_FILE_REQUIRED:<path>` | 读取叶必须普通文件。 | `:340–362` |
| `READ_DRIFT:<path>` | 同 fd 前后及路径复读的 dev/ino/mode/owner/mtime/ctime/size 不一致。 | `:365–376` |
| `INCOMPLETE_PA_PIN` | `checked()` 的 expected key 不是恰好九字段。 | `:402–404` |
| `PIN_MISMATCH:<path>`（或调用方指定前缀） | 完整 pin 不同。 | `:402–409` |
| `REREAD_DRIFT` | read 字节与 expected raw hash 不一致。 | `:410` |
| `DUPLICATE_JSON_KEY:<key>` | 重复 JSON 键。 | `:308–316` |
| `NONFINITE_JSON:<literal>` | JSON NaN/Infinity 等非有限常量。 | 同上 |
| `UNPROTECTED_AUTHORITY_OR_PUBLICATION:<path>` | 叶/祖先 symlink、uid非0或可组/其他人写。 | `:547–552` |
| `PUBLICATION_NOT_READONLY:<path>` | statvfs 不为只读。 | `:553–554` |
| `PROC_FDINFO_MOUNT_ID_MALFORMED` | 打开对象 fdinfo 缺有效 mnt_id。 | `:561–563` |
| `PROC_MOUNTINFO_MALFORMED` | mountinfo 必需结构错误。 | `:465–474` |
| `PROTECTED_PUBLICATION_MOUNT_NOT_PRIVATE_RO` | 对应 mount 行不唯一、非ro，或含 shared/master。 | `:477–480,565–569` |
| `PROTECTED_PUBLICATION_MOUNT_DRIFT` | 保护检查期间 mountinfo 改变。 | `:570` |
| `PROC_STAT_FIELDS_MALFORMED:<source>` | H/祖先进程 stat 不能可靠解析。 | `:436–443,512–520` |
| `PROC_STATUS_FIELDS_MALFORMED:<source>` | context 缺必需 proc status 字段。 | `:483–494` |
| 原生 OS / JSON 解码异常 | ENOENT/EACCES/ELOOP、非法 JSON、类型错误等；不统一包装成某一授权 token。 | `:308–316,324–392,483–520` |

root/current 的 `validate_authority` 直接 `read/decode`，不会对两件本身先调用 `checked(expected)`；上表 pin 错误还涉及 CP/SP/DP/源引用及控制方按表复验。两件实际 pin 在 A4、返回 grant、handoff 中比较，不能声称它们自带了一个受校验的自 pin。

### 7.5 launcher/原生 H 的前置与交接 token

以下是正式 launcher 到桥之前及 PA/交接与本两件直接相关的边界；E6 verifier 的其它产品/挂载/历史闭包 token 不属于新增 root/current schema。

| token | 检查位置/含义 |
| --- | --- |
| `EXACT_ROOT_RELEASE_AND_FRESH_CURRENT_CONTROL_REQUIRED` | launcher execute 缺两个 CLI 参数；W21 `launch-runtime.py:61–63`。 |
| `AUTHORITY_SOURCE_PATH_MISMATCH` | launcher 两件 CLI 路径非固定 AUTH；`:64–65`。 |
| `ENTRY_PATH_MISMATCH` | launcher 自身路径不对；`:66`。 |
| `ENTRY_SYMLINK`、`ENTRY_ANCESTOR_WRITABLE` | initial_read 叶/祖先 symlink 或 owner/mode 不符；`:22–26`。 |
| `CONTROL_FILE_POLICY_MISMATCH` | launcher bootstrap 读取的 control/桥文件必须 regular、0:0/0644；`:29–31`。这是代码文件的精确权限门，不要冒称 root/current 也在此处读取。 |
| `BOOTSTRAP_READ_DRIFT` | bootstrap 稳定读取失败；`:34–36`。 |
| `PREPARATION_HAS_NO_AUTHORITY` | seal.execution_authorized 必须仍为 false；不能改 true 伪造授权；`:67–68`。 |
| `SEALED_LIBRARY_BYTES_MISMATCH` | e6lib raw 长度/hash 与 seal 不符；`:69–72`。 |
| `ENTRY_SEAL_GENERATION_MISMATCH` | seal generation 不为 e6lib GEN；`:75`。 |
| `IDENTITY_MISMATCH`、`IDENTITY_MAP_UNAVAILABLE` | M 的真实 65534/groups/caps/maps 不符；W21 `e6lib.py:192–215`，launcher `:76–78`。 |
| `CONTROL_SEAL_CLOSURE_MISMATCH`、`CONTROL_PIN_PATH_MISMATCH`、`CONTROL_REREAD_DRIFT` | 十一件控制闭包、固定路径、复读不符；W21 `launch-runtime.py:79–85`。 |
| `INCOMPLETE_STRICT_PIN`、`PIN_MISMATCH:<path>:<key>` | E6 通用 pin 检查；W21 `e6lib.py:94–101`。不是九字段 PA pin 的报错格式。 |
| `WIRING_PROGRAM_PATH_MISMATCH`、`WIRING_PROGRAM_PIN_MISMATCH` | 只有 execute 分支装载固定桥时核 seal 桥 pin；W21 `launch-runtime.py:102–108`。 |
| `EXACT_ROOT_RELEASE_AND_CURRENT_CONTROL_REQUIRED` | 原生 PA H execute 缺两参数；**这里没有 FRESH 字样**；PA `e6-host-controller.py:309–311`。 |
| `AUTHORIZATION_OR_CURRENT_CONTROL_MISMATCH` | 原生 PA H 联合核 root status/authorize/CP、current status/root pin/CP/boot/expires/DP；`:312–323`。其门比桥窄，不能拿它替代桥的 signer/fresh/context 检查。 |
| `PA_HANDOFF_CONFIG_MISMATCH` | M 所见 mode/scenario/argv/cwd/DP/implementation 与合同不符；W20 `entry_wiring.py:1317–1322`。 |
| `PA_HANDOFF_GRANT_MISMATCH` | run-config.grant 两个 pin 与当下正式路径不符；`:1323–1324`。 |
| `OUTPUT_ALREADY_CONSUMED:<path>`、`DUPLICATE_OUTPUT_ROOT` | 授权后仍查输出不存在；包含 dangling symlink，不能以“有签件”越过；`:618–628,1245–1246,1359`。 |

正式 launcher 捕获异常通常 stderr `runtime launcher rejected: <Type>:<reason>`，若已取得身份还输出 status=REJECTED，最终 exit 120；entry-controller 失败前缀为 `entry controller rejected:`、exit 120。不要把上面的诊断 token 当作 JSON 签件字段或验收状态。`W21/launch-runtime.py:112–121`、`W20/entry-controller.py:46–51`。

## 8. 三份外部 wait 与两件的关系

准确角色为 **supervisor、chain、watchdog**。来自 `X61:7,25`、`RUNBOOK:205–267`，不是 root-release/current-control 两者各有一份 wait，也不是 PA 协议 `O0/O1/O2` 收养 wait。

| 记录 | 执行/签署要求 | 与两件的关系 |
| --- | --- | --- |
| supervisor-wait | supervisor 的真实原父保留可 wait 关系，不先 poll/wait/communicate；同父通过 execve 执行外部 wait CLI，带真实 PID/starttime/boot、`--require-parent`；通常上限30秒，再裁剪共同剩余预算。 | 是获准运行后真实子进程回收证据；不能在 fresh current 中预填 WAITED。 |
| chain-wait | chain 组外独立 CLI，真实身份，不强行 `--require-parent`；通常上限5秒，裁剪剩余预算。 | 非子可如实 UNKNOWN_NOT_CHILD，不替代实际父 wait。 |
| watchdog-wait | 同 chain 规则，独立角色和输出。 | 不能借 supervisor 或 PA wait PID 顶替。 |

三份原件 create-only，保存工具 pin、argv/env/cwd、stdout/stderr、真实工具 exit、起止 UTC/CST/monotonic、目标身份、status/terminal_status/wait_status/signal/wait_error、输出写入结果及回读 pin。supervisor/chain/watchdog 结果不得由工具 exit0 推定 WAITED，更不能推定目标 exit0；未启动就 NOT_STARTED，身份/亲子/超时未知照原件保留。最后 Bodhi 具名 launch-after/wait 控制收据绑定 **current-control 发布 pin、launch、三角色原件索引、版本关系、执行者/时间/boot、完整状态**。`RUNBOOK:209–213,237–267`。

**无反向授权：** 原生 root/current 验证函数不读这三份 wait；wait 工具本身也不读 root-release/current-control，不内置 `root_release_pin/current_control_pin` 字段。关联由外部控制收据/索引建立，不能往冻结 wait 输出补字段覆盖原件。示例工具源码：`FROZEN-WAIT:87–152`；最终字段/工具仍按启动日实际消费 pin 复核。

**不要混用同名 CLI：** `/pa/external_wait_record.py` 是 PA 六件之一，参数是 `--config/--pid/--starttime/--wait-deadline/--require-parent`，经原生 Client 发 `WAIT_EXEC_ENTERED/WAIT/P_DONE`；不是 RUNBOOK 三角色使用的 `--boot-id/--role/--wait-timeout/--output` 冻结工具接口。来源：`PA/external_wait_record.py:11–38` 与 `FROZEN-WAIT:87–105`。

## 9. UNKNOWN、现场核实方法与停止条件

| 未确定项 | 当前结论与现场查证办法 |
| --- | --- |
| `FIX2x_CURRENT_CONTROL` / root-release 件级 schema 常量 | **UNKNOWN（若另有外部格式规范）**；接受版 W20/W21 消费代码中未定义/未校验，不能猜版本。现场从本调用 CP→probe/seal→实际选中的 e6lib/bridge/launcher pins 逐项核接受字节，再只读检查其源码常量/字段读取；若有人要求另加版本，索取已接受规范准确路径/pin/裁定。未取得时按本报告实证的字段语义描述，不伪称某常量已接受。 |
| 是否存在其它已接受 FORMAL root-release 实例 | 本次可读证据范围内未找到；不可读域/仓库外为 **UNKNOWN**。由控制方给出声称实例的准确路径、raw/完整 pin 与接受裁定；核 status/purpose/signer/CP/D/发布来源。即使找到，也只能参考形态，不能复用旧调用。 |
| 两件物理发布 backing 的唯一名称、逐条挂载脚本 | **UNKNOWN / 接受源码未指定**；合同指定的是固定逻辑发布路径及 protected 终态，X61 指定原文入 CONTROL。控制方在新调用发布计划中列清原件→backing→AUTH、最终权限、只读目录后续加件办法、碰撞处理和挂载所有者；按 §6 实读。不得照搬 S354 “生产授权必须不存在”的非启动步骤后，私自解除 D 保护补件。 |
| 本次 call-id、CP/SP/DP、原始 D、root/current pin、H PID/starttime/boot、namespace/maps、UTC日、expires | 全部**启动日现场值 UNKNOWN**，本报告不预填。只从本调用实际原始 receipt、正式发布实物与内核读；不复用 R22 或 WB 例值。 |
| current 的生产 TTL、治理附件统一 JSON 键名 | **UNKNOWN / 无统一常量**；代码只给 expires<=D 的边界，手册规定现场内容而非唯一键集合。由控制方在本调用预算/签署计划中明确，Bodhi 具名确认；不从 witness now+120 推导生产期限。 |
| Root/Bodhi 的密码学签名载体/证书 | 已读代码**没有该验证机制**；实际具名签发的可核交付链与 protected-source 发布才是此实现的信任边界。若现场另要求密码学签件，索取其已接受格式/公钥/验证规则，不能用自造 signature 字符串代替。 |

现场任一 pin、来源、权限、mount、call、身份、时间或治理证据不符，保留原错及差异并停；源 st_dev 漂移只记录并停止，不自动重绑/更换 policy、seal、桥或来源。不得用本报告或一次“只读检查通过”替代授权和启动日现场门。出处：`X61:25–27`、`R22:35–37`、`RUNBOOK:62,85–89,269–279`。

## 10. 本次完成范围

已只读核对接受桥、launcher、e6lib、原生 PA H/pin、生成器、R20/R22/X61/RUNBOOK，读到接受见证批次的 root/current 实物，并核 W21 代码与 R22 回收代码 raw 身份。没有签署或发布两件，没有调用生产校验/执行入口，没有启动 child 或正式链，没有修改旧证据及产品源码。本报告中的模板未发送，现场步骤未执行；UNKNOWN 仍为 UNKNOWN。
