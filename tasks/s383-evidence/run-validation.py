from pathlib import Path
import collections, datetime, fcntl, hashlib, json, os, re, stat, subprocess, time

ROOT = Path('/home/hatch/workspace/projects/LevNote')
EVIDENCE = ROOT / 'tasks/s383-evidence'
RUN = EVIDENCE / 'run01'
RUN.mkdir(exist_ok=False)
COMMAND = ['bash', '.localtools/native-go.sh', 'test', '-vet=off', '-count=1', '-timeout=300s', '-p=1', '-v', './core/i18n/...']
BEFORE = json.loads((EVIDENCE / 'before-inputs.json').read_text())
TARGET = 'native/core/i18n/inventory_test.go'
FINAL_SHA = '3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062'

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def create_json(path, obj):
    with path.open('x') as f:
        json.dump(obj, f, indent=2, ensure_ascii=False)
        f.write('\n')

def snapshot():
    result = []
    for entry in BEFORE:
        path = ROOT / entry['path']
        data, info = path.read_bytes(), path.lstat()
        result.append({'path': entry['path'], 'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest(), 'regular': stat.S_ISREG(info.st_mode), 'nlink': info.st_nlink})
    return result

def scan():
    found = []
    for directory in Path('/proc').glob('[0-9]*'):
        try:
            name = (directory / 'comm').read_text().strip()
            if name in {'go', 'compile', 'link', 'asm', 'cgo', 'gofmt', 'gccgo', 'vet'}:
                found.append({'pid': int(directory.name), 'comm': name, 'cmdline': (directory / 'cmdline').read_bytes().replace(b'\0', b' ').decode(errors='replace')})
        except (FileNotFoundError, ProcessLookupError):
            continue
    return sorted(found, key=lambda x: x['pid'])

pre = snapshot()
for old, new in zip(BEFORE, pre):
    assert new['regular'] and new['nlink'] == 1, new
    if old['path'] == TARGET:
        assert new['sha256'] == FINAL_SHA, new
    else:
        assert old == new, (old, new)
create_json(EVIDENCE / 'source-frozen.json', {'time': now(), 'inputs': pre, 'source_writes_stopped': True})
create_json(RUN / 'command.json', {'cwd': str(ROOT), 'argv': COMMAND, 'independent_vet_build': 'NOT_RUN', 'test_vet': 'disabled via -vet=off'})
lock_path = '/tmp/levnote-native-go.slot.lock'
request_time, request_mono = now(), time.monotonic()
create_json(RUN / 'lock-requested.json', {'time': request_time, 'path': lock_path, 'pid': os.getpid()})
fd = os.open(lock_path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
assert stat.S_ISREG(os.fstat(fd).st_mode)
lock_conflicts = 0
while True:
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        break
    except BlockingIOError:
        lock_conflicts += 1
        print(f'{now()} flock busy; waiting 2 seconds', flush=True)
        time.sleep(2)
create_json(RUN / 'lock-acquired.json', {'time': now(), 'path': lock_path, 'pid': os.getpid(), 'wait_seconds': time.monotonic() - request_mono, 'busy_observations': lock_conflicts})
with (RUN / 'proc-scans.jsonl').open('x') as scans:
    while True:
        conflicts = scan()
        scans.write(json.dumps({'time': now(), 'phase': 'pre-run', 'conflicts': conflicts}) + '\n')
        scans.flush()
        if not conflicts:
            break
        print(f'{now()} Go process conflict: {conflicts}; waiting 2 seconds', flush=True)
        time.sleep(2)
    current = snapshot()
    assert current == pre, 'frozen inputs changed while waiting for Go slot'
    create_json(RUN / 'pre-run-inputs.json', current)
    started = now()
    print(f'{started} slot clear; starting {COMMAND}', flush=True)
    with (RUN / 'stdout.txt').open('xb') as out, (RUN / 'stderr.txt').open('xb') as err:
        result = subprocess.run(COMMAND, cwd=ROOT, stdin=subprocess.DEVNULL, stdout=out, stderr=err, check=False)
    ended = now()
    post = snapshot()
    create_json(RUN / 'post-run-inputs.json', post)
    scans.write(json.dumps({'time': now(), 'phase': 'post-run', 'conflicts': scan()}) + '\n')
create_json(RUN / 'completion.json', {'started': started, 'ended': ended, 'exit': result.returncode, 'inputs_unchanged': pre == post})
fcntl.flock(fd, fcntl.LOCK_UN)
os.close(fd)
create_json(RUN / 'lock-released.json', {'time': now(), 'path': lock_path})
stdout = (RUN / 'stdout.txt').read_text()
runs = re.findall(r'^=== RUN\s+(\S+)\s*$', stdout, re.M)
terminals = re.findall(r'^\s*--- (PASS|FAIL|SKIP): (\S+)', stdout, re.M)
statuses = {name: status for status, name in terminals}
prior = json.loads((ROOT / 'tasks/s379-evidence/audit.json').read_text())['identities']['terminals']
assert len(runs) == len(set(runs)) == len(terminals) == len(statuses) == 85, (len(runs), len(terminals))
assert set(runs) == set(statuses) == {x['name'] for x in prior}
assert result.returncode == 0 and all(x == 'PASS' for x in statuses.values())
assert '\nPASS\n' in stdout and re.search(r'^ok\s+levnote\.local/native/core/i18n\s+', stdout, re.M)
assert pre == post
with (RUN / 'terminal-statuses.txt').open('x') as f:
    for name in runs:
        f.write(f'{statuses[name]}\t{name}\n')
summary = {'identities': {'total': len(runs), 'top_level': sum('/' not in x for x in runs), 'children': sum('/' in x for x in runs), 'counts': dict(collections.Counter(statuses.values())), 'matches_s379_identity_set': True, 'new_identities': [], 'terminals': [{'name': name, 'status': statuses[name]} for name in runs]}, 'exit': result.returncode, 'package': 'levnote.local/native/core/i18n', 'package_terminal': 'PASS', 'inputs_unchanged': pre == post, 'stderr_bytes': (RUN / 'stderr.txt').stat().st_size}
create_json(EVIDENCE / 'audit.json', summary)
print(json.dumps({k: v for k, v in summary.items() if k != 'identities'}, ensure_ascii=False), flush=True)
print('85 identities: 12 top-level + 73 children; all PASS; unchanged from S379', flush=True)
