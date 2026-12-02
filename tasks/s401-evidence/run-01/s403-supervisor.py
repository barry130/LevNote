#!/usr/bin/env python3
"""Create-only S403 execution of the unchanged S401 frozen argv.

Launch once using flock -n -E 75 -F /tmp/levnote-native-go.slot.lock.
No source, assertion, old evidence, frozen plan or input is writable here.
"""
import base64
import collections
import ctypes
import hashlib
import json
import multiprocessing as mp
import os
from pathlib import Path
import signal
import stat
import subprocess
import threading
import time
import traceback
from datetime import datetime, timezone

ROOT = Path(__file__).resolve().parents[3]
OUT = Path(__file__).resolve().parent
PREP = OUT.parent
LOCK = Path('/tmp/levnote-native-go.slot.lock')
GEN = 'S401-A15-Tab-Freeze-01'
GO = str(ROOT / '.localtools/go1.27.3/bin/go')
PLAN = json.loads((PREP / 'execution-plan-frozen.json').read_text())
FROZEN = json.loads((PREP / 'frozen-inputs.json').read_text())
SELF = os.getpid()
ABORT = mp.Event()
DONE = mp.Event()
READY = mp.Event()
ACTIVE = mp.Value('i', -1)
PIN_MANIFEST = '03c0408d55f1c1ee55c5c17f0f7f59b4fd0ceddac30592adb20f1315c6ec53bf'
PIN_PLAN = '6ebc990ec9911365a1151ddcbf47529389056f2a1eb7bcee23725d83b5f46795'


def now():
    return datetime.now(timezone.utc).isoformat()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def encoded(obj):
    return json.dumps(obj, ensure_ascii=True, sort_keys=True, separators=(',', ':'))


def save(name, obj):
    with (OUT / name).open('x') as stream:
        json.dump(obj, stream, ensure_ascii=True, indent=2)
        stream.write('\n')
        stream.flush()
        os.fsync(stream.fileno())


def append(stream, obj):
    stream.write(encoded(obj) + '\n')
    stream.flush()


def snapshot(rel):
    p = ROOT / rel
    before = p.lstat()
    if not stat.S_ISREG(before.st_mode):
        raise RuntimeError('not regular: ' + rel)
    data = p.read_bytes()
    after = p.lstat()
    keys = ('st_size', 'st_ino', 'st_mode', 'st_mtime_ns', 'st_ctime_ns')
    if any(getattr(before, k) != getattr(after, k) for k in keys):
        raise RuntimeError('changed during hash: ' + rel)
    return dict(path=rel, bytes=len(data), sha256=digest(data), inode=after.st_ino,
                mode=after.st_mode, mtime_ns=after.st_mtime_ns, ctime_ns=after.st_ctime_ns)


def guard(label, full=False):
    started = time.monotonic()
    rows, drift, members, membership_drift = [], [], [], []
    for row in FROZEN['files']:
        try:
            actual = snapshot(row['path'])
            rows.append(actual)
            if actual != row:
                drift.append(dict(expected=row, actual=actual))
        except Exception as exc:
            drift.append(dict(path=row['path'], error=repr(exc)))
    for row in FROZEN['directory_membership']:
        try:
            actual = sorted(p.name for p in (ROOT / row['path']).iterdir())
            members.append(dict(path=row['path'], children=actual))
            if actual != row['children']:
                membership_drift.append(dict(path=row['path'], expected=row['children'], actual=actual))
        except Exception as exc:
            membership_drift.append(dict(path=row['path'], error=repr(exc)))
    manifest_match = digest((PREP / 'frozen-inputs.json').read_bytes()) == PIN_MANIFEST
    plan_match = digest((PREP / 'execution-plan-frozen.json').read_bytes()) == PIN_PLAN
    result = dict(label=label, time=now(), monotonic=started,
                  elapsed_seconds=time.monotonic()-started, files_checked=len(rows),
                  directories_checked=len(members), drift=drift, membership_drift=membership_drift,
                  actual_files_sha256=digest(encoded(rows).encode()),
                  actual_directory_membership_sha256=digest(encoded(members).encode()),
                  manifest_pin_match=manifest_match, plan_pin_match=plan_match)
    result['ok'] = not drift and not membership_drift and len(rows) == 1540 and len(members) == 137 and manifest_match and plan_match
    if full:
        result.update(actual_files=rows, actual_directory_membership=members)
    if not result['ok']:
        ABORT.set()
    return result


def lock_receipt(label):
    s = LOCK.stat()
    fds = []
    for fd in Path('/proc/self/fd').iterdir():
        try:
            fs = fd.stat()
            if fs.st_ino == s.st_ino and fs.st_dev == s.st_dev:
                fds.append(dict(fd=int(fd.name), target=os.readlink(fd), fdinfo=(Path('/proc/self/fdinfo') / fd.name).read_text()))
        except FileNotFoundError:
            pass
    locks = Path('/proc/locks').read_text()
    owned = [line for line in locks.splitlines() if 'FLOCK' in line and str(SELF) in line.split() and line.split()[5].endswith(':' + str(s.st_ino))]
    if not owned or not fds:
        raise RuntimeError('same inherited flock descriptor is not proved')
    return dict(label=label, time=now(), supervisor_pid=SELF, slot=str(LOCK), inode=s.st_ino,
                device=s.st_dev, fds=fds, owned_flock_lines=owned, proc_locks=locks)


def read_proc(pid):
    p = Path('/proc') / str(pid)
    raw = (p / 'stat').read_text()
    tail = raw[raw.rfind(')') + 2:].split()
    result = dict(pid=pid, ppid=int(tail[1]), pgid=int(tail[2]), sid=int(tail[3]),
                  state=tail[0], starttime=int(tail[19]), stat=raw)
    if tail[0] in ('Z', 'X'):
        result['exited_or_zombie'] = True
        return result
    cmd = (p / 'cmdline').read_bytes()
    result.update(cmdline_base64=base64.b64encode(cmd).decode(),
                  argv=[v.decode('utf-8', 'surrogateescape') for v in cmd.rstrip(b'\0').split(b'\0')] if cmd else [],
                  comm=(p / 'comm').read_text().rstrip('\n'), status=(p / 'status').read_text())
    if int(tail[6]) & 0x00200000:
        result['kernel_thread'] = True
    else:
        result.update(exe=os.readlink(p / 'exe'), cwd=os.readlink(p / 'cwd'))
        if (p / 'cmdline').read_bytes() != cmd or os.readlink(p / 'exe') != result['exe']:
            raise RuntimeError('exec transition during scan; reread identity')
    after = (p / 'stat').read_text()
    aft = after[after.rfind(')') + 2:].split()
    if int(aft[19]) != result['starttime']:
        raise RuntimeError('PID identity changed during scan')
    return result


def kind(row):
    if row.get('exited_or_zombie'):
        return None
    argv = row.get('argv', [])
    exe = row.get('exe', '').removesuffix(' (deleted)')
    base = Path(exe).name
    if len(argv) > 1 and Path(argv[0]).name in ('bash', 'sh') and Path(argv[1]).name == 'native-go.sh':
        return 'wrapper'
    if base in ('go', 'go.exe') or (argv and Path(argv[0]).name in ('go', 'go.exe')):
        return 'go'
    if base.endswith(('.test', '.test.exe')) or (argv and Path(argv[0]).name.endswith(('.test', '.test.exe'))):
        return 'test'
    if base in ('compile', 'link', 'asm', 'cgo', 'cover', 'vet', 'preprofile', 'test2json'):
        return 'tool'
    return None


def proc_scan(label, seen):
    started = time.monotonic()
    rows, missing, vanished = [], [], []
    for p in sorted(Path('/proc').iterdir(), key=lambda p: int(p.name) if p.name.isdigit() else -1):
        if not p.name.isdigit():
            continue
        pid = int(p.name)
        try:
            row = read_proc(pid)
        except Exception as first:
            try:
                row = read_proc(pid)
            except Exception as second:
                if p.exists():
                    missing.append(dict(pid=pid, first=repr(first), second=repr(second)))
                else:
                    vanished.append(pid)
                continue
        rows.append(row)
    owned = {SELF}
    for row in rows:
        if (row['pid'], row['starttime']) in seen:
            owned.add(row['pid'])
    while True:
        more = {r['pid'] for r in rows if r['ppid'] in owned}
        if more.issubset(owned):
            break
        owned.update(more)
    seen.update((r['pid'], r['starttime']) for r in rows if r['pid'] in owned)
    violations, relevant, wrappers = [], [], []
    for row in rows:
        k = kind(row)
        row['owned'] = row['pid'] in owned
        if not k:
            continue
        relevant.append(dict(pid=row['pid'], starttime=row['starttime'], kind=k, owned=row['owned']))
        if not row['owned']:
            violations.append(dict(reason='foreign-go-test-tool-or-wrapper', process=row))
            continue
        if k == 'wrapper':
            wrappers.append(row['pid'])
            i = ACTIVE.value
            if i < 0 or row['argv'] != PLAN['stages'][i]['planned_argv_only']:
                violations.append(dict(reason='wrapper-argv-mismatch', process=row))
        elif k == 'go':
            argv = row['argv']
            i = ACTIVE.value
            expected = [GO] + PLAN['stages'][i]['planned_argv_only'][2:] if i >= 0 else []
            if row['exe'] != GO or (argv != [GO, 'version'] and argv != expected):
                violations.append(dict(reason='go-executable-or-argv-mismatch', process=row))
        elif k == 'tool' and not row['exe'].startswith(str(ROOT / '.localtools/go1.27.3/pkg/tool/') + '/'):
            violations.append(dict(reason='unexpected-compiler-tool', process=row))
    if len(wrappers) > 1:
        violations.append(dict(reason='second-wrapper', pids=wrappers))
    if missing:
        violations.append(dict(reason='missing-live-proc-identity', missing=missing))
    result = dict(label=label, time=now(), monotonic=started, elapsed_seconds=time.monotonic()-started,
                  boot_id=Path('/proc/sys/kernel/random/boot_id').read_text().strip(), processes=rows,
                  owned_pid_tree=sorted(owned), relevant=relevant, vanished_during_scan=vanished,
                  missing=missing, violations=violations, ok=not violations)
    if violations:
        ABORT.set()
    return result


def monitor():
    seen = set()
    def inputs():
        try:
            with (OUT / 'input-monitor.jsonl').open('x') as stream:
                target = time.monotonic()
                n = 0
                while not DONE.is_set():
                    append(stream, guard('runtime-%06d' % n))
                    n += 1
                    target += 1.0
                    if DONE.wait(max(0, target-time.monotonic())):
                        break
        except BaseException:
            save('input-monitor-exception.json', dict(time=now(), traceback=traceback.format_exc()))
            ABORT.set()
    t = threading.Thread(target=inputs)
    t.start()
    try:
        with (OUT / 'proc-monitor.jsonl').open('x') as stream:
            target, n = time.monotonic(), 0
            while not DONE.is_set():
                append(stream, proc_scan('runtime-%06d' % n, seen))
                READY.set()
                n += 1
                target += .250
                if DONE.wait(max(0, target-time.monotonic())):
                    break
    except BaseException:
        save('proc-monitor-exception.json', dict(time=now(), traceback=traceback.format_exc()))
        ABORT.set()
        READY.set()
    finally:
        t.join()


def pin_checks():
    result = {}
    for name, count in [('caller-pins-check.json', 5), ('inputs-28-check.json', 28),
                        ('four-stopped-check.json', 4), ('s374-after-check.json', 8)]:
        data = json.loads((PREP / name).read_text())
        rows = data['files'] if isinstance(data, dict) else data
        actual = []
        for row in rows:
            s = snapshot(row['path'])
            actual.append(dict(path=row['path'], bytes=s['bytes'], sha256=s['sha256'],
                               match=s['bytes'] == row['bytes'] and s['sha256'] == row['sha256']))
        result[name] = dict(expected_count=count, actual=actual, ok=len(rows) == count and all(r['match'] for r in actual))
    result['ok'] = all(r['ok'] for r in result.values())
    return result


def parse_stage(stage, filename):
    runs, terms = collections.Counter(), collections.defaultdict(list)
    errors, package_terminals = [], []
    if filename.exists():
        with filename.open('rb') as stream:
            for line_no, line in enumerate(stream, 1):
                try:
                    e = json.loads(line)
                except Exception as exc:
                    errors.append(dict(line=line_no, error=repr(exc)))
                    continue
                action = e.get('Action')
                if not e.get('Test'):
                    if action in ('pass', 'fail', 'skip'):
                        package_terminals.append(e)
                    continue
                identity = e.get('Package', '') + '::' + e['Test']
                if action == 'run':
                    runs[identity] += 1
                elif action in ('pass', 'fail', 'skip'):
                    terms[identity].append(dict(action=action.upper(), line=line_no, event=e))
    actual = set(runs) | set(terms)
    expected = set(stage['expected'])
    forbidden = set(PLAN['excluded_identities'])
    cases = [dict(identity=i, run_count=runs[i], terminal_count=len(terms[i]),
                  status=terms[i][0]['action'] if len(terms[i]) == 1 else ('INCOMPLETE' if runs[i] else 'NOT_RUN'),
                  terminals=terms[i]) for i in stage['expected']]
    result = dict(stage=stage['name'], expected=len(expected), actual=len(actual), cases=cases,
                  counts=dict(collections.Counter(c['status'] for c in cases)),
                  missing=sorted(expected-actual), unexpected=sorted(actual-expected),
                  nonunique_runs={i: n for i, n in runs.items() if n != 1},
                  nonunique_terminals={i: len(terms[i]) for i in actual if len(terms[i]) != 1},
                  missing_runs=sorted(i for i in actual if runs[i] != 1),
                  forbidden_run_intersection=sorted(forbidden & set(runs)),
                  forbidden_terminal_intersection=sorted(forbidden & set(terms)),
                  unexpected_skips=sorted(i for i in terms if any(t['action'] == 'SKIP' for t in terms[i]) and i not in stage['allowed_skips']),
                  parse_errors=errors, package_terminals=package_terminals)
    result['ok'] = (actual == expected and all(c['run_count'] == c['terminal_count'] == 1 and c['status'] in ('PASS', 'SKIP') for c in cases)
                    and not result['unexpected_skips'] and not result['forbidden_run_intersection']
                    and not result['forbidden_terminal_intersection'] and not errors
                    and len(package_terminals) == len(stage['packages']) and all(e['Action'] == 'pass' for e in package_terminals))
    return result


def run_stage(index, stage):
    prefix = stage['name']
    argv = stage['planned_argv_only']
    excluded = set(PLAN['excluded_identities'])
    before = guard('before-' + prefix)
    save(prefix + '.inputs-before.json', before)
    intersection = sorted(excluded & (set(stage['expected']) | set(stage['roots'])))
    save(prefix + '.selection-check.json', dict(time=now(), planned_argv=argv,
         planned_roots=stage['roots'], planned_expected=stage['expected'], forbidden_intersection=intersection,
         selector_from_frozen_plan=True, selector_equal=argv[-1] == stage['run_regex']))
    if not before['ok'] or intersection or ABORT.is_set():
        return dict(stage=prefix, status='NOT_RUN', reason='pre-stage guard')
    ACTIVE.value = index
    start = time.monotonic()
    save(prefix + '.command.json', dict(time=now(), monotonic=start, argv=argv, cwd=str(ROOT),
                                      parent_budget_seconds=stage['parent_budget_seconds'], executor='S403', seat='S402',
                                      inherited_go_environment={k: os.environ[k] for k in (
                                          'GOENV', 'GOWORK', 'GOFLAGS', 'GOROOT', 'GOPATH', 'GOCACHE',
                                          'GOTMPDIR', 'TMPDIR', 'GOVCS', 'GOTOOLCHAIN', 'GOTELEMETRY',
                                          'CGO_ENABLED', 'GOPROXY', 'GOSUMDB') if k in os.environ}))
    errors, fail_events = [], []
    with (OUT / (prefix + '.stdout.raw')).open('xb') as stdout, (OUT / (prefix + '.stderr.raw')).open('xb') as stderr, (OUT / (prefix + '.jsonl')).open('xb') as jsonl:
        p = subprocess.Popen(argv, cwd=ROOT, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                             start_new_session=True, close_fds=True)
        save(prefix + '.launch.json', dict(time=now(), pid=p.pid, pgid=p.pid, argv=argv, supervisor=SELF))
        def read_stdout():
            try:
                for line in iter(p.stdout.readline, b''):
                    stdout.write(line); stdout.flush()
                    jsonl.write(line); jsonl.flush()
                    e = json.loads(line)
                    identity = e.get('Package', '') + '::' + e.get('Test', '')
                    if e.get('Action') == 'fail':
                        fail_events.append(e)
                        ABORT.set()
                    elif e.get('Test') and e.get('Action') in ('run', 'pass', 'skip'):
                        if identity not in stage['expected'] or identity in excluded or (e['Action'] == 'skip' and identity not in stage['allowed_skips']):
                            errors.append(dict(reason='unexpected-identity-or-skip', event=e))
                            ABORT.set()
            except BaseException:
                errors.append(dict(traceback=traceback.format_exc()))
                ABORT.set()
        def read_stderr():
            try:
                while True:
                    data = p.stderr.read(65536)
                    if not data:
                        break
                    stderr.write(data); stderr.flush()
            except BaseException:
                errors.append(dict(traceback=traceback.format_exc()))
                ABORT.set()
        readers = [threading.Thread(target=read_stdout), threading.Thread(target=read_stderr)]
        for t in readers:
            t.start()
        terminated, kill_at, timed_out = False, None, False
        while p.poll() is None:
            if time.monotonic()-start > stage['parent_budget_seconds']:
                timed_out = True
                ABORT.set()
            if ABORT.is_set() and not terminated:
                try:
                    os.killpg(p.pid, signal.SIGTERM)
                except ProcessLookupError:
                    pass
                terminated, kill_at = True, time.monotonic() + 5
            if terminated and time.monotonic() > kill_at:
                try:
                    os.killpg(p.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
            time.sleep(.025)
        rc = p.wait()
        for t in readers:
            t.join(timeout=10)
        if any(t.is_alive() for t in readers):
            errors.append(dict(reason='incomplete-stream-wait'))
            ABORT.set()
    result = parse_stage(stage, OUT / (prefix + '.jsonl'))
    receipt = dict(time=now(), argv=argv, pid=p.pid, exit_code=rc, elapsed_seconds=time.monotonic()-start,
                   wait_complete=True, streams_complete=not any(t.is_alive() for t in readers), timed_out=timed_out,
                   terminated_by_supervisor=terminated, live_parse_errors=errors, real_fail_events=fail_events,
                   jsonl_result=result)
    receipt['ok'] = rc == 0 and result['ok'] and not errors and not ABORT.is_set()
    save(prefix + '.receipt.json', receipt)
    if not receipt['ok']:
        ABORT.set()
    print(encoded(dict(stage=prefix, exit=rc, counts=result['counts'], ok=receipt['ok'])), flush=True)
    return receipt


def main():
    monitor_process = None
    results, reason = [], None
    try:
        save('lock-acquired.json', lock_receipt('before-first-baseline'))
        if ctypes.CDLL(None).prctl(36, 1, 0, 0, 0) != 0:
            raise RuntimeError('cannot enable subreaper for complete child waits')
        save('authority.json', dict(time=now(), generation=GEN, executor='S403 星驰', seat='S402 single seat',
                                   authority='User assignment and X134c PREFLIGHT_PASS',
                                   x134_report=str(Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134c-result.md')),
                                   x134_sha256=digest(Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134c-result.md').read_bytes()),
                                   plan_sha256=PIN_PLAN, frozen_inputs_sha256=PIN_MANIFEST))
        first = guard('startup-full-1540-files-137-directories', full=True)
        save('startup-full-guard.json', first)
        print(encoded(dict(startup_guard_ok=first['ok'], files=first['files_checked'], directories=first['directories_checked'])), flush=True)
        if not first['ok']:
            raise RuntimeError('startup frozen input or directory drift; no Go launch')
        pins = pin_checks()
        save('startup-pins-check.json', pins)
        if not pins['ok']:
            raise RuntimeError('startup explicit pin failure; no Go launch')
        baseline = proc_scan('locked-baseline-before-stage-01', set())
        save('proc-baseline.json', baseline)
        if not baseline['ok']:
            raise RuntimeError('baseline process overlap or incomplete identity; no Go launch')
        monitor_process = mp.Process(target=monitor, name='s403-independent-monitor')
        monitor_process.start()
        if not READY.wait(10) or ABORT.is_set():
            raise RuntimeError('independent monitor not ready or failed')
        for index, stage in enumerate(PLAN['stages']):
            if ABORT.is_set():
                break
            results.append(run_stage(index, stage))
            if ABORT.is_set():
                break
        # Wait/reap any adopted descendants, with monitor still active.
        reaped, live = [], []
        deadline = time.monotonic() + 15
        while True:
            live = []
            for path in Path('/proc').iterdir():
                if not path.name.isdigit() or int(path.name) == monitor_process.pid:
                    continue
                try:
                    row = read_proc(int(path.name))
                    if row['ppid'] == SELF:
                        live.append(row)
                except FileNotFoundError:
                    continue
            if not live:
                break
            for row in live:
                if row.get('exited_or_zombie'):
                    pid, status = os.waitpid(row['pid'], os.WNOHANG)
                    if pid:
                        reaped.append(dict(pid=pid, wait_status=status))
                elif ABORT.is_set():
                    os.kill(row['pid'], signal.SIGTERM)
            if time.monotonic() > deadline:
                ABORT.set()
                break
            time.sleep(.050)
        save('descendant-waits.json', dict(time=now(), reaped=reaped, remaining=live, complete=not live))
        if live:
            raise RuntimeError('incomplete descendant wait')
    except BaseException as exc:
        reason = repr(exc)
        ABORT.set()
        save('supervisor-exception.json', dict(time=now(), reason=reason, traceback=traceback.format_exc()))
        print(reason, flush=True)
    finally:
        try:
            save('final-full-guard.json', guard('after-final-child-wait'))
            save('proc-final.json', proc_scan('after-final-child-wait', set()))
        except BaseException:
            ABORT.set()
            save('final-check-exception.json', dict(time=now(), traceback=traceback.format_exc()))
        if monitor_process is not None:
            DONE.set()
            monitor_process.join(timeout=15)
            save('monitor-wait.json', dict(time=now(), pid=monitor_process.pid, exit_code=monitor_process.exitcode,
                                           joined=not monitor_process.is_alive()))
            if monitor_process.is_alive() or monitor_process.exitcode != 0:
                ABORT.set()
        save('post-monitor-final-guard.json', guard('after-monitor-and-all-child-waits'))
        save('post-monitor-final-proc.json', proc_scan('after-monitor-and-all-child-waits', set()))
        for stage in PLAN['stages']:
            if not (OUT / (stage['name'] + '.receipt.json')).exists():
                save(stage['name'] + '.not-run.json', dict(time=now(), stage=stage['name'], status='NOT_RUN', reason=reason or 'earlier guard/stage failure',
                     cases=[dict(identity=i, status='NOT_RUN') for i in stage['expected']]))
        all_results = [parse_stage(s, OUT / (s['name'] + '.jsonl')) for s in PLAN['stages']]
        final = dict(time=now(), generation=GEN, executor='S403', seat='S402', stopped=ABORT.is_set(), reason=reason,
                     stages=all_results, app_full_package='DEFERRED', A15_K12_TAB_001='OPEN',
                     independent_result_review='PENDING X134', Root_slice_acceptance='PENDING',
                     no_source_or_assertion_edits=True, no_retry=True)
        save('execution-result.json', final)
        save('lock-before-seal.json', lock_receipt('same-lock-before-evidence-seal'))
        files = [dict(path=str(p.relative_to(OUT)), bytes=p.stat().st_size, sha256=digest(p.read_bytes()))
                 for p in sorted(OUT.iterdir()) if p.is_file() and p.name not in ('supervisor.stdout.raw', 'supervisor.stderr.raw')]
        save('evidence-seal.json', dict(time=now(), lock_held=True, generation=GEN, files=files,
                                      external_streams='launcher captures supervisor.stdout.raw/stderr.raw; these open streams are excluded from this seal'))
        print(encoded(dict(sealed=True, stopped=ABORT.is_set(), stage_counts=[r['counts'] for r in all_results])), flush=True)
    return 1 if ABORT.is_set() else 0


if __name__ == '__main__':
    raise SystemExit(main())
