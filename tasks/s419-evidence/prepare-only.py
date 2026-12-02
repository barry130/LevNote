#!/usr/bin/env python3
"""S419 create-only static freeze compilation. Never executes Go or opens its lock.

Writes only new S419 evidence/report; source, tests and prior evidence are read-only.
This is neither an execution supervisor nor a preflight approval.
"""
import copy
import hashlib
import json
import re
import stat
import time
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / 'tasks/s419-evidence'
GEN = 'S419-A15-Tab-Freeze-04'
BASE = 'tasks/s409-evidence/'
RENAME = 'native/app/source_language_rename.go'
IMAGE = 'native/modules/markdownview/image_reference.go'
IMAGE_TEST = 'native/modules/markdownview/image_reference_test.go'
EXPECTED = {
    RENAME: (31463, 'e3ad985e02ce8495f33d6ab0e4ab340d015990cc62bb42e80b1ff9dbee754323'),
    IMAGE: (6112, '9f44f9169865a3ee8ca949d166444d7ea27c09120ad53229407fef5b1d585a33'),
    IMAGE_TEST: (42132, '5ff2cdcde65af95c8efdfa0da01a7846ef1f8f446bc739cae4279aff239a0f8b'),
}
PROVENANCE = {
    RENAME: 'S417b approved product fix; X134h source after-image review PASS; not execution acceptance.',
    IMAGE: 'Added by S413 A9 batch 02; S418 terminal/reentry correction supplies current after-image; O05-O10 NOT_REGISTERED / NOT_RUN.',
    IMAGE_TEST: 'S413 A9 batch 02 expanded tests; S418 minimum-review corrections supply current after-image; no test executed.',
}


def now():
    return datetime.now(timezone.utc).isoformat()


def read(rel):
    return json.loads((ROOT / rel).read_text(encoding='utf-8'))


def save(name, value):
    with (OUT / name).open('x', encoding='utf-8') as stream:
        json.dump(value, stream, ensure_ascii=False, indent=2)
        stream.write('\n')


def write(path, value):
    with path.open('x', encoding='utf-8') as stream:
        stream.write(value)


def snapshot(rel):
    path = ROOT / rel
    before = path.lstat()
    assert stat.S_ISREG(before.st_mode) and not path.is_symlink(), str(path)
    data = path.read_bytes()
    after = path.lstat()
    fields = ('st_size', 'st_ino', 'st_mode', 'st_mtime_ns', 'st_ctime_ns')
    assert all(getattr(before, key) == getattr(after, key) for key in fields), str(path)
    return dict(path=rel, bytes=len(data), sha256=hashlib.sha256(data).hexdigest(),
                inode=after.st_ino, mode=after.st_mode,
                mtime_ns=after.st_mtime_ns, ctime_ns=after.st_ctime_ns)


def membership(rel):
    path = ROOT / rel
    assert path.is_dir() and not path.is_symlink(), rel
    return dict(path=rel, children=sorted(p.name for p in path.iterdir()))


def digest(value):
    return hashlib.sha256(json.dumps(value, ensure_ascii=False, sort_keys=True,
                                    separators=(',', ':')).encode()).hexdigest()


def names(rel):
    return re.findall(r'^func (Test\w+)\(', (ROOT / rel).read_text(encoding='utf-8'), re.M)


def ident(package, name):
    return 'levnote.local/native/' + package + '::' + name


assert sorted(p.name for p in OUT.iterdir()) == ['prepare-only.py'], 'create-only namespace already consumed'
assert not (ROOT / 'tasks/s419-result.md').exists()
old = read(BASE + 'frozen-inputs.json')
old_plan = read(BASE + 'execution-plan-frozen.json')
base_manifest_pin = snapshot(BASE + 'frozen-inputs.json')
base_plan_pin = snapshot(BASE + 'execution-plan-frozen.json')
assert base_manifest_pin['sha256'] == 'ba2df77f80822496b3e16bf7747e7b273268d772f1cd761e6c66e98c4f7ccf77'
assert base_plan_pin['sha256'] == 'd6066a6105eac2f61c74482e3c8e19c4fbfceba66dd126256ec1c1fc0e21045e'
assert old['generation'] == old_plan['generation'] == 'S409-A15-Tab-Freeze-03'
assert len(old['files']) == 1540 and len(old['directory_membership']) == 137
before_files = {row['path']: row for row in old['files']}
before_dirs = {row['path']: row for row in old['directory_membership']}

# Enumerate the actual trees recursively, not just predecessor file names.
# Explicit extra files outside those trees are inherited without dropping any.
tree_roots = ['native/' + name for name in
              ['app', 'cmd', 'core', 'formats', 'modules', 'ui', 'vendor', 'dependency-patches']]
tree_roots += ['tasks/s395-evidence', 'tasks/s399-evidence',
               '.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129',
               'tasks/s368-evidence', 'tasks/s374-evidence']


def enumerate_scope():
    files = set(before_files)
    dirs = set()
    for rel in tree_roots:
        base = ROOT / rel
        assert base.is_dir() and not base.is_symlink(), rel
        dirs.add(rel)
        for path in base.rglob('*'):
            assert not path.is_symlink(), str(path)
            name = str(path.relative_to(ROOT))
            if path.is_dir():
                dirs.add(name)
            elif path.is_file():
                files.add(name)
            else:
                raise AssertionError('unsupported filesystem item: ' + name)
    files.update(str(p.relative_to(ROOT)) for p in (ROOT / 'native').glob('go.*') if p.is_file())
    return sorted(files), sorted(dirs)


file_paths, dir_paths = enumerate_scope()
files = [snapshot(rel) for rel in file_paths]
dirs = [membership(rel) for rel in dir_paths]
after_files = {row['path']: row for row in files}
after_dirs = {row['path']: row for row in dirs}
added = sorted(set(after_files) - set(before_files))
removed = sorted(set(before_files) - set(after_files))
modified = sorted(p for p in before_files.keys() & after_files.keys() if before_files[p] != after_files[p])
dir_changes = [dict(path=p, before=before_dirs.get(p), after=after_dirs.get(p),
                    added_members=sorted(set(after_dirs.get(p, {}).get('children', [])) - set(before_dirs.get(p, {}).get('children', []))),
                    removed_members=sorted(set(before_dirs.get(p, {}).get('children', [])) - set(after_dirs.get(p, {}).get('children', []))))
               for p in sorted(before_dirs.keys() | after_dirs.keys()) if before_dirs.get(p) != after_dirs.get(p)]
assert added == [IMAGE] and not removed
assert modified == sorted([RENAME, IMAGE_TEST]), modified
assert len(files) == 1541 and len(dirs) == 137
assert len(dir_changes) == 1 and dir_changes[0]['path'] == 'native/modules/markdownview'
assert dir_changes[0]['added_members'] == ['image_reference.go'] and not dir_changes[0]['removed_members']
for rel, (size, sha) in EXPECTED.items():
    assert (after_files[rel]['bytes'], after_files[rel]['sha256']) == (size, sha), rel
file_changes = [dict(path=p, kind='ADDED' if p in added else 'MODIFIED',
                     changed_fields=list(after_files[p]) if p in added else [k for k in after_files[p] if before_files[p][k] != after_files[p][k]],
                     before=before_files.get(p), after=after_files[p], provenance=PROVENANCE[p])
                for p in sorted(added + modified)]
unchanged = sorted(set(before_files) - set(modified))
assert all(before_files[p] == after_files[p] for p in unchanged)

# These source documents and the closed Freeze-03 run are consumed read-only,
# never imported as this generation's results. Keep every raw old stream pinned.
goal = Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks')
review_sources = [goal / n for n in ['s413-result.md', 's417b-result-full.md',
                  's418-result.md', 'x134h-result.md', 'x134e-result.md', 'x134f-result.md']]
review_sources += [ROOT / 'tasks/s409-evidence/run-01/x141-review.read-only-copy.md']
consumed_paths = {'AGENTS.md', 'native/AGENTS.md', 'HANDOFF.md',
                  'tasks/s409-result.md', 'tasks/s412-result.md', 'tasks/s417-result.md',
                  'tasks/s413-result.md', 'tasks/s401-evidence/regression-current-source-check.json'}
consumed_dirs = {'tasks/s409-evidence', 'tasks/s409-evidence/run-01',
                 '.localtools/bodhi-continuation/a15-tab-productfix-design-r49-20261129'}
for rel in list(consumed_dirs):
    for p in (ROOT / rel).rglob('*'):
        assert not p.is_symlink()
        if p.is_file():
            consumed_paths.add(str(p.relative_to(ROOT)))
        elif p.is_dir():
            consumed_dirs.add(str(p.relative_to(ROOT)))
consumed_paths.update(str(p) if not p.is_relative_to(ROOT) else str(p.relative_to(ROOT)) for p in review_sources)
consumed = [snapshot(p) for p in sorted(consumed_paths)]
consumed_members = [membership(p) for p in sorted(consumed_dirs)]
historic = read(BASE + 'run-01/01-full-twenty-two.results.json')
assert sum(c['status'] == 'PASS' for c in historic['cases']) == 13
assert sum(c['status'] == 'FAIL' for c in historic['cases']) == 1
assert sum(c['status'] == 'NOT_RUN' for c in historic['cases']) == 8
assert snapshot('.localtools/bodhi-continuation/a15-tab-productfix-design-r49-20261129/DESIGN.md')['sha256'] == '05a43cdd4a1a56ecc568dc883612a441ff27c75358125345c1b6e7e84c26391a'

# The two pin groups containing rename.go change only that approved expectation.
pin_delta = []
pin_groups = {}
for name in ['caller-pins-check.json', 'inputs-28-check.json', 'four-stopped-check.json', 's374-after-check.json']:
    original = read(BASE + name)
    rows = original['files'] if isinstance(original, dict) else original
    new_rows = []
    for row in rows:
        rel = row['path']
        got = snapshot(rel)
        sha = row.get('expected_sha256', row.get('expected'))
        size = row.get('expected_bytes', row['bytes'])
        changed = rel == RENAME
        expected_sha, expected_size = (EXPECTED[RENAME][1], EXPECTED[RENAME][0]) if changed else (sha, size)
        if changed:
            pin_delta.append(dict(group=name, path=rel, before_bytes=size, before_sha256=sha,
                                  after_bytes=expected_size, after_sha256=expected_sha,
                                  basis=PROVENANCE[rel]))
        assert got['bytes'] == expected_size and got['sha256'] == expected_sha, (name, rel)
        if not changed:
            assert all(got[k] == row[k] for k in got), (name, rel, 'unrelated stat refresh forbidden')
        new = copy.deepcopy(row)
        new.update(got)
        if 'expected_sha256' in row:
            new.update(expected_bytes=expected_size, expected_sha256=expected_sha)
        else:
            new['expected'] = expected_sha
        new['match'] = True
        new_rows.append(new)
    pin_groups[name] = dict(generation=GEN, files=new_rows, all_match=True) if isinstance(original, dict) else new_rows
assert [len(v['files'] if isinstance(v, dict) else v) for v in pin_groups.values()] == [5, 28, 4, 8]
assert len(pin_delta) == 2

# Exact root sets and relevant regression source bytes are checked without Go.
declared = [ident(pkg, n) for pkg, rel in [('ui/editor', 'native/ui/editor/tab_navigation_a15_test.go'),
            ('app', 'native/app/source_language_rename_tab_a15_test.go')] for n in names(rel)]
assert len(declared) == 22 and set(declared) == set(old_plan['stages'][0]['roots'])
assert all('t.Run(' not in (ROOT / rel).read_text() for rel in
           ['native/ui/editor/tab_navigation_a15_test.go', 'native/app/source_language_rename_tab_a15_test.go'])
related_files = ['source_language_rename_test.go', 'source_language_rename_controls_test.go',
                 'source_language_rename_lifecycle_test.go', 'source_language_lifecycle_test.go',
                 'command_palette_test.go', 'workbench_theme_test.go']
related = [ident('app', n) for rel in related_files for n in names('native/app/' + rel)]
related += [ident('app', 'TestSyntaxPalettesMeetContrastAndFollowTheme')]
editor = [ident('ui/editor', n) for p in sorted((ROOT / 'native/ui/editor').glob('*_test.go'))
          for n in names(str(p.relative_to(ROOT))) if not n.startswith('TestA15Tabfix')]
assert len(related) == 55 and set(related) == set(old_plan['stages'][1]['roots'])
assert len(editor) == 166 and set(editor) == set(old_plan['stages'][2]['roots'])
regression_rows = read('tasks/s401-evidence/regression-current-source-check.json')
assert all(snapshot(row['path'])['sha256'] == row['sha256'] for row in regression_rows)
excluded = old_plan['excluded_identities']
assert len(excluded) == len(set(excluded)) == 9
for stage in old_plan['stages']:
    assert len(stage['roots']) == len(set(stage['roots']))
    assert len(stage['expected']) == len(set(stage['expected']))
    assert not set(excluded).intersection(stage['roots'] + stage['expected'])
    assert stage['planned_argv_only'][:2] == ['bash', '.localtools/native-go.sh']
    assert stage['planned_argv_only'][-2:] == ['-run', stage['run_regex']]
    assert stage['run_regex'].startswith('^(') and stage['run_regex'].endswith(')$')
assert [len(s['roots']) for s in old_plan['stages']] == [22, 55, 166]
assert [len(s['expected']) for s in old_plan['stages']] == [22, 168, 525]
assert [s['allowed_skips'] for s in old_plan['stages']] == [[], [], [ident('ui/editor', 'TestRenderAcceptance')]]

(OUT / 'run-01').mkdir()
(OUT / 'source-reviews').mkdir()
review_copies = []
for source in review_sources:
    destination = OUT / 'source-reviews' / source.name
    with destination.open('xb') as stream:
        stream.write(source.read_bytes())
    review_copies.append(dict(original=str(source), copy=snapshot(str(destination.relative_to(ROOT)))))
for source, dest in [('frozen-inputs.json', 's409-source-frozen-inputs.json'),
                     ('execution-plan-frozen.json', 's409-source-execution-plan-frozen.json')]:
    with (OUT / dest).open('xb') as stream:
        stream.write((ROOT / (BASE + source)).read_bytes())

frozen = dict(generation=GEN, time=now(), count=len(files), files=files,
              directory_membership=dirs, source_generation=old['generation'],
              source_manifest_sha256=base_manifest_pin['sha256'],
              policy='CREATE_ONLY actual-tree static freeze; no Go, no slot, no runtime watchers.',
              scope=dict(recursive_roots=tree_roots, native_go_files='native/go.*',
                         inherited_explicit_files='All predecessor explicit file paths retained; every current recursive member re-enumerated.',
                         excluded='Unrelated repository trees, mutable output/cache/lock and new S419 evidence are outside the inherited source-freeze scope. Consumed originals and new artifacts are separately pinned.'),
              inheritance='2 modified file rows, 1 added file, 0 removed; 1 changed directory membership; remaining 1,538 file rows and 136 directory rows exactly equal Freeze-03.')
save('frozen-inputs.json', frozen)
frozen_pin = snapshot('tasks/s419-evidence/frozen-inputs.json')
save('generation-delta.json', dict(generation=GEN, source_generation=old['generation'],
     source_manifest_pin=base_manifest_pin, source_plan_pin=base_plan_pin,
     file_changes=file_changes, directory_changes=dir_changes, pin_expectation_changes=pin_delta,
     modified_file_count=2, added_file_count=1, removed_file_count=0,
     unchanged_file_rows=1538, unchanged_file_rows_exact=True,
     changed_directory_count=1, unchanged_directory_rows=136,
     added_directories=[], removed_directories=[], frozen_bytes=sum(r['bytes'] for r in files),
     unreported_or_unrelated_pin_refreshes=0,
     other_manifest_metadata_changes=['generation/time/provenance/policy/scope describe S419; file/directory changes are exhaustively enumerated above.']))
for name, value in pin_groups.items():
    save(name, value)
save('s374-excluded-identities.json', excluded)
save('consumed-inputs.json', dict(generation=GEN, time=now(), files=consumed,
     directory_membership=consumed_members, source_review_copies=review_copies,
     scope='Separate from the 1,541-file/137-directory source freeze; full originals hash/stat and directory guards must also match at startup and during execution.',
     freeze03_history=dict(run_root='tasks/s409-evidence/run-01/', pass_count=13, fail_count=1,
                           not_run_count=8, imported_passes=0, status='STOPPED_ORIGINALS_ONLY'),
     batch02_status='S418 stopped after-images; O05-O10 NOT_REGISTERED / NOT_RUN; no A9 runtime or acceptance imported.'))
scenario = ROOT / (BASE + 'scenario-contract-s399-as-registered.json')
assert hashlib.sha256(scenario.read_bytes()).hexdigest() == old_plan['scenario_contract_sha256']
with (OUT / 'scenario-contract-s399-as-registered.json').open('xb') as stream:
    stream.write(scenario.read_bytes())


def full_readback(label, previous=None):
    started, tick = now(), time.monotonic_ns()
    drift, unreadable, member_drift, dir_unreadable = [], [], [], []
    for group, expected_rows in [('frozen', files), ('consumed', consumed)]:
        for row in expected_rows:
            try:
                got = snapshot(row['path'])
                if got != row:
                    drift.append(dict(group=group, expected=row, actual=got))
            except Exception as exc:
                unreadable.append(dict(group=group, path=row['path'], error=repr(exc)))
    for group, expected_rows in [('frozen', dirs), ('consumed', consumed_members)]:
        for row in expected_rows:
            try:
                got = membership(row['path'])
                if got != row:
                    member_drift.append(dict(group=group, expected=row, actual=got))
            except Exception as exc:
                dir_unreadable.append(dict(group=group, path=row['path'], error=repr(exc)))
    got_files, got_dirs = enumerate_scope()
    path_sets_equal = got_files == file_paths and got_dirs == dir_paths
    done = time.monotonic_ns()
    result = dict(generation=GEN, label=label, started_utc=started, completed_utc=now(),
                  started_monotonic_ns=tick, completed_monotonic_ns=done,
                  duration_seconds=(done-tick)/1e9,
                  gap_from_previous_completion_seconds=None if previous is None else (tick-previous)/1e9,
                  files_checked=len(files), directories_checked=len(dirs),
                  consumed_files_checked=len(consumed), consumed_directories_checked=len(consumed_members),
                  current_recursive_path_sets_equal=path_sets_equal,
                  drift=drift, unreadable=unreadable, membership_drift=member_drift,
                  directory_unreadable=dir_unreadable,
                  zero_drift=not (drift or unreadable or member_drift or dir_unreadable) and path_sets_equal,
                  Go_invoked=False, Go_slot_held=False,
                  scope='Static full hash/stat/member readback only; no runtime continuity or held-lock claim.')
    save(label + '.json', result)
    assert result['zero_drift'], label
    return result


first = full_readback('freeze-readback-01')
time.sleep(5)
second = full_readback('freeze-readback-02', first['completed_monotonic_ns'])
assert second['gap_from_previous_completion_seconds'] >= 5

# Preserve all stages byte-for-byte as JSON values; update only generation,
# provenance, current pin references/counts, review state and control-bound seat.
plan = copy.deepcopy(old_plan)
plan.update(generation=GEN, time=now(), writer='S419 星驰',
            source_generation=old['generation'], source_manifest_sha256=base_manifest_pin['sha256'],
            source_plan_sha256=base_plan_pin['sha256'], frozen_manifest_pin=frozen_pin,
            future_executor='S420-ONLY; actual assignee to be bound by Control before launch; no S412 or other historical executor resumes.',
            independent_reviewer='X134: S417b source review PASS is consumed history; this Freeze-04 preflight and future original-result review remain PENDING.',
            authority='S419 current caller brief: new actual-tree generation after S417b/X134h and stopped S418; preserve Freeze-03 contracts.',
            dedicated_output='tasks/s419-evidence/run-01/',
            scenario_contract_source='tasks/s419-evidence/scenario-contract-s399-as-registered.json; exact inherited bytes.',
            consumed_inputs='tasks/s419-evidence/consumed-inputs.json; originals only; no prior result imports.',
            x134_preflight_status='PENDING_THIS_GENERATION; do not reuse X134e Freeze-03 preflight or X134h source review as Freeze-04 approval.',
            x141_batch01_review_status='PASS_AS_CONSUMED_HISTORY; original x141 review and X134e acknowledgement pinned; no new A9 acceptance claimed.',
            x141_batch02_review_status='NOT_CLAIMED; S418 stopped source after-images only; O05-O10 remain NOT_REGISTERED / NOT_RUN.',
            product_source_review=dict(reviewer='X134', status='PASS', source='source-reviews/x134h-result.md', applies_to='S417b source after-image only'),
            run_gate='X134 actual Freeze-04 preflight PASS; Control-issued single S420 seat binding; all startup current-generation pins, own-fd lock/contender, exact argv/selectors and full guards PASS. S419 does not execute. Prior approvals do not replace this gate.',
            invalidation='Any further frozen source/hash/stat/member drift or required correction invalidates this generation. Stop, preserve originals, compile a new generation in a new directory with two spaced full readbacks; never refresh pins in place.',
            freeze_gate='Two spaced full static readbacks; future held-lock startup and back-to-back runtime guards cover all 1,541 files/137 member sets, consumed originals, current manifest/plan/artifact pins, and stage boundaries/final waits. Static preparation is not runtime evidence.',
            fail_policy='Start all three stages from the beginning in order; no previous-generation PASS splicing, including Freeze-03 13 PASS. Stop on first real failure; preserve partial outcomes; remainder NOT_RUN; no same-generation retry.')
plan.pop('s409_static_full_rechecks', None)
plan['s419_static_full_rechecks'] = ['tasks/s419-evidence/freeze-readback-01.json', 'tasks/s419-evidence/freeze-readback-02.json']
plan['executor_seat'] = dict(seat='S420-ONLY', assignee='PENDING_CONTROL_ASSIGNMENT',
    assignment='Control must name the sole actual executor for S420. Startup receipt binds its assignment text/hash, executor identity, supervisor PID/starttime/namespace, generation, frozen manifest SHA-256, frozen plan SHA-256 and run root. Any mismatch or second executor STOPs.',
    separation='S419 only compiles; X134 independently preflights and reviews raw results; S420 alone may run after Control binding and X134 approval. Historical seats are not resumed.')
plan['slot_protocol']['scope'] = 'S419 never opens or holds the Go lock. Only the Control-bound S420 supervisor after this generation preflight may execute. Mutual exclusion proof is limited to project runs honoring the same flock.'
plan['input_guards']['startup'] = 'Prove supervisor own-fd flock, fd/path device+inode and independent same-namespace contender EAGAIN/EWOULDBLOCK with full wait. Then verify 1,541 frozen file hash/stat rows, 137 directory memberships, all consumed originals and their member sets, new S419 manifest/plan/artifact pins. Use S419 caller 5/5 unchanged, R37 28/28 and stopped 4/4 with ONLY approved S417b rename.go replacement, S374 8/8 unchanged, exact stage identities and zero excluded intersections. Bind Control S420 assignment; historical pin expectations stay historical.'
plan['input_guards']['output'] = 'Create-only run output under tasks/s419-evidence/run-01/ after binding. Directory is empty at compilation. Never overwrite any older generation or preparation artifact; no same-generation retry.'
for obj, key in [(plan['input_guards'], 'during'), (plan['monitoring_cadence'], 'detection'),
                 (plan['proof_equivalence'], 'guard_cadence_equivalence')]:
    obj[key] = obj[key].replace('1,540', '1,541')
plan['input_guards']['additional_inputs'] = 'Full guard rounds also verify consumed-inputs.json originals, exact consumed directory memberships and all sealed S419 artifact pins; report their coverage separately from frozen source counts.'
assert plan['stages'] == old_plan['stages']
assert plan['excluded_identities'] == old_plan['excluded_identities']
assert plan['T02'] == old_plan['T02']
for key in ['acquisition', 'hold', 'independent_contender']:
    assert plan['slot_protocol'][key] == old_plan['slot_protocol'][key]
assert plan['proc_scan'] == old_plan['proc_scan']
save('execution-plan-frozen.json', plan)
plan_pin = snapshot('tasks/s419-evidence/execution-plan-frozen.json')

old_tail = (ROOT / (BASE + 'execution-plan.md')).read_text().split('## Ordered test commands\n', 1)[1]
tail = old_tail.replace('single locked S402 supervisor', 'single locked S420 supervisor')
assert tail.replace('single locked S420 supervisor', 'single locked S402 supervisor') == old_tail
cadence = plan['monitoring_cadence']
prefix = f'''# S419 第四冻结代执行计划

Generation: `{GEN}`。本材料仅编制，全部身份 NOT_RUN；没有运行 Go、打开 Go 锁或启动运行期监视器。当前实际树冻结 1,541 文件 / 137 目录成员集合，合计 {sum(r['bytes'] for r in files):,} B；全部差异见 `generation-delta.json` 和 `generation-delta.md`。源清单是 Freeze-03 `ba2df77f80822496b3e16bf7747e7b273268d772f1cd761e6c66e98c4f7ccf77`。除两项修改、一项新增和一个目录成员变化，其他 1,538 文件完整行与 136 目录行精确相同。

## 前置核定与唯一席位绑定

S417b / X134h 源码后像复审 PASS 只证明源码审查完成。本代 X134 前置核定 PENDING，不能复用 Freeze-03 的 X134e；未来原始结果独审、Root 片级接受也均 PENDING。A9 批次① X141 既有 PASS 作为只读原件消费；批次②仅冻结 S418 停写后像，不宣称其复审或实跑通过，O05–O10 保持 NOT_REGISTERED / NOT_RUN。

本代唯一执行席位编号 `S420-ONLY`；实际受派执行者仍由控制方指派。启动收据必须绑定控制方任命原文及 pin、执行者身份、supervisor PID/starttime/namespace、本代编号、冻结清单与计划 SHA-256、专用 run 根。未指派、未绑定、错代或第二执行者均停止。S419 不执行，S412 及更早席位不自动恢复。

唯一 Go 入口 `bash .localtools/native-go.sh`；只允许下方三阶段顺序启动，从完整 22 身份重头开始。阶段对象、完整 argv、参数顺序、包、锚定选择器、根/全深度身份、父级预算与唯一允许 SKIP 均与 Freeze-03 深相等。不得宽跑再事后过滤。Markdown 命令尾部仅把既有 S402 席位字样替为 S420，实际命令及身份无变化。

## 持锁自证、连续守卫与辅助记录

supervisor 自己打开 `/tmp/levnote-native-go.slot.lock`，确认普通文件，在自身 fd 上非阻塞 `flock(LOCK_EX|LOCK_NB)` 成功；失败立即 STOP，不等待排队。同一 fd 与锁覆盖启动、所有阶段、监视、子孙完整 wait、末次守卫与封存，不得中途释放重抢。周期核对 `fstat(fd)` / `stat(path)` 的设备/inode，缺失、替换或不一致即 STOP。

启动及周期由同命名空间短命子进程独立打开同路径试抢，不继承或复用 supervisor 锁 fd；必须核对同设备/inode、返回 EAGAIN/EWOULDBLOCK、未获锁并完整 wait，保存收据。`/proc/locks` PID 匹配禁用。所有遵守同一共享 flock 的项目 Go 运行受持续独占锁约束，作为无重叠主证。

{cadence['full_guard']}

逐轮登记 `{', '.join(cadence['required_round_fields'])}`。{cadence['interval_definition']} {cadence['detection']} {cadence['equivalence']}

{cadence['proc_cadence']} /proc 仅记录本命名空间可见且可读身份，保留可读的 argv/comm/exe/stat/status/cwd/PID/PPID/PGID/SID/starttime；不可读项与原因记 not_visible，不据残缺扫描宣称全系统无 Go。记录实际最小/最大间隔及超目标轮数；可见外部 wrapper/Go/test/compiler 触发 STOP，不杀外部进程。历史节奏数值只在机器计划的 observed_basis 登记，不冒充本代观测。

启动、每阶段前、阶段间、最终子孙 wait 后、监视器 join 后均作完整全量守卫，锁全程不放。检查 1,541 文件大小/SHA-256/inode/mode/mtime_ns/ctime_ns 及 137 精确目录成员；另核对 consumed-inputs 原件与成员集、本代封存清单/计划/全部 artifact pin。caller 5 项期待全部不变；R37 28 与四停写组仅 rename.go 期待换为获批 S417b 后像；S374 八后像不变。所有期待更新逐项在差异表登记，不使用历史旧期待误判，也不原地修改历史 pin。

输入或目录漂移、不可读冻结项、锁自证/试抢失败、inode 替换、可见外部相关运行、wrapper/argv 不符、非零退出/包构建失败、超时、监视器异常/死亡或 wait/join 不完整均立即停止本代。保全原始 stdout/stderr/JSONL、真实退出/信号、部分收据和等待记录；后续 NOT_RUN，同代不重试、不补跑拼接、不覆盖。顺序轮询不构成原子快照，不承诺发现无痕恢复的瞬时变化。

## 证据域与结果口径

证据仅 `tasks/s419-evidence/`，执行输出仅 `tasks/s419-evidence/run-01/`，编制完成时为空。`consumed-inputs.json` 独立列出旧代原件及源码审查来源，不计入源冻结 1,541/137。Freeze-03 的 13 PASS / 1 FAIL / 8 NOT_RUN 和其他任何旧代结果不并入本代；全部 715 个阶段身份逐项 NOT_RUN、run/terminal=0、JSONL=null。唯一允许的既有 TestRenderAcceptance SKIP 是政策，不是本代结果。app 全包 DEFERRED；A15-K12-TAB-001 OPEN；S374 九项禁跑在启动选择器与原始结果 run/terminal 均须零交集。

X134 核定本代实际后像与席位绑定后，由控制方绑定的 S420 从头实跑三阶段；之后 X134 独立解析原始 JSONL、双流、退出/wait、锁及独立试抢、/proc 辅助记录、全量守卫与间隔，再交 Root 片级接受。本静态编制不能替代任何运行证明。任何后续冻结变化必须换新代、新目录、重算 pin 和两次间隔回读。

'''
write(OUT / 'execution-plan.md', prefix + '## Ordered test commands\n' + tail)
md_pin = snapshot('tasks/s419-evidence/execution-plan.md')
save('delivery-pins.json', dict(generation=GEN, frozen_manifest=frozen_pin,
     machine_plan=plan_pin, readable_plan=md_pin,
     policy='Executor binds these exact pins plus Control S420 assignment; artifact-manifest.json seals remaining preparation files.'))
save('source-contract-check.json', dict(generation=GEN, time=now(),
     stages_deep_equal_to_freeze03=True, stage_contract_sha256=digest(plan['stages']),
     actual_source_root_sets_match=True, regression_source_files_checked=len(regression_rows),
     regression_source_hashes_unchanged=True, stage_root_counts=[22, 55, 166],
     stage_full_depth_counts=[22, 168, 525], allowed_skips=[s['allowed_skips'] for s in plan['stages']],
     S374_excluded_count=9, S374_intersections_empty=True,
     owner_fd_and_independent_contender_protocol_unchanged=True, proc_protocol_unchanged=True,
     command_markdown_only_change='S402 seat label -> S420 (3 occurrences); actual commands and identity lists unchanged.',
     source_contract_sha256=plan['scenario_contract_sha256'],
     descendant_basis='Inherited EXPECTED identities, never old results; all participating test source bytes and root sets match.'))
save('startup-and-pin-guards.json', dict(generation=GEN, caller_pins_unchanged=5,
     R37=dict(checked=28, approved_replacement_only=RENAME),
     stopped=dict(checked=4, approved_replacement_only=RENAME), S374_after_unchanged=8,
     all_match=True, pin_changes=pin_delta, unreported_pin_updates=0,
     two_static_full_readbacks_zero_drift=True, Go_invoked=False, Go_slot_held=False))
save('execution-status.json', dict(generation=GEN, time=now(),
     basis='Preparation only; no Go/slot/runtime monitor/test terminal; all prior-generation results excluded, including Freeze-03 13 PASS.',
     cases=[dict(identity=i, status='NOT_RUN', run_count=0, terminal_count=0, jsonl=None) for i in plan['stages'][0]['expected']],
     stages=[dict(stage=s['name'], roots=len(s['roots']), planned_all_depth=len(s['expected']),
                  status='NOT_RUN', executed=0, pass_count=0, fail_count=0, skip_count=0,
                  identities=[dict(identity=i, status='NOT_RUN', run_count=0, terminal_count=0, jsonl=None) for i in s['expected']]) for s in plan['stages']],
     old_passes_imported=0, freeze03_passes_imported=0, s374_executed=0,
     app_full_package='DEFERRED', A15_K12_TAB_001='OPEN', X134_re_preflight='PENDING',
     formal_run='NOT_RUN', X134_result_review='PENDING', Root_slice_acceptance='PENDING',
     future_execution_seat='S420-ONLY / PENDING_CONTROL_ASSIGNMENT',
     A9_batch02_O05_O10='NOT_REGISTERED / NOT_RUN', Go_invoked=False, Go_slot_held=False))

table = '| 文件 | 类型 | Freeze-03 bytes / SHA-256 | Freeze-04 bytes / SHA-256 | 来源 |\n|---|---|---|---|---|\n'
for change in file_changes:
    before = change['before']
    table += f"| `{change['path']}` | {change['kind']} | "
    table += '不存在（未列入 Freeze-03）' if before is None else f"{before['bytes']:,} / `{before['sha256']}`"
    table += f" | {change['after']['bytes']:,} / `{change['after']['sha256']}` | {change['provenance']} |\n"
stats = '| 文件 | 字段 | Freeze-03 | Freeze-04 |\n|---|---|---:|---:|\n'
for change in file_changes:
    for field in ['inode', 'mode', 'mtime_ns', 'ctime_ns']:
        stats += f"| `{change['path']}` | {field} | {change['before'][field] if change['before'] else '不存在'} | {change['after'][field]} |\n"
delta_md = f'''# Freeze-03 → Freeze-04 全部差异

基线清单 530,079 B / `{base_manifest_pin['sha256']}`。新代 1,541 文件 / 137 目录 / {sum(r['bytes'] for r in files):,} B。

{table}
两个既有文件仅 bytes/SHA-256/mtime_ns/ctime_ns 改变，inode/mode 均未变；新增文件完整 stat 如下。其余 1,538 文件完整行（含 stat）与旧清单精确相同，无其他内容或元数据刷新。

{stats}
目录唯一变化：`native/modules/markdownview` 新增成员 `image_reference.go`，无移除。其余 136 目录精确成员集合不变，无目录新增/移除。当前递归成员独立重新枚举，未只按旧文件名回读。

期待 pin 派生更新恰好两处：`inputs-28-check.json` 与 `four-stopped-check.json` 中 rename.go 从 28,651 B / `1a33dc68b5cd6d27a8e77d8871349c4eb8370cbcdf3d2c447c3b06fba814974b` 换为 31,463 B / `{EXPECTED[RENAME][1]}`；来源都是 S417b / X134h。其余 R37 27 项、四停写 3 项、全部 5 caller 与 8 S374 期待及 stat 不变。历史 pin 原件不改。

新代计划改变的登记项：代号/时间/来源、当前清单 pin 与文件数、证据及 run 路径、S420 控制方席位绑定、X134 本代前置核定 PENDING、已完成源码复审与 A9 批次①复审的消费来源、批次②未验收声明及旧成绩不继承声明。三阶段对象、T02、九禁跑、argv、selector、预算、预期根/全深度与 SKIP 深相等；自身 fd 锁、试抢与 /proc 协议不变；全量守卫仅把覆盖计数改为 1,541，背靠背与实际间隔口径不变。Markdown 仅三处旧 S402 席位说明替为 S420；命令无变化。新 source-reviews、consumed-inputs 与 artifact 清单均为显式新增编制材料，未并入源冻结数，也不冒充历史 pin 不变。

机器可读逐字段前后像、全部成员变化和 pin 更新见 `generation-delta.json`；完整当前树路径/后像见 `frozen-inputs.json`；新原件 pin 与审查来源见 `consumed-inputs.json`。
'''
write(OUT / 'generation-delta.md', delta_md)
save('preparation-checks.json', dict(generation=GEN, time=now(), source_generation=old['generation'],
     files=1541, directories=137, frozen_bytes=sum(r['bytes'] for r in files),
     file_changes=3, directory_membership_changes=1, unrelated_pin_refreshes=0,
     two_spaced_full_readbacks_zero_drift=True,
     actual_readback_gap_seconds=second['gap_from_previous_completion_seconds'],
     stage_contract_deep_equal=True, all_715_stage_identities_NOT_RUN=True,
     old_passes_imported=0, freeze03_13_passes_imported=0,
     monitoring_mode='BACK_TO_BACK_SEQUENTIAL', proc_target_seconds=0.25,
     execution_seat='S420-ONLY / actual assignee pending Control binding',
     X134_preflight='PENDING', formal_run='NOT_RUN', X134_result_review='PENDING',
     Root_slice_acceptance='PENDING', Go_invoked=False, Go_slot_held=False,
     runtime_directory_empty=not list((OUT / 'run-01').iterdir()),
     report_fallback='tasks/s419-result.md; goals task directory outside permitted writable roots.'))
report = f'''# S419（星驰）交付：S419-A15-Tab-Freeze-04

已在当前实际树编制 Freeze-04：**1,541 文件 / 137 目录成员集合 / {sum(r['bytes'] for r in files):,} B**。本代只编制材料；未运行 Go、test、vet、build、gofmt、worker，未打开或持有 Go 槽，未启动运行期监视器。全部 715 个阶段身份（其中 A15 22 个）均 NOT_RUN，不导入任何旧成绩，尤其 Freeze-03 的 13 PASS。

## 交付 pin

| 材料 | bytes | SHA-256 |
|---|---:|---|
| [新冻结清单](s419-evidence/frozen-inputs.json) | {frozen_pin['bytes']:,} | `{frozen_pin['sha256']}` |
| [机器可读执行计划](s419-evidence/execution-plan-frozen.json) | {plan_pin['bytes']:,} | `{plan_pin['sha256']}` |
| [完整可读执行计划](s419-evidence/execution-plan.md) | {md_pin['bytes']:,} | `{md_pin['sha256']}` |

基线为 Freeze-03 清单 530,079 B / `{base_manifest_pin['sha256']}`；基线计划 140,196 B / `{base_plan_pin['sha256']}`。历史原件保持不变，新代保留字节一致副本和原件 pin。[delivery-pins.json](s419-evidence/delivery-pins.json) 供 X134 和执行席位绑定。

## 相对 Freeze-03 全部实际树差异

{table}
因此不是旧清单三行简单替换：image_reference.go 是新增文件；`native/modules/markdownview` 成员集合相应新增该成员。两项修改 + 一项新增、零删除；其余 1,538 文件完整行和 136 目录行与 Freeze-03 精确相同。现有两个变化文件 inode/mode 不变，仅 bytes/hash/mtime_ns/ctime_ns 变化。详细完整 stat、目录成员与派生 pin 全表见 [差异全表](s419-evidence/generation-delta.md) 和 [机器差异](s419-evidence/generation-delta.json)。所有同范围递归树重新枚举，未只回读旧路径。

R37 28 输入与四停写组各有一项 rename.go 期待随获批 S417b 后像更新，已逐项报告；其余 27/3 项以及 caller 5 项、S374 八后像的期待和 stat 均不刷新。新 A9 后像只冻结，不宣称 A9 接受；O05–O10 NOT_REGISTERED / NOT_RUN。设计、审查、已停止 Freeze-03 原始双流/JSONL/收据等在 [consumed-inputs.json](s419-evidence/consumed-inputs.json) 单独 pin，不混入源冻结数；这些消费原件也参与两次全量回读。

## 两次间隔全量回读

| 回读 | UTC 开始 | UTC 完成 | 源文件 / 目录 | 消费原件 / 目录 | 结果 |
|---|---|---|---:|---:|---|
| [01](s419-evidence/freeze-readback-01.json) | {first['started_utc']} | {first['completed_utc']} | 1,541 / 137 | {len(consumed)} / {len(consumed_members)} | 零漂移 |
| [02](s419-evidence/freeze-readback-02.json) | {second['started_utc']} | {second['completed_utc']} | 1,541 / 137 | {len(consumed)} / {len(consumed_members)} | 零漂移 |

二次启动距一次完成实际 **{second['gap_from_previous_completion_seconds']:.9f} 秒**。每次从磁盘重读并重新计算 bytes/SHA-256，比较 inode/mode/mtime_ns/ctime_ns、全部精确目录成员及递归当前路径集合；零漂移、零不可读、零成员漂移。此为静态编制证据，不代替持锁或运行期连续守卫。

## 执行计划与 NOT_RUN

| 顺序 | 阶段 | 根 / 全深度 | 本代状态 |
|---|---|---:|---|
| 01 | 完整 A15 | 22 / 22 | 全部 NOT_RUN |
| 02 | app 相关 / T02 / 颜色 | 55 / 168 | 全部 NOT_RUN |
| 03 | Editor 既有回归 | 166 / 525 | 全部 NOT_RUN |

三阶段完整对象与 Freeze-03 深相等，argv、包、参数顺序、锚定选择器、身份及预算不变；唯一允许 SKIP 为既有 TestRenderAcceptance，政策不算实测。S374 九禁跑与所有计划根/全深度身份零交集；app 全包 DEFERRED；A15-K12-TAB-001 OPEN。见 [逐项状态](s419-evidence/execution-status.json)、[合同检查](s419-evidence/source-contract-check.json)。

唯一 Go 入口仍 `bash .localtools/native-go.sh`。supervisor 自身 fd 获取并连续持有独占 flock，周期核对路径/fd 设备 inode；同命名空间独立开锁试抢必须 EAGAIN/EWOULDBLOCK、同 inode、完整等待并保存收据；/proc/locks PID 匹配禁用。全量守卫背靠背串行连续，逐轮登记 UTC/单调时钟起止、耗时、启动间隔及完成至下一次启动空档；/proc 只作辅助可见/可读记录，250ms 是目标，实际间隔和不可见项如实登记。阶段前/间/中、子孙 wait 后、监视器 join 后完整守卫与 STOP 保全规则不变。

证据域 `tasks/s419-evidence/`；`tasks/s419-evidence/run-01/` **保持为空**，仅留给控制方绑定的唯一 **S420** 执行席位。实际受派者尚待控制方指派，须以任命原文 pin、执行者身份、supervisor 身份、本代 manifest/plan pin 与 run 根绑定；不自动恢复 S412 或旧席位。S417b 的 X134 源码 PASS 已记录，但 **本代 X134 前置核定仍 PENDING**；之后才由获派 S420 从头依次实跑。原始结果 X134 独审及 Root 片级接受均 PENDING，本材料不是启动或产品接受。

## 保存位置与写域

指定 goals 任务目录 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/` 位于当前允许写入根之外，本环境不可写；按用户回退口径报告保存为项目 **`tasks/s419-result.md`**。仅写新 S419 证据/报告，没有修改产品源码、测试、旧冻结材料/原始运行证据或任何旧 pin，没有 Git 操作。[artifact-manifest.json](s419-evidence/artifact-manifest.json) 封存本代编制文件；run-01 不放入编制器、收据或占位文件。
'''
write(ROOT / 'tasks/s419-result.md', report)
assert not list((OUT / 'run-01').iterdir())
artifacts = [snapshot(str(p.relative_to(ROOT))) for p in sorted(OUT.rglob('*')) if p.is_file()]
artifacts.append(snapshot('tasks/s419-result.md'))
save('artifact-manifest.json', dict(generation=GEN, time=now(), files=artifacts,
     scope='Create-only static evidence index; excludes itself and later final-verification.json. No runtime results.',
     reserved_empty_runtime_directory='tasks/s419-evidence/run-01/', runtime_directory_entries=0,
     Go_invoked=False, Go_slot_held=False))
print(json.dumps(dict(generation=GEN, frozen_manifest=frozen_pin, machine_plan=plan_pin,
      readable_plan=md_pin, source_files=len(files), directories=len(dirs),
      consumed_files=len(consumed), consumed_directories=len(consumed_members),
      readback01=first, readback02=second, report='tasks/s419-result.md',
      runtime_directory_empty=True, Go_invoked=False, Go_slot_held=False), ensure_ascii=False, indent=2))
