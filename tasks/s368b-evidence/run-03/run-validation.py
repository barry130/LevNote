#!/usr/bin/env python3
"""S368b evidence-only runner; never writes product or historical evidence."""
import collections, ctypes, errno, fcntl, hashlib, json, os, re, shlex, signal, struct, subprocess, sys, time, traceback
from datetime import datetime, timezone
from pathlib import Path
ROOT = Path('/home/hatch/workspace/projects/LevNote')
OUT = ROOT / 'tasks/s368b-evidence/run-03'
os.chdir(ROOT)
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

def prepare():
    old = json.loads((ROOT/'tasks/s368-evidence/results-22.json').read_text())
    cases = old['cases']; assert len(cases)==22
    assert collections.Counter(x['status'] for x in cases)=={'PASS':13,'FAIL':1,'NOT_RUN':8}
    inputs = json.loads((ROOT/'tasks/s368-evidence/before.json').read_text()); assert len(inputs)==28
    stopped = ['native/ui/editor/editor.go','native/app/source_language_rename.go','native/ui/editor/tab_navigation_a15_test.go','native/app/source_language_rename_tab_a15_test.go']
    records=[]
    for row in inputs:
        p=ROOT/row['path']; got=snapshot(p); expected=row['sha256']; basis='S368 original read-only pin'
        if row['path'] in stopped:
            expected=sha((ROOT/'tasks/s368-evidence'/(p.name+'.stopped')).read_bytes()); basis='S368 stopped bytes'
        if p.name=='workbench_chrome.go':
            expected='f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec'; basis='R37 Q2/S374 actual after-image'
            assert got['bytes']==8521
        records.append(dict(**got,expected=expected,basis=basis,match=got['sha256']==expected,old_pin=row['sha256']))
    save('inputs-28-check.json',records)
    if not all(x['match'] for x in records): raise RuntimeError('28-input drift')
    four=[]
    for name in stopped:
        p=ROOT/name; got=snapshot(p); expected=sha((ROOT/'tasks/s368-evidence'/(p.name+'.stopped')).read_bytes())
        four.append(dict(**got,stopped_sha256=expected,match=got['sha256']==expected))
    save('four-stopped-check.json',four)
    assert all(x['match'] for x in four)
    # Check S368's sealed index and parse original streams without altering their ledger.
    old_index=json.loads((ROOT/'tasks/s368-evidence/evidence-index.json').read_text())
    index_check=[dict(path=x['path'],match=sha((ROOT/x['path']).read_bytes())==x['sha256']) for x in old_index]
    save('old-evidence-integrity.json',index_check); assert all(x['match'] for x in index_check)
    old_term={}; red_term={}
    for filename, target in [('green-01.jsonl',old_term),('red.jsonl',red_term)]:
        for line in (ROOT/'tasks/s368-evidence'/filename).read_text().splitlines():
            e=json.loads(line)
            if e.get('Test') and e['Action'] in ['pass','fail','skip']: target[e['Package']+'::'+e['Test']]=e['Action'].upper()
    for row in cases: assert old_term.get(row['identity'],'NOT_RUN')==row['status']
    save('old-ledger-separate.json',dict(counts={'PASS':13,'FAIL':1,'NOT_RUN':8},cases=cases,original_red_terminals=red_term,source='S368 original streams; no carry-forward into S368b scores'))
    s374=json.loads((ROOT/'tasks/s374-evidence/after.json').read_text())
    excluded=[]; s374_checks=[]
    for row in s374['files']:
        p=ROOT/row['path']; got=snapshot(p)
        s374_checks.append(dict(path=row['path'],expected=row['sha256'],actual=got['sha256'],match=got['sha256']==row['sha256']))
        for n in row['added_top_level_names']:
            assert names(p).count(n)==1
            excluded.append(identity('app' if '/app/' in row['path'] else 'modules/graphview',n))
    assert len(excluded)==9 and sum('/app::' in x for x in excluded)==3
    save('s374-after-check.json',s374_checks)
    if not all(x['match'] for x in s374_checks): raise RuntimeError('S374 actual after-image has drifted')
    save('s374-excluded-identities.json',dict(source='tasks/s374-evidence/after.json',identities=excluded,scope='not selected, not run; compilation of app dependencies is not test execution'))
    full=[x['identity'] for x in cases]
    declared=[identity(pkg,n) for pkg,f in [('ui/editor',stopped[2]),('app',stopped[3])] for n in names(ROOT/f)]
    assert set(full)==set(declared) and len(declared)==22
    gaps=[x['identity'] for x in cases if x['status'] in ['FAIL','NOT_RUN']]; assert len(gaps)==9
    related_files=['source_language_rename_test.go','source_language_rename_controls_test.go','source_language_rename_lifecycle_test.go','source_language_lifecycle_test.go','command_palette_test.go','workbench_theme_test.go']
    related=[n for f in related_files for n in names(ROOT/'native/app'/f)] + ['TestSyntaxPalettesMeetContrastAndFollowTheme']
    children={
      'TestRename1024FullPreviewAnd256SelectionsVersus1025AtomicLimit':['A','B'],
      'TestRenameServiceNameSyntaxConflictPackageAndSelectorOutcomes':['empty','keyword','underscore','space','newline','conflict','capture','captures-use','syntax','package','import','selector'],
      'TestRenameNativeNamePendingPointerAndForeignGroupsPreserveOwner':['marked-name','markless-name','field-foreign-group','field-foreign-composition','source-foreign-group','source-foreign-composition'],
      'TestRenamePreviewDoubleClickNeverConfirmsAndExplicitActionsApplyOnce':['enter','button'],
      'TestRenamePreviewPendingAndForeignInputDoubleClickKeepsFieldOwner':['pending-click-escape','pending-double-final','markless-double-escape','foreign-group-double','foreign-composition-double'],
      'TestRenameSourceIdentityABAAndMetadataNeverRepairOriginal':['selection','selection-ABA','secondary-ABA','direction-ABA','primary-ABA','text-undo-journal','buffer-ABA','editor','readonly-ABA','document-readonly','route','mode-ABA','session','activation','encoding','bom','path','name','new-tab'],
      'TestRenameNameOpaqueIdentityWithoutCallbackOrFrameRejectsDelayedRealSuccess':['commit-ABA','empty-preedit-end','mark-cancel','markless-refusal-cancel','attachment-ABA','readonly-ABA','view-release','field-replacement','buffer-pointer','caret-only'],
      'TestLanguageHostOwnerABAMatrix':['selection-read','readonly-ABA','buffer-ABA','text-undo','journal-over-64','editor','document','profile-ABA','mode-ABA','activation-ABA','recover-draft','restore','close-reopen','reload','reopen-encoding'],
      'TestLanguageHostNativeInputAndForeignGroupsRemainOwned':['native-compose','markless-pending','foreign-group','foreign-composition'],
      'TestLanguageHostCancellationAndFailureShape':['invalid-go','invalid-json','invalid-limits','limit','unsupported','unsupported-json-operation','ambiguous','canceled','service-canceled','host-error','panic','malformed'],
      'TestLanguageHostPendingCapturesDispatcherAndRetiresStaleIntent':['changed-false','changed-true'],
      'TestLanguageHostAdmissionBudgetRefusalsRetainFullState':[n+'-busy-'+v for n in ['bytes','prefix','new-name','invalid-byte-budget'] for v in ['false','true']],
      'TestCommandPaletteRichDraftGrowthAndReentrantOpening':['growth','reentry'],
      'TestCommandPaletteLayoutAndCapture':['dark='+v+'-width='+str(w) for v in ['true','false'] for w in [760,1180]],
      'TestWorkbenchThemeRestoreAndPersist':['new_config','no_preferences','no_theme','empty_theme','system_default','unknown_theme','saved_light','saved_dark'],
      'TestWorkbenchThemeReadableColors':['light','dark'],
    }
    assert set(children)<=set(related)
    app_expected=[identity('app',n) for n in related]
    app_expected += [identity('app',p+'/'+c) for p,cs in children.items() for c in cs]
    editor=[n for p in sorted((ROOT/'native/ui/editor').glob('*_test.go')) for n in names(p) if not n.startswith('TestA15Tabfix')]
    assert len(editor)==len(set(editor)) and len(related)==len(set(related))
    stages=[
      dict(name='01-gap-nine',packages=['./app/'],roots=gaps,expected=gaps,exact_all_identities=True),
      dict(name='02-full-twenty-two',packages=['./ui/editor/','./app/'],roots=full,expected=full,exact_all_identities=True),
      dict(name='03-app-related-t02-color',packages=['./app/'],roots=[identity('app',n) for n in related],expected=app_expected,exact_all_identities=True),
      dict(name='04-editor-existing',packages=['./ui/editor/'],roots=[identity('ui/editor',n) for n in editor],expected=[identity('ui/editor',n) for n in editor],exact_all_identities=False),
    ]
    for s in stages:
        assert not (set(s['expected']) & set(excluded))
        s['run_regex']='^('+'|'.join(re.escape(x.split('::')[1]) for x in s['roots'])+')$'
        s['argv']=['bash','.localtools/native-go.sh','test','-json','-p','1','-parallel','1','-count=1','-timeout=300s','-shuffle=off']+s['packages']+['-run',s['run_regex']]
        s['parent_budget_seconds']=900
    plan=dict(time=now(),executor='星驰 / S368b',ruling='R37 Q2 plus direct S368b user assignment',source_write_authority='NONE; source frozen read-only throughout',independent_reviewer='NOT_NAMED_BY_CONTROL; no self-review acceptance; remains pending',slot='/tmp/levnote-native-go.slot.lock',stages=stages,excluded_identities=excluded,app_full_package='DEFERRED until A8-S1 execution authorized',contrast_156='S368 historical 156 PASS retained only; not rerun',A15_K12_TAB_001='OPEN',t02=['TestCommandPaletteKeyboardFilterExecuteAndEscape','TestCommandPaletteStaleActionAndModalLifecycle'],editor_children_policy='all existing declared-root subtests; top-level exact match; raw all-depth terminal list retained separately')
    save('execution-plan-frozen.json',plan)
    freeze_paths=set()
    dirs=[]
    for d in ['app','cmd','core','formats','modules','ui','vendor','dependency-patches']:
        base=ROOT/'native'/d; dirs += [base]+[p for p in base.rglob('*') if p.is_dir()]
        freeze_paths.update(p for p in base.rglob('*') if p.is_file())
    freeze_paths.update(p for p in (ROOT/'native').glob('go.*') if p.is_file())
    freeze_paths.update(ROOT/x for x in ['.localtools/env.sh','.localtools/native-go.sh','.localtools/go1.27.3/bin/go'])
    for d in ['tasks/s368-evidence','tasks/s374-evidence']:
        base=ROOT/d; dirs += [base]+[p for p in base.rglob('*') if p.is_dir()]
        freeze_paths.update(p for p in base.rglob('*') if p.is_file())
    freeze_paths.update(ROOT/x for x in ['tasks/s368-result.md','tasks/s374-result.md','.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md'])
    # inotify starts before the snapshot; no writable test output belongs in these roots.
    watch=Watcher(dirs, [p for p in freeze_paths if not any(p.is_relative_to(d) for d in dirs)])
    frozen={str(p.relative_to(ROOT)):snapshot(p) for p in sorted(freeze_paths)}
    watch.check()
    save('frozen-inputs.json',dict(time=now(),files=list(frozen.values()),count=len(frozen),hash_policy='all bytes pre/post each command, stat tuple and inotify during execution'))
    return plan,frozen,watch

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

def audit(stage):
    observed=[]; terms=collections.defaultdict(list); package_terms=[]; errors=[]
    for i,line in enumerate((OUT/(stage['name']+'.jsonl')).read_text().splitlines(),1):
        try: e=json.loads(line)
        except Exception as exc: errors.append(dict(line=i,error=str(exc)));continue
        if e.get('Test'):
            ident=e['Package']+'::'+e['Test']
            if e['Action']=='run': observed.append(ident)
            if e['Action'] in ['pass','fail','skip']: terms[ident].append(dict(status=e['Action'].upper(),elapsed=e.get('Elapsed')))
        elif e['Action'] in ['pass','fail','skip']: package_terms.append(e)
    all_actual=set(observed)|set(terms)
    comparable=all_actual if stage['exact_all_identities'] else {x for x in all_actual if '/' not in x.split('::')[1]}
    expected=set(stage['expected']); extras=sorted(comparable-expected);missing=sorted(expected-comparable)
    unexpected_exclusions=sorted(all_actual & set(PLAN['excluded_identities']))
    duplicates=[k for k,v in collections.Counter(observed).items() if v!=1]
    bad_terminal=[x for x in all_actual if len(terms[x])!=1]
    audit=dict(time=now(),stage=stage['name'],exact_at_all_depths=stage['exact_all_identities'],expected=stage['expected'],actual_run_identities=observed,actual_all_identities=sorted(all_actual),missing=missing,extra=extras,excluded_executed=unexpected_exclusions,duplicate_runs=duplicates,missing_or_duplicate_terminals=bad_terminal,parse_errors=errors,package_terminals=package_terms,equal=not(extras or missing or unexpected_exclusions or duplicates or bad_terminal or errors),results=[dict(identity=x,terminal=terms[x][0] if len(terms[x])==1 else None) for x in sorted(all_actual)],counts=dict(collections.Counter(v[0]['status'] for v in terms.values() if len(v)==1)))
    save(stage['name']+'-audit.json',audit)
    return audit

def run_stage(stage,frozen,watch,proc_log):
    global ACTIVE
    watch.check();check_frozen(frozen,True)
    pre=scan_processes();save(stage['name']+'-proc-before.json',dict(time=now(),processes=pre))
    if pre: raise RuntimeError('Foreign Go process before stage')
    capture=OUT/(stage['name']+'-captures');capture.mkdir()
    env=os.environ.copy();env['LEVNOTE_A15_CAPTURE_DIR']=str(capture)
    # Preserve the existing optional Editor capture SKIP; do not enable extra acceptance work.
    if env.get('LEVNOTE_EDITOR_SCREENSHOT_DIR'): raise RuntimeError('Unexpected Editor capture environment')
    record=dict(time=now(),cwd=str(ROOT),argv=stage['argv'],shell_display=shlex.join(stage['argv']),capture_dir=str(capture),parent_budget_seconds=stage['parent_budget_seconds'])
    save(stage['name']+'-command.json',record)
    scans=0;seen={};start=time.monotonic()
    with (OUT/(stage['name']+'.jsonl')).open('xb') as stdout, (OUT/(stage['name']+'.stderr')).open('xb') as stderr:
        ACTIVE=subprocess.Popen(stage['argv'],cwd=ROOT,env=env,stdout=stdout,stderr=stderr,start_new_session=True,close_fds=True)
        pid=ACTIVE.pid
        host_pgrp=resolve_host_group(pid)
        save(stage['name']+'-launch.json',dict(time=now(),local_pid=pid,local_pgrp=pid,host_pgrp=host_pgrp,runner_local_pid=os.getpid(),runner_host_pid=HOST_PID))
        print('START',stage['name'],'pid',pid,flush=True)
        while True:
            watch.check();check_frozen(frozen)
            ps=scan_processes();scans+=1
            foreign=[x for x in ps if x['pgrp']!=host_pgrp]
            for p in ps: seen[(p['pid'],p['comm'])]=p
            proc_log.write(json.dumps(dict(time=now(),stage=stage['name'],processes=ps),ensure_ascii=False)+'\n');proc_log.flush()
            if foreign:
                save('STOP-go-slot-overlap.json',dict(time=now(),stage=stage['name'],foreign=foreign));raise RuntimeError('Go slot overlap')
            if time.monotonic()-start>stage['parent_budget_seconds']: raise RuntimeError('Parent execution budget exceeded')
            rc=ACTIVE.poll()
            if rc is not None: break
            time.sleep(.1)
        ACTIVE.wait();ACTIVE=None
    with (OUT/(stage['name']+'.exit')).open('x') as f:f.write(str(rc)+'\n')
    watch.check();check_frozen(frozen,True)
    post=scan_processes();save(stage['name']+'-proc-after.json',dict(time=now(),processes=post,scan_count=scans,seen=list(seen.values())))
    if post: raise RuntimeError('Go remains or foreign Go appears after stage')
    a=audit(stage)
    save(stage['name']+'-completion.json',dict(time=now(),exit=rc,seconds=time.monotonic()-start,input_bytes_unchanged=True,proc_scans=scans,actual_set_equal=a['equal'],counts=a['counts']))
    print('DONE',stage['name'],'exit',rc,'set_equal',a['equal'],'counts',a['counts'],flush=True)
    if not a['equal']: raise RuntimeError('Execution set mismatch/incomplete JSONL terminal set')
    # A failed test is preserved as a terminal; no source repair is attempted.
    return a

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

HOST_PID=int(next(x.split(':',1)[1].split()[0] for x in Path('/proc/self/status').read_text().splitlines() if x.startswith('NSpid:')))
ACTIVE=None;PLAN=None
try:
    # The shell acquired flock on inherited fd 9 before this interpreter started.
    fcntl.flock(9,fcntl.LOCK_EX|fcntl.LOCK_NB)
    lockstat=os.fstat(9);pathstat=Path('/tmp/levnote-native-go.slot.lock').stat()
    assert (lockstat.st_dev,lockstat.st_ino)==(pathstat.st_dev,pathstat.st_ino)
    save('slot-acquired.json',dict(time=now(),pid=os.getpid(),fd=9,inode=lockstat.st_ino,device=lockstat.st_dev,proc_locks=Path('/proc/locks').read_text(),mechanism='shell flock -n 9; retained inherited fd 9 across all stages'))
    self_status={line.split(':',1)[0]:line.split(':',1)[1].strip() for line in Path('/proc/self/status').read_text().splitlines() if ':' in line}
    probe=subprocess.run(['flock','-n','/tmp/levnote-native-go.slot.lock','-c','true'],capture_output=True,text=True)
    save('namespace-and-lock-preflight.json',dict(time=now(),local_pid=os.getpid(),NSpid=self_status['NSpid'],NSpgid=self_status['NSpgid'],pid_namespace=os.readlink('/proc/self/ns/pid'),competing_lock_exit=probe.returncode,lock_probe_stdout=probe.stdout,lock_probe_stderr=probe.stderr,ownership_rule='resolve direct child by host PPid plus NSpid[-1]; compare kernel-global /proc stat process group thereafter; no /proc/<go>/ns or exe required',first_generation='Stopped before JSONL output due to host/local PID comparison bug; no demonstrated foreign Go overlap'))
    assert probe.returncode==1, 'Held lock did not exclude another open file description'
    # Non-Go preflight: prove child binding and independent process groups.
    child_a=subprocess.Popen(['sleep','1'],start_new_session=True)
    child_b=subprocess.Popen(['sleep','1'],start_new_session=True)
    try:
        ga=resolve_host_group(child_a.pid);gb=resolve_host_group(child_b.pid)
        assert ga!=gb
        save('host-process-group-selftest.json',dict(time=now(),runner_host_pid=HOST_PID,child_a_local=child_a.pid,child_a_host_group=ga,child_b_local=child_b.pid,child_b_host_group=gb,groups_distinct=True,go_invoked=False))
    finally:
        child_a.terminate();child_b.terminate();child_a.wait();child_b.wait()
    initial=scan_processes();save('slot-initial-proc.json',dict(time=now(),processes=initial))
    if initial: raise RuntimeError('Go slot not exclusive at start')
    PLAN,FROZEN,WATCH=prepare()
    print('FROZEN',len(FROZEN),'inputs; app regression roots',len(PLAN['stages'][2]['roots']),'all-depth',len(PLAN['stages'][2]['expected']),'editor existing roots',len(PLAN['stages'][3]['roots']),flush=True)
    result=[]
    with (OUT/'proc-monitor.jsonl').open('x') as log:
        for stage in PLAN['stages']:result.append(run_stage(stage,FROZEN,WATCH,log))
    WATCH.check();check_frozen(FROZEN,True)
    save('final-input-verification.json',dict(time=now(),files=len(FROZEN),all_equal=True,inputs_28_equal=True,four_stopped_equal=True,s374_actual_after_equal=True))
    save('run-complete.json',dict(time=now(),stages=[dict(stage=a['stage'],counts=a['counts'],set_equal=a['equal']) for a in result],all_stages_completed=True,all_tests_passed=all(a['counts'].get('FAIL',0)==0 for a in result),independent_acceptance='PENDING',A15_K12_TAB_001='OPEN'))
    print('COMPLETE',flush=True)
except BaseException as exc:
    details=dict(time=now(),error=repr(exc),traceback=traceback.format_exc())
    if ACTIVE is not None:
        try:os.killpg(ACTIVE.pid,signal.SIGTERM)
        except ProcessLookupError:pass
        try:details['owned_process_exit']=ACTIVE.wait(timeout=5)
        except subprocess.TimeoutExpired:
            os.killpg(ACTIVE.pid,signal.SIGKILL);details['owned_process_exit']=ACTIVE.wait(timeout=5)
    try:save('STOP.json',details)
    except FileExistsError:pass
    print('STOP',details,flush=True);sys.exit(2)
