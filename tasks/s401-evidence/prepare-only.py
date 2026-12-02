#!/usr/bin/env python3
"""S401 create-only static preparation. Never launches Go or acquires a slot.

Only writes new S401 evidence; project source and all prior evidence are read-only.
Expected child names are reused only after source hash/root-set equality, never
as results. A separate X134 release and control-assigned run are still required.
"""
import hashlib
import json
import re
import shlex
import time
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / 'tasks/s401-evidence'
GENERATION = 'S401-A15-Tab-Freeze-01'


def now():
    return datetime.now(timezone.utc).isoformat()


def save(name, value):
    with (OUT / name).open('x', encoding='utf-8') as stream:
        json.dump(value, stream, ensure_ascii=False, indent=2)
        stream.write('\n')


def read(rel):
    return json.loads((ROOT / rel).read_text())


def snapshot(path):
    before = path.lstat()
    assert path.is_file() and not path.is_symlink(), str(path)
    data = path.read_bytes()
    after = path.lstat()
    keys = ('st_size', 'st_ino', 'st_mode', 'st_mtime_ns', 'st_ctime_ns')
    assert all(getattr(before, key) == getattr(after, key) for key in keys), str(path)
    return dict(path=str(path.relative_to(ROOT)), bytes=len(data),
                sha256=hashlib.sha256(data).hexdigest(), inode=after.st_ino,
                mode=after.st_mode, mtime_ns=after.st_mtime_ns, ctime_ns=after.st_ctime_ns)


def names(path):
    return re.findall(r'^func (Test\w+)\(', path.read_text(), re.M)


def identity(package, name):
    return 'levnote.local/native/' + package + '::' + name


stop = read('tasks/s399-evidence/write-stop.json')
assert stop['source_write_stop'] and not stop['Go_invoked'] and not stop['Go_slot_held']
target = 'native/app/source_language_rename_tab_a15_test.go'
assert snapshot(ROOT / target)['sha256'] == stop['stopped']['sha256']

caller_pins = [
    ('native/ui/editor/contract.go', 13981, 'ce07c3b63688f368cf4d002dbe1332b9ae6dcf10fc7fcec71db40a79c6166914', 'S397 consumed after-image'),
    ('native/formats/markdown/image.go', 31129, '92becf4c68d8b5c335f8bdb4230ccc6269ca6edaaeadc5a11bbcbb9868c84efd', 'S397 consumed after-image'),
    ('native/formats/markdown/image_test.go', 34735, 'eed8c1a40dbd3969125f4f32da10e7137e94bb8bc19a3edd0d936e88552ead83', 'S397 consumed after-image'),
    (target, 25304, '7811d1f91b12e1176c6768d4b4563611b285b66e6805b67a51d783d16711cb7d', 'S399 stopped after-image; unchanged in S401'),
    ('native/app/workbench_chrome.go', 8521, 'f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec', 'S374 after-image / R37 input'),
]
pin_rows = []
for path, expected_bytes, expected_hash, basis in caller_pins:
    got = snapshot(ROOT / path)
    pin_rows.append(dict(**got, expected_bytes=expected_bytes, expected_sha256=expected_hash,
                         match=got['bytes'] == expected_bytes and got['sha256'] == expected_hash,
                         basis=basis))
save('caller-pins-check.json', dict(generation=GENERATION, files=pin_rows,
                                    all_match=all(row['match'] for row in pin_rows)))
assert len(pin_rows) == 5 and all(row['match'] for row in pin_rows)

checks28 = []
for row in read('tasks/s395-evidence/inputs-28-check.json'):
    got = snapshot(ROOT / row['path'])
    checks28.append(dict(**got, expected=row['expected'],
                         match=got['sha256'] == row['expected'], basis=row['basis']))
save('inputs-28-check.json', checks28)
assert len(checks28) == 28 and all(row['match'] for row in checks28)
chrome = next(row for row in checks28 if row['path'] == 'native/app/workbench_chrome.go')
assert chrome['bytes'] == 8521 and chrome['sha256'] == 'f7877e0246e44d77486e4285d55873a8bcbd29366e2a2b7e88255c12200a06ec'

four = []
for row in read('tasks/s395-evidence/four-stopped-check.json'):
    got = snapshot(ROOT / row['path'])
    expected = stop['stopped']['sha256'] if row['path'] == target else row['sha256']
    four.append(dict(**got, expected=expected, match=got['sha256'] == expected,
                     basis='S399 actual stopped image' if row['path'] == target else 'S395/S368 stopped read-only image'))
save('four-stopped-check.json', four)
assert len(four) == 4 and all(row['match'] for row in four)

s374 = []
excluded = []
for row in read('tasks/s374-evidence/after.json')['files']:
    got = snapshot(ROOT / row['path'])
    s374.append(dict(**got, expected=row['sha256'], match=got['sha256'] == row['sha256']))
    for name in row['added_top_level_names']:
        assert names(ROOT / row['path']).count(name) == 1
        excluded.append(identity('app' if '/app/' in row['path'] else 'modules/graphview', name))
save('s374-after-check.json', s374)
save('s374-excluded-identities.json', excluded)
assert len(s374) == 8 and all(row['match'] for row in s374)
assert len(excluded) == len(set(excluded)) == 9
assert set(excluded) == set(read('tasks/s395-evidence/s374-excluded-identities.json'))

design = read('.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json')
full = [case['identity'] for case in design['cases']]
declared = [identity(package, name) for package, file in [
    ('ui/editor', 'native/ui/editor/tab_navigation_a15_test.go'), ('app', target)]
    for name in names(ROOT / file)]
assert len(full) == len(set(full)) == 22 and set(full) == set(declared)
assert all('t.Run(' not in (ROOT / file).read_text() for file in [target, 'native/ui/editor/tab_navigation_a15_test.go'])

related_files = ['source_language_rename_test.go', 'source_language_rename_controls_test.go',
                 'source_language_rename_lifecycle_test.go', 'source_language_lifecycle_test.go',
                 'command_palette_test.go', 'workbench_theme_test.go']
related = [identity('app', name) for file in related_files for name in names(ROOT / 'native/app' / file)]
related.append(identity('app', 'TestSyntaxPalettesMeetContrastAndFollowTheme'))
editor = [identity('ui/editor', name) for path in sorted((ROOT / 'native/ui/editor').glob('*_test.go'))
          for name in names(path) if not name.startswith('TestA15Tabfix')]
test_paths = {ROOT / 'native/app' / file for file in related_files}
test_paths.update(path for path in (ROOT / 'native/app').glob('*_test.go')
                  if 'TestSyntaxPalettesMeetContrastAndFollowTheme' in names(path))
test_paths.update(path for path in (ROOT / 'native/ui/editor').glob('*_test.go')
                  if path.name != 'tab_navigation_a15_test.go')
old_members = {row['path']: row for row in read('tasks/s395-evidence/regression-current-source-check.json')}
membership = []
for path in sorted(test_paths):
    got = snapshot(path)
    expected = old_members[got['path']]['sha256']
    membership.append(dict(**got, expected=expected, match=got['sha256'] == expected))
save('regression-current-source-check.json', membership)
assert {row['path'] for row in membership} == set(old_members)
assert all(row['match'] for row in membership)

prior_plan = read('tasks/s395-evidence/execution-plan-frozen.json')
stages = []
for old, roots in zip(prior_plan['stages'], [full, related, editor]):
    expected = old['expected']
    assert len(roots) == len(set(roots))
    assert set(roots) == set(old['roots'])
    assert len(expected) == len(set(expected))
    assert set(roots) == {item for item in expected if '/' not in item.split('::')[1]}
    assert not set(expected).intersection(excluded)
    stage = {key: old[key] for key in ['name', 'packages', 'allowed_skips', 'parent_budget_seconds']}
    stage.update(roots=roots, expected=expected, status='NOT_RUN', executed=0)
    stage['run_regex'] = '^(' + '|'.join(re.escape(item.split('::')[1]) for item in roots) + ')$'
    stage['planned_argv_only'] = ['bash', '.localtools/native-go.sh', 'test', '-json', '-p', '1',
                                  '-parallel', '1', '-count=1', '-timeout=300s', '-shuffle=off', '-failfast']
    stage['planned_argv_only'] += stage['packages'] + ['-run', stage['run_regex']]
    stages.append(stage)
assert [len(stage['roots']) for stage in stages] == [22, 55, 166]
assert [len(stage['expected']) for stage in stages] == [22, 168, 525]
assert stages[0]['allowed_skips'] == stages[1]['allowed_skips'] == []
assert stages[2]['allowed_skips'] == [identity('ui/editor', 'TestRenderAcceptance')]
t02 = [identity('app', name) for name in ['TestCommandPaletteStaleActionAndModalLifecycle',
                                        'TestCommandPaletteKeyboardFilterExecuteAndEscape']]
assert set(t02).issubset(related)
assert identity('app', 'TestWorkbenchThemeReadableColors') in related

scenario_source = ROOT / 'tasks/s399-evidence/scenario-contract-preflight.json'
with (OUT / 'scenario-contract-s399-as-registered.json').open('xb') as stream:
    stream.write(scenario_source.read_bytes())
scenario_contract_sha256 = hashlib.sha256(scenario_source.read_bytes()).hexdigest()
assert scenario_contract_sha256 == 'd8f63a8ca5a9a1ad008015e469118a01020e1d68857b1cbcffd34019f6f57bc6'
assert (OUT / 'scenario-contract-s399-as-registered.json').read_bytes() == scenario_source.read_bytes()

plan = dict(generation=GENERATION, time=now(), writer='S401 星驰', future_executor='S402 single execution seat; named assignee pending control assignment',
            independent_reviewer='X134 pre-named; actual-image preflight and result review PENDING',
            authority='Caller assignment based on X134 PREFLIGHT_FAIL minimum repair list; R41 甲 + R39 Q4 + R37 Q2',
            source_write_stop=stop, stages=stages, excluded_identities=excluded, T02=t02,
            app_full_package='DEFERRED', A15_K12_TAB_001='OPEN', Go_invoked=False, Go_slot_held=False,
            scenario_contract_source='tasks/s399-evidence/scenario-contract-preflight.json; exact byte copy retained as scenario-contract-s399-as-registered.json',
            scenario_contract_sha256=scenario_contract_sha256,
            guarded_go_entry='bash .localtools/native-go.sh; sole permitted Go entry for this generation',
            slot_protocol=dict(path='/tmp/levnote-native-go.slot.lock',
                acquisition='Control executor starts one resident supervisor under flock -n /tmp/levnote-native-go.slot.lock; nonblocking acquisition failure means STOP, never wait or queue.',
                hold='The same flock-owning supervisor holds the exclusive lock from before the first /proc baseline scan through all three stages, post-run scans, child waits, and evidence sealing. No release/reacquire between stages.',
                scope='This S401 writer did not acquire the slot. Only the separately assigned S402 executor may acquire it after X134 preflight approval.'),
            executor_seat=dict(seat='S402-ONLY', assignment='Control must name one executor before launch; no second executor or parallel Go worker.',
                separation='S401 preparation writer does not execute; X134 remains independent preflight/result reviewer.'),
            dedicated_output='tasks/s401-evidence/run-01/',
            proc_scan=dict(source='Read /proc/[0-9]*/cmdline, comm, exe, stat, status, cwd and boot_id; preserve NUL-separated argv plus PID, PPID, PGID, SID and stat starttime so PID reuse is detectable.',
                before='With flock held, capture a complete baseline immediately before stage 01. Any live go/native-go.sh/test binary/compiler/linker from another process tree blocks launch.',
                during='A separate monitor polls every 250 ms from before wrapper start until final child wait. Record each scan and owned PID tree in proc-monitor.jsonl; monitor exact wrapper argv, Go 1.27.3 executable, compile/link children and package test binaries.',
                overlap='Any second wrapper, Go/test process outside the assigned supervisor tree, unowned Go process, or missing /proc identity is an overlap/guard failure. Record the scan; stop only this generation, preserve raw streams, and do not kill a foreign process.'),
            input_guards=dict(startup='Before stage 01, rehash and stat every frozen file, compare exact directory child-name sets, verify caller-pins-check (5/5), R37 inputs (28/28), four stopped files (4/4), S374 after-image (8/8), and assert every S374 identity has an empty intersection with every planned stage.',
                between_stages='Repeat full frozen-file/hash/stat and directory-membership checks while the same flock remains held, before each next command.',
                during='A guard watcher repeats full hash/stat and directory child-set comparisons every 1 second; record timestamps/results. Any mismatch, unreadable path or membership change stops this generation and preserves all evidence.',
                output='Append only under the dedicated run-01 directory with create-only names; runtime outputs are not source inputs. Do not rewrite the frozen plan, manifest, prior evidence, or prior run outputs.'),
            stop_preserve='On input drift, directory drift, overlapping process, wrapper mismatch, nonzero stage exit, timeout, or incomplete wait: stop this generation, keep raw stdout/stderr/JSONL and all partial receipts, mark remaining stages NOT_RUN, never retry in this generation and never overwrite artifacts.',
            run_gate='PENDING X134 re-preflight of this actual freeze and explicit control assignment of the S402 seat and unique slot; this preparation helper has no Go launch path.',
            freeze_gate='Two spaced full hash/stat plus exact directory-membership readbacks must be zero-drift before any later run; repeat runtime guards at startup, between stages, during each stage and after final wait.',
            fail_policy='Same-generation complete 22 plus existing regressions; no old PASS splicing; stop on real failure, record remainder NOT_RUN.',
            independent_result_gate='X134 must independently parse original JSONL: exact identities, one run and one terminal per item, expected skips only, S374 run/terminal intersections empty; then Root slice acceptance.',
            child_enumeration_basis='S395 EXPECTED names only, after current relevant source hashes and root sets match; selectors are frozen before launch and passed on argv, never reconstructed by post-hoc JSONL filtering.',
            x134_preflight_status='PREFLIGHT_FAIL; B remediation documented here; no execution authorization.')
plan['stages'][0]['startup_identity_anchor'] = 'Exact 22 package::test identities from frozen test-cases.json and current declarations; require set equality before launch.'
plan['stages'][0]['selection_rule'] = 'One anchored -run ^(name1|...|name22)$ selector is in the actual argv at process start across ./ui/editor/ and ./app/; selection is not post-hoc.'
plan['stages'][1]['startup_identity_anchor'] = 'Exact app regression roots and descendants from frozen prior EXPECTED list; T02 and color names are explicitly included.'
plan['stages'][1]['selection_rule'] = 'One anchored -run ^(name1|...|name55)$ selector is in argv at process start for ./app/; includes the two T02 cases and both theme/color cases.'
plan['stages'][2]['startup_identity_anchor'] = 'Exact 166 existing Editor roots and 525 full-depth identities from frozen EXPECTED list.'
plan['stages'][2]['selection_rule'] = 'One anchored -run ^(name1|...|name166)$ selector is in argv at process start for ./ui/editor/; only TestRenderAcceptance has the pre-existing allowed-SKIP policy.'
save('execution-plan-frozen.json', plan)
run_plan = [
    '# S401 frozen execution plan',
    '',
    f'Generation: {GENERATION}. This is a plan only; no Go command was invoked and no Go slot was acquired.',
    '',
    '## Start gates and ownership',
    '',
    '- X134 must re-review this actual frozen after-image and clear the prior preflight failure. Control must then assign the single S402 executor seat. X134 remains the independent reviewer.',
    '- The sole allowed Go entry is bash .localtools/native-go.sh. Do not invoke Go directly or through another wrapper.',
    '- The S402 supervisor acquires /tmp/levnote-native-go.slot.lock once with nonblocking flock -n before the first process baseline. Keep that same lock continuously through all stages, post-run scans, waits, and sealing. Lock failure means stop without queueing.',
    '- Before stage 01, the supervisor verifies all frozen hashes/stat data and exact directory membership, then scans /proc. During execution, a separate monitor repeats the /proc scan every 250 ms and the full input/directory guard every second.',
    '- On input or directory drift, process overlap, wrapper/argv mismatch, command failure, timeout, or incomplete wait: stop this generation, preserve partial output, mark later stages NOT_RUN, and do not retry or overwrite.',
    '- Stage selection is frozen before launch and appears in the actual -run argv. Never run a broader package and filter JSONL after the fact.',
    '',
    '## Ordered test commands',
    '',
]
for stage in stages:
    run_plan.extend([
        f"### {stage['name']} — {len(stage['roots'])} top-level identities; {len(stage['expected'])} expected full-depth identities",
        '',
        'Allowed SKIP: ' + (', '.join(stage['allowed_skips']) if stage['allowed_skips'] else 'none'),
        '',
        'Exact argv, to execute only under the single locked S402 supervisor:',
        '',
        '    ' + shlex.join(stage['planned_argv_only']),
        '',
        'The name selector is fully anchored with ^( and )$ and is present at process start. Frozen package::test roots:',
        '',
    ])
    run_plan.extend('- ' + item for item in stage['roots'])
    run_plan.extend(['', 'Expected full-depth identities are enumerated in execution-plan-frozen.json.', ''])
run_plan.extend([
    '## S374 forbidden identities',
    '',
    'Before each stage and during final raw-JSONL review, require zero run and terminal intersections with this frozen set:',
    '',
])
run_plan.extend('- ' + item for item in excluded)
run_plan.extend([
    '',
    '## Review after execution',
    '',
    'X134 independently reads original per-stage JSONL, stdout/stderr, exit receipts, process-monitor records, lock record, and before/between/during/after input guards. Verify exact stage identity set, one run and one terminal for every expected identity, only the predeclared TestRenderAcceptance SKIP, no missing/duplicate identities, and empty S374 intersections. Then submit the complete slice to Root for acceptance. No old PASS is carried forward.',
    '',
])
with (OUT / 'execution-plan.md').open('x', encoding='utf-8') as stream:
    stream.write(chr(10).join(run_plan))
    stream.write(chr(10))

# Re-enumerate current affected trees; predecessor paths alone are insufficient.
paths = set()
directories = []
for rel in ['native/' + name for name in ['app', 'cmd', 'core', 'formats', 'modules', 'ui', 'vendor', 'dependency-patches']]:
    base = ROOT / rel
    directories += [base] + [path for path in base.rglob('*') if path.is_dir()]
    paths.update(path for path in base.rglob('*') if path.is_file())
paths.update(path for path in (ROOT / 'native').glob('go.*') if path.is_file())
paths.update(ROOT / row['path'] for row in read('tasks/s395-evidence/frozen-inputs.json')['files'])
paths.update(ROOT / row['path'] for row in read('tasks/s399-evidence/pre-write-integrity.json')
             if 'a15-tabfix-design-20261127/' in row['path'])
for rel in ['tasks/s395-evidence', 'tasks/s399-evidence',
            '.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129',
            'tasks/s368-evidence', 'tasks/s374-evidence']:
    base = ROOT / rel
    directories += [base] + [path for path in base.rglob('*') if path.is_dir()]
    paths.update(path for path in base.rglob('*') if path.is_file())
paths.update(ROOT / rel for rel in [
    '.localtools/bodhi-continuation/a7-candidate/root-ruling-r37-20261129.md',
    '.localtools/bodhi-continuation/a7-candidate/root-ruling-r39-20261129.md',
    '.localtools/bodhi-continuation/a7-candidate/root-ruling-r41-20261129.md',
    'tasks/s395-result.md', 'tasks/s374-result.md', 'tasks/s399-result.md',
    'HANDOFF.md', 'native/AGENTS.md'])
paths.update(path for path in OUT.iterdir() if path.is_file())
frozen = [snapshot(path) for path in sorted(paths)]
directory_rows = [dict(path=str(path.relative_to(ROOT)), children=sorted(child.name for child in path.iterdir()))
                  for path in sorted(set(directories))]
save('frozen-inputs.json', dict(generation=GENERATION, time=now(), count=len(frozen), files=frozen,
                               directory_membership=directory_rows,
                               policy='CREATE_ONLY actual stopped bytes/stat and current membership; static preparation only. No run, held slot, or active runtime watcher claimed.'))
def readback(label):
    drift = [row['path'] for row in frozen if snapshot(ROOT / row['path']) != row]
    membership_drift = [row['path'] for row in directory_rows
                        if sorted(child.name for child in (ROOT / row['path']).iterdir()) != row['children']]
    return dict(generation=GENERATION, label=label, time=now(), files_checked=len(frozen),
                directories_checked=len(directory_rows), drift=drift,
                membership_drift=membership_drift, Go_invoked=False, Go_slot_held=False)

readback1 = readback('freeze-readback-01')
save('freeze-readback-01.json', readback1)
assert not readback1['drift'] and not readback1['membership_drift']
time.sleep(3)
readback2 = readback('freeze-readback-02')
save('freeze-readback-02.json', readback2)
assert not readback2['drift'] and not readback2['membership_drift']
save('execution-status.json', dict(generation=GENERATION, time=now(),
    basis='No Go/test launch; planning states only, no JSONL terminals',
    cases=[dict(identity=item, status='NOT_RUN', jsonl=None) for item in full],
    regressions=[dict(stage=stage['name'], roots=len(stage['roots']), planned_all_depth=len(stage['expected']),
                      executed=0, status='NOT_RUN') for stage in stages[1:]],
    s374_executed=0, Go_invoked=False, Go_slot_held=False, app_full_package='DEFERRED',
    A15_K12_TAB_001='OPEN', X134_re_preflight='PENDING', S402_run='NOT_RUN',
    X134_result_review='PENDING', Root_slice_acceptance='PENDING'))
categories = {}
for row in frozen:
    rel = row['path']
    if rel.startswith('native/'):
        key = '/'.join(rel.split('/')[:2])
    elif rel.startswith('tasks/s399-evidence/'):
        key = 'S399 fixed preparation artifacts'
    elif rel.startswith('.localtools/go1.27.3/'):
        key = 'Go toolchain files (hashed only; never invoked)'
    elif rel.startswith('.localtools/bodhi-continuation/'):
        key = 'rulings and sealed designs'
    elif rel.startswith('tasks/'):
        key = 'prior reports/evidence (read-only)'
    else:
        key = 'wrapper/env'
    categories[key] = categories.get(key, 0) + 1
save('preparation-complete.json', dict(generation=GENERATION, time=now(), source_pin=stop['stopped'],
    frozen_count=len(frozen), directory_count=len(directory_rows), composition=categories,
    inputs28_equal=True, four_stopped_equal=True, s374_eight_equal=True, s374_nine_excluded=True,
    roots=[len(stage['roots']) for stage in stages], expected_all_depth=[len(stage['expected']) for stage in stages],
    current_regression_source_files=len(membership), X134_actual_image_preflight='REVIEW_REQUIRED_AFTER_PRIOR_PREFLIGHT_FAIL',
    formal_run='NOT_RUN', execution_seat='S402 single seat; assignee pending control',
    X134_result_review='PENDING', Root_slice_acceptance='PENDING', Go_invoked=False, Go_slot_held=False,
    report='tasks/s401-result.md'))
print(json.dumps(dict(generation=GENERATION, source_pin=stop['stopped'], files=len(frozen), directories=len(directory_rows),
                      composition=categories, regression_sources=len(membership), static_equal=True, Go_invoked=False),
                 ensure_ascii=False, indent=2))
