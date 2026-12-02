from pathlib import Path
import os, json, hashlib, subprocess, datetime, time

out = Path('tasks/s378-evidence/run02')
frozen = json.loads(Path('tasks/s378-evidence/frozen-inputs02.json').read_text())
command = ['bash', '.localtools/native-go.sh', 'test', '-json', '-vet=off', '-p=1', '-count=1', '-timeout=300s', '-run', '^TestA11ComplexShape', './formats/...', './modules/...']

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def save(name, data):
    with (out / name).open('x') as f:
        json.dump(data, f, indent=2)
        f.write('\n')

def scan():
    found, errors = [], []
    for p in Path('/proc').iterdir():
        if not p.name.isdigit():
            continue
        try:
            argv = (p / 'cmdline').read_bytes().split(b'\0')
            executable = os.path.basename(os.fsdecode(argv[0]))
            if executable in ('go', 'go.exe', 'compile', 'link', 'gofmt', 'test2json', 'asm', 'cgo') or executable.endswith(('.test', '.test.exe')):
                found.append({'pid': int(p.name), 'argv': [os.fsdecode(a) for a in argv if a]})
        except (FileNotFoundError, ProcessLookupError):
            pass
        except Exception as err:
            errors.append({'pid': p.name, 'error': str(err)})
    return {'time': now(), 'processes': found, 'errors': errors}

def inputs():
    return {name: {'bytes': len(b), 'sha256': hashlib.sha256(b).hexdigest()} for name in frozen['files'] for b in [Path(name).read_bytes()]}

scans = []
while True:
    result = scan()
    scans.append(result)
    if not result['processes'] and not result['errors']:
        break
    print('Go slot conflict; holding flock and waiting:', json.dumps(result), flush=True)
    time.sleep(10)
save('proc-scans.json', scans)
before = inputs()
assert before == frozen['files'], 'frozen inputs changed before run'
(out / 'command.txt').write_text(' '.join(command) + '\n')
lock = {'time': now(), 'pid': os.getpid(), 'fd': 9, 'fdTarget': os.readlink('/proc/self/fd/9'), 'fdinfo': Path('/proc/self/fdinfo/9').read_text()}
save('before.json', {'time': now(), 'files': before, 'lastProcScan': result, 'lock': lock, 'cwd': os.getcwd(), 'command': command})
with (out / 'stdout.jsonl').open('xb') as stdout, (out / 'stderr.txt').open('xb') as stderr:
    process = subprocess.Popen(command, stdout=stdout, stderr=stderr, pass_fds=(9,))
    save('running-lock.json', {'time': now(), 'runnerPID': os.getpid(), 'childPID': process.pid, 'fdinfo': Path('/proc/self/fdinfo/9').read_text()})
    code = process.wait()
(out / 'exit.txt').write_text(str(code) + '\n')
after = inputs()
events = [json.loads(line) for line in (out / 'stdout.jsonl').read_text().splitlines()]
test_events = [e for e in events if e.get('Test')]
results = []
for name in frozen['identities']:
    rows = [e for e in test_events if e['Test'] == name]
    runs = [e for e in rows if e['Action'] == 'run']
    terminals = [e for e in rows if e['Action'] in ('pass', 'fail', 'skip')]
    results.append({'test': name, 'package': runs[0]['Package'] if runs else None, 'runCount': len(runs), 'terminalCount': len(terminals), 'terminal': terminals[0]['Action'].upper() if len(terminals) == 1 else 'NOT_RUN'})
actual_names = {e['Test'] for e in test_events if e['Action'] == 'run'}
save('after.json', {'time': now(), 'exit': code, 'files': after, 'inputsUnchanged': before == after, 'postProcScan': scan(), 'lock': {'fdinfo': Path('/proc/self/fdinfo/9').read_text()}, 'identitiesExact': actual_names == set(frozen['identities']), 'results': results, 'packageTerminals': [e for e in events if not e.get('Test') and e['Action'] in ('pass', 'fail', 'skip')]})
print(json.dumps({'exit': code, 'inputsUnchanged': before == after, 'results': results}, indent=2), flush=True)
