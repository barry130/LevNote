from pathlib import Path
import collections, datetime, fcntl, hashlib, json, os, shlex, signal, subprocess, sys, time, traceback

ROOT = Path.cwd()
OUT = ROOT / 'tasks/s382b-evidence'
FROZEN = json.loads((OUT / 'frozen-inputs.json').read_text())
WL = json.loads((ROOT / 'tasks/s382-evidence/graphview-whitelist-frozen.json').read_text())
PREFIX = 'levnote.local/native/'
GRAPH = PREFIX + 'modules/graphview'
STAGE = sys.argv[1]
D = OUT / STAGE
D.mkdir()

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def save(name, value):
    with (D / name).open('x', encoding='utf-8') as f:
        json.dump(value, f, ensure_ascii=False, indent=2)
        f.write('\n')

def append(name, value):
    with (D / name).open('a', encoding='utf-8') as f:
        f.write(json.dumps(value, ensure_ascii=False) + '\n')
        f.flush()

def pin(path):
    p = ROOT / path
    b = p.read_bytes()
    st = p.lstat()
    return {'bytes': len(b), 'sha256': hashlib.sha256(b).hexdigest(), 'mode': st.st_mode,
            'nlink': st.st_nlink, 'symlink': p.is_symlink()}

def inputs():
    product = {str(p.relative_to(ROOT)) for r in FROZEN['roots']
               for p in (ROOT / r).rglob('*') if p.is_file()}
    expected = {p for p in FROZEN['files']
                if any(p.startswith(r + '/') for r in FROZEN['roots'])}
    differences = [{'path': p, 'change': 'added'} for p in sorted(product - expected)]
    for path, want in FROZEN['files'].items():
        try:
            actual = pin(path)
        except FileNotFoundError:
            actual = None
        if actual != want:
            differences.append({'path': path, 'expected': want, 'actual': actual})
    return {'time': now(), 'count': FROZEN['count'], 'equal': not differences,
            'differences': differences}

def scan():
    processes, errors, parents = [], [], {}
    for proc in Path('/proc').iterdir():
        if not proc.name.isdigit():
            continue
        try:
            argv = [os.fsdecode(a) for a in (proc / 'cmdline').read_bytes().split(b'\0') if a]
            tail = (proc / 'stat').read_text().split(') ', 1)[1].split()
            parents[int(proc.name)] = int(tail[1])
            exe = os.path.basename(argv[0]) if argv else ''
            if exe in ('go', 'go.exe', 'compile', 'link', 'gofmt', 'test2json', 'asm', 'cgo', 'vet') or exe.endswith(('.test', '.test.exe')):
                processes.append({'pid': int(proc.name), 'ppid': int(tail[1]), 'pgid': int(tail[2]), 'argv': argv})
        except (FileNotFoundError, ProcessLookupError):
            pass
        except Exception as exc:
            errors.append({'pid': proc.name, 'error': str(exc)})
    return {'time': now(), 'processes': processes, 'errors': errors, 'parents': parents}

def brief(s):
    return {k: v for k, v in s.items() if k != 'parents'}

def stop(reason, data):
    save('STOP.json', {'time': now(), 'reason': reason, 'data': data})
    raise RuntimeError(reason)

def guard(label):
    g = inputs()
    save(label + '-inputs.json', g)
    if not g['equal']:
        stop('INPUT_DRIFT', g)

lock = open('/tmp/levnote-native-go.slot.lock', 'a+')
save('lock-requested.json', {'time': now(), 'pid': os.getpid()})
waits = []
while True:
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        break
    except BlockingIOError:
        waits.append({'time': now(), 'kind': 'flock-busy'})
        append('slot-waits.jsonl', waits[-1])
        time.sleep(2)
save('lock-acquired.json', {'time': now(), 'pid': os.getpid(), 'waitCount': len(waits),
     'fd': lock.fileno(), 'target': os.readlink('/proc/self/fd/' + str(lock.fileno())),
     'fdinfo': Path('/proc/self/fdinfo/' + str(lock.fileno())).read_text()})

try:
    guard('stage-start')
    initial = scan()
    append('proc-scans.jsonl', {'phase': 'before-first-go', **brief(initial)})
    while initial['processes'] or initial['errors']:
        row = {'time': now(), 'kind': 'proc-conflict', **brief(initial)}
        append('slot-waits.jsonl', row)
        time.sleep(2)
        initial = scan()
    if not STAGE.startswith('test'):
        raise RuntimeError('This S382b assignment only authorizes test')

    def run(label, args, jsonl=False):
        guard(label + '-before')
        s = scan()
        append('proc-scans.jsonl', {'phase': label + '-before', **brief(s)})
        while s['processes'] or s['errors']:
            append('slot-waits.jsonl', {'time': now(), 'kind': 'proc-conflict', 'command': label, **brief(s)})
            time.sleep(2)
            s = scan()
        cmd = ['bash', '.localtools/native-go.sh'] + args
        save(label + '-command.json', {'time': now(), 'cwd': str(ROOT), 'argv': cmd,
             'shellDisplay': shlex.join(cmd), 'lockFD': lock.fileno()})
        stdout = D / (label + ('.jsonl' if jsonl else '.stdout'))
        stderr = D / (label + '.stderr')
        with stdout.open('xb') as out, stderr.open('xb') as err:
            proc = subprocess.Popen(cmd, cwd=ROOT, stdout=out, stderr=err,
                                    start_new_session=True, pass_fds=(lock.fileno(),))
            save(label + '-launch.json', {'time': now(), 'pid': proc.pid, 'processGroup': proc.pid})
            interrupted = None
            next_guard = time.monotonic()
            while proc.poll() is None:
                s = scan()
                expected_args = args
                own_go = {p['pid'] for p in s['processes']
                          if os.path.basename(p['argv'][0]) in ('go', 'go.exe') and p['argv'][1:] == expected_args}
                owned = {os.getpid(), proc.pid} | own_go
                changed = True
                while changed:
                    changed = False
                    for pid, ppid in s['parents'].items():
                        if ppid in owned and pid not in owned:
                            owned.add(pid)
                            changed = True
                foreign = [p for p in s['processes'] if p['pid'] not in owned]
                append('proc-monitor.jsonl', {'time': now(), 'command': label,
                       **brief(s), 'foreign': foreign})
                if foreign or s['errors']:
                    interrupted = {'reason': 'GO_SLOT_OVERLAP', 'foreign': foreign, 'scan': brief(s)}
                if time.monotonic() >= next_guard:
                    g = inputs()
                    next_guard = time.monotonic() + 2
                    if not g['equal']:
                        interrupted = {'reason': 'INPUT_DRIFT', 'guard': g}
                if interrupted:
                    os.killpg(proc.pid, signal.SIGTERM)
                    try:
                        proc.wait(timeout=5)
                    except subprocess.TimeoutExpired:
                        os.killpg(proc.pid, signal.SIGKILL)
                    break
                time.sleep(.25)
            code = proc.wait()
        with (D / (label + '.exit')).open('x') as f:
            f.write(str(code) + '\n')
        save(label + '-completion.json', {'time': now(), 'exit': code, 'interrupted': interrupted,
             'stdout': pin(str(stdout.relative_to(ROOT))), 'stderr': pin(str(stderr.relative_to(ROOT)))})
        guard(label + '-after')
        s = scan()
        append('proc-scans.jsonl', {'phase': label + '-after', **brief(s)})
        if interrupted:
            stop(interrupted['reason'], interrupted)
        if s['processes'] or s['errors']:
            stop('GO_POST_SCAN_NOT_EMPTY', brief(s))
        if code:
            stop('REAL_COMMAND_FAILURE', {'command': label, 'exit': code})
        return [json.loads(x) for x in stdout.read_text().splitlines()] if jsonl else stdout.read_text()

    events = run('00-enumerate', ['test', '-json', '-list', '.', '-run', '^$', '-vet=off', '-p=1', './formats/...', './modules/...'], True)
    inventory = collections.defaultdict(list)
    packages = set()
    for event in events:
        if event.get('Action') == 'run':
            stop('ENUMERATION_EXECUTED_TEST', event)
        pkg = event.get('Package')
        if pkg:
            packages.add(pkg)
        line = event.get('Output', '').strip()
        if pkg and line.startswith(('Test', 'Example', 'Fuzz', 'Benchmark')) and ' ' not in line:
            inventory[pkg].append(line)
    inv = {p: sorted(set(n for n in inventory[p] if not n.startswith('Benchmark'))) for p in sorted(packages)}
    if set(inv.get(GRAPH, [])) != set(WL['allSourceTop']):
        stop('GRAPHVIEW_DECLARATION_MISMATCH', {'expected': WL['allSourceTop'], 'actual': inv.get(GRAPH, [])})
    save('enumerated-identities.json', {'time': now(), 'packages': inv,
         'benchmarks': {p: sorted(n for n in inventory[p] if n.startswith('Benchmark')) for p in sorted(packages)}})
    plan = [('formats-' + p.rsplit('/', 1)[-1], p, inv[p], None) for p in sorted(packages) if p.startswith(PREFIX + 'formats/')]
    plan += [('graphview', GRAPH, WL['full'], WL['runRegex'])]
    plan += [('modules-' + p[len(PREFIX):].replace('/', '-'), p, inv[p], None)
             for p in sorted(packages) if p.startswith(PREFIX + 'modules') and p != GRAPH]
    save('execution-plan.json', {'time': now(), 'commands': plan, 'noAppUiCoreTests': True,
         'graphviewExpectedTop': 206, 'graphviewExpectedFull': 592,
         'graphviewExcluded': WL['excluded']})

    results = []
    for label, pkg, expected, regex in plan:
        args = ['test', '-json', '-vet=off', '-p=1', '-parallel=1', '-count=1', '-timeout=300s']
        if regex:
            args += ['-run', regex]
        args += ['./' + pkg[len(PREFIX):] + '/']
        ev = run(label, args, True)
        rows = collections.defaultdict(list)
        for event in ev:
            if event.get('Test'):
                rows[(event['Package'], event['Test'])].append(event)
        entries = []
        for (event_pkg, name), seq in sorted(rows.items()):
            runs = [i for i, e in enumerate(seq) if e['Action'] == 'run']
            terms = [(i, e['Action']) for i, e in enumerate(seq) if e['Action'] in ('pass', 'fail', 'skip')]
            entries.append({'package': event_pkg, 'test': name, 'runs': len(runs), 'terminals': len(terms),
                            'result': terms[0][1].upper() if len(terms) == 1 else 'NOT_RUN',
                            'ordered': len(runs) == len(terms) == 1 and runs[0] < terms[0][0]})
        actual = {e['test'] for e in entries if e['runs']}
        actual_top = {n for n in actual if '/' not in n}
        exact = actual == set(expected) if label == 'graphview' else actual_top == set(expected)
        counts = dict(collections.Counter(e['result'] for e in entries))
        ledger = {'time': now(), 'entries': entries, 'counts': counts,
                  'top': sum('/' not in e['test'] for e in entries),
                  'nested': sum('/' in e['test'] for e in entries),
                  'expectedCount': len(expected), 'expectedKind': 'full' if label == 'graphview' else 'top',
                  'actualFull': len(actual), 'actualTop': len(actual_top), 'setEqual': exact,
                  'missing': sorted(set(expected) - (actual if label == 'graphview' else actual_top)),
                  'extra': sorted((actual if label == 'graphview' else actual_top) - set(expected)),
                  'packageTerminals': [e for e in ev if not e.get('Test') and e['Action'] in ('pass', 'fail', 'skip')]}
        save(label + '-ledger.json', ledger)
        results.append({'command': label, 'package': pkg, 'ledger': label + '-ledger.json'})
        if not exact:
            stop('IDENTITY_SET_MISMATCH', {'command': label, 'ledger': ledger})
        if any(not e['ordered'] or e['result'] not in ('PASS', 'SKIP') for e in entries):
            stop('REAL_TEST_FAILURE_OR_BAD_TERMINAL', {'command': label, 'ledger': ledger})
        if label == 'graphview' and (len(actual_top) != 206 or len(actual) != 592 or any(n.split('/')[0] in WL['excluded'] for n in actual)):
            stop('GRAPHVIEW_WHITELIST_EXECUTION_MISMATCH', {'actualTop': len(actual_top), 'actualFull': len(actual), 'excludedExecuted': sorted(n for n in actual if n.split('/')[0] in WL['excluded'])})
    save('stage-review.json', {'time': now(), 'result': 'PASS',
         'kind': 'EXECUTOR_MECHANICAL_REVIEW_NOT_INDEPENDENT_ACCEPTANCE', 'results': results,
         'graphWhitelistExact': True, 'graphviewTop': 206, 'graphviewFull': 592, 'A8Executed': 0})
except Exception as exc:
    if not (D / 'STOP.json').exists():
        save('STOP.json', {'time': now(), 'reason': 'RUNNER_ERROR', 'error': str(exc), 'traceback': traceback.format_exc()})
    print('STOP: ' + str(exc), flush=True)
    sys.exit(1)
finally:
    save('lock-release-requested.json', {'time': now(), 'pid': os.getpid()})
    fcntl.flock(lock, fcntl.LOCK_UN)
    lock.close()
    save('lock-released.json', {'time': now(), 'pid': os.getpid()})
