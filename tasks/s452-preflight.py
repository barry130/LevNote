#!/usr/bin/env python3
"""S452 evidence only: read frozen inputs, archive unchanged review, exercise gate.

No product/source/control edits; no Go invocation outside the frozen launcher.
Every output is create-only. A rejected launcher must not be retried here.
"""
import collections
import fcntl
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import sys
from datetime import datetime, timezone

ROOT = Path('/home/hatch/workspace/projects/LevNote')
DOMAIN = ROOT / '.localtools/bodhi-continuation/a9-smallchain-20261130-05'
REV = DOMAIN / 's434-revision-01'
OUT = ROOT / 'tasks/s452-evidence'
FIELDS = ('bytes', 'sha256', 'device', 'inode', 'mode', 'nlink', 'mtime_ns', 'ctime_ns')
GENERATION = 'S445-A9-Base-Freeze-05'


def now():
    return datetime.now(timezone.utc).isoformat()


def load(p):
    return json.loads(p.read_bytes())


def save(p, value):
    with p.open('x', encoding='utf-8') as f:
        json.dump(value, f, ensure_ascii=False, indent=2)
        f.write('\n')
        f.flush()
        os.fsync(f.fileno())


def pin(p):
    before = p.lstat()
    if not stat.S_ISREG(before.st_mode) or p.is_symlink():
        raise ValueError('not regular nonsymlink: ' + str(p))
    raw = p.read_bytes()
    after = p.lstat()
    names = ('st_dev', 'st_ino', 'st_mode', 'st_nlink', 'st_size', 'st_mtime_ns', 'st_ctime_ns')
    if any(getattr(before, k) != getattr(after, k) for k in names):
        raise ValueError('file changed during read: ' + str(p))
    return dict(path=str(p), bytes=len(raw), sha256=hashlib.sha256(raw).hexdigest(),
                device=after.st_dev, inode=after.st_ino, mode=after.st_mode,
                nlink=after.st_nlink, mtime_ns=after.st_mtime_ns, ctime_ns=after.st_ctime_ns)


def main():
    OUT.mkdir(exist_ok=False)
    started = now()
    print('S452 full readback started ' + started, flush=True)
    terminal = {
        'artifact-manifest.json': '87917654ca2dbb67c13273d82dcb99ec65e3371c8b1fa38d55acd0365cb6bc1d',
        'delivery-pins.json': 'f7eb18249ec9546d6a9f04173f1fd2563dc362a040dc03e260d3358a29e8d54f',
        'pin-self-check.json': '08d86032f227e8be2bfe58fc41e24317aacdb5fca129b889f72ac5a7e6f2d7ab',
    }
    terminal_rows = []
    for name, digest in terminal.items():
        actual = pin(DOMAIN / name)
        terminal_rows.append(dict(name=name, expected_sha256=digest, actual=actual,
                                  match=actual['sha256'] == digest))
    save(OUT / 'terminal-pins.json', terminal_rows)
    if not all(r['match'] for r in terminal_rows):
        raise ValueError('terminal seals differ from X148o review')
    groups = [
        ('frozen-inputs', DOMAIN / 'frozen-inputs.json', ROOT),
        ('preparation-inputs', DOMAIN / 'preparation-inputs.json', ROOT),
        ('consumed-inputs', DOMAIN / 'consumed-inputs.json', ROOT),
        ('contract-pins', REV / 'contract-pins.json', REV),
        ('artifact-manifest', DOMAIN / 'artifact-manifest.json', ROOT),
        ('delivery-pins', DOMAIN / 'delivery-pins.json', ROOT),
        ('external-tools', DOMAIN / 'external-tools.json', ROOT),
        ('finalization-record', DOMAIN / 'finalization-record.json', ROOT),
    ]
    summaries = []
    errors = []
    with (OUT / 'pin-readback.jsonl').open('x', encoding='utf-8') as stream:
        for label, source, base in groups:
            rows = load(source)['files']
            failed = 0
            for expected in rows:
                p = base / expected['path']
                try:
                    actual = pin(p)
                    differences = {k: dict(expected=expected[k], actual=actual[k])
                                   for k in FIELDS if expected[k] != actual[k]}
                    entry = dict(group=label, expected=expected, actual=actual,
                                 differences=differences, match=not differences)
                except Exception as exc:
                    entry = dict(group=label, expected=expected, match=False, error=repr(exc))
                stream.write(json.dumps(entry, ensure_ascii=False) + '\n')
                if not entry['match']:
                    failed += 1
                    errors.append(entry)
            summaries.append(dict(group=label, checked=len(rows), passed=len(rows)-failed, failed=failed))
            print(json.dumps(summaries[-1]), flush=True)
        stream.flush()
        os.fsync(stream.fileno())
    frozen = load(DOMAIN / 'frozen-inputs.json')
    paths = set(frozen['explicit_files'])
    directories = []
    symlinks = []
    for root in frozen['recursive_roots']:
        for directory, dirs, files in os.walk(ROOT / root, followlinks=False):
            p = Path(directory)
            s = p.lstat()
            directories.append(dict(path=str(p.relative_to(ROOT)), children=sorted(dirs+files),
                                    device=s.st_dev, inode=s.st_ino, mode=s.st_mode))
            paths.update(str((p / name).relative_to(ROOT)) for name in files)
            symlinks.extend(str(p / name) for name in dirs + files if (p / name).is_symlink())
    dir_match = sorted(directories, key=lambda r: r['path']) == frozen['directory_membership']
    path_match = paths == {r['path'] for r in frozen['files']}
    save(OUT / 'directory-readback.json', dict(count=len(directories), directories=directories,
         exact_directory_match=dir_match, exact_file_set_match=path_match, symlinks=symlinks))
    save(OUT / 'full-pin-summary.json', dict(started=started, completed=now(), groups=summaries,
         checks=sum(r['checked'] for r in summaries), errors=errors, fields=FIELDS,
         directory_count=len(directories), directory_match=dir_match, file_set_match=path_match,
         match=not errors and dir_match and path_match and not symlinks, no_go_invocation=True))

    # Execute only read-only functions from exact reviewed source, not main.
    source = DOMAIN / 's436-runner-fix/s437-supervisor-source.py'
    assert pin(source)['sha256'] == 'a0eca5375a578cb2d7c677544ea06566d212a6b32c51a8e5f3b9e1d2e988f541'
    ns = dict(__name__='s452_readonly_s437', __file__=str(source))
    exec(compile(source.read_bytes(), str(source), 'exec'), ns)
    ns.update(DOMAIN=DOMAIN, REV=REV, PLAN=REV / 'execution-plan-frozen.json')
    try:
        checked = ns['verify_frozen_pins']()
        supervisor_pins = dict(match=True, checks=checked)
    except Exception as exc:
        supervisor_pins = dict(match=False, error=repr(exc))
    save(OUT / 's437-pin-gate.json', supervisor_pins)
    verifier = REV / 'verify-inputs.py'
    vns = dict(__name__='s452_readonly_verifier', __file__=str(verifier))
    exec(compile(verifier.read_bytes(), str(verifier), 'exec'), vns)
    verification = vns['verify']()
    save(OUT / 'revision-01-full-input-guard.json', verification)

    lock = Path('/tmp/levnote-native-go.slot.lock')
    fd = os.open(lock, os.O_CREAT | os.O_RDWR, 0o600)
    acquired = False
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        acquired = True
        s = os.fstat(fd)
        lockproof = dict(path=str(lock), acquired=True, device=s.st_dev, inode=s.st_ino,
                         path_fd_identity_equal=(s.st_dev, s.st_ino) == (lock.stat().st_dev, lock.stat().st_ino))
        scan = ns['process_snapshot']([])
        save(OUT / 'process-preflight.json', scan)
        lockproof.update(go_process_count=len(scan['relevant_go']), scan_failure_count=len(scan['failures']))
    except BlockingIOError as exc:
        lockproof = dict(path=str(lock), acquired=False, error=repr(exc))
    finally:
        if acquired:
            fcntl.flock(fd, fcntl.LOCK_UN)
        os.close(fd)
    lockproof['released'] = acquired
    lockproof['observation_only'] = True
    save(OUT / 'slot-observation.json', lockproof)

    report = ROOT / 'tasks/x148o-result.md'
    goals = Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks')
    save(OUT / 'goals-access.json', dict(path=str(goals), ST_RDONLY=bool(os.statvfs(goals).f_flag & os.ST_RDONLY),
                                       W_OK=os.access(goals, os.W_OK), within_writable_roots=False))
    raw = report.read_bytes()
    report_pin = pin(report)
    required = ('X148o', 'PREFLIGHT_PASS', GENERATION)
    report_gate = dict(source=report_pin, goals_original=pin(goals / 'x148o-result.md'),
                       goals_bytes_equal=raw == (goals / 'x148o-result.md').read_bytes(),
                       required_literal_checks={v: v.encode() in raw for v in required})
    save(OUT / 'review-report-content-gate.json', report_gate)
    all_pins = not errors and dir_match and path_match and not symlinks and supervisor_pins['match'] and verification['match']
    if not all_pins:
        save(OUT / 'prelaunch-stop.json', dict(status='INPUT_GATE_STOP', no_go_invocation=True,
             report_gate=report_gate, detail='Do not archive or launch with mismatching frozen pins.'))
        print('INPUT_GATE_STOP', flush=True)
        return 1

    # The user explicitly assigned S452 to execute test, under Bodhi coordination.
    # Archive verbatim. Do not add missing reviewer assertions to the report.
    archive = DOMAIN / 'preflight'
    archive.mkdir(exist_ok=False)
    with (archive / 'x148o-result.md').open('xb') as f:
        f.write(raw)
        f.flush()
        os.fsync(f.fileno())
    receipt = dict(generation=GENERATION, reviewer='X148', review_id='X148o', result='PREFLIGHT_PASS',
                   report=dict(path='x148o-result.md', bytes=len(raw), sha256=report_pin['sha256']))
    for filename, key in [('frozen-inputs.json', 'manifest'), ('execution-plan-frozen.json', 'plan'),
                          ('delivery-pins.json', 'delivery')]:
        item = pin(DOMAIN / filename)
        receipt[key] = {k: item[k] for k in ('bytes', 'sha256')}
    save(archive / 'report-pins.json', receipt)
    receipt_sha = pin(archive / 'report-pins.json')['sha256']
    run = DOMAIN / 'runs/test-s445-01'
    auth = dict(generation=GENERATION, stage='test', authorized=True,
                preflight_pins_sha256=receipt_sha, manifest_sha256=receipt['manifest']['sha256'],
                plan_sha256=receipt['plan']['sha256'], delivery_sha256=receipt['delivery']['sha256'],
                controller='Bodhi', executor='星驰 / S452', run_dir=str(run.relative_to(ROOT)),
                independent_reviewer='X148', result_review='X148p',
                authority='Current explicit user assignment; same text in s452-brief.txt',
                authority_brief=pin(goals / 's452-brief.txt'),
                parallel_work='User declares other sessions read-only/ledger-only; no product tree writes and no Go slot use.',
                created=now())
    save(archive / 's452-test-authorization.json', auth)
    save(OUT / 'launch-binding.json', dict(freeze=GENERATION, executor='星驰 / S452', reviewer='X148 / X148p',
         run_dir=str(run), report_source=report_pin, archived_report=pin(archive / 'x148o-result.md'),
         report_receipt=pin(archive / 'report-pins.json'), authorization=pin(archive / 's452-test-authorization.json'),
         no_product_writes_by_this_executor=True, other_sessions_scope='User-declared read-only/ledger-only',
         no_test_start_declaration='Product stage has not started. Slot scan and full input guards are observations only.'))
    argv = [sys.executable, str(DOMAIN / 's445-launch-test.py'), '--run-dir', str(run),
            '--preflight-pins-sha256', receipt_sha, '--authorization-receipt',
            str(archive / 's452-test-authorization.json'), '--authorization-sha256',
            pin(archive / 's452-test-authorization.json')['sha256']]
    save(OUT / 'launcher-invocation.json', dict(argv=argv, cwd=str(ROOT), started=now(),
         expected_content_gate=report_gate['required_literal_checks']))
    print('Invoking exact frozen launcher; report content checks: ' + json.dumps(report_gate['required_literal_checks']), flush=True)
    with (OUT / 'launcher.stdout.raw').open('xb') as out, (OUT / 'launcher.stderr.raw').open('xb') as err:
        result = subprocess.run(argv, cwd=ROOT, stdout=out, stderr=err, check=False)
    save(OUT / 'launcher-wait.json', dict(exit_code=result.returncode, completed=now(),
         run_exists=run.exists(), runs_parent_exists=run.parent.exists(),
         stdout=pin(OUT / 'launcher.stdout.raw'), stderr=pin(OUT / 'launcher.stderr.raw')))
    print(json.dumps(dict(launcher_exit=result.returncode, run_exists=run.exists())), flush=True)
    return result.returncode


if __name__ == '__main__':
    raise SystemExit(main())
