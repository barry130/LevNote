from pathlib import Path
import datetime, fcntl, hashlib, json, os, shlex, signal, subprocess, time, traceback

ROOT = Path.cwd()
D = ROOT / 'tasks/s392-evidence'
FROZEN = json.loads((ROOT / 'tasks/s382b-evidence/frozen-inputs.json').read_text())
COMMANDS = [('01-formats', ['bash', '.localtools/native-go.sh', 'vet', '-p=1', './formats/...']),
            ('02-modules', ['bash', '.localtools/native-go.sh', 'vet', '-p=1', './modules/...'])]

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def save(name, data):
    with (D / name).open('x', encoding='utf-8') as f:
        json.dump(data, f, ensure_ascii=False, indent=2)
        f.write('\n')

def pin(path):
    p = ROOT / path
    data = p.read_bytes()
    s = p.lstat()
    return dict(bytes=len(data), sha256=hashlib.sha256(data).hexdigest(),
                mode=s.st_mode, nlink=s.st_nlink, symlink=p.is_symlink())

def guard(label):
    actual_set = {str(p.relative_to(ROOT)) for root in FROZEN['roots']
                  for p in (ROOT / root).rglob('*') if p.is_file()}
    expected_set = {p for p in FROZEN['files']
                    if any(p.startswith(root + '/') for root in FROZEN['roots'])}
    differences = [dict(path=p, change='added') for p in sorted(actual_set - expected_set)]
    for p, expected in FROZEN['files'].items():
        try:
            actual = pin(p)
        except FileNotFoundError:
            actual = None
        if actual != expected:
            differences.append(dict(path=p, expected=expected, actual=actual))
    result = dict(time=now(), count=FROZEN['count'], rootSetEqual=actual_set == expected_set,
                  equal=not differences, differences=differences)
    save(label + '-inputs.json', result)
    if differences:
        raise RuntimeError('INPUT_DRIFT: ' + label)

def scan():
    processes, errors, parents = [], [], {}
    for p in Path('/proc').iterdir():
        if not p.name.isdigit():
            continue
        try:
            argv = [os.fsdecode(x) for x in (p / 'cmdline').read_bytes().split(b'\0') if x]
            fields = (p / 'stat').read_text().rsplit(') ', 1)[1].split()
            pid, ppid, pgid = int(p.name), int(fields[1]), int(fields[2])
            parents[pid] = ppid
            exe = os.path.basename(argv[0]) if argv else ''
            if exe in ('go', 'go.exe', 'compile', 'link', 'gofmt', 'test2json', 'asm', 'cgo', 'vet', 'cover', 'preprofile') or exe.endswith(('.test', '.test.exe')):
                processes.append(dict(pid=pid, ppid=ppid, pgid=pgid, argv=argv))
        except (FileNotFoundError, ProcessLookupError):
            pass
        except Exception as exc:
            errors.append(dict(pid=p.name, error=str(exc)))
    return dict(time=now(), processes=processes, errors=errors), parents

save('execution-plan.json', dict(time=now(), executor='星驰 S392',
     independentReviewer=dict(name='星驰', id='X138', appointedBy='Bodhi in S392 brief', status='PENDING'),
     cwd=str(ROOT), commands=[dict(label=n, argv=a) for n, a in COMMANDS],
     inputManifest='tasks/s382b-evidence/frozen-inputs.json', inputManifestPin=pin('tasks/s382b-evidence/frozen-inputs.json'),
     slot='/tmp/levnote-native-go.slot.lock', policy='exclusive flock plus /proc scans; wait on conflicts; stop on drift, nonzero exit, or any vet output; no source edits; no build'))
old = json.loads((ROOT / 'tasks/s378-evidence/frozen-inputs02.json').read_text())
five = json.loads((D / 'a11-pin-check.json').read_text())
baseline_matches = {p: old['files'][p]['bytes'] == w['bytes'] and old['files'][p]['sha256'] == w['sha256']
                    for p, w in five['expected'].items()}
save('baseline-consumption.json', dict(time=now(), s378FiveMatches=baseline_matches,
     sources={str(p): pin(p) for p in [Path('tasks/s378-evidence/frozen-inputs02.json'),
         Path('tasks/s382b-evidence/a11-x128-pin-check.json'), Path('tasks/s382b-result.md'),
         Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x128-result.md'),
         Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x136-result.md'),
         Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/s392-brief.txt')]}))
assert FROZEN['count'] == len(FROZEN['files']) == 1417
assert five['allFiveMatch'] and all(baseline_matches.values())
guard('stage-start')
host_pid = int(os.readlink('/proc/self'))
waits, completed = [], []
lock = open('/tmp/levnote-native-go.slot.lock', 'a+')
save('lock-requested.json', dict(time=now(), namespacePID=os.getpid(), procPID=host_pid))
start_wait = time.monotonic()
with (D / 'slot-events.jsonl').open('x') as events, (D / 'proc-monitor.jsonl').open('x') as monitor:
    def log(f, data):
        f.write(json.dumps(data, ensure_ascii=False) + '\n')
        f.flush()
    while True:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            break
        except BlockingIOError:
            row = dict(time=now(), kind='flock-busy')
            waits.append(row)
            log(events, row)
            time.sleep(2)
    save('lock-acquired.json', dict(time=now(), waitCount=len(waits), elapsedSeconds=time.monotonic()-start_wait,
         namespacePID=os.getpid(), procPID=host_pid, fd=lock.fileno(),
         fdinfo=Path('/proc/self/fdinfo/' + str(lock.fileno())).read_text()))
    try:
        for label, argv in COMMANDS:
            while True:
                s, _ = scan()
                log(events, dict(phase=label+'-before', **s))
                if not s['processes'] and not s['errors']:
                    break
                waits.append(dict(kind='proc-conflict', **s))
                log(events, waits[-1])
                time.sleep(2)
            guard(label+'-before')
            save(label+'-command.json', dict(time=now(), cwd=str(ROOT), argv=argv,
                 shellDisplay=shlex.join(argv), lockFD=lock.fileno()))
            interrupted = None
            with (D / (label+'.stdout')).open('xb') as out, (D / (label+'.stderr')).open('xb') as err:
                proc = subprocess.Popen(argv, cwd=ROOT, stdout=out, stderr=err,
                                        start_new_session=True, pass_fds=(lock.fileno(),))
                save(label+'-launch.json', dict(time=now(), namespacePID=proc.pid, runnerProcPID=host_pid,
                     fdinfo=Path('/proc/self/fdinfo/' + str(lock.fileno())).read_text()))
                while proc.poll() is None:
                    s, parents = scan()
                    owned = {host_pid}
                    while True:
                        expanded = owned | {pid for pid, ppid in parents.items() if ppid in owned}
                        if expanded == owned:
                            break
                        owned = expanded
                    foreign = [p for p in s['processes'] if p['pid'] not in owned]
                    log(monitor, dict(command=label, **s, foreign=foreign, runnerProcPID=host_pid))
                    if foreign or s['errors']:
                        interrupted = dict(reason='GO_SLOT_OVERLAP', scan=s, foreign=foreign)
                        os.killpg(proc.pid, signal.SIGTERM)
                        try:
                            proc.wait(timeout=5)
                        except subprocess.TimeoutExpired:
                            os.killpg(proc.pid, signal.SIGKILL)
                        break
                    time.sleep(.25)
                code = proc.wait()
            with (D / (label+'.exit')).open('x') as f:
                f.write(str(code)+'\n')
            stdout, stderr = pin(D / (label+'.stdout')), pin(D / (label+'.stderr'))
            result = dict(time=now(), label=label, argv=argv, exit=code, stdout=stdout, stderr=stderr,
                          interrupted=interrupted, verdict='PASS' if code == 0 and not interrupted and stdout['bytes'] == stderr['bytes'] == 0 else 'FAIL')
            save(label+'-completion.json', result)
            completed.append(result)
            guard(label+'-after')
            s, _ = scan()
            log(events, dict(phase=label+'-after', **s))
            if s['processes'] or s['errors']:
                raise RuntimeError('GO_POST_SCAN_NOT_EMPTY')
            if result['verdict'] != 'PASS':
                raise RuntimeError('VET_FAIL: '+label)
            print(label, 'PASS exit=0 stdout=0 stderr=0', flush=True)
        guard('stage-final')
        save('stage-result.json', dict(time=now(), verdict='PASS', commands=completed, waits=waits,
             independentReviewer='X138 (星驰), preappointed by Bodhi; PENDING', build='NOT_RUN'))
    except BaseException as exc:
        save('STOP.json', dict(time=now(), verdict='FAIL', reason=str(exc), traceback=traceback.format_exc(), commands=completed, waits=waits))
        raise
    finally:
        save('lock-release-requested.json', dict(time=now(), fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
        fcntl.flock(lock, fcntl.LOCK_UN)
        save('lock-released.json', dict(time=now(), waitCount=len(waits), fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
        lock.close()
