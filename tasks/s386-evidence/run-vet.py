from pathlib import Path
import datetime, fcntl, hashlib, json, os, stat, subprocess, time

ROOT = Path('/home/hatch/workspace/projects/LevNote')
E = ROOT / 'tasks/s386-evidence'
RUN = E / 'run01'
RUN.mkdir(exist_ok=False)
COMMAND = ['bash', '.localtools/native-go.sh', 'vet', './core/i18n/...']
BASELINE = json.loads((ROOT / 'tasks/s383-evidence/source-frozen.json').read_text())['inputs']
PINS = [x for x in BASELINE if x['path'].startswith('native/core/i18n/') and x['path'] != 'native/core/i18n/testdata/']
EXPECTED = {
    'native/core/i18n/inventory_test.go': (17316, '3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062'),
}
SLOT = '/tmp/levnote-native-go.slot.lock'

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def save(path, value):
    with path.open('x') as f:
        json.dump(value, f, indent=2, ensure_ascii=False)
        f.write('\n')

def digest(path):
    data = path.read_bytes()
    return {'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest(), 'regular': stat.S_ISREG(path.lstat().st_mode), 'nlink': path.lstat().st_nlink}

def snapshot():
    return [{'path': p['path'], **digest(ROOT / p['path'])} for p in PINS]

def go_processes():
    names = {'go', 'compile', 'link', 'asm', 'cgo', 'gofmt', 'gccgo', 'vet'}
    rows = []
    for d in Path('/proc').glob('[0-9]*'):
        try:
            comm = (d / 'comm').read_text().strip()
            if comm in names:
                cmd = (d / 'cmdline').read_bytes().replace(b'\0', b' ').decode(errors='replace')
                rows.append({'pid': int(d.name), 'comm': comm, 'cmdline': cmd})
        except (FileNotFoundError, ProcessLookupError, PermissionError):
            continue
    return sorted(rows, key=lambda x: x['pid'])

pre = snapshot()
for row in pre:
    assert row['regular'] and row['nlink'] == 1, row
    if row['path'] in EXPECTED:
        assert (row['bytes'], row['sha256']) == EXPECTED[row['path']], row
    else:
        pin = next(x for x in PINS if x['path'] == row['path'])
        assert (row['bytes'], row['sha256']) == (pin['bytes'], pin['sha256']), row
save(E / 'pin-check.json', {'time': now(), 'baseline': 'tasks/s383-evidence/source-frozen.json', 'count': len(pre), 'all_match': True, 'inputs': pre})
save(E / 'run-plan.json', {'created': now(), 'reviewer': 'X133（星驰）', 'reviewer_appointed_by': 'Bodhi', 'appointment_timing': '预先具名：在本次 vet 运行之前由控制方在任务简报中任命', 'sequence': 'test（S379+S383）→ review（X132 PASS）→ vet（本次）→ review（X133 待执行）→ build（未运行）', 'stop_rule': 'vet 若有任何输出问题或 exit 非零即停；vet 通过后停止，不自动运行 build', 'argv': COMMAND, 'cwd': str(ROOT)})
save(RUN / 'command.json', {'cwd': str(ROOT), 'argv': COMMAND, 'stage': 'vet', 'scope': './core/i18n/...', 'wrapper': '.localtools/native-go.sh'})
save(RUN / 'lock-requested.json', {'time': now(), 'path': SLOT, 'pid': os.getpid()})
fd = os.open(SLOT, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
assert stat.S_ISREG(os.fstat(fd).st_mode)
requested = time.monotonic()
waits = []
while True:
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        break
    except BlockingIOError:
        waits.append({'time': now(), 'kind': 'flock-busy', 'wait_seconds': 2})
        time.sleep(2)
save(RUN / 'lock-acquired.json', {'time': now(), 'path': SLOT, 'pid': os.getpid(), 'wait_seconds': time.monotonic() - requested, 'busy_observations': len(waits)})
scanlog = (RUN / 'proc-scans.jsonl').open('x')
while True:
    found = go_processes()
    scanlog.write(json.dumps({'time': now(), 'phase': 'pre-run', 'conflicts': found}) + '\n')
    scanlog.flush()
    if not found:
        break
    waits.append({'time': now(), 'kind': 'go-process-conflict', 'processes': found, 'wait_seconds': 2})
    time.sleep(2)
current = snapshot()
assert current == pre, 'pinned i18n inputs changed while waiting for Go slot'
save(RUN / 'pre-run-inputs.json', current)
save(RUN / 'slot-wait.json', {'wait_events': waits, 'total_wait_seconds': sum(x.get('wait_seconds', 0) for x in waits), 'flock_busy_observations': sum(x['kind'] == 'flock-busy' for x in waits), 'process_conflict_observations': sum(x['kind'] == 'go-process-conflict' for x in waits)})
started = now()
with (RUN / 'stdout.txt').open('xb') as out, (RUN / 'stderr.txt').open('xb') as err:
    result = subprocess.run(COMMAND, cwd=ROOT, stdin=subprocess.DEVNULL, stdout=out, stderr=err, check=False)
ended = now()
post = snapshot()
save(RUN / 'post-run-inputs.json', post)
scanlog.write(json.dumps({'time': now(), 'phase': 'post-run', 'conflicts': go_processes()}) + '\n')
scanlog.close()
save(RUN / 'completion.json', {'started': started, 'ended': ended, 'exit': result.returncode, 'inputs_unchanged': pre == post})
fcntl.flock(fd, fcntl.LOCK_UN)
os.close(fd)
save(RUN / 'lock-released.json', {'time': now(), 'path': SLOT})
stdout = (RUN / 'stdout.txt').read_bytes()
stderr = (RUN / 'stderr.txt').read_bytes()
save(RUN / 'output-hashes.json', {'stdout_bytes': len(stdout), 'stdout_sha256': hashlib.sha256(stdout).hexdigest(), 'stderr_bytes': len(stderr), 'stderr_sha256': hashlib.sha256(stderr).hexdigest()})
print(json.dumps({'exit': result.returncode, 'stdout_bytes': len(stdout), 'stderr_bytes': len(stderr), 'inputs_unchanged': pre == post, 'wait_events': len(waits)}, ensure_ascii=False))
