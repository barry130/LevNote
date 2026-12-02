from pathlib import Path
import datetime, difflib, fcntl, hashlib, json, os, re, shlex, signal, subprocess, time, traceback

ROOT = Path.cwd()
D = ROOT / 'tasks/s396-evidence'
GOALS = Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks')
MANIFEST = 'tasks/s382b-evidence/frozen-inputs.json'
FROZEN = json.loads((ROOT / MANIFEST).read_text())
COMMANDS = [('01-formats', ['bash', '.localtools/native-go.sh', 'build', '-p=1', './formats/...']),
            ('02-modules', ['bash', '.localtools/native-go.sh', 'build', '-p=1', './modules/...'])]
EXCEPTION = 'native/app/source_language_rename_tab_a15_test.go'
ALLOWED_FUNCTIONS = {'TestA15TabfixReadyButtonsAndListSequence', 'TestA15TabfixForeignInputsBlockTraversal'}
EXPECTED_FIVE = {
    'native/formats/drawio/parse.go': (44524, '470fdb8694ad513a8e45c21a5604bfce545e45b0e636ca197edf664a430b0d6c'),
    'native/formats/drawio/svg.go': (16106, '1b9c4c3a6251fd8b506d4d709006805f17f1f7785195d55ab96ac48995ad283c'),
    'native/modules/graphview/draw.go': (12366, '8204dcc684231e0663ecdba054074d78b49ae6aaa3c820a059bfd35c7c45de8f'),
    'native/formats/drawio/complex_shapes_test.go': (24539, '3028b48f6cdba4fcb09e3880ebfc0e1b61112307618bb0ae4f9d21d7776ae06e'),
    'native/modules/graphview/drawio_shapes_test.go': (12626, '4fbe2fed5a61fd659abd003e091cbfdc3d197b309ad403d96b477afc104ce4da'),
}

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

def blocks(data):
    # Top-level declarations are unindented; preserve every byte between them.
    starts = list(re.finditer(rb'^func ([A-Za-z0-9_]+)\(', data, re.M))
    result = {'<prefix>': data[:starts[0].start()]}
    for i, m in enumerate(starts):
        result[m[1].decode()] = data[m.start():starts[i+1].start() if i+1 < len(starts) else len(data)]
    return result

EXCEPTION_PIN = None

def guard(label):
    actual_set = {str(p.relative_to(ROOT)) for root in FROZEN['roots']
                  for p in (ROOT / root).rglob('*') if p.is_file() or p.is_symlink()}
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
    accepted = [d for d in differences if d['path'] == EXCEPTION and d.get('actual') == EXCEPTION_PIN]
    blocking = [d for d in differences if d not in accepted]
    # S395's inspected postimage is also stable, even though it is outside A11.
    if pin(EXCEPTION) != EXCEPTION_PIN:
        blocking.append(dict(path=EXCEPTION, change='unclassified-change-after-opening'))
    result = dict(time=now(), source=MANIFEST, count=FROZEN['count'], actualCount=len(actual_set)+len(FROZEN['supportFiles']),
                  rootSetEqual=actual_set == expected_set, equal=not differences,
                  differences=differences, acceptedS395Differences=accepted,
                  a11RelevantEqual=not blocking, blockingDifferences=blocking,
                  policy='Only the inspected S395 app test postimage is exempt; every other original frozen input must match.')
    save(label + '-inputs.json', result)
    if blocking or actual_set != expected_set:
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
            if exe in ('go', 'go.exe', 'compile', 'link', 'gofmt', 'test2json', 'asm', 'cgo', 'vet', 'cover', 'preprofile', 'fix') or exe.endswith(('.test', '.test.exe')):
                processes.append(dict(pid=pid, ppid=ppid, pgid=pgid, argv=argv))
        except (FileNotFoundError, ProcessLookupError):
            pass
        except Exception as exc:
            errors.append(dict(pid=p.name, error=str(exc)))
    return dict(time=now(), processes=processes, errors=errors), parents

def prepare():
    global EXCEPTION_PIN
    assert FROZEN['count'] == len(FROZEN['files']) == 1417
    assert pin(MANIFEST)['sha256'] == '6552527ec8d11001c0264a843a5b80a35c9fc793050785cf5831c97109a3ec77'
    sources = [MANIFEST, 'tasks/s378-evidence/frozen-inputs02.json', 'tasks/s382b-evidence/a11-x128-pin-check.json',
               'tasks/s382b-result.md', 'tasks/s392-result.md', 'tasks/s392-evidence/stage-result.json',
               *[str(GOALS / p) for p in ['x128-result.md', 'x136-result.md', 'x138-result.md', 's395-brief.txt', 's396-brief.txt']]]
    save('baseline-consumption.json', dict(time=now(), sources={p:pin(p) for p in sources}))
    old = json.loads((ROOT / 'tasks/s378-evidence/frozen-inputs02.json').read_text())
    x128 = json.loads((ROOT / 'tasks/s382b-evidence/a11-x128-pin-check.json').read_text())
    actual = {p:pin(p) for p in EXPECTED_FIVE}
    matches = {p: all((source[p]['bytes'], source[p]['sha256']) == want for source in [actual, old['files'], FROZEN['files']])
               for p, want in EXPECTED_FIVE.items()}
    save('a11-pin-check.json', dict(time=now(), expected={p:dict(bytes=w[0],sha256=w[1]) for p,w in EXPECTED_FIVE.items()},
         actual=actual, matches=matches, allFiveMatch=all(matches.values()), s382bX128Record=x128))
    assert all(matches.values()), 'A11_PIN_MISMATCH'
    before_path = 'tasks/s395-evidence/source_language_rename_tab_a15_test.go.before'
    before = (ROOT / before_path).read_bytes()
    after = (ROOT / EXCEPTION).read_bytes()
    expected = FROZEN['files'][EXCEPTION]
    assert len(before) == expected['bytes'] and hashlib.sha256(before).hexdigest() == expected['sha256'], 'S395_PREIMAGE_MISMATCH'
    a, b = blocks(before), blocks(after)
    assert a.keys() == b.keys(), 'S395_DECLARATION_SET_CHANGED'
    changed = sorted(p for p in a if a[p] != b[p])
    assert set(changed) == ALLOWED_FUNCTIONS, 'S395_OUTSIDE_AUTHORIZED_FUNCTIONS'
    for name, data in [('s395-app-test.before',before),('s395-app-test.observed',after)]:
        with (D/name).open('xb') as f: f.write(data)
    with (D/'s395-app-test.patch').open('x') as f:
        f.writelines(difflib.unified_diff(before.decode().splitlines(True),after.decode().splitlines(True),fromfile=before_path,tofile=EXCEPTION))
    EXCEPTION_PIN = pin(EXCEPTION)
    save('s395-exception-assessment.json', dict(time=now(), path=EXCEPTION, beforeSource=before_path,
         beforeSourcePin=pin(before_path), frozenPin=expected, observedPin=EXCEPTION_PIN, changedFunctions=changed,
         allOtherDeclarationBlocksByteEqual=True, source='Bodhi S395 brief write scope plus S396 explicit exception',
         verdict='AUTHORIZED_OUTSIDE_A11_SCOPE_CHANGE', independentA15Review='NOT_PERFORMED; X134 owns that review'))
    # Conservative closure: freeze all original roots and support inputs except this single app test.
    # Check every source import in formats/modules/core/ui/vendor for reverse app/cmd edges.
    hits = []
    checked = 0
    for subroot in ['native/formats','native/modules','native/core','native/ui','native/vendor']:
        for path in (ROOT/subroot).rglob('*.go'):
            checked += 1
            for line_number, line in enumerate(path.read_text().splitlines(),1):
                if re.search(r'"levnote\.local/native/(app|cmd)(?:/|")',line):
                    hits.append(dict(path=str(path.relative_to(ROOT)),line=line_number,text=line))
    save('dependency-scope-check.json', dict(time=now(), checkedGoFiles=checked, reverseAppOrCmdImportHits=hits,
         protectedRoots=FROZEN['roots'], protectedSupportFiles=FROZEN['supportFiles'],
         exception=EXCEPTION, approach='Conservative superset of formats/modules dependency closure: every original frozen input except one app _test.go. No extra Go list command.'))
    assert not hits, 'APP_OR_CMD_REVERSE_DEPENDENCY'
    save('execution-plan.json', dict(time=now(), executor='星驰 S396',
         independentReviewer=dict(name='星驰',id='X139',appointedBy='Bodhi in S396 brief',status='PENDING'),
         cwd=str(ROOT), commands=[dict(label=n,argv=a) for n,a in COMMANDS],
         inputManifest=MANIFEST,inputManifestPin=pin(MANIFEST), exceptionPin=EXCEPTION_PIN,
         slot='/tmp/levnote-native-go.slot.lock',
         policy='Only these two builds; exclusive flock plus /proc scans; wait on conflicts; stop on input drift, overlap, scan error or nonzero exit; no source edits; no test/vet/A9; no self-acceptance'))
    guard('opening-frozen-check')

def execute():
    guard('stage-start')
    host_pid = int(os.readlink('/proc/self'))
    waits, completed = [], []
    lock = open('/tmp/levnote-native-go.slot.lock','a+')
    save('lock-requested.json',dict(time=now(),namespacePID=os.getpid(),procPID=host_pid))
    start_wait = time.monotonic()
    with (D/'slot-events.jsonl').open('x') as events, (D/'proc-monitor.jsonl').open('x') as monitor:
        def log(f,data):
            f.write(json.dumps(data,ensure_ascii=False)+'\n'); f.flush()
        while True:
            try:
                fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
                break
            except BlockingIOError:
                s,_ = scan()
                row=dict(time=now(),kind='flock-busy',scan=s)
                waits.append(row); log(events,row)
                print('Go slot busy; waiting',row['time'],flush=True)
                time.sleep(2)
        save('lock-acquired.json',dict(time=now(),waitCount=len(waits),elapsedSeconds=time.monotonic()-start_wait,
             namespacePID=os.getpid(),procPID=host_pid,fd=lock.fileno(),
             fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
        try:
            for label,argv in COMMANDS:
                while True:
                    s,_=scan(); log(events,dict(phase=label+'-before',**s))
                    if s['errors']: raise RuntimeError('PROC_SCAN_ERROR')
                    if not s['processes']: break
                    row=dict(kind='proc-conflict',**s); waits.append(row); log(events,row)
                    print('Go processes still active; waiting',s['time'],flush=True)
                    time.sleep(2)
                guard(label+'-before')
                save(label+'-command.json',dict(time=now(),cwd=str(ROOT),argv=argv,shellDisplay=shlex.join(argv),lockFD=lock.fileno()))
                interrupted=None
                with (D/(label+'.stdout')).open('xb') as out,(D/(label+'.stderr')).open('xb') as err:
                    proc=subprocess.Popen(argv,cwd=ROOT,stdout=out,stderr=err,start_new_session=True,pass_fds=(lock.fileno(),))
                    save(label+'-launch.json',dict(time=now(),namespacePID=proc.pid,runnerProcPID=host_pid,
                         fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
                    while proc.poll() is None:
                        s,parents=scan(); owned={host_pid}
                        while True:
                            expanded=owned|{pid for pid,ppid in parents.items() if ppid in owned}
                            if expanded==owned: break
                            owned=expanded
                        foreign=[p for p in s['processes'] if p['pid'] not in owned]
                        log(monitor,dict(command=label,**s,foreign=foreign,runnerProcPID=host_pid))
                        if foreign or s['errors']:
                            interrupted=dict(reason='GO_SLOT_OVERLAP_OR_SCAN_ERROR',scan=s,foreign=foreign)
                            os.killpg(proc.pid,signal.SIGTERM)
                            try: proc.wait(timeout=5)
                            except subprocess.TimeoutExpired: os.killpg(proc.pid,signal.SIGKILL)
                            break
                        time.sleep(.25)
                    code=proc.wait()
                with (D/(label+'.exit')).open('x') as f: f.write(str(code)+'\n')
                result=dict(time=now(),label=label,argv=argv,exit=code,stdout=pin(D/(label+'.stdout')),
                            stderr=pin(D/(label+'.stderr')),interrupted=interrupted,
                            verdict='PASS' if code==0 and not interrupted else 'FAIL')
                save(label+'-completion.json',result); completed.append(result)
                guard(label+'-after')
                s,_=scan(); log(events,dict(phase=label+'-after',**s))
                if s['processes'] or s['errors']: raise RuntimeError('GO_POST_SCAN_NOT_EMPTY')
                if result['verdict']!='PASS': raise RuntimeError('BUILD_FAIL: '+label)
                print(label,'PASS exit=0',flush=True)
            guard('stage-final')
            save('stage-result.json',dict(time=now(),verdict='PASS',commands=completed,waits=waits,
                 independentReviewer='X139 (星驰), preappointed by Bodhi; PENDING',
                 acceptance='NOT_DECLARED; awaiting X139 and Bodhi',nextSliceA9='NOT_STARTED'))
        except BaseException as exc:
            save('STOP.json',dict(time=now(),verdict='FAIL',reason=str(exc),traceback=traceback.format_exc(),commands=completed,waits=waits))
            raise
        finally:
            save('lock-release-requested.json',dict(time=now(),fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
            fcntl.flock(lock,fcntl.LOCK_UN)
            save('lock-released.json',dict(time=now(),waitCount=len(waits),fdinfo=Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()))
            lock.close()

try:
    prepare()
except BaseException as exc:
    save('PRELAUNCH-STOP.json',dict(time=now(),goLaunched=False,reason=str(exc),traceback=traceback.format_exc()))
    raise
execute()
