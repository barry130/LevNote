# S354 · 同一实例的正式合同消费证明 EXEC PACK

设计人：星驰；日期：2026-11-28。状态：**执行设计，未执行、未验收、NOT RELEASE**。

唯一目标是第二十一审第三节要求的「同一发布实例、未签生产授权的 `FIX20_PA_CONTRACT_V1`，由正式消费判据与独立读者双验」。W21 后继 policy/seal/真实别名绑定及阻断一主机证明已接受；本包不重做它们，也不从既有 PASS 推定本次新 inode 已通过。

## 0. 已读依据、入口和执行边界

本工作区的裁定与证据实际位于项目根下 `.localtools/bodhi-continuation/`；用户所称 `a7-candidate/…` 是该证据根的相对路径。以下变量固定此解析，禁止误用项目根另一个 `a7-candidate/` 骨架。

```bash
export S354_REPO=/home/hatch/workspace/projects/LevNote
export S354_EVIDENCE="$S354_REPO/.localtools/bodhi-continuation"
export S354_RECEIPTS="$S354_EVIDENCE/a7-validation6-fix6-20261125-02/receipts"
export S354_CORR="$S354_RECEIPTS/corrections"
export S354_W20="$S354_CORR/FIX21-ENTRY-WIRING-20"
export S354_W21="$S354_CORR/FIX21-ENTRY-WIRING-21"
export S354_V3="$S354_EVIDENCE/formal-proof-tool-v3"
export S354_PY=/usr/bin/python3.12
```

必须先回读：

| 依据 | 本包采用的判据 |
|---|---|
| `a7-candidate/fix6-validation6-attempt2-rereview21.md` §一、§三、§四 | 同实例原生合同；接受项不重开；不启动 X61、不签授权 |
| W20 `entry_wiring.py:574`，尤其 `:598` | `validate_publication`；八件闭包、同调用物理源前缀、复制元数据、同 inode 别名、真实 context、private/ro |
| W20 `entry_wiring.py:1080`，尤其 `:1090`，以及 `:752` | 完整 `validate_contract(FORMAL, authority=False, phase='H')` 从 `layout['contract']` 读取原生合同，沿真实 pin 读静态表、探针、seal、selection；不得抽 AST 片段代替 |
| W20 `generate-instance.py:326–370`，尤其 `:347–365` | 正式 CLI `formal-proposal` 先消费发布收据，再调用 `make_contract`；不签、不启动 |
| W21 `generate-binding.py:113–161` | 先测桥实物，后生成 policy，原版 rebind CLI，后测控制 policy，再生成 static |
| v3 `bin/materialize.py` 的 `materialize` / `bind` | 首次复制、元数据策略、八件收据与实测 bind；只复用 material/bind 思路，不调用 proof/topology |

**正式生成不被生产授权门挡住。** `formal-proposal` 要求真实本调用原始 D、protected 发布、有效发布收据，但不要求 root-release/current-control 存在。`make_contract` 文档明确是 unsigned material proposal。其成功 stdout 应为：

```json
{"status":"UNSIGNED_FORMAL_PROPOSAL_REQUIRES_READONLY_PUBLICATION_AND_ROOT_REVIEW","authority_created":false,"formal_chain_run":false}
```

这几个是生成结果字段，不能把它们手加到原生合同顶层。合同中应保留原生成器写出的 `entry_wiring.native_contract_authority="NONE_UNTIL_INDEPENDENT_ROOT_AND_BODHI_SIGN"`，`purpose="FORMAL"`、`version="FIX20_PA_CONTRACT_V1"`、`mode="host-65534"`。静态表 `release=false/authority_created=false`；探针、seal、selection 的 `execution_authorized=false`；selection 的 `formal_parent.admitted=false`。

**止步点**：原生合同生成、完成只读发布、A/B 两路读取验证、证据回收之后立即停止。禁止调用 `entry-controller.py` 的执行入口、生产 launcher、任何 `--execute`/`--run`、`run_topology`、H/M/P/A 拓扑、proof K/ACK/F、探针或 35 格、真实 F/C/A、Go；禁止创建、签署或消费 `root-release.json`、`current-control.json`。合同里存储的 `main_argv` 含 `--execute` 是正式 schema 的**数据**，绝不能作为命令执行。

## 1. 新调用域与八件物化

控制方在任务原始调用创建时一次确定 call-id：`FIX21-YYYYMMDDTHHMMSSZ-<12位小写随机hex>`，正则 `FIX21-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{12}`。本次 call-id 不能用旧 `FIX21-FORMAL-PROOF-…`（不匹配正式生成器正则），也不能复用 host-run-01。

```text
/var/lib/levnote-controller/FIX21-ENTRY-WIRING-20/<call-id>/       CASE
  material/pa/                       六件独立新副本
  material/entry/                    先两件桥程序，后加入五件正式入口文件
  w21/                              新 W21 生成域（原件不改）
    <十件原版 W21 程序> policy.json static-selection.json
    instances/formal-contract-01/{control,runtime,host-contract.json,...}
    receipts/                       rebind 原始双流与执行记录、E6 只读验证记录
  authority/{origin.json,original-deadline.json}  控制方本调用原始 D；不是生产授权
  records/                          每步 argv/exit/双流、环境、发布及双验收据
```

八件必须 create-only，来源文件及所有祖先无 symlink；内容及源的完整 pin 先核验，再复制。`material/entry` 最终七个成员准确为 `entry_wiring.py / entry-controller.py / static-selection.json / probe-contract.json / publication-receipt.json / dependencies.json / pa-contract.json`。不能把日志、脚本、pycache、projection 或 GENERATION-RECORD 放进该目录。

| 物化相对路径 | 接受来源域 | bytes / SHA-256 |
|---|---|---|
| `pa/e6-host-controller.py` | `FIX20-FORMAL-PA-02/e6-host-controller.py` | 20145 / `533c30067642f9f83cfb91acd307016a2ba29c09fc1177874f4ddde1bc078f8f` |
| `pa/e6-external-adopter.py` | 同域同名 | 30011 / `81084bf1472ffed71acd28eb0caea82701fa8f6bba44447ae98a823006d5874c` |
| `pa/e6-external-parent.py` | 同域同名 | 2810 / `eea684272fc7058f8cf86dbd8fa12d6f56c5d1d4e3f4c46160901654b876ec06` |
| `pa/external_wait_record.py` | 同域同名 | 1949 / `514d8a6a21944cdc071f45a740591f84059dbadd0ef1521fbebabec98c67a22c` |
| `pa/pa_common.py` | 同域同名 | 24891 / `dc07a1b17769b5960b1b55e8e21a7f2b2e8d51068253b9d07d1bf63780bed537` |
| `pa/pa_harness.py` | 同域同名 | 20402 / `727a7f198547e3f2fdc7be28729b10be57daa62ff0c2a559aa0762bd083c1aa9` |
| `entry/entry_wiring.py` | `FIX21-ENTRY-WIRING-20/entry_wiring.py` | 75713 / `54cf8d195dd9a8641ec77f45b0d46069e34fca65ba598a0f6f34d73b657c6eb2` |
| `entry/entry-controller.py` | `FIX21-ENTRY-WIRING-20/entry-controller.py` | 2305 / `cd51d1cdd72dd25cf8ea480328fb46117fd5bcf4daecede1c99de0068a8ada17` |

源 pin 的批准依据是 W21 接受静态表保留的 `pa_baseline_six`、`formal_pa_materialization.items[name].source_pin` 与 `programs[entry程序]`，PA 六件还要交叉核 `FIX20-FORMAL-PA-02/publication-manifest-final.json.runtime_six`（该 manifest SHA-256 为 `958ee7c2a128bc111cf601288b322f2de577fee5efef8c48b26639c1e9a2da64`）。PA 接受源当前 mode 是 `0660`，**不能改旧源**。新物化件统一 `0644`、owner `0:0`，保留批准源的 `mtime_ns`、bytes/hash，必须具有新 `(dev,ino)`；这正是正式复制规则，不要求源与新件 mode 相同。两件桥程序同样保留原 mtime。

原生 pin 九字段为 `path,bytes,sha256,mode,uid,gid,mtime_ns,dev,ino`。E6 pin 还含 `type`，JSON 可含 `canonical_bytes/canonical_sha256`；保留完整 E6 pin 参与 E6 等式，只有原生 schema 接口才投影九字段。**内容摘要相同不能代替 inode 等式。** 原批准表明确省略 dev 的历史 source pin，依其原规则核余下字段；对所有本次物化、控制副本和别名完整核 dev，不自动吸收漂移。遇到包含 dev 的批准 pin 不符即停，不能补填本机 dev。

本包适配器直接从接受 PA 六件复制，未调用 v3 `materialize` CLI：后者强制要求同次 `C_review/pa` 及 driver receipt，而 `review()` 又会生成 W20 的本地 seal 模型。此处不需要生成那组模型。发布收据记录 `source_chain.required_order=[accepted source,material,bind alias]`、`generator_output_pin=null`，不伪称走过 C_review。正式 `validate_publication` 不要求 C_review 字段。若控制方坚持走 v3 materialize，须另交同次 C_review 来源及差异；不得拿旧 stage A 的 receipt/material 当本次产物。

## 2. 可执行适配器、顺序和 argv

以下两个 Python 代码块分别保存为全新、控制方审阅后冻结的 `s354-controller.py` 和 `s354-reader-b.py`；存入**本次独立工具目录**（例如 `/tmp/s354-<call-id>-tools/`），不要覆盖 W20/W21/v3 或旧证据。先记录两个脚本的 raw bytes/hash 与本 Markdown 的 hash。它们是本包新增控制方适配器，不冒充现成 W21 CLI，也不是产品/正式桥改动。

现成 W21 `generate-binding.py` 无 `--material-root` 参数，且在 116–117 行写死 `HERE/material/entry_wiring.py`；直接执行仍会复现缺口。本适配器保留其 policy → 原版 rebind → static 的生成算法，明确把唯一桥实物改为 `CASE/material/entry/entry_wiring.py`；policy/static 的生成程序与输入差异均另留收据。**不修改 `entry_wiring.py`、`rebind.py`、launcher 或任何验证条件，不手改 seal。**

W21 继承源选已接受的 `W21/host-run-01`（不是旧 W20/W03 policy）。新的 domain/program pins、桥 alias pin、控制 policy pin、探针与 instance artifacts、launcher source pin、`source_policy_pin` 均重测。静态表 `programs.entry_wiring.py/entry-controller.py` 仍是八件的**批准源**，与收据 `approved_source_pin` 对应；不能错误地把它们改成新物化件而抹掉源→副本证据。新桥物理身份经 policy `fix21_alignment.wiring_program_pin`、seal 和发布收据闭合。

### 2.1 控制方适配器 `s354-controller.py`

```python
#!/usr/bin/env python3
import argparse, copy, hashlib, json, os, re, runpy, shutil, subprocess, sys, time
from pathlib import Path

REPO = Path('/home/hatch/workspace/projects/LevNote')
E = REPO / '.localtools/bodhi-continuation'
R = E / 'a7-validation6-fix6-20261125-02/receipts'
W20 = R / 'corrections/FIX21-ENTRY-WIRING-20'
W21 = R / 'corrections/FIX21-ENTRY-WIRING-21'
ACCEPTED = W21 / 'host-run-01'
V3 = E / 'formal-proof-tool-v3'
BASE = Path('/run/levnote-e6/FIX21-ENTRY-WIRING-01')
C = Path('/run/levnote-e6/FIX19-E6-ENTRY-01/control')
AUTH = Path('/run/levnote-e6-authority/FIX21-ENTRY-WIRING-01')
KEYS = ('path','bytes','sha256','mode','uid','gid','mtime_ns','dev','ino')
ENV = dict(PATH='/usr/bin:/bin', LANG='C.UTF-8', TZ='UTC',
           PYTHONDONTWRITEBYTECODE='1', PYTHONHASHSEED='0')
os.environ.update(ENV)
os.umask(0o077)

def need(ok, token):
    if not ok:
        raise ValueError(token)

# Pure producer helpers only. Their main() is not invoked.
G = runpy.run_path(str(W21 / 'generate-binding.py'))
measure, save, clone = G['measure'], G['save'], G['clone']
def load(p):
    return json.loads(Path(p).read_bytes(), object_pairs_hook=unique,
                      parse_constant=lambda x: (_ for _ in ()).throw(ValueError(x)))
def unique(pairs):
    d = {}
    for k, v in pairs:
        need(k not in d, 'DUPLICATE_JSON_KEY:' + k)
        d[k] = v
    return d
def native(p):
    return {k:p[k] for k in KEYS}
def stable_source(expected):
    got = measure(expected['path'])
    need(all(got.get(k) == v for k,v in expected.items()), 'ACCEPTED_SOURCE_PIN_DRIFT')
    return got
def copy_input(src,dst):
    before = measure(src)
    need(before['uid'] == before['gid'] == 0,'ORIGINAL_INPUT_NOT_ROOT_OWNED')
    G['write'](dst,Path(src).read_bytes(),src)
    os.chmod(dst,int(before['mode'],8))
    after = measure(dst)
    need(measure(src) == before and all(after[k] == before[k] for k in
         ('bytes','sha256','mode','uid','gid','mtime_ns')),'ORIGINAL_INPUT_COPY_DRIFT')
    need((after['dev'],after['ino']) != (before['dev'],before['ino']),'ORIGINAL_INPUT_HARDLINK')
def newdir(p):
    p.mkdir(mode=0o755)
    os.chmod(p, 0o755)
def run(argv, label, records):
    started = time.monotonic()
    q = subprocess.run(list(map(str,argv)), env=ENV, capture_output=True)
    G['write'](records / (label+'.stdout.raw'), q.stdout)
    G['write'](records / (label+'.stderr.raw'), q.stderr)
    save(records / (label+'.json'), dict(argv=list(map(str,argv)), exit=q.returncode,
         started_monotonic=started, completed_monotonic=time.monotonic(), env=ENV))
    need(q.returncode == 0, 'STEP_FAILED:'+label)
    return q
def mount(src, dst, readonly, records, label):
    # Top-level collisions are checked separately; child targets already exist.
    if not dst.exists():
        dst.parent.mkdir(mode=0o755, parents=True, exist_ok=True)
        need(src.is_dir(), 'MISSING_FILE_BIND_TARGET')
        newdir(dst)
    run(['mount','--bind',src,dst], label+'-bind', records)
    run(['mount','--make-private',dst], label+'-private', records)
    if readonly:
        run(['mount','-o','remount,bind,ro',dst], label+'-ro', records)
def environment():
    p = Path('/proc/self')
    return dict(boot_id=Path('/proc/sys/kernel/random/boot_id').read_text().strip(),
        namespaces={n:os.readlink(p/'ns'/n) for n in ('user','pid','mnt')},
        uid_map=(p/'uid_map').read_text(), gid_map=(p/'gid_map').read_text(),
        status_raw_hex=(p/'status').read_bytes().hex(),
        mountinfo_raw_hex=(p/'mountinfo').read_bytes().hex(),
        resuid=list(os.getresuid()), resgid=list(os.getresgid()),
        interpreter_pin=measure(Path(sys.executable).resolve()))
def authority_absent():
    need(all(not os.path.lexists(AUTH/n) for n in ('root-release.json','current-control.json')),
         'PRODUCTION_AUTHORITY_MUST_BE_ABSENT')

def prepare(a, case):
    need(os.getresuid() == (0,0,0) and os.getresgid() == (0,0,0), 'CONTROLLER_ROOT_REQUIRED')
    need(not os.path.lexists(case), 'CALL_DOMAIN_ALREADY_USED')
    for p in (BASE, C, C.parent/'runtime', Path('/valwork8-ns'), AUTH, Path('/pa')):
        need(not os.path.lexists(p), 'FIXED_ALIAS_COLLISION:'+str(p))
    authority_absent()
    newdir(case)
    for n in ('material','w21','authority','records'):
        newdir(case/n)
    for n in ('pa','entry'):
        newdir(case/'material'/n)
    rec, domain = case/'records', case/'w21'
    save(rec/'ENVIRONMENT-before.json', environment())
    inputs = {str(p):measure(p) for p in (
        W20/'entry_wiring.py', W20/'entry-controller.py', W20/'generate-instance.py',
        W21/'generate-binding.py', ACCEPTED/'policy.json', ACCEPTED/'static-selection.json',
        ACCEPTED/'rebind.py', V3/'bin/materialize.py', V3/'bin/common.py',
        Path(__file__).absolute(), Path(a.reader_b).absolute())}
    need(inputs[str(W20/'generate-instance.py')]['sha256'] ==
         '0475eaab38d2cf3ae4875a53c7fbe5f8151e272e426bef563df3e7f2c5b913ee', 'GENERATOR_DRIFT')
    need(inputs[str(W21/'generate-binding.py')]['sha256'] ==
         '54378295d5a67bb809e054c22ffa598197862d4ff9807cc1d508b4bce8900ef8', 'W21_GENERATOR_DRIFT')
    need(inputs[str(ACCEPTED/'policy.json')]['sha256'] ==
         'bd67de1ff87a41dd0d32cc58c97ccaf3c9d9cbe9946429438085a5f6b8af418a', 'W21_POLICY_DRIFT')
    need(inputs[str(ACCEPTED/'static-selection.json')]['sha256'] ==
         'a9338a57bf7b807a8450f1271be1b3a9d6c96e136800aae48aa5cdf48c7e953f', 'W21_STATIC_DRIFT')
    save(rec/'INPUT-PINS.json', inputs)
    # This is controller-original input, never a synthetic/fresh D minted here.
    origin, deadline = load(a.origin), load(a.deadline)
    need(deadline['origin_receipt_pin'] == measure(a.origin), 'ORIGINAL_D_INPUT_PIN')
    need(origin['call_id'] == deadline['call_id'] == a.call_id, 'ORIGINAL_D_CALL')
    copy_input(a.origin, case/'authority/origin.json')
    # Keep the original referenced path/pin; do not rewrite the deadline JSON.
    copy_input(a.deadline, case/'authority/original-deadline.json')
    static0 = load(ACCEPTED/'static-selection.json')
    need(static0['release'] is False and static0['authority_created'] is False, 'STATIC_NO_AUTHORITY')
    manifest_path = R/'corrections/FIX20-FORMAL-PA-02/publication-manifest-final.json'
    need(measure(manifest_path)['sha256'] ==
         '958ee7c2a128bc111cf601288b322f2de577fee5efef8c48b26639c1e9a2da64', 'PA_MANIFEST_DRIFT')
    manifest = load(manifest_path)
    rows = {}
    for name, approved in static0['pa_baseline_six'].items():
        need(approved == static0['formal_pa_materialization']['items'][name]['source_pin'],
             'PA_APPROVED_SOURCE_DISAGREEMENT')
        need(all(approved[k] == manifest['runtime_six'][name][k] for k in approved if k != 'dev'),
             'PA_MANIFEST_SOURCE_DISAGREEMENT')
        rows['pa/'+name] = dict(approved_source_pin=approved)
    for name in ('entry_wiring.py','entry-controller.py'):
        rows['entry/'+name] = dict(approved_source_pin=static0['programs'][name])
    for key,row in rows.items():
        approved = row['approved_source_pin']
        before = stable_source(approved)
        dst = case/'material'/key
        # G.write creates new 0644 objects and preserves source mtime.
        G['write'](dst, Path(approved['path']).read_bytes(), approved['path'])
        os.chown(dst,0,0)
        got = measure(dst)
        need(measure(approved['path']) == before, 'SOURCE_CHANGED_DURING_COPY')
        need(all(got[k] == approved[k] for k in ('bytes','sha256','mtime_ns')) and
             (got['mode'],got['uid'],got['gid']) == ('0644',0,0), 'MATERIAL_COPY_POLICY')
        need((got['dev'],got['ino']) != (before['dev'],before['ino']), 'MATERIAL_HARDLINK')
        row.update(material_source_pin=got, destination_pin=None, generator_output_pin=None)
    bridge = measure(case/'material/entry/entry_wiring.py', BASE/'entry_wiring.py')
    need((bridge['bytes'],bridge['sha256']) == (75713,
         '54cf8d195dd9a8641ec77f45b0d46069e34fca65ba598a0f6f34d73b657c6eb2'), 'BRIDGE_DRIFT')
    old = load(ACCEPTED/'policy.json')
    for n in old['programs']:
        clone(ACCEPTED/n, domain/n)
    need(measure(domain/'rebind.py')['sha256'] ==
         '6a34174d3d68fce8c045bdae7585287556a4855099dc5f40d61ee605c775c49c', 'REBIND_DRIFT')
    L = runpy.run_path(str(domain/'e6lib.py'))
    for n,pin in old['programs'].items():
        got = L['pin'](ACCEPTED/n)
        need(all(got.get(k) == v for k,v in pin.items()), 'W21_PROGRAM_SOURCE_DRIFT:'+n)
    policy = copy.deepcopy(old)
    policy['domain'] = str(domain)
    policy['programs'] = {n:L['stable'](L['pin'](domain/n)) for n in old['programs']}
    policy['fix21_alignment']['wiring_program_pin'] = bridge
    save(domain/'policy.json', policy)
    save(rec/'POLICY-DELTA.json', G['difference'](old,policy))
    for n in ('instances','receipts'):
        newdir(domain/n)
    instance = domain/'instances/formal-contract-01'
    digest = measure(domain/'policy.json')['sha256']
    run([sys.executable,'-B',domain/'rebind.py','--policy',domain/'policy.json',
         '--policy-sha256',digest,'--instance',instance], 'REBIND', rec)
    probe = load(instance/'host-contract.json')
    pp = L['pin'](instance/'control/policy.json', C/'policy.json')
    need(pp == probe['policy_pin'], 'CONTROL_POLICY_IDENTITY')
    need((instance/'control/policy.json').read_bytes() == (domain/'policy.json').read_bytes(),
         'POLICY_COPY_CONTENT')
    need(load(instance/'control/entry-seal.json')['wiring_program_pin'] == bridge, 'SEAL_BRIDGE')
    selection = copy.deepcopy(static0)
    selection['source_policy_pin'] = measure(domain/'policy.json')
    selection['programs']['launch-runtime.py'] = measure(domain/'launch-runtime.py')
    interface = selection['rebinding_interface']
    interface['policy_pin'] = pp
    interface['program_pins'] = {n:measure(domain/n) for n in interface['program_pins']}
    interface['probe_contract_pin'] = measure(instance/'host-contract.json')
    interface['instance_artifacts'] = {str(p.relative_to(instance)):measure(p)
        for p in sorted(instance.rglob('*')) if p.is_file()}
    save(domain/'static-selection.json',selection)
    save(rec/'STATIC-DELTA.json',G['difference'](static0,selection))
    clone(domain/'static-selection.json', case/'material/entry/static-selection.json')
    clone(instance/'host-contract.json', case/'material/entry/probe-contract.json')
    save(case/'PUBLICATION-MATERIAL-PENDING.json',dict(
        version='FIX21_PUBLICATION_RECEIPT_V1', purpose='FORMAL',
        status='MATERIAL_BOUND_NOT_AUTHORIZED',call_id=a.call_id,context=None,items=rows,
        formal_authorization=False,source_chain=dict(required_order=['accepted source','material','bind alias'],
        metadata_policy='new 0:0 0644 object; accepted mtime; no mutation of accepted originals')))
    save(rec/'GENERATION-RECORD.json',dict(call_id=a.call_id,instance=str(instance),
        predecessor_policy_pin=measure(ACCEPTED/'policy.json'),
        source_policy_pin=measure(domain/'policy.json'),control_policy_pin=pp,
        bridge_material_pin=measure(case/'material/entry/entry_wiring.py'),bridge_alias_expected=bridge,
        rebind_pin=measure(domain/'rebind.py'),seal_pin=measure(instance/'control/entry-seal.json'),
        static_pin=measure(domain/'static-selection.json'),
        seal_hand_edited=False,review_called=False,projection_generated=False,
        root_release_created=False,current_control_created=False,formal_chain_run=False,go_run=False))

def publish(a, case):
    rec, instance = case/'records',case/'w21/instances/formal-contract-01'
    authority_absent()
    need(not os.path.lexists(BASE) and not os.path.lexists('/pa'), 'ALIAS_ALREADY_PUBLISHED')
    # Original v3 bind: only eight material objects; emits final V1 receipt
    # after bind in THIS namespace and calls unmodified validate_publication.
    run([sys.executable,'-B',V3/'bin/materialize.py','bind','--case-root',case,
         '--static',case/'w21/static-selection.json','--entry-wiring',W20/'entry_wiring.py'],
         'PUBLICATION-BIND',rec)
    # Original rebind describes 13 control/runtime mounts. Publish that new
    # instance, keeping physical source inodes; never invoke its launcher.
    for i,row in enumerate(load(instance/'control/runtime-selection.json')['mounts']):
        mount(Path(row['source']),Path(row['target']),row['read_only'],rec,'E6-'+str(i))
    newdir(AUTH) if AUTH.parent.exists() else AUTH.mkdir(mode=0o755,parents=True)
    copy_input(case/'authority/original-deadline.json',AUTH/'original-deadline.json')
    # Protect both the fixed deadline alias and its original receipt path.
    mount(AUTH,AUTH,True,rec,'D-authority')
    origin = Path(load(AUTH/'original-deadline.json')['origin_receipt_pin']['path'])
    mount(origin,origin,True,rec,'D-origin')
    # Entry construction view must permit the generator to create exactly
    # dependencies.json and pa-contract.json. Keep the five existing leaves
    # private/ro individually, including the two bridge aliases validated below.
    run(['mount','-o','remount,bind,rw',BASE],'ENTRY-CONSTRUCTION-RW',rec)
    clone(case/'publication-receipt.json',case/'material/entry/publication-receipt.json')
    for n in ('entry_wiring.py','entry-controller.py','static-selection.json',
              'probe-contract.json','publication-receipt.json'):
        mount(BASE/n,BASE/n,True,rec,'ENTRY-LEAF-'+n)
    save(rec/'ENVIRONMENT-published.json',environment())

def generate(a, case):
    rec = case/'records'
    authority_absent()
    # Official generator, official operation, exact fixed inputs/output.
    q = run([sys.executable,'-B',W20/'generate-instance.py','formal-proposal',
        '--call-id',a.call_id,'--static',BASE/'static-selection.json',
        '--probe',BASE/'probe-contract.json','--output',BASE/'pa-contract.json',
        '--pa-output','/evidence/'+a.call_id+'/pa-topology'],'FORMAL-GENERATE',rec)
    out = json.loads(q.stdout)
    need(out['status'] == 'UNSIGNED_FORMAL_PROPOSAL_REQUIRES_READONLY_PUBLICATION_AND_ROOT_REVIEW'
         and out['authority_created'] is False and out['formal_chain_run'] is False,
         'UNEXPECTED_GENERATOR_STATE')
    run(['mount','-o','remount,bind,ro',BASE],'ENTRY-FINAL-RO',rec)
    save(rec/'ENVIRONMENT-final.json',environment())

def verify_a(a, case):
    rec = case/'records'
    authority_absent()
    # No path adapter, AST extraction, monkeypatch, fake context or fake clock.
    W = runpy.run_path(str(BASE/'entry_wiring.py'))
    c, result = W['validate_contract'](W['FORMAL'],authority=False,phase='H')
    w = c['entry_wiring']
    s = W['decode'](W['checked'](w['static_selection_pin']))
    impl = W['validate_publication'](w['publication_receipt_pin'],s,w['call_id'],read_sources=True)
    need(impl == c['implementation'], 'A_IMPLEMENTATION_MISMATCH')
    p = W['decode'](W['checked'](w['probe_contract_pin']))
    seal = W['decode'](W['checked'](w['entry_seal_pin']))
    runtime = W['decode'](W['checked'](w['runtime_selection_pin']))
    L = runpy.run_path(str(C/'e6lib.py'))
    V = runpy.run_path(str(C/'entry-verifier.py'),init_globals={'L':L})
    payloads = {n:Path(p['control_files'][n]['path']).read_bytes() for n in seal['files']}
    V['verify'](payloads,seal,L['pin'],lambda path:Path(path).read_bytes())
    mounts = V['verify_mounts'](runtime,L['document'](payloads['source-verification.json']),
                                L['document'](payloads['policy.json']))
    pp = p['policy_pin']
    need(pp == p['control_files']['policy.json'] == runtime['policy_pin'] ==
         seal['files']['policy.json'] == s['rebinding_interface']['policy_pin'], 'A_POLICY_EQUALITY')
    policy = L['document'](Path(pp['path']).read_bytes())
    need(policy['fix21_alignment']['wiring_program_pin'] == seal['wiring_program_pin'], 'A_POLICY_BRIDGE')
    save(rec/'A-FORMAL-CONSUMER.json',dict(status='PASS',mismatch_count=0,
        native_PA_contract_generated=True,authority=False,call_id=w['call_id'],
        **result,policy_pin=pp,bridge_pin=seal['wiring_program_pin'],
        publication_receipt_pin=w['publication_receipt_pin'],validator_pin=measure(BASE/'entry_wiring.py'),
        environment=environment(),mount_observations=mounts,formal_chain_run=False,go_run=False))

def recover(a,case):
    authority_absent()
    rec = case/'records'
    drift = []
    if (rec/'INPUT-PINS.json').exists():
        for path,expected in load(rec/'INPUT-PINS.json').items():
            try:
                got = measure(path)
                if got != expected:
                    drift.append(dict(path=path,expected=expected,actual=got))
            except Exception as error:
                drift.append(dict(path=path,token=type(error).__name__+':'+str(error)))
    save(rec/'INPUT-READBACK.json',dict(status='STOP' if drift else 'UNCHANGED',mismatches=drift))
    if not drift and (rec/'A-FORMAL-CONSUMER.json').exists() and (rec/'B-INDEPENDENT.json').exists():
        x,y = load(rec/'A-FORMAL-CONSUMER.json'),load(rec/'B-INDEPENDENT.json')
        need(x['mismatch_count'] == y['mismatch_count'] == 0, 'DUAL_MISMATCH')
        for k in ('call_id','contract_pin','policy_pin','bridge_pin','publication_receipt_pin'):
            need(x[k] == y[k], 'DUAL_INSTANCE_MISMATCH:'+k)
        save(rec/'DUAL-VERIFICATION.json',dict(status='PASS_SAME_INSTANCE_NATIVE_FORMAL_CONSUMPTION',
            call_id=a.call_id,mismatch_count=0,contract_pin=x['contract_pin'],
            policy_pin=x['policy_pin'],bridge_pin=x['bridge_pin'],
            publication_receipt_pin=x['publication_receipt_pin'],
            A_record_pin=measure(rec/'A-FORMAL-CONSUMER.json'),B_record_pin=measure(rec/'B-INDEPENDENT.json'),
            native_PA_contract_generated=True,formal_authorization=False))
    # Failure domains can be recovered too; absence of DUAL stays absence.
    dst = R/'controller-evidence'/('formal-contract-consumption-'+a.call_id)
    need(not os.path.lexists(dst),'RECOVERY_DOMAIN_COLLISION')
    dst.mkdir(mode=0o755)
    recovered = dst/'recovered'
    recovered.mkdir(mode=0o755)
    files = sorted(p for p in case.rglob('*') if p.is_file())
    need(not any(p.is_symlink() for p in case.rglob('*')),'RECOVERY_SYMLINK')
    before = {str(p.relative_to(case)):measure(p) for p in files}
    rows = {}
    for rel,srcpin in before.items():
        target = recovered/rel
        target.parent.mkdir(mode=0o755,parents=True,exist_ok=True)
        need(not target.exists(),'RECOVERY_CREATE_ONLY')
        with target.open('xb') as f:
            f.write((case/rel).read_bytes())
            f.flush(); os.fsync(f.fileno())
        os.chown(target,srcpin['uid'],srcpin['gid'])
        os.chmod(target,int(srcpin['mode'],8))
        os.utime(target,ns=(srcpin['mtime_ns'],srcpin['mtime_ns']))
        got = measure(target)
        need(all(got[k] == srcpin[k] for k in ('bytes','sha256','mode','uid','gid','mtime_ns')),
             'RECOVERY_COPY_DRIFT')
        need((got['dev'],got['ino']) != (srcpin['dev'],srcpin['ino']),'RECOVERY_HARDLINK')
        rows[rel] = dict(source_pin=srcpin,recovered_pin=got)
    after = {str(p.relative_to(case)):measure(p) for p in sorted(case.rglob('*')) if p.is_file()}
    need(before == after,'RECOVERY_SOURCE_CHANGED')
    save(dst/'RECOVERY-MANIFEST.json',dict(version='S354_RECOVERY_V1',call_id=a.call_id,
        source_root=str(case),items=rows,source_unchanged=True,
        result='DUAL_VERIFIED' if 'records/DUAL-VERIFICATION.json' in rows else 'INCOMPLETE',
        formal_authorization=False))
    print(str(dst))

p = argparse.ArgumentParser()
p.add_argument('operation',choices=['prepare','publish','generate','verify-a','recover'])
p.add_argument('--call-id',required=True)
p.add_argument('--origin'); p.add_argument('--deadline'); p.add_argument('--reader-b')
a = p.parse_args()
need(re.fullmatch(r'FIX21-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{12}',a.call_id),'CALL_ID_FORMAT')
case = Path('/var/lib/levnote-controller/FIX21-ENTRY-WIRING-20')/a.call_id
try:
    {'prepare':prepare,'publish':publish,'generate':generate,
     'verify-a':verify_a,'recover':recover}[a.operation](a,case)
except Exception as error:
    # Never replace a partial output or convert a failure into PASS.
    if (case/'records').is_dir():
        path = case/'records'/('FAILURE-'+a.operation+'.json')
        if not path.exists():
            save(path,dict(operation=a.operation,call_id=a.call_id,
                status='STOP',token=type(error).__name__+':'+str(error),environment=environment()))
    raise
```

### 2.2 实际执行顺序

由控制方在**全新 private mount namespace** 中执行全套步骤；不得在共享宿主挂载树上发布，也不得把同一套步骤拆到不同 boot/user/pid/mnt namespace。只需合同材料构建与读取环境，不启动低权 H/M。控制方须先用 `/proc` 证明确实处于隔离 namespace，`mount --make-rprivate /`；现有固定路径冲突就停，不能覆盖挂载旧实例。若环境继承了旧别名，应在创建本次隔离环境时处理并记录，不能由脚本现场替换它。

先设置 `S354_CALL`、`S354_TOOLS`、`S354_ORIGIN`、`S354_DEADLINE` 为**控制方实际值**，并保存原始调用记录。call-id 和 D 在原始调用创建时确定，不得在生成或验证时重新计时。`S354_ORIGIN` 是该调用原始 receipt，不是 proof D、测试 fixture、旧任务租约。原始 receipt 至少含 `purpose="FORMAL",call_id,boot_id,issued_monotonic,original_D,budget_source_pin`；deadline 必须是 `FIX21_ORIGINAL_D_V1`，`clock="CLOCK_MONOTONIC_SECONDS"`、`origin="X61_NAMED_CONTROLLER_ORIGINAL_CALL_RECEIPT"`，携带该 receipt 的完整 pin、相同 issued/boot/call/budget_source_pin、静态表原 `budget_rules`、非空 `bounds[{kind:"CONTROLLER_INVOCATION_OUTER",D:original_D,origin:同值}]`。记录范围为 `UNSIGNED_CONTRACT_CONSUMPTION_ONLY`，不能解释为 X61 启动许可。控制方须保证原始 D 足够覆盖完整依赖扫描与双验；过期就停，不续租、不伪造 monotonic。

```bash
# 已进入控制方的新 private namespace；此块不是自动创建原始 D 的程序。
umask 0077
export PYTHONDONTWRITEBYTECODE=1 PYTHONHASHSEED=0 LANG=C.UTF-8 TZ=UTC
export PATH=/usr/bin:/bin
export S354_CASE="/var/lib/levnote-controller/FIX21-ENTRY-WIRING-20/$S354_CALL"
"$S354_PY" -B "$S354_TOOLS/s354-controller.py" prepare --call-id "$S354_CALL" \
  --origin "$S354_ORIGIN" --deadline "$S354_DEADLINE" --reader-b "$S354_TOOLS/s354-reader-b.py"
# 仅在前一步 exit=0 后执行下一步；每一步均单独检查真实 exit。
"$S354_PY" -B "$S354_TOOLS/s354-controller.py" publish --call-id "$S354_CALL"
"$S354_PY" -B "$S354_TOOLS/s354-controller.py" generate --call-id "$S354_CALL"
"$S354_PY" -B "$S354_TOOLS/s354-controller.py" verify-a --call-id "$S354_CALL"
"$S354_PY" -B "$S354_TOOLS/s354-reader-b.py" --call-id "$S354_CALL"
"$S354_PY" -B "$S354_TOOLS/s354-controller.py" recover --call-id "$S354_CALL"
```

上面是逐步执行清单，**不要无条件粘贴连跑**；若用 shell 包装须 `set -euo pipefail` 并在失败后只进入回收分支。控制方还须在运行前：创建 root-owned/non-group-writable 的 `CASE` 父目录（CASE 自身必须不存在）、`/evidence/<call-id>` 空父目录（不创建 `pa-topology`）、确保 original receipt 的所有祖先 protected、固定解释器解析为真实文件，记录 namespace、mount 能力及输入 manifest。`/valwork8-ns/runs` 与 `/valwork8-ns/supervisor-output-fix8` 均须不存在。

关键子步骤的准确 argv 已由脚本固化并回收：

| 步骤 | 程序/argv 与输入输出 |
|---|---|
| 八件物化 | 适配器 `prepare`；批准源 → `CASE/material/{pa,entry}`，新 inode，先测后发布 |
| policy | 同步骤，继承 `W21/host-run-01/policy.json` → `CASE/w21/policy.json`，桥 pin 只从上述 material 取得，路径投影到固定 alias |
| seal | `[PY,-B,CASE/w21/rebind.py,--policy,CASE/w21/policy.json,--policy-sha256,<实测raw hash>,--instance,CASE/w21/instances/formal-contract-01]`；原程序直接生成 seal/selection/探针/控制副本，不编辑产物 |
| static | 同步骤，继承接受的 W21 static，原 W21 规则测新控制 policy 与 instance artifacts，产出 `CASE/w21/static-selection.json`，复制成新入口 static；探针只复制原 rebind 产物 |
| 八件发布 | `[PY,-B,V3/bin/materialize.py,bind,--case-root,CASE,--static,CASE/w21/static-selection.json,--entry-wiring,W20/entry_wiring.py]`；正式 V1 收据在 CASE 根生成，内容不变复制至固定 BASE；此时静态表已是 W21 后继 |
| 控制与 runtime 发布 | 逐行消费本次 rebind 的 13 行 mounts；`mount --bind source target; mount --make-private target`，read_only 行加 `mount -o remount,bind,ro target`；保存每个 argv/exit/双流 |
| 正式合同 | 原 W20 CLI `formal-proposal --call-id CALL --static BASE/static-selection.json --probe BASE/probe-contract.json --output BASE/pa-contract.json --pa-output /evidence/CALL/pa-topology`；输入本次发布收据、W21 static/probe、原始 D；输出原生合同与完整 dependencies |
| 最终封只读 | 构造视图 BASE 曾为 rw，但原先五叶独立 private/ro；正式生成只新建两叶。随后 BASE 整体 private/ro，才做完整 A/B 验证。不能宣称构造中整个 BASE 已 ro |

**发布收据字段**沿用 `FIX21_PUBLICATION_RECEIPT_V1`：`purpose=FORMAL`、`status=MATERIAL_BOUND_NOT_AUTHORIZED`、同一 `call_id`、`context={boot_id,namespaces,uid_map,gid_map}`、`items` 准确八件。每行 `approved_source_pin` 是接受源，`material_source_pin.path` 在该调用正式前缀内，`destination_pin={...material_source_pin,path:固定alias}`；即九字段除 path 全等，PA 固定 `/pa/<name>`，桥固定 BASE。v3 `bind` 在最终 namespace bind 后采 context，新增实测 `mount_measurements`（fdinfo 原字节、mountinfo 前后原字节、准确 mnt_id 对应行、fd dev/ino、stable/private/readonly），并调用真实 `validate_publication(read_sources=True)`，输出 `PUBLICATION.json`。本次 receipt 的 `formal_authorization=false`；它不是签署或 grant。合同中的 receipt pin 必须是 **BASE/publication-receipt.json 的新入口副本 pin**，不是 CASE 根 receipt 的 inode；内容相同不等于这两个 pin 可交换。

v3 的 mount 观测属于「八件初次发布」时刻。后续明示的构造 rw/五叶 ro/整体 ro 会改变 mount 表，不能把旧 mount ID 当作最终 mount ID；原 namespace 与八件 dev/ino 必须始终不变。最终 A 的 `protected`、E6 `verify_mounts` 与 B 的独立 fd/mountinfo 观测重新证明最终状态；两时刻的原始记录均保留，不改旧收据。

## 3. 两路核验与独立读者

A 路由上文 `verify-a` **完整调用**发布桥的 `validate_contract(FORMAL,authority=False,phase='H')`，其内部正式路径会调用 `validate_publication`，另显式回读一次 publication 比较 implementation；再调用生产 E6 的纯 `verify`，用真实 fixed aliases 的 pin/read，不映射本地路径。不能用旧 `verify-binding.py`、投影、AST 抽取、换时钟、替换 `protected/read/pin/context` 来获得 PASS。A 的 `authority=false` 只停止于授权之前，不削弱 formal publication/deadline/闭包检查。

B 路仅用标准库和接受的 `verify-secondary.py`（它无生产 imports）的独立 pin、JSON、E6 读者，**不 import 桥、生成器、e6lib、launcher、生产 verifier 或 v3 common**。以下为独立新入口，从固定原生合同开始；原版 secondary 的 `verify()` 只是附加的 E6 只读深核，不能替代本段 native/publication 检查。

### 3.1 `s354-reader-b.py`

```python
#!/usr/bin/env python3
import argparse, hashlib, json, math, os, re, runpy, time
from pathlib import Path

BASE = Path('/run/levnote-e6/FIX21-ENTRY-WIRING-01')
C = Path('/run/levnote-e6/FIX19-E6-ENTRY-01/control')
AUTH = Path('/run/levnote-e6-authority/FIX21-ENTRY-WIRING-01')
KEYS = ('path','bytes','sha256','mode','uid','gid','mtime_ns','dev','ino')
p = argparse.ArgumentParser(); p.add_argument('--call-id',required=True); a = p.parse_args()
assert re.fullmatch(r'FIX21-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{12}',a.call_id), 'B_CALL_FORMAT'
case = Path('/var/lib/levnote-controller/FIX21-ENTRY-WIRING-20')/a.call_id
domain, rec = case/'w21',case/'records'
assert hashlib.sha256((domain/'verify-secondary.py').read_bytes()).hexdigest() == \
    'faa328d749cc8d09168279f5f47167b8a40db08b044732b854e94d044cbf72fb', 'B_READER_SOURCE_DRIFT'
S = runpy.run_path(str(domain/'verify-secondary.py'))
observed, parse, must = S['observed'],S['parse'],S['must']
def native(pin):
    return {k:pin[k] for k in KEYS}
def check(pin):
    got = observed(pin['path'])
    must(all(got.get(k) == v for k,v in pin.items()),'B_PIN:'+pin['path'])
    return got
def read(pin):
    before = check(pin)
    raw = Path(pin['path']).read_bytes()
    must(observed(pin['path']) == before and len(raw) == pin['bytes'] and
         hashlib.sha256(raw).hexdigest() == pin['sha256'],'B_READ_DRIFT')
    return parse(raw)
def mount_ro(path):
    for parent in (Path(path),*Path(path).parents):
        st = parent.lstat()
        must(st.st_uid == 0 and not st.st_mode & 0o022 and not parent.is_symlink(),
             'B_UNPROTECTED_ANCESTRY:'+str(parent))
    raw = Path('/proc/self/mountinfo').read_text()
    r = S['independent_effective'](str(path),raw)['top']
    must('ro' in r['options'] and not any(x.startswith(('shared:','master:'))
         for x in r['optional']) and bool(os.statvfs(path).f_flag & os.ST_RDONLY), 'B_PRIVATE_RO')
    # Independent fd-based effective mount check; no bridge import.
    fd = os.open(path,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
    try:
        mid = S['independent_fd_id'](fd)
        S['independent_validate_sample'](str(path),raw,
            Path('/proc/self/mountinfo').read_text(),mid,S['independent_fd_id'](fd))
    finally:
        os.close(fd)
def save(path,value):
    with path.open('x') as f:
        json.dump(value,f,sort_keys=True,indent=2,ensure_ascii=False,allow_nan=False)
        f.write('\n'); f.flush(); os.fsync(f.fileno())
    os.chmod(path,0o644)

try:
    must(not any(os.path.lexists(AUTH/n) for n in ('root-release.json','current-control.json')),
         'B_AUTHORITY_MUST_BE_ABSENT')
    cp = native(observed(BASE/'pa-contract.json')); c = read(cp); w = c['entry_wiring']
    must(c['version'] == 'FIX20_PA_CONTRACT_V1' and c['mode'] == 'host-65534'
         and w['purpose'] == 'FORMAL' and w['call_id'] == a.call_id,'B_NATIVE_CONTRACT')
    layout = dict(purpose='FORMAL',base=str(BASE),pa='/pa',launcher=str(C/'launch-runtime.py'),
        contract=str(BASE/'pa-contract.json'),release=str(AUTH/'root-release.json'),
        current=str(AUTH/'current-control.json'),deadline=str(AUTH/'original-deadline.json'),
        cwd='/valwork8-ns',umask='0077')
    must(w['layout'] == layout and w['version'] == 'FIX21_ENTRY_WIRING_V5' and
         w['native_contract_authority'] == 'NONE_UNTIL_INDEPENDENT_ROOT_AND_BODHI_SIGN','B_LAYOUT_VERSION')
    paths = dict(static_selection_pin=BASE/'static-selection.json',probe_contract_pin=BASE/'probe-contract.json',
        entry_seal_pin=C/'entry-seal.json',runtime_selection_pin=C/'runtime-selection.json',
        dependency_inventory_pin=BASE/'dependencies.json',publication_receipt_pin=BASE/'publication-receipt.json')
    for k,path in paths.items():
        must(w[k]['path'] == str(path),'B_FIXED_PIN_PATH:'+k); check(w[k]); mount_ro(path)
    s,probe,seal,runtime,inv,pub = [read(w[k]) for k in paths]
    must(s['version'] == 'FIX21_STATIC_SELECTION_V1' and s['release'] is False and
         s['authority_created'] is False and
         s['rebinding_interface']['status'] == 'FINAL_ALIGNED_REVIEW_REQUIRED','B_STATIC')
    must(s['pa_selection_binding'] == dict(FORMAL='pa_baseline_six',
         NONSTART_REVIEW='pa_baseline_six',WITNESS_ONLY='pa_six'),'B_PA_SELECTION')
    must(probe['schema'] == 'R18_E6_PROBE_CONTRACT_V3' and probe['execution_authorized'] is False
         and seal['execution_authorized'] is False and runtime['execution_authorized'] is False
         and runtime['formal_parent']['admitted'] is False,'B_NO_AUTHORITY')
    pp = probe['policy_pin']; policy = read(pp)
    must(pp == probe['control_files']['policy.json'] == runtime['policy_pin'] ==
         seal['files']['policy.json'] == s['rebinding_interface']['policy_pin'],'B_CONTROL_POLICY_EQUALITY')
    check(s['source_policy_pin'])
    must(policy == read(s['source_policy_pin']) and
         (pp['dev'],pp['ino']) != (s['source_policy_pin']['dev'],s['source_policy_pin']['ino']),
         'B_POLICY_SOURCE_VS_CONTROL_COPY')
    for name,pin in probe['control_files'].items():
        must(pin['path'] == str(C/name),'B_PROBE_CONTROL_PATH'); check(pin); mount_ro(C/name)
    for name,pin in seal['files'].items():
        must(pin == probe['control_files'][name],'B_SEAL_PROBE_FILES'); check(pin)
    for name,key in [('entry-seal.json','entry_seal_pin'),('runtime-selection.json','runtime_selection_pin')]:
        must(native(probe['control_files'][name]) == w[key],'B_REVERSE_PIN')
    must(probe['generation'] == seal['generation'] == runtime['generation'],'B_GENERATION')
    launcher = c['launcher_pin']; check(launcher)
    must(launcher == native(probe['control_files']['launch-runtime.py']) ==
         native(seal['files']['launch-runtime.py']) and launcher['path'] == layout['launcher'], 'B_LAUNCHER')
    must((launcher['bytes'],launcher['sha256']) == (5990,
         '19345b4d741de0bf729e5809934bb2db663f2efede4e836f30cefd0e5e7c8d23'),'B_LAUNCHER_BYTES')
    for name in ('launch-runtime.py','entry-verifier.py','e6lib.py'):
        source = s['programs'][name] if name == 'launch-runtime.py' else s['rebinding_interface']['program_pins'][name]
        check(source)
        must(all(source[k] == policy['programs'][name][k] for k in KEYS if k != 'dev'),
             'B_STATIC_POLICY_PROGRAM_SOURCE')
        must(all(probe['control_files'][name][k] == source[k] for k in ('bytes','sha256')),
             'B_STATIC_CONTROL_PROGRAM_BYTES')
    must(c['main_argv'] == [c['interpreter_pin']['path'],'-B',layout['launcher'],'--execute',
         '--root-release',layout['release'],'--current-control',layout['current']]
         and c['launcher_argv_index'] == 2 and
         str(Path(probe['formal_inspect_argv'][0]).resolve()) == c['interpreter_pin']['path'] and
         probe['formal_inspect_argv'][1:] == ['-B',layout['launcher']],'B_ARGV_DATA')
    must(w['finalizer_argv'] == runtime['finalizer_argv'] == s['finalizer_argv'] and
         w['exec_cwd'] == runtime['cwd'] == c['main_cwd'] == layout['cwd'] and
         w['umask'] == runtime['umask'] == '0077','B_EXEC_DATA')
    bridge = seal['wiring_program_pin']; check(bridge)
    must(bridge == policy['fix21_alignment']['wiring_program_pin'] and
         bridge == native(observed(BASE/'entry_wiring.py')),'B_BRIDGE_POLICY_SEAL')
    must(pub['version'] == 'FIX21_PUBLICATION_RECEIPT_V1' and pub['purpose'] == 'FORMAL' and
         pub['status'] == 'MATERIAL_BOUND_NOT_AUTHORIZED' and pub['call_id'] == a.call_id,'B_PUBLICATION')
    ctx = dict(boot_id=Path('/proc/sys/kernel/random/boot_id').read_text().strip(),
        namespaces={n:os.readlink('/proc/self/ns/'+n) for n in ('user','pid','mnt')},
        uid_map=Path('/proc/self/uid_map').read_text(),gid_map=Path('/proc/self/gid_map').read_text())
    must(pub['context'] == ctx,'B_CONTEXT')
    names = set(s['pa_baseline_six'])
    must(set(pub['items']) == {'pa/'+n for n in names} |
         {'entry/entry_wiring.py','entry/entry-controller.py'},'B_EIGHT_CLOSURE')
    must(set(c['implementation']) == names,'B_IMPLEMENTATION_CLOSURE')
    for key,row in pub['items'].items():
        role,name = key.split('/')
        approved = s['pa_baseline_six'][name] if role == 'pa' else s['programs'][name]
        must(all(row['approved_source_pin'][k] == v for k,v in approved.items() if k != 'dev'),
             'B_APPROVED_SOURCE'); check(row['approved_source_pin'])
        if role == 'pa':
            must(row['approved_source_pin'] == s['formal_pa_materialization']['items'][name]['source_pin'],
                 'B_FORMAL_PA_SOURCE')
        src,dst = row['material_source_pin'],row['destination_pin']
        must(Path(src['path']) == case/'material'/key,'B_PHYSICAL_SOURCE_PATH')
        must(all(src[k] == approved[k] for k in ('bytes','sha256','mtime_ns')) and
             (src['mode'],src['uid'],src['gid']) == ('0644',0,0),'B_COPY_POLICY')
        alias = Path('/pa')/name if role == 'pa' else BASE/name
        must(dst == dict(src,path=str(alias)),'B_ALIAS_NOT_SAME_OBJECT'); check(src); check(dst); mount_ro(alias)
        must((src['dev'],src['ino']) != (row['approved_source_pin']['dev'],row['approved_source_pin']['ino']),
             'B_COPY_REUSED_SOURCE_INODE')
        if role == 'pa':
            must(c['implementation'][name] == dst,'B_CONTRACT_IMPLEMENTATION')
        elif name == 'entry_wiring.py':
            must(bridge == dst,'B_SEAL_RECEIPT_BRIDGE')
    must({p.name for p in BASE.iterdir()} == {'entry_wiring.py','entry-controller.py','static-selection.json',
         'probe-contract.json','publication-receipt.json','dependencies.json','pa-contract.json'},'B_ENTRY_CLOSURE')
    must({p.name for p in Path('/pa').iterdir()} == names,'B_PA_CLOSURE')
    must(inv['version'] == 'FIX21_DEPENDENCIES_V1' and c['dependencies'] == inv['files'] and
         w['dependency_inventory_sha256'] == w['dependency_inventory_pin']['sha256'],'B_DEPENDENCY_BINDING')
    must(len({pin['path'] for pin in inv['files']}) == len(inv['files']),'B_DUPLICATE_DEPENDENCY')
    for pin in inv['files']: check(pin)
    check(c['interpreter_pin'])
    must(c['interpreter_pin'] in inv['files'] and
         any(pin['path'] == '/usr/bin/setpriv' for pin in inv['files']),'B_INTERPRETER_CLOSURE')
    for root,entries in inv['closed_trees'].items():
        must(sorted(str(p.relative_to(root)) for p in Path(root).rglob('*')) == entries,'B_CLOSED_TREE')
    for alias,actual in inv['resolutions'].items():
        must(str(Path(alias).resolve(strict=True)) == actual,'B_RESOLUTION')
    for path in inv['absent_search_paths']:
        must(not os.path.lexists(path),'B_SEARCH_PATH_APPEARED')
    d = read(c['deadline_source']); origin = read(w['deadline_origin_receipt_pin'])
    must(c['deadline_source']['path'] == layout['deadline'] and
         d['version'] == 'FIX21_ORIGINAL_D_V1' and d['purpose'] == origin['purpose'] == 'FORMAL' and
         d['call_id'] == origin['call_id'] == a.call_id and d['boot_id'] == origin['boot_id'] == ctx['boot_id'] and
         d['clock'] == 'CLOCK_MONOTONIC_SECONDS' and
         d['origin'] == 'X61_NAMED_CONTROLLER_ORIGINAL_CALL_RECEIPT' and
         d['origin_receipt_pin'] == w['deadline_origin_receipt_pin'] and
         d['budget_rules'] == s['budget_rules'] and d['budget_source_pin'] == origin['budget_source_pin'] == s['x61_pin'],
         'B_D_PROVENANCE')
    must(d['bounds'] and all(type(b['D']) in (float,int) and math.isfinite(b['D']) and
         b['kind'] == 'CONTROLLER_INVOCATION_OUTER' and b['origin'] == d['origin'] for b in d['bounds']), 'B_D_BOUNDS')
    D = min(b['D'] for b in d['bounds'])
    must(type(d['issued_monotonic']) in (float,int) and math.isfinite(d['issued_monotonic']) and
         d['issued_monotonic'] == origin['issued_monotonic'] <= time.monotonic() < D == origin['original_D'], 'B_D_EXPIRED')
    expected = ['/evidence/'+a.call_id+'/pa-topology','/valwork8-ns/runs','/valwork8-ns/supervisor-output-fix8']
    must(c['output_root'] == w['pa_output_root'] == expected[0] and
         w['finalizer_output_root'] == expected[2] and w['outputs_absent_before_H'] == expected and
         w['outputs_absent_before_M_exec'] == expected[1:],'B_OUTPUT_SELECTION')
    must(not any(os.path.lexists(x) for x in expected),'B_OUTPUT_CONSUMED')
    e6 = S['verify'](domain/'instances/formal-contract-01',observed(domain/'policy.json')['sha256'])
    must(e6['mismatches'] == [],'B_E6_MISMATCH')
    mounts = []
    for row in runtime['mounts']:
        observation = S['independent_observation'](row['target'],exact=True,expected=row['source_pin'])
        S['independent_bound'](row,observation)
        mounts.append(dict(target=row['target'],observation=observation))
    for path in (BASE,Path('/pa'),C,AUTH/'original-deadline.json',Path(w['deadline_origin_receipt_pin']['path'])):
        mount_ro(path)
    check(cp)
    save(rec/'B-INDEPENDENT.json',dict(status='PASS',mismatch_count=0,call_id=a.call_id,
        contract_pin=cp,policy_pin=pp,bridge_pin=bridge,publication_receipt_pin=w['publication_receipt_pin'],
        reader_pin=native(observed(Path(__file__).absolute())),context=ctx,e6=e6,mount_observations=mounts,
        bridge_imported=False,formal_authorization=False,formal_chain_run=False,go_run=False))
except Exception as error:
    save(rec/'B-FAILURE.json',dict(status='STOP',call_id=a.call_id,token=type(error).__name__+':'+str(error)))
    raise
```

### 3.2 两路逐项对照清单

执行者与独立复核者须从新合同实际引用出发保存对象及差异，不能只填「PASS」。

| 链路 | 必须比较的 pin / 路径 |
|---|---|
| 合同身份 | `BASE/pa-contract.json` 的九字段 pin；两路同一 raw bytes/hash/ino；原生 version/mode、entry_wiring.version/purpose/call_id/layout |
| 合同 → static/probe/seal/runtime | 四个合同 pin 分别为 BASE 的 static/probe 与 CONTROL 的 seal/runtime；完整回读 pin，不用投影代入 |
| 控制 policy 等式 | `probe.policy_pin == probe.control_files['policy.json'] == seal.files['policy.json'] == runtime.policy_pin == static.rebinding_interface.policy_pin`，完整 E6 pin 相等且实际固定 CONTROL/policy.json 相符 |
| source 与控制副本 | `static.source_policy_pin` 指向本次 CASE/w21/policy.json；内容与控制副本相同、inode 独立；不能混用旧 1430524/1430691 或旧 hash 作本次期待 |
| rebind 来源 | 原 rebind bytes/hash 不变，实际 argv/raw policy hash/exit=0；seal 原件 pin、探针/control files、generation 与 selection 同实例；不得手改 seal |
| seal → policy → bridge | `seal.wiring_program_pin == policy.fix21_alignment.wiring_program_pin == pin(BASE/entry_wiring.py)`；九字段同本次 receipt 的桥 destination；material 的九字段只替换 path 即为 destination |
| 原生 contract → publication | 合同 publication_receipt_pin 路径 BASE/publication-receipt.json，按新入口副本 inode 核；收据 version/purpose/status/call/context 准确；八件闭包，无旧 call-id |
| 接受源 → 新物化 → alias | 每件 approved_source_pin 对 static/manifest；正式物理前缀 CASE/material/；source bytes/hash/mtime、0644/0:0；新 inode；dest 与 source 除 path 全等；实际 private/ro alias 与 dest 全等 |
| PA implementation | `contract.implementation` 六件逐行等于 receipt PA destination，与 static 的 FORMAL→pa_baseline_six 选择一致，不取 witness `pa_six` |
| launcher 与执行数据 | 合同/探针/seal launcher 九字段相等；5990 B/19345b4d…；policy 源程序、static 源程序与控制 launcher bytes/hash 一致；main_argv/index/cwd/umask、finalizer_argv 只读比较 |
| 依赖 | 合同 dependencies 与完整 inventory.files、inventory pin/sha、解释器/setpriv、closed_trees/resolutions/absent paths 全核；不删慢项或改 closure 白名单 |
| D 与环境 | 本次 origin/deadline pin、boot/context、固定 deadline 路径、预算来源 static.x61_pin、原 issued/D；原时钟期限有效；发布/两路 user,pid,mnt namespace 与 maps 一致 |
| 未授权与未消费 | 授权两文件均不存在；原生 authority 字段原样；三个输出根不存在；不执行合同里的 argv；保留 private/ro 原始 mountinfo/fdinfo 观测 |

注意：A 的正式桥对 static 的 policy 主要有 bytes/hash 判断，本包额外的 A 完整 pin 等式和 B 完整 E6 pin 等式用于证明**同一控制副本**。不要求给原生合同新增顶层 `policy_pin`。

## 4. 证据回收与交付状态

唯一新回收域为：

```text
-02/receipts/controller-evidence/formal-contract-consumption-<call-id>/
  RECOVERY-MANIFEST.json
  recovered/
    publication-receipt.json             v3 原始收据
    PUBLICATION-MEASURED.json / PUBLICATION.json
    material/entry/publication-receipt.json  正式入口收据原字节
    material/entry/pa-contract.json      原生未授权合同原字节
    material/entry/dependencies.json
    material/entry/{两桥,static,probe}
    material/pa/<六件>
    w21/policy.json / static-selection.json
    w21/instances/formal-contract-01/control/{entry-seal.json,policy.json,runtime-selection.json,...}
    w21/instances/formal-contract-01/host-contract.json
    records/{INPUT-PINS,GENERATION-RECORD,POLICY-DELTA,STATIC-DELTA,...}.json
    records/{REBIND,PUBLICATION-BIND,FORMAL-GENERATE,...}.{json,stdout.raw,stderr.raw}
    records/{ENVIRONMENT-before,ENVIRONMENT-published,ENVIRONMENT-final}.json
    records/{A-FORMAL-CONSUMER,B-INDEPENDENT,DUAL-VERIFICATION}.json
    authority/{origin.json,original-deadline.json}
```

控制方还须把两个实际执行脚本、本文、原始 invocation receipt/D 的**原引用文件字节**、其外部控制记录、最外层每个命令的 argv/cwd/env/exit/原始双流、独立复核说明保存在新回收域内的 `controller-records/`（create-only）。脚本内的输入 pin 并不替代脚本原字节；authority/origin.json 的副本也不能替换 deadline 仍引用的原路径。对 `controller-records/` 另建逐叶 `CONTROLLER-RECORDS-MANIFEST.json`，再生成包含 `RECOVERY-MANIFEST.json`、该清单与所有回收叶子的最终 SHA256SUMS；不自包含 SHA256SUMS。不得用 v3 proof 索引要求 H/M/F/K 记录的规则给本包补造空收据。

回收在 namespace 仍存活、原路径可核时进行。`recover` 冻结全部 CASE 普通叶集合、逐叶独立复制、核 bytes/hash/mode/owner/mtime 和独立 inode、再次比对源完整清单；源 pin 与回收 pin 分列。离线副本 inode 永不代填现场 pin。未成功双验时其结果保持 `INCOMPLETE`，失败域一样回收。最后退出本次 namespace；不要改变其他实例挂载，不清理或覆盖失败原件。

只有同一调用 A/B 原生消费均成功、`DUAL-VERIFICATION.json` 的 call/contract/policy/bridge/receipt 完整 pin 全等、`mismatch_count=0`、控制回收完整且独立复核确认，才提交 Root 申请关闭该缺口。**这仍不是 RELEASE，不授予 X61 启动。** W21 封印、旧 15/15 bind、探针/35 格和阻断一主机证明引用既有接受账，不写本次重跑 PASS。

## 5. 失败分支与待 Root 口径

任一步非零、字段缺失、pin 或路径不符、context 不同、namespace/mount 能力不足、原始 D 缺失/过期、固定 alias/输出/域碰撞、rebind 或完整依赖校验失败：**立即停后续工作**，记录原异常类型与 token、输入/实际 pin、argv、exit、stdout/stderr、环境；只允许回收失败域和报告。禁止重写产物、续 D、换 call-id 在原目录重试、改 inode/hash/dev、抽掉慢校验、把 `protected`/read_sources 关掉、映射路径或将错误转 PASS。重试必须另立原始调用、全新 call-id/目录并保留前次原件。

重点 token：`PUBLICATION_PHYSICAL_SOURCE_PATH_MISMATCH`、`PUBLICATION_APPROVED_SOURCE_DRIFT`、`PUBLICATION_COPY_POLICY_MISMATCH`、`PUBLICATION_ALIAS_EXPECTATION_NOT_FROM_SOURCE`、`PUBLICATION_CONTEXT_MISMATCH`、`PUBLICATION_NOT_READONLY`、`SEAL_WIRING_PROGRAM_MISMATCH`、`ROOT_STATIC_POLICY_BRIDGE_MISMATCH`、`DEPENDENCY_PIN_MISMATCH`、`DEPENDENCY_TREE_CLOSURE_MISMATCH`、`FORMAL_D_SOURCE_REQUIRED_NOT_FIXTURE`、`ORIGINAL_D_EXPIRED`、`CONTRACT_CREATE_ONLY_COLLISION`；保留程序实际输出，不把本表当错误白名单。

**当前无「授权门挡住合同生成」问题，不申请放宽。** 若执行发现本包所读程序与现场不同或正式 CLI 仍在未签授权状态拒绝：先报告精确源码 pin、token 与失败位置，不自动替代。最小可讨论替代是 **同一 W20 `generate-instance.py:208` 的 `make_contract(layout,static_path,probe_path,output,call_id,pa_output,deadline_path,dep_path,implementation=真实发布实现,publication_receipt_pin=真实收据pin)`**：它本身没有授权参数/输出，可产同 schema；但直接调用绕过 `formal()` 的 original-D/protected/publication/path 检查和依赖 inventory 的正式构造，**不等价于正式 CLI 路径**。需补原条件逐项独立验证，且原生完整 consumer 双验仍必需。`review()` 虽也产同 schema，却是 `NONSTART_REVIEW`、过期本地 D、可手工建模 seal，不满足本次关闭；v3 `derive_proof.py` 也改变执行 argv/作用域，不能替代。

推荐口径：坚持原 `formal-proposal`；无控制方原始 D 或现场能力则保留缺口，向 Root 提交「是否接受直接调用 make_contract 并完整补齐 formal 前置证明」的**待裁定问题**。控制方不得自行选择替代、不以修生成器或签生产授权越过本轮范围。

## 6. 本包本地核验范围

设计阶段只读取了裁定及上述源程序/既有收据，核对接口、固定路径、SHA 与生成状态；执行包内 Python 可作语法编译、shell 可作 `bash -n`，不运行任何物化/挂载/原生合同生成或双验。现场执行结果由新调用收据据实填写；本文不预填成功。
