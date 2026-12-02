"""Single-slot diagnostic execution of exactly two original test identities."""
import collections, fcntl, hashlib, json, os, signal, subprocess, time, traceback
from pathlib import Path
from datetime import datetime, timezone
ROOT = Path('/home/hatch/workspace/projects/LevNote')
OUT = ROOT/'tasks/s384-evidence'
TREE = OUT/'tree'
ACTIVE = None
HOST_PID = int(next(x.split(':',1)[1].split()[0] for x in Path('/proc/self/status').read_text().splitlines() if x.startswith('NSpid:')))
def now(): return datetime.now(timezone.utc).isoformat()
def save(name, value):
    with (OUT/name).open('x') as f: json.dump(value, f, ensure_ascii=False, indent=2); f.write('\n')
def scan():
    result=[]
    for p in Path('/proc').iterdir():
        if not p.name.isdigit(): continue
        try:
            rest=(p/'stat').read_text().rsplit(')',1)[1].split()
            comm=(p/'comm').read_text().strip()
            args=[os.fsdecode(x) for x in (p/'cmdline').read_bytes().split(b'\0') if x]
            base=os.path.basename(args[0]) if args else ''
            if rest[0]=='Z': continue
            names=['go','go.exe','compile','link','vet','gofmt','asm','cgo']
            if comm in names or base in names or comm.endswith('.test') or base.endswith('.test') or (base in ['bash','sh'] and any(x.endswith('native-go.sh') for x in args[1:3])):
                result.append(dict(host_pid=int(p.name),host_ppid=int(rest[1]),host_pgrp=int(rest[2]),comm=comm,argv=args))
        except (FileNotFoundError,ProcessLookupError): pass
    return result
def bind(local_pid):
    for p in Path('/proc').iterdir():
        if not p.name.isdigit(): continue
        try:
            rest=(p/'stat').read_text().rsplit(')',1)[1].split()
            if int(rest[1])!=HOST_PID: continue
            status=dict(l.split(':',1) for l in (p/'status').read_text().splitlines() if ':' in l)
            if int(status['NSpid'].split()[-1])==local_pid:
                assert int(rest[2])==int(p.name)
                return int(rest[2])
        except (FileNotFoundError,ProcessLookupError): pass
    raise RuntimeError('Unable to bind local child to host process group')
def identity(p):
    st=p.stat()
    return [st.st_size,st.st_ino,st.st_mtime_ns,st.st_ctime_ns,hashlib.sha256(p.read_bytes()).hexdigest()]
baseline=json.loads((OUT/'copy-baseline.json').read_text())
paths=[ROOT/r['path'] for r in baseline]
paths += [p for p in TREE.rglob('*') if p.is_file() and not p.is_symlink()]
paths += [ROOT/'tasks/s368-result.md',ROOT/'tasks/s368b-result.md']
paths += list((ROOT/'tasks/s368b-evidence/run-03').glob('*.jsonl'))
frozen={str(p):identity(p) for p in paths}
def verify(full=False):
    for path,entry in frozen.items():
        p=Path(path); st=p.stat()
        assert [st.st_size,st.st_ino,st.st_mtime_ns,st.st_ctime_ns]==entry[:4], 'Input changed '+path
        if full: assert identity(p)==entry, 'Bytes changed '+path
try:
    fcntl.flock(9,fcntl.LOCK_EX|fcntl.LOCK_NB)
    assert os.fstat(9).st_ino==Path('/tmp/levnote-native-go.slot.lock').stat().st_ino
    probe=subprocess.run(['flock','-n','/tmp/levnote-native-go.slot.lock','-c','true'],capture_output=True,text=True)
    assert probe.returncode==1
    save('slot.json',dict(time=now(),runner_local_pid=os.getpid(),runner_host_pid=HOST_PID,fd=9,competing_lock_exit=probe.returncode,initial_proc=scan()))
    assert not scan(), 'Go slot occupied; no test launched'
    save('frozen-inputs.json',frozen)
    results=[]
    with (OUT/'proc-monitor.jsonl').open('x') as monitor:
        for index,name in enumerate(['TestA15TabfixReadyButtonsAndListSequence','TestA15TabfixForeignInputsBlockTraversal'],1):
            stage=f'run-{index:02d}'
            snapshots=OUT/(stage+'-snapshots');snapshots.mkdir()
            assert not scan()
            verify(True)
            argv=['bash',str(TREE/'.localtools/native-go.sh'),'test','-json','-p','1','-parallel','1','-count=1','-timeout=180s','-shuffle=off','-run','^'+name+'$','./app/']
            env=os.environ.copy();env['S384_SNAPSHOT_DIR']=str(snapshots)
            save(stage+'-command.json',dict(time=now(),argv=argv,cwd=str(TREE),expected=[name],snapshot_dir=str(snapshots),pre_proc=scan()))
            start=time.monotonic()
            with (OUT/(stage+'.jsonl')).open('xb') as stdout,(OUT/(stage+'.stderr')).open('xb') as stderr:
                ACTIVE=subprocess.Popen(argv,cwd=TREE,env=env,stdout=stdout,stderr=stderr,start_new_session=True,close_fds=True)
                host_group=bind(ACTIVE.pid)
                save(stage+'-launch.json',dict(time=now(),local_pid=ACTIVE.pid,host_pgrp=host_group))
                print('START',stage,name,flush=True)
                while True:
                    ps=scan()
                    monitor.write(json.dumps(dict(time=now(),stage=stage,processes=ps))+'\n');monitor.flush()
                    if any(p['host_pgrp']!=host_group for p in ps): raise RuntimeError('Foreign Go overlap')
                    verify()
                    rc=ACTIVE.poll()
                    if rc is not None: break
                    if time.monotonic()-start>300: raise RuntimeError('Parent timeout')
                    time.sleep(.1)
                ACTIVE.wait();ACTIVE=None
            (OUT/(stage+'.exit')).write_text(str(rc)+'\n')
            verify(True)
            post=scan();assert not post
            events=[json.loads(l) for l in (OUT/(stage+'.jsonl')).read_text().splitlines()]
            runs=[e['Test'] for e in events if e['Action']=='run' and e.get('Test')]
            terminals=[dict(test=e['Test'],action=e['Action']) for e in events if e.get('Test') and e['Action'] in ['pass','fail','skip']]
            assert runs==[name] and len(terminals)==1 and terminals[0]['test']==name
            result=dict(stage=stage,time=now(),exit=rc,seconds=time.monotonic()-start,runs=runs,terminals=terminals,post_proc=post,inputs_unchanged=True)
            save(stage+'-completion.json',result);results.append(result)
            print('DONE',stage,result['terminals'],flush=True)
    verify(True)
    save('complete.json',dict(time=now(),results=results,original_and_copy_inputs_unchanged=True,product_acceptance=False))
except BaseException as e:
    error=dict(time=now(),error=repr(e),traceback=traceback.format_exc())
    if ACTIVE is not None:
        try: os.killpg(ACTIVE.pid,signal.SIGTERM)
        except ProcessLookupError: pass
        try: error['owned_wait']=ACTIVE.wait(timeout=5)
        except subprocess.TimeoutExpired:
            os.killpg(ACTIVE.pid,signal.SIGKILL);error['owned_wait']=ACTIVE.wait()
    save('STOP.json',error)
    print(error,flush=True)
    raise
