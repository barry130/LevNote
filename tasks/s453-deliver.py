#!/usr/bin/env python3
"""S453 read-only raw JSONL accounting and create-only evidence/report delivery."""
from pathlib import Path
from collections import Counter, defaultdict
from datetime import datetime, timezone
import hashlib, json, os

ROOT=Path('/home/hatch/workspace/projects/LevNote')
DOMAIN=ROOT/'.localtools/bodhi-continuation/a9-smallchain-20261130-05'
RUN=DOMAIN/'runs/test-s445-01'
OUT=ROOT/'tasks/s453-evidence'
REV=DOMAIN/'s434-revision-01'
TERM={'pass','fail','skip'}
def load(p):return json.loads(p.read_bytes())
def lines(p):return [json.loads(x) for x in p.read_bytes().splitlines()]
def save(p,obj):
    with p.open('x',encoding='utf-8') as f:json.dump(obj,f,ensure_ascii=False,indent=2);f.write('\n');f.flush();os.fsync(f.fileno())
def pin(p):
    a=p.stat();b=p.read_bytes();z=p.stat()
    assert (a.st_dev,a.st_ino,a.st_size,a.st_mtime_ns,a.st_ctime_ns)==(z.st_dev,z.st_ino,z.st_size,z.st_mtime_ns,z.st_ctime_ns)
    return dict(path=str(p.relative_to(ROOT)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest())
def rel(p):return str(p.relative_to(ROOT))
def link(p):return '['+p.name+']('+str(p)+')'
def main():
    wait=load(OUT/'launcher-wait.json')
    final=load(RUN/'run-final.json') if (RUN/'run-final.json').exists() else load(RUN/'stop-receipt.json')
    plan=load(REV/'execution-plan-frozen.json');contract=load(REV/'expected-descendants.json')
    audit=load(RUN/'audit/mechanical-check.json') if (RUN/'audit/mechanical-check.json').exists() else None
    top={k for c in plan['test']['commands'] for k in c['required_top_level']}
    desc={r['key'] for r in contract['identities'] if r['allowed']};expected=top|desc
    counts=defaultdict(Counter);refs=defaultdict(list);packages=[];raw_errors=[];failures=[]
    all_counts=Counter();top_counts=Counter();desc_counts=Counter();streams={}
    for c in plan['test']['commands']:
        cid=c['command_id'];d=RUN/'commands'/cid;p=d/'test.jsonl';stdout=d/'stdout.raw'
        if not p.exists() and stdout.exists():p=stdout
        row=dict(command_id=cid,package=c['package'],expected_top=len(c['required_top_level']),expected_desc=sum(k.startswith(c['package']+'::') for k in desc),status='NOT_RUN',exit_code=None,pass_count=0,fail=0,skip=0,package_terminals={})
        if p.exists():
            streams[cid]=str(p);pc=Counter();tc=Counter()
            raw=p.read_bytes()
            if not raw.endswith(b'\n'):raw_errors.append(dict(command_id=cid,kind='truncated-stream'))
            for n,line in enumerate(raw.splitlines(),1):
                try:e=json.loads(line)
                except Exception as ex:raw_errors.append(dict(command_id=cid,line=n,error=repr(ex)));continue
                name=e.get('Test');action=e.get('Action')
                if not name:
                    if action in TERM:pc[action]+=1
                    continue
                key=e['Package']+'::'+name;counts[key][action]+=1
                refs[key].append(dict(command_id=cid,line=n,action=action))
                if action in TERM:
                    tc[action]+=1;all_counts[action]+=1
                    (desc_counts if '/' in name else top_counts)[action]+=1
                    if action=='fail':failures.append(dict(key=key,reference=dict(command_id=cid,line=n),event=e))
            cr=load(d/'command-result.json') if (d/'command-result.json').exists() else {}
            row.update(status=cr.get('status','STARTED_NO_FINAL_RECEIPT'),exit_code=cr.get('exit_code'),pass_count=tc['pass'],fail=tc['fail'],skip=tc['skip'],package_terminals=dict(pc),raw=pin(p))
            if (d/'command.json').exists():assert load(d/'command.json')['argv']==c['argv']
        packages.append(row)
    observed=set(counts);waived={x['key']:x for x in (audit or {}).get('waived_descendants',[])}
    diff=dict(expected_count=len(expected),observed_count=len(observed),missing=sorted(expected-observed),extra=sorted(observed-expected),
              missing_without_frozen_skip_waiver=sorted(expected-observed-set(waived)),waived_descendants=list(waived.values()),
              missing_command_streams=[c['command_id'] for c in plan['test']['commands'] if c['command_id'] not in streams],raw_errors=raw_errors)
    unfinished=[dict(key=k,actions=dict(v),references=refs[k]) for k,v in counts.items() if v['run'] and sum(v[t] for t in TERM)==0]
    diff['started_without_terminal']=unfinished
    save(OUT/'execution-set-differences.json',diff)
    save(OUT/'per-package-results.json',packages)
    save(OUT/'terminal-counts.json',dict(method='Each raw JSONL Test pass/fail/skip event counted once; package terminals separate; never inferred from command exits.',all_tests=dict(all_counts),top_level=dict(top_counts),descendants=dict(desc_counts),package_terminals={r['command_id']:r['package_terminals'] for r in packages},failures=failures))
    a9=lines(RUN/'audit/a9-33-check.jsonl') if audit else []
    a8=lines(RUN/'audit/a8-nine-check.jsonl') if audit else []
    assert len(a9)==33 and len(a8)==9, 'The original revision-01 auditor output is required before delivery'
    assert {x['key'] for x in a9}==set(plan['test']['required_a9'])
    assert {x['key'] for x in a8}==set(plan['test']['forbidden'])
    ledger=lines(RUN/'audit/full-depth-ledger.jsonl')
    for x in ledger:
        assert Counter(x['actions'])==counts[x['key']], 'Independent raw count differs from auditor: '+x['key']
    # Copy no raw data: index original files and exact failure event line numbers.
    failure_index=[]
    for c in packages:
        if c['fail'] or c['status'] in ('FAIL','STOP','STARTED_NO_FINAL_RECEIPT'):
            d=RUN/'commands'/c['command_id']
            failure_index.append(dict(command_id=c['command_id'],files=[pin(d/n) for n in ['command.json','invocation.json','stdout.raw','stderr.raw','test.jsonl','wait.json','exit.json','command-result.json'] if (d/n).exists()],test_failures=[f for f in failures if f['reference']['command_id']==c['command_id']]))
    save(OUT/'failure-original-index.json',failure_index)
    assembly=load(OUT/'archive-assembly.json');before=load(OUT/'archive-before.json');arc=DOMAIN/'preflight'
    assert (arc/'x148o-original-report.md').read_bytes()==(ROOT/'tasks/x148o-result.md').read_bytes()
    assert (arc/'x148p-supplement.txt').read_bytes()==(ROOT/'tasks/x148p-supplement.txt').read_bytes()
    assert (arc/'x148o-result.md').read_bytes()==(arc/'x148o-original-report.md').read_bytes()+bytes.fromhex(assembly['boundary_hex'])+(arc/'x148p-supplement.txt').read_bytes()
    assert pin(arc/'report-pins.s452-original.json')['sha256']==before['binding']['sha256']
    access=load(OUT/'goals-access.json');fullpins=load(OUT/'full-pin-summary.json')
    cleanup=load(RUN/'cleanup.json') if (RUN/'cleanup.json').exists() else {}
    release=load(RUN/'slot-release-receipt.json')
    finalguard=load(RUN/'input-after.json') if (RUN/'input-after.json').exists() else {}
    save(OUT/'delivery-readback.json',dict(time=datetime.now(timezone.utc).isoformat(),archive_byte_checks=True,
         raw_counts_equal_original_auditor_ledger=True,final_input_guard_match=finalguard.get('match'),
         slot_release=release,launcher_exit=wait['exit_code'],stage_status=final['stage_status'],
         independent_review='X148 / X148q PENDING',source_edits_by_executor=0,reruns=0,vet='NOT_RUN',build='NOT_RUN'))
    out=[]
    def w(s=''):out.append(s)
    w('# S453 · Freeze-05 test 阶段结果')
    w();w('执行者：星驰 / S453，续 S452。冻结代：`S445-A9-Base-Freeze-05`。独立复审者：**X148 / X148q，PENDING**。')
    w();w('**阶段结果：`'+final['stage_status']+'`；冻结 launcher exit='+str(wait['exit_code'])+'。** '+str(final.get('stop_reason'))+'。本报告为执行和机械审计结果，不构成独立复审、产品验收或 vet/build 放行。')
    w();w('goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks` 实测 `ST_RDONLY='+str(access['ST_RDONLY']).lower()+'`、`W_OK='+str(access['W_OK']).lower()+'`，且在允许写域外；故报告保存于项目 `tasks/s453-result.md`。')
    w();w('## 归档组装与补充 pin 出入')
    w();w('已先通读 `tasks/x148p-result.md` 全文及 X148p §3 指令；补充按交付文本原字节使用。原归档报告和旧 report-pins 以改名方式保留，分别为 `preflight/x148o-original-report.md`、`preflight/report-pins.s452-original.json`；项目和 goals 的原报告未改动。冻结入口要求的 `preflight/x148o-result.md` 现为组合归档，`preflight/report-pins.json` 已绑定组合件。')
    w();w('| 对象 | bytes | SHA-256 |');w('|---|---:|---|')
    for label,k in [('原报告','original_report'),('补充原文','supplement'),('组合归档','combined_report'),('旧绑定原件','original_binding'),('更新后绑定','updated_binding')]:
        p=assembly[k];w('| '+label+' | '+str(p['bytes'])+' | `'+p['sha256']+'` |')
    w();w('组合顺序为原报告 3,075 B + LF + 字面分隔行 `----- X148o ORIGINAL REPORT / X148p SUPPLEMENT BOUNDARY -----` + LF + 补充全文。原报告没有末尾 LF，因此两侧换行均属于额外边界（共 '+str(assembly['boundary_bytes'])+' B），未改动原报告。已自验原报告前缀逐字节相等、补充与交付原件逐字节相等，组合件同时含 `X148o`、`PREFLIGHT_PASS`、`S445-A9-Base-Freeze-05`；交付时再次回读通过。')
    w();w('**单列 pin 出入，待 X148q 裁定：** X148p 报告声称补充独立 pin 为 **4,245 B / `c0c7867ac240c6c7e8afe370b7f4bc4740a949d4a6c3b8a9fe10b0cf44fcbd5a`**；实际交付文本为 **1,909 B / `9fcdba3e07c5d24e2ce98ba409779a3f58d6a8a9455ff6745a68fa205e54fb77`**。本执行按用户明确授权采用实测交付值，未为凑 pin 更改正文，未自行裁定报告声称 pin 的来源。')
    w();w('组装与逐项回读证据：'+link(OUT/'archive-assembly.json')+'、'+link(OUT/'archive-before.json')+'、'+link(OUT/'launch-binding.json')+'。')
    w();w('## 开工守卫与执行边界')
    w();w('授权来源为本轮用户指令及 goals `s453-brief.txt`，延续 S452 brief 中其他会话只读/账本、不写产品树、不占 Go 槽的声明。开工时本执行者无产品写线，仅执行 test；controller Bodhi，executor 星驰 / S453，结果复审 X148 / X148q。无源码、测试源码或冻结 launcher/审计器/守卫改动；预检归档绑定更新是本轮明确授权的唯一旧路径更新。')
    w();w('全量回读：'+fullpins['started']+' 至 '+fullpins['completed']+'。八字段 bytes/SHA-256/device/inode/mode/nlink/mtime_ns/ctime_ns 全对。')
    w();w('| Pin 集 | 检查 | 通过 | 不符 |');w('|---|---:|---:|---:|')
    for r in fullpins['groups']:w(f"| {r['group']} | {r['checked']} | {r['passed']} | {r['failed']} |")
    w();w('合计 **'+str(fullpins['checks'])+' 次比对，0 不符**；17,291 件冻结输入、1,838 份目录记录及路径成员集相同；原 revision-01 verify() 的冻结输入及 34 份原始证据也匹配。开工观察取得 `flock /tmp/levnote-native-go.slot.lock`，fd/path 身份一致，/proc 扫描其他 Go 进程 0、失败 0；观察后释放。正式 S437 独立重取排他锁并取得争用拒绝证明，持锁覆盖执行、最终守卫、清理、原始输出封存；最后释放记录见 '+link(RUN/'slot-release-receipt.json')+'。')
    w();w('冻结 launcher 仅调用一次；全新 `runs/test-s445-01` 从 test-01 启动，逐包按原计划顺序。命令唯一入口 `bash .localtools/native-go.sh test`，全部保留 `-json -vet=off -p=1 -parallel=1 -count=1 -timeout=300s -shuffle=off`，无 `-failfast`。已启动命令 argv 与冻结计划逐字核对；未运行 Go list 或独立枚举命令。遇真实失败按原停跑规则在当前包退出后停止，无同代重试、无跳序、无源码修正，**vet/build 均 NOT_RUN**。')
    w();w('S437 原件中的 S435b/S433/X148d/X148e 等标签保留为历史兼容元数据；实际本次执行身份、代号、复审及授权由 S445 launcher、S453 独立绑定回执和本报告给出，没有改写冻结控制原文。')
    w();w('## 逐包结果与 JSONL 终态计数')
    w();w('| 命令 | 包（省略 levnote.local/native/） | 预期顶层 | 预期子例 | PASS | FAIL | SKIP | exit | 状态 |');w('|---|---|---:|---:|---:|---:|---:|---|---|')
    for r in packages:w('| '+r['command_id']+' | '+r['package'].removeprefix('levnote.local/native/')+' | '+str(r['expected_top'])+' | '+str(r['expected_desc'])+' | '+str(r['pass_count'])+' | '+str(r['fail'])+' | '+str(r['skip'])+' | '+str(r['exit_code'] if r['exit_code'] is not None else '—')+' | '+r['status']+' |')
    w();w('| JSONL Test 终态范围 | PASS | FAIL | SKIP | 合计 |');w('|---|---:|---:|---:|---:|')
    for label,c in [('顶层',top_counts),('子例（全部层级）',desc_counts),('合计',all_counts)]:w('| '+label+' | '+str(c['pass'])+' | '+str(c['fail'])+' | '+str(c['skip'])+' | '+str(sum(c.values()))+' |')
    w();w('以上按每个真实 JSONL `Test` 终态事件逐项计数；包级终态单列在 '+link(OUT/'terminal-counts.json')+'，不计入测试数。未启动命令不冒充 SKIP；命令退出码、launcher exit、审计错误数均不充当测试 FAIL 数。')
    if unfinished:
        w();w('已启动但未取得 Test 终态（不计作额外 FAIL）：'+', '.join('`'+x['key']+'`' for x in unfinished)+'。其完整动作及原流行号另列于 execution-set-differences.json 的 started_without_terminal。')
    w();w('## A9 33 个顶层身份逐名终态')
    w();w('| 身份（完整 package::Test） | run | PASS | FAIL | SKIP | 原审计结论 |');w('|---|---:|---:|---:|---:|---|')
    for r in a9:w('| `'+r['key']+'` | '+str(r['run'])+' | '+str(r['pass_count'])+' | '+str(r['fail'])+' | '+str(r['skip'])+' | '+r['check']+' |')
    w();w('原审计引用精确到 command_id/JSONL 行号：'+link(RUN/'audit/a9-33-check.jsonl')+'。缺失项没有终态，不冒充 FAIL 或 SKIP。')
    w();w('## A8 九行审计')
    w();w('| 身份 | 观察到事件数 | run | terminal | stream_set_complete | 原审计结论 |');w('|---|---:|---:|---:|---|---|')
    for r in a8:w('| `'+r['key']+'` | '+str(r['events'])+' | '+str(r['run'])+' | '+str(r['terminal'])+' | '+str(r['stream_set_complete']).lower()+' | '+r['check']+' |')
    w();w('A8 只有完整执行流及其他全部检查成功后才可声明 ZERO_EVENTS；当前严格采用 revision-01 原始结论。观察到零事件与完整流零事件证明分开表述。原件：'+link(RUN/'audit/a8-nine-check.jsonl')+'。')
    w();w('## 执行集差异与机械审计')
    w();w('revision-01 原审计器 exit='+str(load(RUN/'auditor-wait.json')['exit_code'])+'；status=`'+audit['status']+'`，stream_set_complete='+str(audit['stream_set_complete']).lower()+'。预期 1,999 顶层 + 3,541 子例 = **5,540 身份**；实际观察 **'+str(len(observed))+'**；缺失 **'+str(len(diff['missing']))+'**，多余 **'+str(len(diff['extra']))+'**，冻结来源 skip 豁免缺失 '+str(len(waived))+'，未豁免缺失 '+str(len(diff['missing_without_frozen_skip_waiver']))+'。缺失命令流：'+', '.join(diff['missing_command_streams'])+'。')
    w();w('缺失、多余逐名完整清单（不省略）：'+link(OUT/'execution-set-differences.json')+'；逐名动作/引用账本：'+link(RUN/'audit/full-depth-ledger.jsonl')+'；原审计全部错误：'+link(RUN/'audit/mechanical-check.json')+'。另由本交付器直接重读全部实际 JSONL，逐身份 action 计数与原审计账本完全相同。机械审计错误种类分布：`'+json.dumps(dict(Counter(e['kind'] for e in audit['errors'])),ensure_ascii=False)+'`。')
    w();w('## 真实失败原件索引')
    for f in failures:
        k=f['key'];ref=f['reference'];w();w('- `'+k+'`，原始终态位于 `commands/'+ref['command_id']+'/test.jsonl` 第 '+str(ref['line'])+' 行。')
        for e in lines(RUN/'commands'/ref['command_id']/'test.jsonl'):
            if e.get('Package','')+'::'+e.get('Test','')==k and e.get('OutputType')=='error':w('  原始错误：`'+e['Output'].strip().replace('`','\\`')+'`。')
    for cid,sp in streams.items():
        for n,e in enumerate(lines(Path(sp)),1):
            if 'panic: test timed out' in e.get('Output',''):
                w();w('包级超时原文：`'+e['Output'].strip()+'`，'+cid+' 原始 JSONL 第 '+str(n)+' 行；该包级输出不折算成一条 Test FAIL。')
    w();w('每个失败命令的 command/invocation、原始 stdout/stderr、JSONL、wait/exit、command-result 的 bytes/SHA 及失败终态行号均列于 '+link(OUT/'failure-original-index.json')+'。原始流未改写；`stdout.raw` 与 `test.jsonl` 由 S437 原件硬链接（或保真复制），保留原件。')
    w();w('最终输入守卫 match='+str(finalguard.get('match')).lower()+'；已启动子进程已 wait、清理及锁释放详见 '+link(RUN/'cleanup.json')+'、'+link(RUN/'slot-release-receipt.json')+'；交付回读见 '+link(OUT/'delivery-readback.json')+'。**保持 test 失败/不完整状态，X148q 独立复审 PENDING；vet/build 未运行且不放行。**')
    report=ROOT/'tasks/s453-result.md'
    with report.open('x',encoding='utf-8') as f:f.write('\n'.join(out)+'\n');f.flush();os.fsync(f.fileno())
    save(OUT/'report-pin.json',pin(report))
    print(json.dumps(dict(report=pin(report),stage=final['stage_status'],counts=dict(all_counts),observed=len(observed),missing=len(diff['missing']),extra=len(diff['extra']),a9_match=sum(r['check']=='MATCH' for r in a9),a8_zero=sum(r['check']=='ZERO_EVENTS' for r in a8)),ensure_ascii=False))
if __name__=='__main__':main()
