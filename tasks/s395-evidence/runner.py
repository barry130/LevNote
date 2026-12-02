#!/usr/bin/env python3
"""S395 create-only evidence runner. No product writes; stop at first FAIL.
Read-only utility source adapted from S368b; its old runner is never launched.
"""
import collections, ctypes, fcntl, hashlib, json, os, re, shlex, signal, struct, subprocess, sys, time, traceback
from datetime import datetime, timezone
from pathlib import Path
ROOT = Path('/home/hatch/workspace/projects/LevNote')
OUT = ROOT / 'tasks/s395-evidence'
HOST_PID = int(next(x.split(':',1)[1].split()[0] for x in Path('/proc/self/status').read_text().splitlines() if x.startswith('NSpid:')))
ACTIVE = None
def now(): return datetime.now(timezone.utc).isoformat()

def sha(b): return hashlib.sha256(b).hexdigest()

def save(name, data):
    p = OUT / name
    with p.open('x', encoding='utf-8') as f: f.write(json.dumps(data, ensure_ascii=False, indent=2)+'\n')

def snapshot(p):
    st = p.lstat()
    if p.is_symlink() or not p.is_file(): raise RuntimeError('Nonregular input '+str(p))
    b = p.read_bytes()
    return dict(path=str(p.relative_to(ROOT)), bytes=len(b), sha256=sha(b), inode=st.st_ino, mode=st.st_mode, mtime_ns=st.st_mtime_ns, ctime_ns=st.st_ctime_ns)

def names(p): return re.findall(r'^func (Test\w+)\(', p.read_text(), re.M)

def identity(pkg, name): return 'levnote.local/native/'+pkg+'::'+name

class Watcher:
    def __init__(self, dirs, files):
        self.libc=ctypes.CDLL(None,use_errno=True)
        self.fd=self.libc.inotify_init1(os.O_NONBLOCK|os.O_CLOEXEC)
        if self.fd<0: raise OSError(ctypes.get_errno(),'inotify_init1')
        self.wds={}; self.mask=0x2|0x4|0x8|0x40|0x80|0x100|0x200|0x400|0x800
        for p in sorted(set(dirs+files)):
            wd=self.libc.inotify_add_watch(self.fd,os.fsencode(p),self.mask)
            if wd<0: raise OSError(ctypes.get_errno(),'inotify_add_watch '+str(p))
            self.wds[wd]=p
    def check(self):
        events=[]
        while True:
            try: b=os.read(self.fd,65536)
            except BlockingIOError: break
            if not b: break
            off=0
            while off<len(b):
                wd,mask,cookie,n=struct.unpack_from('iIII',b,off); off+=16
                name=os.fsdecode(b[off:off+n].split(b'\0')[0]);off+=n
                events.append(dict(path=str(self.wds.get(wd,'UNKNOWN')),name=name,mask=mask,cookie=cookie))
        if events:
            save('STOP-input-write-events.json',dict(time=now(),events=events)); raise RuntimeError('Frozen input write event (or inotify overflow)')

def scan_processes():
    found=[]
    for p in Path('/proc').iterdir():
        if not p.name.isdigit(): continue
        try:
            stat=(p/'stat').read_text();rest=stat[stat.rfind(')')+2:].split()
            comm=(p/'comm').read_text().strip();raw=(p/'cmdline').read_bytes();args=raw.split(b'\0');base=os.path.basename(os.fsdecode(args[0])) if args else ''
            if rest[0]=='Z': continue
            if comm in ['go','go.exe','compile','link','vet','gofmt','asm','cgo'] or comm.endswith('.test') or base in ['go','go.exe','compile','link','vet','gofmt','asm','cgo'] or base.endswith('.test') or (base in ['bash','sh'] and any(x.endswith(b'native-go.sh') for x in args[1:3])):
                status=dict(line.split(':',1) for line in (p/'status').read_text().splitlines() if ':' in line)
                nspgid=[int(x) for x in status['NSpgid'].split()]
                nspid=[int(x) for x in status['NSpid'].split()]
                found.append(dict(pid=int(p.name),ppid=int(rest[1]),pgrp=int(rest[2]),local_pgrp=nspgid[-1],nspgid=nspgid,nspid=nspid,comm=comm,argv=[os.fsdecode(x) for x in args if x]))
        except (FileNotFoundError,ProcessLookupError): pass
        except PermissionError as e: raise RuntimeError('Cannot reliably inspect /proc: '+str(e))
    return sorted(found,key=lambda x:x['pid'])

def check_frozen(frozen,full=False):
    drift=[]
    for n,row in frozen.items():
        p=ROOT/n
        try:
            st=p.lstat();same=(st.st_size==row['bytes'] and st.st_ino==row['inode'] and st.st_mode==row['mode'] and st.st_mtime_ns==row['mtime_ns'] and st.st_ctime_ns==row['ctime_ns'])
            if not same or (full and sha(p.read_bytes())!=row['sha256']): drift.append(n)
        except OSError: drift.append(n)
    if drift:
        save('STOP-input-drift.json',dict(time=now(),paths=drift));raise RuntimeError('Frozen inputs drifted')

def resolve_host_group(local_pid):
    for p in Path('/proc').iterdir():
        if not p.name.isdigit(): continue
        try:
            rest=(p/'stat').read_text().rsplit(')',1)[1].split()
            if int(rest[1]) != HOST_PID: continue
            status=dict(line.split(':',1) for line in (p/'status').read_text().splitlines() if ':' in line)
            nspid=[int(x) for x in status['NSpid'].split()]
            nspgid=[int(x) for x in status['NSpgid'].split()]
            if nspid[-1] != local_pid: continue
            assert int(rest[2])==int(p.name)==nspid[0] and nspgid[-1]==local_pid
            return int(rest[2])
        except (FileNotFoundError,ProcessLookupError): pass
    raise RuntimeError('Cannot bind owned child to a host process group')

def prepare():
    stopped = json.loads((OUT/'write-stop.json').read_text())
    old_root = ROOT/'tasks/s368b-evidence/run-03'
    old_freeze = {r['path']:r for r in json.loads((old_root/'frozen-inputs.json').read_text())['files']}
    checks = []
    for row in json.loads((old_root/'inputs-28-check.json').read_text()):
        got = snapshot(ROOT/row['path'])
        expected = row['expected']
        if row['path'] == 'native/app/workbench_chrome.go':
            assert got['bytes'] == 8521
            assert expected == 'f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec'
        checks.append(dict(**got,expected=expected,match=got['sha256']==expected,basis=row['basis']))
    save('inputs-28-check.json',checks)
    assert len(checks)==28 and all(r['match'] for r in checks), '28-input mismatch'
    four = []
    for rel in ['native/ui/editor/editor.go','native/app/source_language_rename.go','native/ui/editor/tab_navigation_a15_test.go','native/app/source_language_rename_tab_a15_test.go']:
        got=snapshot(ROOT/rel)
        expected=stopped['stopped']['sha256'] if rel.endswith('/source_language_rename_tab_a15_test.go') else old_freeze[rel]['sha256']
        four.append(dict(**got,expected=expected,match=got['sha256']==expected,basis='S395 stopped authorized test' if rel.endswith('/source_language_rename_tab_a15_test.go') else 'S368 stopped read-only image'))
    save('four-stopped-check.json',four)
    assert all(r['match'] for r in four), 'Four stopped inputs mismatch'
    s374=json.loads((ROOT/'tasks/s374-evidence/after.json').read_text())
    s374_checks=[]; excluded=[]
    for row in s374['files']:
        got=snapshot(ROOT/row['path'])
        s374_checks.append(dict(**got,expected=row['sha256'],match=got['sha256']==row['sha256']))
        for name in row['added_top_level_names']:
            assert names(ROOT/row['path']).count(name)==1
            excluded.append(identity('app' if '/app/' in row['path'] else 'modules/graphview',name))
    save('s374-after-check.json',s374_checks)
    assert len(excluded)==9 and all(r['match'] for r in s374_checks)
    save('s374-excluded-identities.json',excluded)
    design=json.loads((ROOT/'.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json').read_text())
    full=[r['identity'] for r in design['cases']]
    declared=[identity(pkg,n) for pkg,file in [('ui/editor','native/ui/editor/tab_navigation_a15_test.go'),('app','native/app/source_language_rename_tab_a15_test.go')] for n in names(ROOT/file)]
    assert len(full)==len(set(full))==22 and set(full)==set(declared)
    related_files=['source_language_rename_test.go','source_language_rename_controls_test.go','source_language_rename_lifecycle_test.go','source_language_lifecycle_test.go','command_palette_test.go','workbench_theme_test.go']
    related=[identity('app',n) for file in related_files for n in names(ROOT/'native/app'/file)]+[identity('app','TestSyntaxPalettesMeetContrastAndFollowTheme')]
    editor=[identity('ui/editor',n) for p in sorted((ROOT/'native/ui/editor').glob('*_test.go')) for n in names(p) if not n.startswith('TestA15Tabfix')]
    # Revalidate current declarations and all relevant source bytes before
    # reusing old child names as a new EXPECTED set, never as new results.
    tests=[ROOT/'native/app'/f for f in related_files]
    tests += [p for p in (ROOT/'native/app').glob('*_test.go') if 'TestSyntaxPalettesMeetContrastAndFollowTheme' in names(p)]
    tests += [p for p in (ROOT/'native/ui/editor').glob('*_test.go') if p.name!='tab_navigation_a15_test.go']
    membership=[]
    for p in sorted(set(tests)):
        got=snapshot(p); prior=old_freeze[got['path']]
        membership.append(dict(**got,expected=prior['sha256'],match=got['sha256']==prior['sha256']))
    save('regression-current-source-check.json',membership)
    assert all(r['match'] for r in membership), 'Existing regression source changed: re-enumeration needs review'
    app_children=json.loads((old_root/'03-app-related-t02-color-audit.json').read_text())['actual_all_identities']
    editor_children=json.loads((old_root/'04-editor-existing-audit.json').read_text())['actual_all_identities']
    assert set(related)=={x for x in app_children if '/' not in x.split('::')[1]}
    assert set(editor)=={x for x in editor_children if '/' not in x.split('::')[1]}
    assert len(related)==len(set(related)) and len(editor)==len(set(editor))
    stages=[dict(name='01-full-twenty-two',packages=['./ui/editor/','./app/'],roots=full,expected=full,allowed_skips=[]),
            dict(name='02-app-related-t02-color',packages=['./app/'],roots=related,expected=app_children,allowed_skips=[]),
            dict(name='03-editor-existing',packages=['./ui/editor/'],roots=editor,expected=editor_children,allowed_skips=[identity('ui/editor','TestRenderAcceptance')])]
    for stage in stages:
        assert not(set(stage['expected'])&set(excluded))
        stage['run_regex']='^('+'|'.join(re.escape(x.split('::')[1]) for x in stage['roots'])+')$'
        stage['argv']=['bash','.localtools/native-go.sh','test','-json','-p','1','-parallel','1','-count=1','-timeout=300s','-shuffle=off','-failfast']+stage['packages']+['-run',stage['run_regex']]
        stage['parent_budget_seconds']=900
    plan=dict(time=now(),executor='S395（星驰）',independent_reviewer='X134（星驰）; pre-named by Bodhi in S387; design PASS only; test after-image/results pending',ruling='R39 Q2/Q4 + direct S395 assignment',source_write_stop=stopped,stages=stages,excluded_identities=excluded,slot='/tmp/levnote-native-go.slot.lock',fail_policy='-failfast; real FAIL stops this generation immediately, unexecuted identities recorded NOT_RUN; no regression after a failed 22 stage',run_gate='PENDING X134 actual-image scenario-contract review and control clarification; prepare does not run Go',app_full_package='DEFERRED',A15_K12_TAB_001='OPEN',child_enumeration_basis='Reused names only after current source hash equality and root declaration equality; no old scores carried forward')
    save('execution-plan-frozen.json',plan)
    paths=set(); dirs=[]
    for d in ['app','cmd','core','formats','modules','ui','vendor','dependency-patches']:
        base=ROOT/'native'/d
        dirs += [base]+[p for p in base.rglob('*') if p.is_dir()]
        paths.update(p for p in base.rglob('*') if p.is_file())
    paths.update(p for p in (ROOT/'native').glob('go.*') if p.is_file())
    paths.update(ROOT/p for p in ['.localtools/native-go.sh','.localtools/env.sh','.localtools/go1.27.3/bin/go','.localtools/go1.27.3/VERSION'])
    paths.update(p for p in (ROOT/'.localtools/go1.27.3/pkg/tool/linux_amd64').rglob('*') if p.is_file())
    for d in ['.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129','tasks/s368-evidence','tasks/s374-evidence']:
        base=ROOT/d
        dirs += [base]+[p for p in base.rglob('*') if p.is_dir()]
        paths.update(p for p in base.rglob('*') if p.is_file())
    paths.update(ROOT/p for p in ['.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md','.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md','tasks/s387-result.md','tasks/s384-result.md','tasks/s368b-result.md','tasks/s368b-correction-supplement-20261129.md'])
    paths.update(OUT/p for p in ['runner.py','execution-plan-frozen.json','write-stop.json','scenario-contract-preflight.json','x134-design-review.read-only-copy.md'])
    watch=Watcher(dirs,[p for p in paths if not any(p.is_relative_to(d) for d in dirs)])
    frozen={str(p.relative_to(ROOT)):snapshot(p) for p in sorted(paths)}
    watch.check()
    save('frozen-inputs.json',dict(time=now(),count=len(frozen),files=list(frozen.values()),policy='create-only actual stopped bytes; all hashes/stat before and after commands, inotify/stat/proc sampling during commands'))
    save('preparation-complete.json',dict(time=now(),Go_invoked=False,freeze_count=len(frozen),inputs_28_equal=True,four_stopped_equal=True,s374_equal=True,full_22_count=len(full),app_roots=len(related),app_all_depth=len(app_children),editor_roots=len(editor),editor_all_depth=len(editor_children),execution='PENDING pre-run scenario-contract gate; no Go launch'))
    print('PREPARED',len(frozen),'frozen inputs; 22 +',len(app_children),'app +',len(editor_children),'editor planned identities; NO GO INVOKED',flush=True)

def audit(stage):
    runs=collections.Counter(); terms=collections.defaultdict(list); packages=[]; parse_errors=[]
    for line_no,line in enumerate((OUT/(stage['name']+'.jsonl')).read_text().splitlines(),1):
        try: event=json.loads(line)
        except Exception as exc: parse_errors.append(dict(line=line_no,error=str(exc)));continue
        if event.get('Test'):
            ident=event['Package']+'::'+event['Test']
            if event['Action']=='run':runs[ident]+=1
            if event['Action'] in ['pass','fail','skip']:terms[ident].append(event['Action'].upper())
        elif event['Action'] in ['pass','fail','skip']:packages.append(event)
    actual=set(runs)|set(terms);expected=set(stage['expected'])
    results=[dict(identity=i,status=terms[i][0] if len(terms[i])==1 else 'NOT_RUN' if i not in actual else 'INCOMPLETE',runs=runs[i],terminals=terms[i]) for i in sorted(expected|actual)]
    result=dict(time=now(),stage=stage['name'],results=results,counts=dict(collections.Counter(x['status'] for x in results)),unexpected=sorted(actual-expected),excluded_executed=sorted(actual&set(PLAN['excluded_identities'])),parse_errors=parse_errors,package_terminals=packages,unexpected_skips=sorted(i for i in terms if terms[i]==['SKIP'] and i not in stage['allowed_skips']),bad_runs_or_terminals=sorted(i for i in actual if runs[i]!=1 or len(terms[i])!=1),all_expected_executed=actual==expected)
    save(stage['name']+'-audit.json',result)
    return result

def run_stage(stage,frozen,watch,log):
    global ACTIVE
    watch.check();check_frozen(frozen,True)
    pre=scan_processes();save(stage['name']+'-proc-before.json',dict(time=now(),processes=pre))
    if pre:raise RuntimeError('Foreign Go after slot acquired')
    capture=OUT/(stage['name']+'-captures');capture.mkdir()
    env=os.environ.copy();env['LEVNOTE_A15_CAPTURE_DIR']=str(capture)
    assert not env.get('LEVNOTE_EDITOR_SCREENSHOT_DIR')
    save(stage['name']+'-command.json',dict(time=now(),cwd=str(ROOT),argv=stage['argv'],shell_display=shlex.join(stage['argv']),capture_dir=str(capture)))
    start=time.monotonic();scans=0
    with (OUT/(stage['name']+'.jsonl')).open('xb') as stdout,(OUT/(stage['name']+'.stderr')).open('xb') as stderr:
        ACTIVE=subprocess.Popen(stage['argv'],cwd=ROOT,env=env,stdout=stdout,stderr=stderr,start_new_session=True,close_fds=True)
        group=resolve_host_group(ACTIVE.pid)
        save(stage['name']+'-launch.json',dict(time=now(),local_pid=ACTIVE.pid,host_pgrp=group,runner_host_pid=HOST_PID))
        print('START',stage['name'],ACTIVE.pid,flush=True)
        while True:
            watch.check();check_frozen(frozen)
            procs=scan_processes();scans+=1
            log.write(json.dumps(dict(time=now(),stage=stage['name'],processes=procs),ensure_ascii=False)+'\n');log.flush()
            foreign=[p for p in procs if p['pgrp']!=group]
            if foreign:
                save('STOP-go-slot-overlap.json',dict(time=now(),foreign=foreign));raise RuntimeError('Go slot overlap')
            if time.monotonic()-start>stage['parent_budget_seconds']:raise RuntimeError('Parent timeout')
            rc=ACTIVE.poll()
            if rc is not None:break
            time.sleep(.1)
        ACTIVE.wait();ACTIVE=None
    with (OUT/(stage['name']+'.exit')).open('x') as f:f.write(str(rc)+'\n')
    watch.check();check_frozen(frozen,True)
    post=scan_processes();save(stage['name']+'-proc-after.json',dict(time=now(),processes=post,samples=scans))
    if post:raise RuntimeError('Go process remains after parent wait')
    result=audit(stage)
    save(stage['name']+'-completion.json',dict(time=now(),exit=rc,parent_wait=True,seconds=time.monotonic()-start,input_unchanged=True,proc_samples=scans,counts=result['counts']))
    print('DONE',stage['name'],rc,result['counts'],flush=True)
    if rc or result['counts'].get('FAIL',0):raise RuntimeError('Real test failure/exit: stop; no source repair or next stage')
    if not result['all_expected_executed'] or result['unexpected'] or result['excluded_executed'] or result['parse_errors'] or result['unexpected_skips'] or result['bad_runs_or_terminals']:raise RuntimeError('Identity/terminal mismatch')
    return result

def run():
    global PLAN
    approval=OUT/'pre-run-contract-release.json'
    if not approval.is_file():raise RuntimeError('Pre-run specific contract gate has no release; Go NOT launched')
    # Control/reviewer release is recorded verbatim, never synthesized by executor.
    release=json.loads(approval.read_text());assert release.get('approved') is True
    PLAN=json.loads((OUT/'execution-plan-frozen.json').read_text())
    data=json.loads((OUT/'frozen-inputs.json').read_text());frozen={r['path']:r for r in data['files']}
    watch=Watcher([], [ROOT/p for p in frozen])
    fcntl.flock(9,fcntl.LOCK_EX|fcntl.LOCK_NB)
    stat=os.fstat(9);assert stat.st_ino==Path(PLAN['slot']).stat().st_ino
    probe=subprocess.run(['flock','-n',PLAN['slot'],'-c','true'],capture_output=True,text=True)
    save('slot-acquired.json',dict(time=now(),fd=9,inode=stat.st_ino,competing_lock_exit=probe.returncode,proc_locks=Path('/proc/locks').read_text()))
    assert probe.returncode==1
    with (OUT/'slot-wait-proc.jsonl').open('x') as log:
        while True:
            procs=scan_processes();log.write(json.dumps(dict(time=now(),processes=procs))+'\n');log.flush()
            if not procs:break
            check_frozen(frozen,True);time.sleep(1)
    check_frozen(frozen,True)
    children=[subprocess.Popen(['sleep','1'],start_new_session=True) for _ in range(2)]
    try:
        groups=[resolve_host_group(c.pid) for c in children];assert len(set(groups))==2
        save('host-process-group-selftest.json',dict(time=now(),host_groups=groups,distinct=True,Go_invoked=False))
    finally:
        for c in children:c.terminate();c.wait()
    results=[]
    with (OUT/'proc-monitor.jsonl').open('x') as log:
        for stage in PLAN['stages']:results.append(run_stage(stage,frozen,watch,log))
    watch.check();check_frozen(frozen,True)
    save('run-complete.json',dict(time=now(),all_stages_completed=True,counts=[r['counts'] for r in results],review='X134 pending; no self acceptance'))

if __name__=='__main__':
    try:
        if sys.argv[1:] == ['prepare']:prepare()
        elif sys.argv[1:] == ['run']:run()
        else:raise RuntimeError('Use prepare or run')
    except BaseException as exc:
        detail=dict(time=now(),error=repr(exc),traceback=traceback.format_exc())
        if ACTIVE is not None:
            try:os.killpg(ACTIVE.pid,signal.SIGTERM)
            except ProcessLookupError:pass
            try:detail['owned_exit']=ACTIVE.wait(timeout=5)
            except subprocess.TimeoutExpired:
                os.killpg(ACTIVE.pid,signal.SIGKILL);detail['owned_exit']=ACTIVE.wait(timeout=5)
        save('STOP-'+sys.argv[1]+'.json',detail)
        print('STOP',detail,flush=True);sys.exit(2)
