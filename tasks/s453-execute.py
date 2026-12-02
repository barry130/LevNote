#!/usr/bin/env python3
"""S453 evidence only: read frozen inputs, archive unchanged review, exercise gate.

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
OUT = ROOT / 'tasks/s453-evidence'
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
    print('S453 full readback started ' + started, flush=True)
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
    ns = dict(__name__='s453_readonly_s437', __file__=str(source))
    exec(compile(source.read_bytes(), str(source), 'exec'), ns)
    ns.update(DOMAIN=DOMAIN, REV=REV, PLAN=REV / 'execution-plan-frozen.json')
    try:
        checked = ns['verify_frozen_pins']()
        supervisor_pins = dict(match=True, checks=checked)
    except Exception as exc:
        supervisor_pins = dict(match=False, error=repr(exc))
    save(OUT / 's437-pin-gate.json', supervisor_pins)
    verifier = REV / 'verify-inputs.py'
    vns = dict(__name__='s453_readonly_verifier', __file__=str(verifier))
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


    # The current explicit S453 brief supersedes the old content binding only.
    goals = Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks')
    save(OUT / 'goals-access.json', dict(path=str(goals), ST_RDONLY=bool(os.statvfs(goals).f_flag & os.ST_RDONLY),
         W_OK=os.access(goals, os.W_OK), within_writable_roots=False))
    all_pins = not errors and dir_match and path_match and not symlinks and supervisor_pins['match'] and verification['match']
    slot_ok = lockproof.get('acquired') and lockproof.get('path_fd_identity_equal') and lockproof.get('go_process_count') == 0 and lockproof.get('scan_failure_count') == 0
    save(OUT / 'ownership-declaration.json', dict(time=now(), executor='星驰 / S453', controller='Bodhi',
         independent_reviewer='X148', result_review='X148q', authorized_stage='test only',
         authority_brief=pin(goals / 's453-brief.txt'), continued_brief=pin(goals / 's452-brief.txt'),
         other_sessions='As explicitly carried forward from S452 brief: read-only/ledger-only; no product-tree writes or Go-slot use.',
         executor_product_writes=False, source_and_frozen_controls_unchanged=True,
         stage_start='The exact S437 main will reacquire and retain the slot; this observation is not stage lock possession.'))
    if not all_pins or not slot_ok:
        save(OUT / 'prelaunch-stop.json', dict(status='INPUT_OR_SLOT_GATE_STOP', all_pins=all_pins, slot_ok=bool(slot_ok), no_go_invocation=True))
        return 1

    archive = DOMAIN / 'preflight'
    report = ROOT / 'tasks/x148o-result.md'
    supplement = ROOT / 'tasks/x148p-supplement.txt'
    raw = report.read_bytes(); supp = supplement.read_bytes()
    assert len(raw) == 3075 and hashlib.sha256(raw).hexdigest() == '2de64454be0fd2d08ee485d1bc45d6303f924a17fd7e704ab90620e5d1011e3b'
    assert len(supp) == 1909 and hashlib.sha256(supp).hexdigest() == '9fcdba3e07c5d24e2ce98ba409779a3f58d6a8a9455ff6745a68fa205e54fb77'
    assert (archive / 'x148o-result.md').read_bytes() == raw
    assert (goals / 'x148o-result.md').read_bytes() == raw
    prior_raw = (archive / 'report-pins.json').read_bytes()
    prior = json.loads(prior_raw)
    assert prior['report'] == dict(path='x148o-result.md', bytes=3075, sha256=hashlib.sha256(raw).hexdigest())
    old_report = archive / 'x148o-original-report.md'
    old_binding = archive / 'report-pins.s452-original.json'
    assert not old_report.exists() and not old_binding.exists()
    save(OUT / 'archive-before.json', dict(report=pin(archive / 'x148o-result.md'), binding=pin(archive / 'report-pins.json'),
         original=pin(report), supplement=pin(supplement), x148p_delivery=pin(ROOT / 'tasks/x148p-result.md')))
    # The original report has no final LF. Add exactly one before the boundary line.
    boundary = b'\n----- X148o ORIGINAL REPORT / X148p SUPPLEMENT BOUNDARY -----\n'
    combined = raw + boundary + supp
    assert combined[:len(raw)] == raw
    required = ('X148o', 'PREFLIGHT_PASS', GENERATION)
    assert all(t.encode() in combined for t in required)
    os.rename(archive / 'x148o-result.md', old_report)
    os.rename(archive / 'report-pins.json', old_binding)
    with (archive / 'x148p-supplement.txt').open('xb') as f:
        f.write(supp); f.flush(); os.fsync(f.fileno())
    with (archive / 'x148o-result.md').open('xb') as f:
        f.write(combined); f.flush(); os.fsync(f.fileno())
    assert old_report.read_bytes() == raw and (archive / 'x148p-supplement.txt').read_bytes() == supp
    assert (archive / 'x148o-result.md').read_bytes() == combined
    assert old_binding.read_bytes() == prior_raw
    receipt = dict(prior)
    cp = pin(archive / 'x148o-result.md')
    receipt['report'] = dict(path='x148o-result.md', bytes=cp['bytes'], sha256=cp['sha256'])
    receipt['binding_supplement'] = dict(review_id='X148p', reviewer='X148',
         original_report={k:pin(old_report)[k] for k in ('path','bytes','sha256')},
         supplement={k:pin(supplement)[k] for k in ('path','bytes','sha256')},
         previous_binding={k:pin(old_binding)[k] for k in ('path','bytes','sha256')},
         authority='X148p section 3 plus explicit S453 brief', result_review='X148q',
         reported_supplement_pin_discrepancy='Reported 4245 B / c0c7867ac240c6c7e8afe370b7f4bc4740a949d4a6c3b8a9fe10b0cf44fcbd5a; delivered actual 1909 B / 9fcdba3e07c5d24e2ce98ba409779a3f58d6a8a9455ff6745a68fa205e54fb77; preserved delivered bytes; X148q adjudication pending.')
    save(archive / 'report-pins.json', receipt)
    receipt_sha = pin(archive / 'report-pins.json')['sha256']
    save(OUT / 'archive-assembly.json', dict(time=now(), original_report=pin(old_report), supplement=pin(archive / 'x148p-supplement.txt'),
         combined_report=cp, original_binding=pin(old_binding), updated_binding=pin(archive / 'report-pins.json'),
         boundary_bytes=len(boundary), boundary_hex=boundary.hex(),
         original_prefix_byte_equal=True, original_source_byte_equal=old_report.read_bytes()==report.read_bytes(),
         supplement_source_byte_equal=supp==(archive / 'x148p-supplement.txt').read_bytes(),
         required_literal_checks={t:t.encode() in combined for t in required},
         discrepancy=receipt['binding_supplement']['reported_supplement_pin_discrepancy'], no_go_invocation=True))
    run = DOMAIN / 'runs/test-s445-01'
    assert not run.exists() and (not run.parent.exists() or not any(run.parent.iterdir()))
    auth = dict(generation=GENERATION, stage='test', authorized=True,
         preflight_pins_sha256=receipt_sha, manifest_sha256=receipt['manifest']['sha256'],
         plan_sha256=receipt['plan']['sha256'], delivery_sha256=receipt['delivery']['sha256'],
         controller='Bodhi', executor='星驰 / S453', run_dir=str(run.relative_to(ROOT)),
         independent_reviewer='X148', result_review='X148q', authority='Current explicit user assignment and s453-brief.txt; S452 continuation.',
         authority_brief=pin(goals / 's453-brief.txt'),
         parallel_work='S452 brief carried forward: read-only/ledger-only; no product-tree writes, no Go-slot use.', created=now())
    save(archive / 's453-test-authorization.json', auth)
    save(OUT / 'launch-binding.json', dict(freeze=GENERATION, executor='星驰 / S453', reviewer='X148 / X148q',
         run_dir=str(run), report_receipt=pin(archive / 'report-pins.json'), authorization=pin(archive / 's453-test-authorization.json'),
         source_controls_unchanged=True, legacy_S435b_X148d_labels='Exact S437 source contains historical labels; current binding is this S453 receipt and S445 launcher. No original labels edited.'))
    argv = [sys.executable, str(DOMAIN / 's445-launch-test.py'), '--run-dir', str(run),
         '--preflight-pins-sha256', receipt_sha, '--authorization-receipt', str(archive / 's453-test-authorization.json'),
         '--authorization-sha256', pin(archive / 's453-test-authorization.json')['sha256']]
    save(OUT / 'launcher-invocation.json', dict(argv=argv, cwd=str(ROOT), started=now()))
    print('Archive assembled and read back; invoking exact frozen launcher once: '+now(), flush=True)
    with (OUT / 'launcher.stdout.raw').open('xb') as out, (OUT / 'launcher.stderr.raw').open('xb') as err:
        result = subprocess.run(argv, cwd=ROOT, stdout=out, stderr=err, check=False)
    save(OUT / 'launcher-wait.json', dict(exit_code=result.returncode, completed=now(), run_exists=run.exists(),
         stdout=pin(OUT / 'launcher.stdout.raw'), stderr=pin(OUT / 'launcher.stderr.raw')))
    print(json.dumps(dict(launcher_exit=result.returncode, run_exists=run.exists())), flush=True)
    return result.returncode

if __name__ == '__main__':
    raise SystemExit(main())
