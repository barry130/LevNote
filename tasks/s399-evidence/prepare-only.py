#!/usr/bin/env python3
"""S399 create-only static preparation. Never launches Go or acquires a slot.

Only writes new S399 evidence; project source and all prior evidence are read-only.
Expected child names are reused only after source hash/root-set equality, never
as results. A separate X134 release and control-assigned run are still required.
"""
import hashlib
import json
import re
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / 'tasks/s399-evidence'
GENERATION = 'S399-source-retained-freeze-01'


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

contracts = dict(generation=GENERATION, time=now(), writer='S399 星驰',
                 source_after_image=stop['stopped'], authority='R41 甲; R39/R37',
                 kind='STATIC_EXPECTED_CONTRACT_ONLY; no execution or X134 preflight claimed',
                 preserved_barrier='One Tab and one Shift+Tab, immediate original field focus/source/name/error/foreign-input checks remain byte-identical.',
                 source_retained=dict(
                     before_refusal='Save original SourceTarget, full source/selection-generation/history/ChangeStamp/disk and name state; install observational OnChange/analyzer counters.',
                     cleanup='Original source Editor Escape; assert Editor/app barriers clear first; separately check saved original SourceTarget is stale.',
                     after_frame='Old dialog/owner/field callbacks/request/patch/presentation retired; name AT node absent; exact reopen message.',
                     exact_message='重命名原目标已变化；请重新打开重命名',
                     invariant='Full source state including version and selection generation unchanged without normalization; ChangeStamp/disk/name state unchanged.',
                     source_rollback=0, rename_commits=0, analyzer_starts=0, old_key_or_action_replays=0,
                     followup='One bounded follow-up Frame repeats retirement and invariant checks; request/activation stable.',
                     navigation='No opener-focus requirement; later navigation requires separate explicit OPEN.'),
                 other_three={
                     'name-group': dict(setup='BeginGroup on d.buffer only', cleanup='d.buffer.CancelGroup()',
                                        source_effect='Name Buffer only; empty group has no source edits, owner replacement or source-composition generation change.'),
                     'find': dict(setup='FindQueryComposing = true', cleanup='FindQueryComposing = false',
                                  source_effect='Host flag only; no source text/selection/attachment/composition change.'),
                     'goto': dict(setup='GoToLineComposing = true', cleanup='GoToLineComposing = false',
                                  source_effect='Host flag only; no source text/selection/attachment/composition change.')},
                 other_three_expected='Saved source original target remains valid; same dialog and name field survive and are focused; no old key replay. These are pre-run contracts, not new PASS.',
                 other_three_code='All three setup/cleanup and shared post-cleanup focus code byte-identical to S395; no assertions added outside retained scope.',
                 references=['native/app/source_language_rename_tab_a15_test.go::TestA15TabfixForeignInputsBlockTraversal',
                             'native/core/text/buffer.go::CancelGroup', 'native/app/source_language.go::sourceLanguageInputError',
                             'native/app/source_language_rename.go::sourceRenameInputError/sourceRenameOriginalValid/checkSourceRenameFrame',
                             'native/ui/editor/language.go::CheckSourceTarget/sourceReadAdmission',
                             'native/ui/editor/editor.go::retainCompositionError/cancelInputAction',
                             'native/ui/editor/native_input.go::clearComposition'],
                 protected_design='S387 three documents unchanged; R41 settles only the previously pending source-retained cleanup contract.',
                 X134_actual_after_image_preflight='PENDING; historical design-only PASS is insufficient')
save('scenario-contract-preflight.json', contracts)
plan = dict(generation=GENERATION, time=now(), writer='S399 星驰', future_executor='CONTROL_TO_ASSIGN',
            independent_reviewer='X134 pre-named; actual-image preflight and result review PENDING',
            authority='R41 甲 + R39 Q4 + R37 Q2; S399 authorizes preparation only',
            source_write_stop=stop, stages=stages, excluded_identities=excluded, T02=t02,
            app_full_package='DEFERRED', A15_K12_TAB_001='OPEN', Go_invoked=False, Go_slot_held=False,
            future_slot='/tmp/levnote-native-go.slot.lock; control must assign the unique slot before any launch',
            run_gate='PENDING X134 actual-image/scope/five-scenario preflight plus explicit control run assignment; no automatic launch route in this helper',
            freeze_gate='Rehash/stat all actual frozen files, protect exact directory membership, then monitor inputs/processes and exclusive slot throughout a separately authorized run; drift/overlap stops and preserves evidence.',
            fail_policy='Same-generation complete 22 plus existing regressions; no old PASS splicing; stop on real failure, record remainder NOT_RUN.',
            independent_result_gate='X134 must independently parse original JSONL: exact identities, one run and one terminal per item, expected skips only, S374 run/terminal intersections empty; then Root slice acceptance.',
            child_enumeration_basis='S395 EXPECTED names only, after current relevant source hashes and root sets match; no old outcomes imported.')
save('execution-plan-frozen.json', plan)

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
for rel in ['tasks/s395-evidence', '.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129',
            'tasks/s368-evidence', 'tasks/s374-evidence']:
    base = ROOT / rel
    directories += [base] + [path for path in base.rglob('*') if path.is_dir()]
    paths.update(path for path in base.rglob('*') if path.is_file())
paths.update(ROOT / rel for rel in ['.localtools/bodhi-continuation/a7-candidate/root-ruling-r41-20261129.md',
                                  'tasks/s395-result.md', 'tasks/s374-result.md'])
paths.update(path for path in OUT.iterdir() if path.is_file())
frozen = [snapshot(path) for path in sorted(paths)]
directory_rows = [dict(path=str(path.relative_to(ROOT)), children=sorted(child.name for child in path.iterdir()))
                  for path in sorted(set(directories))]
save('frozen-inputs.json', dict(generation=GENERATION, time=now(), count=len(frozen), files=frozen,
                               directory_membership=directory_rows,
                               policy='CREATE_ONLY actual stopped bytes/stat and current membership; static preparation only. No run, held slot, or active runtime watcher claimed.'))
drift = [row['path'] for row in frozen if snapshot(ROOT / row['path']) != row]
membership_drift = [row['path'] for row in directory_rows
                    if sorted(child.name for child in (ROOT / row['path']).iterdir()) != row['children']]
save('freeze-readback.json', dict(generation=GENERATION, time=now(), files_checked=len(frozen),
                                 directories_checked=len(directory_rows), drift=drift,
                                 membership_drift=membership_drift, Go_invoked=False, Go_slot_held=False))
assert not drift and not membership_drift
save('execution-status.json', dict(generation=GENERATION, time=now(),
    basis='No Go/test launch; planning states only, no JSONL terminals',
    cases=[dict(identity=item, status='NOT_RUN', jsonl=None) for item in full],
    regressions=[dict(stage=stage['name'], roots=len(stage['roots']), planned_all_depth=len(stage['expected']),
                      executed=0, status='NOT_RUN') for stage in stages[1:]],
    s374_executed=0, Go_invoked=False, Go_slot_held=False, app_full_package='DEFERRED', A15_K12_TAB_001='OPEN'))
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
    current_regression_source_files=len(membership), X134_actual_image_preflight='PENDING', formal_run='NOT_RUN',
    X134_result_review='PENDING', Root_slice_acceptance='PENDING', Go_invoked=False, Go_slot_held=False,
    goals_report='NOT_WRITTEN: outside writable roots; no archival tool available; control archival required'))
print(json.dumps(dict(generation=GENERATION, source_pin=stop['stopped'], files=len(frozen), directories=len(directory_rows),
                      composition=categories, regression_sources=len(membership), static_equal=True, Go_invoked=False),
                 ensure_ascii=False, indent=2))
