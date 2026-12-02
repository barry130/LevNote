"""Run the registered development union once, with raw streams and slot guards."""
import collections
import datetime
import fcntl
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
registry = json.loads((OUT / 'identity-registry.json').read_bytes())
copy = Path(registry['cwd'])
freeze = json.loads((OUT / 'copy-freeze.json').read_bytes())

def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()

def write(name, value):
    with (OUT / name).open('x') as f:
        json.dump(value, f, ensure_ascii=False, indent=2)
        f.write('\n')

def processes():
    rows = {}
    for d in Path('/proc').iterdir():
        if not d.name.isdigit():
            continue
        try:
            stat = (d / 'stat').read_text().rsplit(')', 1)[1].split()
            exe = (d / 'exe').readlink().name
            rows[int(d.name)] = {'pid': int(d.name), 'ppid': int(stat[1]), 'exe': exe,
                'argv': [a.decode(errors='replace') for a in (d / 'cmdline').read_bytes().split(b'\0') if a]}
        except OSError:
            pass
    return rows

def go_rows(rows):
    return [r for r in rows.values() if r['exe'] in ['go', 'compile', 'link', 'vet'] or r['exe'].endswith('.test')]

def owned(row, rows, pid):
    seen = set()
    while row['pid'] not in seen:
        if row['pid'] == pid:
            return True
        seen.add(row['pid'])
        if row['ppid'] not in rows:
            return False
        row = rows[row['ppid']]
    return False

# Lock is a local advisory guard; the /proc check detects other noncooperators.
wait_started = now()
slot = open('/tmp/levnote-native-go.slot.lock', 'a+')
fcntl.flock(slot, fcntl.LOCK_EX)
conflicts = []
while True:
    others = go_rows(processes())
    if not others:
        break
    conflicts.append({'utc': now(), 'processes': others})
    print('Waiting for existing Go execution slot', flush=True)
    time.sleep(5)

for entry in freeze['files']:
    p = copy / entry['path']
    assert hashlib.sha256(p.read_bytes()).hexdigest() == entry['sha256'], p
# Concurrent writers may update live product files. This run consumes only its
# frozen execution copy; verify the two assigned A13 tests against live as well.
for name in ['native/core/plugins/fixture_test.go', 'native/app/plugin_fixture_test.go']:
    assert (ROOT / name).read_bytes() == (copy / name).read_bytes(), name

start = now()
write('launch.json', {'started_utc': start, 'wait_started_utc': wait_started,
    'conflicts_before_launch': conflicts, 'guard': 'flock + /proc exe/ancestry checks',
    'argv': registry['argv'], 'cwd': str(copy), 'environment_additions': registry['env_additions'],
    'authority': 'S369 user-authorized development test, not formal round',
    'registry_sha256': hashlib.sha256((OUT / 'identity-registry.json').read_bytes()).hexdigest()})
env = os.environ.copy()
env.update(registry['env_additions'])
observations = []
with (OUT / 'stdout.jsonl').open('xb') as stdout, (OUT / 'stderr.txt').open('xb') as stderr:
    child = subprocess.Popen(registry['argv'], cwd=copy, env=env, stdout=stdout, stderr=stderr)
    while child.poll() is None:
        rows = processes()
        active = go_rows(rows)
        external = [r for r in active if not owned(r, rows, child.pid)]
        observations.append({'utc': now(), 'go_pids': [r['pid'] for r in active], 'external': external})
        time.sleep(1)
    code = child.wait()
write('wait-and-cleanup.json', {'started_utc': start, 'finished_utc': now(),
    'wait_pid': child.pid, 'returncode': code, 'wait_kind': 'subprocess.wait',
    'observations': observations, 'remaining_go_processes': go_rows(processes()),
    'slot_conflict': any(o['external'] for o in observations), 'slot_wait_observations': conflicts})
fcntl.flock(slot, fcntl.LOCK_UN)
slot.close()

events = [json.loads(line) for line in (OUT / 'stdout.jsonl').read_text().splitlines()]
terminals = collections.defaultdict(list)
packages = []
for event in events:
    if event['Action'] in ['pass', 'fail', 'skip']:
        if 'Test' in event:
            terminals[(event['Package'], event['Test'])].append(event['Action'].upper())
        else:
            packages.append(event)
results = []
expected = {(e['package'], e['test']) for e in registry['identities']}
for entry in registry['identities']:
    actual = terminals.get((entry['package'], entry['test']), [])
    results.append({**entry, 'actual_terminals': actual, 'result': actual[0] if len(actual) == 1 else 'MISSING_OR_DUPLICATE',
                    'matches_registered_expectation': len(actual) == 1 and actual[0] in entry['expected_terminal']})
extra = [{'package': p, 'test': t, 'terminals': v} for (p, t), v in terminals.items() if (p, t) not in expected]
segments = {}
for label in ['REAL_VIEW_SVG', 'FAKE_HOST_PUBLICATION']:
    matches = [e for e in events if 'A13 ledger ' + label + ':' in e.get('Output', '')]
    segments[label] = {'result': 'PASS' if len(matches) == 1 else 'NOT_CONFIRMED', 'events': matches}
write('results.json', {'returncode': code, 'counts': dict(collections.Counter(e['result'] for e in results)),
    'new_counts': dict(collections.Counter(e['result'] for e in results if e['group'].startswith('A13 successor'))),
    'registered_count': len(results), 'unregistered_terminals': extra, 'identities': results,
    'package_terminals': packages, 'segments': segments, 'REAL_WORKER_WINDOWS': 'OUT_OF_SCOPE_NOT_RUN'})
print(json.dumps({'returncode': code, 'counts': dict(collections.Counter(e['result'] for e in results)),
                  'unregistered_terminals': extra, 'packages': len(packages)}, ensure_ascii=False), flush=True)
