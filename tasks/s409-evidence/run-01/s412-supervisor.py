#!/usr/bin/env python3
"""S412: single-use execution of the unchanged S409 frozen three-stage plan."""
import base64, collections, ctypes, errno, fcntl, hashlib, json, multiprocessing as mp
import os, signal, stat, subprocess, sys, threading, time, traceback
from datetime import datetime, timezone
from pathlib import Path
ROOT=Path(__file__).resolve().parents[3]
OUT=Path(__file__).resolve().parent
PREP=OUT.parent
GEN='S409-A15-Tab-Freeze-03'
LOCK=Path('/tmp/levnote-native-go.slot.lock')
GO=str(ROOT/'.localtools/go1.27.3/bin/go')
PLAN=json.loads((PREP/'execution-plan-frozen.json').read_text())
FROZEN=json.loads((PREP/'frozen-inputs.json').read_text())
PINS={'prepare-only.py': '0879d2b37ade0374a44777194667d3b423fdf67f8ef4e855379a8cf1badc3846', 'frozen-inputs.json': 'ba2df77f80822496b3e16bf7747e7b273268d772f1cd761e6c66e98c4f7ccf77', 's406-source-frozen-inputs.json': '9e0b50cfa06b9bd47ee35171650a37d571a1741008c083254301d9ebbd8ae4f0', 's406-source-execution-plan-frozen.json': 'f2324f2700a26f9a3d99c728c4bc89b139ea45d5738e44b5300eb4fd4995e69c', 'generation-delta.json': '4e205c31942a6016a44cb569bfe800e448a3aa24c8ed7a165d36ffde9d07a028', 'freeze-readback-01.json': 'ce1ba8a95a0fdb3acaa003402681210e0bad1a532e0a5868b7c49dd0ee5aac1a', 'freeze-readback-02.json': '17daeba1ccd223bbc3a7efc20d15b6593eb86d5c434537987500a52a5608d319', 'caller-pins-check.json': '217e71ca14f3dd5a9293bb9af28aee9495b6873aba923176535aff064de606a1', 'inputs-28-check.json': '36b050bd768fb8c97a38abc632a19abe175ec42cc167a787680363362433f785', 'four-stopped-check.json': 'edae90d9fcbf7a8d1db27eceaa1004b0ad98652918bc494a4e6474e0f6420d8a', 's374-after-check.json': '93cb1f041c2c481ff83654fb4acdd4d762abbe41ad05351ef056d8933f2a6759', 's374-excluded-identities.json': '7d7827f34bd9d89df9b7f74046c92ea6dffbbac64d0ddd7ca505161b56fe036b', 'scenario-contract-s399-as-registered.json': 'd8f63a8ca5a9a1ad008015e469118a01020e1d68857b1cbcffd34019f6f57bc6', 'execution-plan-frozen.json': 'd6066a6105eac2f61c74482e3c8e19c4fbfceba66dd126256ec1c1fc0e21045e', 'execution-plan.md': '0a8ce5cef3aa65fd90f7c727df97d1c16e07d7ba10b996df16172d65c70027a6', 'source-contract-check.json': '2db661fd70215ac4c81c430afc6d3df74f705cd0a31690c89c5c18c9f691505a', 'startup-and-pin-guards.json': 'c23cf31378f35ece4d259c088b8598726586c0cdffb1c1cf9898190c47feb400', 'execution-status.json': 'bd60de36257324a5e1140a52720a51301742e87fa7db1918ffb5c4b4adaa066c', 'consumed-inputs.json': '7e284ff3c51e19f65201b4bc2c4e14fb1b30e44f6124a9ae678130d1791e2383', 'preparation-checks.json': 'f4ab97924482cb1857cc912a9cd998af8d8485667f5aeda49b94eb182dc1945d', 'artifact-manifest.json': '8d96d797e68402102aa464fa1a93ab09b13881f22a25664fbfe9d44eeb2ff3a7'}
ABORT=mp.Event(); DONE=mp.Event(); READY=mp.Event(); ACTIVE=mp.Value('i',-1)
HOST_SELF=int(Path('/proc/self/stat').read_text().split(' ',1)[0])
LOCAL_SELF=os.getpid()
FD=None
LOCK_LOG=None
LOCK_MUTEX=threading.Lock()
GUARD_MUTEX=threading.Lock()
CONSUMED=json.loads((PREP/"consumed-inputs.json").read_text())["files"]
STOP_REASONS=[]

def now(): return datetime.now(timezone.utc).isoformat()
def digest(b): return hashlib.sha256(b).hexdigest()
def enc(x): return json.dumps(x,ensure_ascii=True,sort_keys=True,separators=(',',':'))
def save(name,x):
    with (OUT/name).open('x') as f:
        json.dump(x,f,ensure_ascii=True,indent=2); f.write('\n'); f.flush(); os.fsync(f.fileno())
def append(f,x): f.write(enc(x)+'\n'); f.flush()
def stop(reason):
    STOP_REASONS.append(dict(time=now(),reason=reason)); ABORT.set()
def require(ok,reason):
    if not ok: raise RuntimeError(reason)
def snap(rel):
    p=ROOT/rel; a=p.lstat()
    require(stat.S_ISREG(a.st_mode),'not regular: '+rel)
    b=p.read_bytes(); z=p.lstat()
    require(all(getattr(a,k)==getattr(z,k) for k in ('st_size','st_ino','st_mode','st_mtime_ns','st_ctime_ns')),'changed during hash: '+rel)
    return dict(path=rel,bytes=len(b),sha256=digest(b),inode=z.st_ino,mode=z.st_mode,mtime_ns=z.st_mtime_ns,ctime_ns=z.st_ctime_ns)
def guard(label,full=False):
    with GUARD_MUTEX:
        return guard_locked(label,full)

def guard_locked(label,full=False):
    start=time.monotonic_ns(); ts=now(); rows=[]; dirs=[]; drift=[]; unreadable=[]; md=[]; consumed_drift=[]
    if label.startswith('runtime-'): lock_proof(label)
    for r in FROZEN['files']:
        try:
            x=snap(r['path']); rows.append(x)
            if x!=r: drift.append(dict(expected=r,actual=x))
        except Exception as e: unreadable.append(dict(path=r['path'],error=repr(e)))
    for r in FROZEN['directory_membership']:
        try:
            p=ROOT/r['path']; require(stat.S_ISDIR(p.lstat().st_mode),'not directory: '+str(p))
            x=dict(path=r['path'],children=sorted(v.name for v in p.iterdir())); dirs.append(x)
            if x!=r: md.append(dict(expected=r,actual=x))
        except Exception as e: unreadable.append(dict(path=r['path'],error=repr(e)))
    for r in CONSUMED:
        try:
            x=snap(r['path'])
            if x!=r: consumed_drift.append(dict(expected=r,actual=x))
        except Exception as e: consumed_drift.append(dict(path=r['path'],error=repr(e)))
    pins={}
    for k,v in PINS.items():
        try: pins[k]=digest((PREP/k).read_bytes())==v
        except Exception as e: pins[k]=False;unreadable.append(dict(path=str(PREP/k),error=repr(e)))
    end=time.monotonic_ns()
    x=dict(time=ts,finished=now(),monotonic=start/1e9,label=label,started_utc=ts,completed_utc=now(),started_monotonic_ns=start,completed_monotonic_ns=end,duration_seconds=(end-start)/1e9,elapsed_seconds=(end-start)/1e9,files_checked=len(rows),directories_checked=len(dirs),bytes_read=sum(r['bytes'] for r in rows),drift=drift,unreadable=unreadable,membership_drift=md,consumed_inputs_checked=len(CONSUMED),consumed_input_drift=consumed_drift,plan_and_freeze_pins=pins,actual_files_sha256=digest(enc(rows).encode()),actual_directories_sha256=digest(enc(dirs).encode()))
    x['ok']=x['zero_drift']=len(rows)==1540 and len(dirs)==137 and not(drift or unreadable or md or consumed_drift) and all(pins.values())
    if full: x.update(actual_files=rows,actual_directory_membership=dirs)
    if not x['ok']: stop('full freeze guard failed: '+label)
    return x

def lock_identity():
    a=os.fstat(FD); b=LOCK.lstat()
    require(stat.S_ISREG(a.st_mode) and stat.S_ISREG(b.st_mode),'lock must remain a regular file')
    require((a.st_dev,a.st_ino)==(b.st_dev,b.st_ino),'lock path inode replaced')
    return dict(fd=FD,device=a.st_dev,inode=a.st_ino,mode=a.st_mode,path_device=b.st_dev,path_inode=b.st_ino)
CONTENDER='''import os,sys,json,fcntl,errno,stat\np=sys.argv[1]; expected=json.loads(sys.argv[2]); f=os.open(p,os.O_RDWR|os.O_NOFOLLOW); s=os.fstat(f); r=dict(pid=os.getpid(),proc_self=os.readlink('/proc/self'),pid_namespace=os.readlink('/proc/self/ns/pid'),device=s.st_dev,inode=s.st_ino,regular=stat.S_ISREG(s.st_mode),independent_open=True,acquired=False,errno=None)\ntry:\n fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB); r['acquired']=True\nexcept OSError as e:\n r['errno']=e.errno; r['error']=str(e)\nr['ok']=r['regular'] and [s.st_dev,s.st_ino]==expected and not r['acquired'] and r['errno'] in [errno.EWOULDBLOCK,errno.EAGAIN]\nprint(json.dumps(r),flush=True); os.close(f); sys.exit(0 if r['ok'] else 1)'''
def lock_proof(label):
    with LOCK_MUTEX:
        before=lock_identity(); start=time.monotonic()
        argv=[sys.executable,'-c',CONTENDER,str(LOCK),json.dumps([before['device'],before['inode']])]
        p=subprocess.Popen(argv,stdout=subprocess.PIPE,stderr=subprocess.PIPE,close_fds=True)
        try: stdout,stderr=p.communicate(timeout=5)
        except subprocess.TimeoutExpired:
            p.kill(); stdout,stderr=p.communicate(); raise RuntimeError('lock contender timeout')
        after=lock_identity()
        try: child=json.loads(stdout)
        except Exception: child=None
        x=dict(time=now(),label=label,supervisor_pid=LOCAL_SELF,supervisor_proc_pid=HOST_SELF,pid_namespace=os.readlink('/proc/self/ns/pid'),before=before,after=after,child_argv=argv,child_pid=p.pid,child_exit=p.returncode,child_wait_complete=True,stdout=stdout.decode(errors='replace'),stderr=stderr.decode(errors='replace'),child_receipt=child,elapsed_seconds=time.monotonic()-start)
        x['ok']=p.returncode==0 and child is not None and child.get('ok') is True and child.get('pid_namespace')==x['pid_namespace'] and before==after
        append(LOCK_LOG,x)
        require(x['ok'],'independent lock contention proof failed: '+label)
        return x

def pin_checks():
    result={}
    for name,n in [('caller-pins-check.json',5),('inputs-28-check.json',28),('four-stopped-check.json',4),('s374-after-check.json',8)]:
        d=json.loads((PREP/name).read_text()); rows=d['files'] if isinstance(d,dict) else d; actual=[]
        for r in rows:
            a=snap(r['path']); actual.append(dict(path=r['path'],bytes=a['bytes'],sha256=a['sha256'],match=a['bytes']==r['bytes'] and a['sha256']==r['sha256']))
        result[name]=dict(expected_count=n,actual=actual,ok=len(actual)==n and all(x['match'] for x in actual))
    ex=set(PLAN['excluded_identities']); intersections={s['name']:sorted(ex&(set(s['roots'])|set(s['expected']))) for s in PLAN['stages']}
    result['S374']=dict(excluded=sorted(ex),intersections=intersections,ok=len(ex)==9 and not any(intersections.values()))
    result['ok']=all(x['ok'] for x in result.values()); return result

def proc_read(pid):
    p=Path('/proc')/str(pid); raw=(p/'stat').read_text(); tail=raw[raw.rfind(')')+2:].split()
    r=dict(pid=pid,ppid=int(tail[1]),pgid=int(tail[2]),sid=int(tail[3]),state=tail[0],starttime=int(tail[19]),stat=raw,inaccessible=[])
    if r['state'] in ('Z','X'): r['exited_or_zombie']=True; return r
    for field in ['cmdline','comm','status','exe','cwd']:
        try:
            if field=='cmdline':
                b=(p/field).read_bytes();r['cmdline_base64']=base64.b64encode(b).decode();r['argv']=[v.decode('utf-8','surrogateescape') for v in b.rstrip(b'\0').split(b'\0')] if b else []
            elif field in ['exe','cwd']: r[field]=os.readlink(p/field)
            else: r[field]=(p/field).read_text()
        except OSError as e: r['inaccessible'].append(dict(field=field,error=repr(e),visibility='not_visible'))
    r['identity_visibility']='partial_not_visible' if r['inaccessible'] else 'visible_readable'
    after=(p/'stat').read_text(); a=after[after.rfind(')')+2:].split()
    require(int(a[19])==r['starttime'],'proc identity changed during read')
    return r

def proc_kind(r):
    if r.get('exited_or_zombie'): return None
    a=r.get('argv',[]); b=Path(r.get('exe','').removesuffix(' (deleted)')).name
    if a and Path(a[0]).name in ('bash','sh') and any(Path(v).name=='native-go.sh' for v in a[1:3]): return 'wrapper'
    if b in ('go','go.exe') or (a and Path(a[0]).name in ('go','go.exe')): return 'go'
    if b.endswith(('.test','.test.exe')) or (a and Path(a[0]).name.endswith(('.test','.test.exe'))): return 'test'
    if b in ('compile','link','asm','cgo','cover','vet','preprofile','test2json') or (a and Path(a[0]).name in ('compile','link','asm','cgo','cover','vet','preprofile','test2json')): return 'tool'
    return None

def scan(label,seen):
    start=time.monotonic(); rows=[]; invisible=[]; vanished=[]
    for p in sorted((p for p in Path('/proc').iterdir() if p.name.isdigit()),key=lambda p:int(p.name)):
        try: rows.append(proc_read(int(p.name)))
        except Exception as e:
            (invisible if p.exists() else vanished).append(dict(pid=int(p.name),visibility='not_visible',error=repr(e)))
    owned={HOST_SELF}|{r['pid'] for r in rows if (r['pid'],r['starttime']) in seen}
    while True:
        more={r['pid'] for r in rows if r['ppid'] in owned}
        if more<=owned: break
        owned.update(more)
    seen.update((r['pid'],r['starttime']) for r in rows if r['pid'] in owned)
    relevant=[]; violations=[]
    for r in rows:
        k=proc_kind(r);r['owned']=r['pid'] in owned
        if not k: continue
        relevant.append(dict(pid=r['pid'],starttime=r['starttime'],kind=k,owned=r['owned'],visibility=r.get('identity_visibility')))
        if not r['owned']: violations.append(dict(reason='visible-external-go-wrapper-test-compiler',process=r));continue
        a=r.get('argv',[]); index=ACTIVE.value
        if k=='wrapper' and (index<0 or a!=PLAN['stages'][index]['planned_argv_only']): violations.append(dict(reason='wrapper-argv-mismatch',process=r))
        if k=='go':
            expected=[GO]+PLAN['stages'][index]['planned_argv_only'][2:] if index>=0 else []
            if a and a not in ([GO,'version'],expected): violations.append(dict(reason='go-argv-mismatch',process=r))
            if r.get('exe') and r['exe']!=GO: violations.append(dict(reason='go-executable-mismatch',process=r))
        if k=='tool' and r.get('exe') and not r['exe'].startswith(str(ROOT/'.localtools/go1.27.3/pkg/tool')+'/'): violations.append(dict(reason='unexpected-tool-path',process=r))
    x=dict(time=now(),label=label,monotonic=start,elapsed_seconds=time.monotonic()-start,supervisor_proc_pid=HOST_SELF,processes=rows,not_visible_entries=invisible,vanished_during_scan=vanished,partial_identity_count=sum(bool(r.get('inaccessible')) for r in rows),owned_pid_tree=sorted(owned),relevant=relevant,violations=violations,ok=not violations,scope='auxiliary namespace-visible/readable only; no global Go absence claim')
    if violations: ABORT.set()
    return x

def proc_monitor():
    if FD is not None: os.close(FD)
    try:
        seen=set(); target=time.monotonic(); i=0; previous_start=None;previous_end=None
        with (OUT/'proc-monitor.jsonl').open('x') as f:
            while not DONE.is_set():
                start=time.monotonic_ns();ts=now();x=scan('runtime-%06d'%i,seen);end=time.monotonic_ns()
                x.update(round=i,started_utc=ts,completed_utc=now(),started_monotonic_ns=start,completed_monotonic_ns=end,duration_seconds=(end-start)/1e9,start_interval_seconds=None if previous_start is None else (start-previous_start)/1e9,gap_from_previous_completion_seconds=None if previous_end is None else (start-previous_end)/1e9,target_seconds=.250)
                x['start_interval_exceeds_target']=x['start_interval_seconds'] is not None and x['start_interval_seconds']>.250
                append(f,x); READY.set(); i+=1; previous_start=start; previous_end=end
                target=max(target+.250,time.monotonic())
                if DONE.wait(max(0,target-time.monotonic())): break
    except BaseException:
        save('proc-monitor-exception.json',dict(time=now(),traceback=traceback.format_exc()));ABORT.set();READY.set()

def input_monitor():
    try:
        i=0;previous_start=None;previous_end=None
        with (OUT/'input-monitor.jsonl').open('x') as f:
            while not DONE.is_set():
                x=guard('runtime-%06d'%i)
                start=x['started_monotonic_ns'];end=x['completed_monotonic_ns']
                x.update(round=i,start_interval_seconds=None if previous_start is None else (start-previous_start)/1e9,gap_from_previous_completion_seconds=None if previous_end is None else (start-previous_end)/1e9)
                append(f,x);i+=1;previous_start=start;previous_end=end
    except BaseException:
        save('input-monitor-exception.json',dict(time=now(),traceback=traceback.format_exc()));stop('input/lock monitor exception')

def parse_stage(s):
    runs=collections.Counter();terms=collections.defaultdict(list); errors=[];packages=[];p=OUT/(s['name']+'.jsonl')
    if p.exists():
        for n,line in enumerate(p.open('rb'),1):
            try: e=json.loads(line)
            except Exception as ex: errors.append(dict(line=n,error=repr(ex)));continue
            a=e.get('Action')
            if not e.get('Test'):
                if a in ('pass','fail','skip'): packages.append(e)
                continue
            k=e.get('Package','')+'::'+e['Test']
            if a=='run': runs[k]+=1
            if a in ('pass','fail','skip'): terms[k].append(dict(action=a.upper(),line=n,event=e))
    actual=set(runs)|set(terms);expected=set(s['expected']);ex=set(PLAN['excluded_identities'])
    cases=[dict(identity=k,run_count=runs[k],terminal_count=len(terms[k]),status=terms[k][0]['action'] if len(terms[k])==1 else ('INCOMPLETE' if runs[k] else 'NOT_RUN'),terminals=terms[k]) for k in s['expected']]
    x=dict(stage=s['name'],expected_roots=len(s['roots']),expected_full_depth=len(expected),actual_full_depth=len(actual),cases=cases,counts=dict(collections.Counter(c['status'] for c in cases)),missing=sorted(expected-actual),unexpected=sorted(actual-expected),nonunique_runs={k:runs[k] for k in actual if runs[k]!=1},nonunique_terminals={k:len(terms[k]) for k in actual if len(terms[k])!=1},forbidden_run_intersection=sorted(ex&set(runs)),forbidden_terminal_intersection=sorted(ex&set(terms)),unexpected_skips=sorted(k for k in terms if any(t['action']=='SKIP' for t in terms[k]) and k not in s['allowed_skips']),parse_errors=errors,package_terminals=packages,raw_jsonl_exists=p.exists())
    x['ok']=actual==expected and all(c['run_count']==c['terminal_count']==1 and c['status'] in ('PASS','SKIP') for c in cases) and not any(x[k] for k in ['unexpected_skips','forbidden_run_intersection','forbidden_terminal_intersection','parse_errors']) and len(packages)==len(s['packages']) and all(e['Action']=='pass' for e in packages)
    return x

def run_stage(index,s):
    name=s['name'];argv=s['planned_argv_only'];ex=set(PLAN['excluded_identities'])
    lock_proof('before-'+name);g=guard('before-'+name);save(name+'.inputs-before.json',g)
    intersections=sorted(ex&(set(s['roots'])|set(s['expected'])))
    selection=dict(time=now(),argv=argv,roots=s['roots'],expected=s['expected'],excluded=sorted(ex),forbidden_intersection=intersections,selector_equal=argv[-1]==s['run_regex'],anchored=s['run_regex'].startswith('^(') and s['run_regex'].endswith(')$'))
    save(name+'.selection-check.json',selection)
    require(PROC_MONITOR.is_alive() and INPUT_MONITOR.is_alive(),'monitor not alive before stage')
    require(g['ok'] and not ABORT.is_set() and not intersections and selection['selector_equal'] and selection['anchored'],'prestage gate failed')
    ACTIVE.value=index; start=time.monotonic();errors=[];fails=[];killed=False;timeout=False
    save(name+'.command.json',dict(time=now(),monotonic=start,argv=argv,cwd=str(ROOT),parent_budget_seconds=s['parent_budget_seconds'],executor='S412',seat='S409 single execution seat',environment_before_wrapper={k:os.environ[k] for k in ('PATH','GOENV','GOWORK','GOFLAGS','GOROOT','GOPATH','GOCACHE','GOTMPDIR','TMPDIR','GOVCS','GOTOOLCHAIN','GOTELEMETRY','CGO_ENABLED','GOPROXY','GOSUMDB','TEST_TELEMETRY_DIR') if k in os.environ},effective_environment_source='.localtools/env.sh (frozen input)',lock_identity=lock_identity()))
    with (OUT/(name+'.stdout.raw')).open('xb') as stdout,(OUT/(name+'.stderr.raw')).open('xb') as stderr,(OUT/(name+'.jsonl')).open('xb') as jsonl:
        p=subprocess.Popen(argv,cwd=ROOT,stdout=subprocess.PIPE,stderr=subprocess.PIPE,start_new_session=True,close_fds=True)
        save(name+'.launch.json',dict(time=now(),pid=p.pid,pgid=p.pid,argv=argv,supervisor_pid=LOCAL_SELF,supervisor_proc_pid=HOST_SELF))
        def readout():
            try:
                for line in iter(p.stdout.readline,b''):
                    stdout.write(line);stdout.flush();jsonl.write(line);jsonl.flush();e=json.loads(line);a=e.get('Action');k=e.get('Package','')+'::'+e.get('Test','')
                    if a=='fail': fails.append(e);stop('raw JSONL FAIL: '+k)
                    if e.get('Test') and a in ('run','pass','skip') and (k not in s['expected'] or k in ex or (a=='skip' and k not in s['allowed_skips'])):
                        errors.append(dict(reason='identity-or-skip-contract',event=e));stop('JSONL identity/skip mismatch')
            except BaseException: errors.append(dict(traceback=traceback.format_exc()));stop('stdout reader exception')
        def readerr():
            try:
                while True:
                    b=p.stderr.read(65536)
                    if not b: break
                    stderr.write(b);stderr.flush()
            except BaseException: errors.append(dict(traceback=traceback.format_exc()));stop('stderr reader exception')
        readers=[threading.Thread(target=readout),threading.Thread(target=readerr)]
        for t in readers:t.start()
        kill_at=None
        while p.poll() is None:
            if not PROC_MONITOR.is_alive() or not INPUT_MONITOR.is_alive(): stop('monitor died during stage')
            if time.monotonic()-start>s['parent_budget_seconds']: timeout=True;stop('parent stage timeout')
            if ABORT.is_set() and not killed:
                try:os.killpg(p.pid,signal.SIGTERM)
                except ProcessLookupError:pass
                killed=True;kill_at=time.monotonic()+5
            if killed and time.monotonic()>kill_at:
                try:os.killpg(p.pid,signal.SIGKILL)
                except ProcessLookupError:pass
            time.sleep(.020)
        rc=p.wait()
        for t in readers:t.join(10)
        complete=not any(t.is_alive() for t in readers)
        if not complete:stop('incomplete output wait')
    result=parse_stage(s)
    save(name+'.receipt.json',dict(time=now(),exit_code=rc,wait_complete=True,streams_joined=complete,parent_timeout=timeout,owned_group_terminated=killed,elapsed_seconds=time.monotonic()-start,reader_errors=errors,raw_fail_events=fails,jsonl_result_ok=result['ok']))
    save(name+'.results.json',result)
    print(enc(dict(stage=name,exit_code=rc,counts=result['counts'],identity_contract_ok=result['ok'])),flush=True)
    if rc!=0 or not result['ok'] or errors:stop('stage failed: '+name)
    return result

def wait_adopted(monitor_pid,label='final'):
    with LOCK_MUTEX:
        return wait_adopted_locked(monitor_pid,label)

def wait_adopted_locked(monitor_pid,label):
    deadline=time.monotonic()+15;reaped=[];remaining=[]
    while True:
        # Children are listed in the supervisor's PID namespace by this kernel API.
        childfile=Path('/proc/self/task')/str(HOST_SELF)/'children'
        local_children=childfile.read_text().split()
        # /proc child IDs are host IDs; map to the innermost NSpid for waitpid.
        children=[]
        for v in local_children:
            try:
                status=(Path('/proc')/v/'status').read_text(); line=next(x for x in status.splitlines() if x.startswith('NSpid:'));pid=int(line.split()[-1])
            except FileNotFoundError:continue
            if pid!=monitor_pid:children.append(pid)
        remaining=[]
        for pid in children:
            try:
                w,status=os.waitpid(pid,os.WNOHANG)
                if w:reaped.append(dict(pid=w,wait_status=status))
                else:
                    remaining.append(pid)
                    if ABORT.is_set():os.kill(pid,signal.SIGTERM)
            except ChildProcessError:pass
            except ProcessLookupError:pass
        if not remaining:break
        if time.monotonic()>deadline:stop('incomplete adopted child wait');break
        time.sleep(.05)
    save(label+'-descendant-waits.json',dict(time=now(),reaped=reaped,remaining=remaining,complete=not remaining));return not remaining

def main():
    global FD,LOCK_LOG,PROC_MONITOR,INPUT_MONITOR
    monitor=None;watcher=None;acquired=False;reason=None;results=[]
    try:
        require(ctypes.CDLL(None,use_errno=True).prctl(36,1,0,0,0)==0,'subreaper unavailable')
        FD=os.open(LOCK,os.O_RDWR|os.O_CREAT|os.O_NOFOLLOW|os.O_CLOEXEC,0o600)
        require(stat.S_ISREG(os.fstat(FD).st_mode),'slot not regular')
        fcntl.flock(FD,fcntl.LOCK_EX|fcntl.LOCK_NB);acquired=True
        save('lock-acquired.json',dict(time=now(),method='supervisor own fd flock LOCK_EX|LOCK_NB',supervisor_pid=LOCAL_SELF,supervisor_proc_pid=HOST_SELF,identity=lock_identity(),continuous_fd_retention=True,proc_locks_pid_matching=False))
        LOCK_LOG=(OUT/'lock-probes.jsonl').open('x');lock_proof('startup')
        g=guard('startup-full',True);save('startup-full-guard.json',g);require(g['ok'],'startup freeze mismatch')
        pins=pin_checks();save('startup-pin-and-exclusion-check.json',pins);require(pins['ok'],'pin/exclusion mismatch')
        b=scan('startup-before-stage-01',set());save('proc-baseline.json',b);require(b['ok'],'visible external Go overlap at baseline')
        monitor=mp.Process(target=proc_monitor,name='s412-proc-monitor');monitor.start()
        watcher=threading.Thread(target=input_monitor,name='s412-input-lock-monitor');watcher.start()
        PROC_MONITOR=monitor;INPUT_MONITOR=watcher
        require(READY.wait(10) and not ABORT.is_set(),'monitor startup failed')
        save('monitor-started.json',dict(time=now(),proc_monitor_pid=monitor.pid,input_thread=watcher.name,proc_target_seconds=.250,input_schedule='BACK_TO_BACK_SEQUENTIAL'))
        for i,s in enumerate(PLAN['stages']):
            if ABORT.is_set():break
            results.append(run_stage(i,s))
            require(wait_adopted(monitor.pid,s['name']),'stage descendant wait failed')
            save(s['name']+'.inputs-after.json',guard('after-'+s['name']))
            if ABORT.is_set():break
        require(wait_adopted(monitor.pid),'descendant wait failed')
    except BaseException as e:
        reason=repr(e);stop(reason);save('supervisor-exception.json',dict(time=now(),reason=reason,traceback=traceback.format_exc()));print(reason,flush=True)
    finally:
        try:
            save('final-full-guard.json',guard('after-final-child-waits',True));save('proc-final.json',scan('after-final-child-waits',set()))
            if acquired:lock_proof('after-final-child-waits')
        except BaseException:stop('final guard exception');save('final-guard-exception.json',dict(time=now(),traceback=traceback.format_exc()))
        DONE.set()
        if watcher is not None:
            watcher.join(15)
            if watcher.is_alive():stop('input monitor join incomplete')
        if monitor is not None:
            monitor.join(15)
            if monitor.is_alive() or monitor.exitcode!=0:stop('proc monitor join incomplete/nonzero')
            save('monitor-waits.json',dict(time=now(),proc_pid=monitor.pid,proc_exit=monitor.exitcode,proc_joined=not monitor.is_alive(),input_joined=watcher is None or not watcher.is_alive()))
        try:
            save('post-monitor-final-guard.json',guard('after-all-monitor-waits'))
            save('post-monitor-final-proc.json',scan('after-all-monitor-waits',set()))
            if acquired:lock_proof('before-evidence-seal')
        except BaseException:stop('postmonitor guard exception');save('post-monitor-exception.json',dict(time=now(),traceback=traceback.format_exc()))
        allresults=[parse_stage(s) for s in PLAN['stages']]
        for s,r in zip(PLAN['stages'],allresults):
            if not (OUT/(s['name']+'.receipt.json')).exists():save(s['name']+'.not-run.json',dict(time=now(),reason=reason or 'earlier failure/guard stop',cases=r['cases']))
        final=dict(time=now(),generation=GEN,executor='S412',stopped=ABORT.is_set(),reason=reason,stop_reasons=STOP_REASONS,stages=allresults,app_full_package='DEFERRED',A15_K12_TAB_001='OPEN',independent_result_review='PENDING X134',Root_slice_acceptance='PENDING',Go_invoked=bool(results) or any((OUT/(s['name']+'.launch.json')).exists() for s in PLAN['stages']),same_generation_no_retry=True,no_source_or_assertion_edits=True,lock_acquired=acquired)
        save('execution-result.json',final)
        if LOCK_LOG is not None:LOCK_LOG.flush();os.fsync(LOCK_LOG.fileno());LOCK_LOG.close()
        if acquired:
            identity=lock_identity();files=[dict(path=str(p.relative_to(OUT)),bytes=p.stat().st_size,sha256=digest(p.read_bytes())) for p in sorted(OUT.iterdir()) if p.is_file() and p.name not in ('supervisor.stdout.raw','supervisor.stderr.raw')]
            save('evidence-seal.json',dict(time=now(),generation=GEN,lock_held=True,lock_identity=identity,files=files,excluded_open_launcher_streams=['supervisor.stdout.raw','supervisor.stderr.raw'],scope='seal files listed here while exact supervisor fd remains locked; launcher streams and later report separately inventoried'))
        print(enc(dict(sealed=acquired,stopped=ABORT.is_set(),stage_counts=[r['counts'] for r in allresults])),flush=True)
        if FD is not None:os.close(FD)
    return 1 if ABORT.is_set() else 0
if __name__=='__main__':raise SystemExit(main())
