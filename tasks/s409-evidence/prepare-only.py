#!/usr/bin/env python3
"""Create-only S409 freeze preparation: no Go execution or Go-lock operations.

Only new S409 evidence/report are writable. Existing source and evidence are
read-only. This helper is not an execution supervisor or a preflight approval.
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
OUT = ROOT / 'tasks/s409-evidence'
GEN = 'S409-A15-Tab-Freeze-03'
IMAGE = 'native/formats/markdown/image.go'
IMAGE_HASH = '0e0e72ae7e26fad5202c4559eb1f3b1e354a9a88f48202a61a5560e158dc446c'


def now():
    return datetime.now(timezone.utc).isoformat()


def read(rel):
    return json.loads((ROOT / rel).read_text(encoding='utf-8'))


def save(name, value):
    with (OUT / name).open('x', encoding='utf-8') as stream:
        json.dump(value, stream, ensure_ascii=False, indent=2)
        stream.write('\n')


def write_text(path, value):
    with path.open('x', encoding='utf-8') as stream:
        stream.write(value)


def snapshot(rel):
    path = ROOT / rel
    before = path.lstat()
    assert stat.S_ISREG(before.st_mode) and not path.is_symlink(), rel
    data = path.read_bytes()
    after = path.lstat()
    keys = ('st_size', 'st_ino', 'st_mode', 'st_mtime_ns', 'st_ctime_ns')
    assert all(getattr(before, key) == getattr(after, key) for key in keys), rel
    return dict(path=rel, bytes=len(data), sha256=hashlib.sha256(data).hexdigest(),
                inode=after.st_ino, mode=after.st_mode,
                mtime_ns=after.st_mtime_ns, ctime_ns=after.st_ctime_ns)


def digest_object(value):
    return hashlib.sha256(json.dumps(value, ensure_ascii=False, sort_keys=True,
                                    separators=(',', ':')).encode()).hexdigest()


assert sorted(p.name for p in OUT.iterdir()) == ['prepare-only.py']
assert not (ROOT / 'tasks/s409-result.md').exists()
(OUT / 'run-01').mkdir()
source_manifest_path = 'tasks/s406-evidence/frozen-inputs.json'
source_plan_path = 'tasks/s406-evidence/execution-plan-frozen.json'
old = read(source_manifest_path)
old_plan = read(source_plan_path)
assert old['generation'] == old_plan['generation'] == 'S406-A15-Tab-Freeze-02'
assert len(old['files']) == 1540 and len(old['directory_membership']) == 137
assert len({r['path'] for r in old['files']}) == 1540
source_manifest_pin = snapshot(source_manifest_path)
source_plan_pin = snapshot(source_plan_path)
assert source_manifest_pin['sha256'] == '9e0b50cfa06b9bd47ee35171650a37d571a1741008c083254301d9ebbd8ae4f0'
assert source_plan_pin['sha256'] == 'f2324f2700a26f9a3d99c728c4bc89b139ea45d5738e44b5300eb4fd4995e69c'

# Register the original stopped generation and S408 build originals as consumed
# inputs, without copying any old PASS into the new generation's result state.
consumed_paths = {'HANDOFF.md', 'AGENTS.md', 'native/AGENTS.md',
                  'tasks/s406-result.md', 'tasks/s407-result.md', 'tasks/s408-result.md'}
for directory in ['tasks/s406-evidence', 'tasks/s408-evidence']:
    consumed_paths.update(str(p.relative_to(ROOT)) for p in (ROOT / directory).rglob('*') if p.is_file())
consumed = [snapshot(p) for p in sorted(consumed_paths)]
receipt = read('tasks/s408-evidence/build-receipt.json')
command = read('tasks/s408-evidence/build-command.json')
assert receipt['exit_code'] == 0 and receipt['wait_completed']
assert command['argv'] == ['bash', '.localtools/native-go.sh', 'build', '-p=1',
                           'levnote.local/native/formats/markdown']
for stream in read('tasks/s408-evidence/build-streams.json'):
    actual = snapshot('tasks/s408-evidence/' + stream['path'])
    assert actual['bytes'] == stream['bytes'] == 0
    assert actual['sha256'] == stream['sha256']
s408_image = next(r for r in read('tasks/s408-evidence/pins-after.json')['files'] if r['path'] == IMAGE)
assert s408_image['bytes'] == 31147 and s408_image['sha256'] == IMAGE_HASH
image = snapshot(IMAGE)
assert image['bytes'] == 31147 and image['sha256'] == IMAGE_HASH

frozen = copy.deepcopy(old)
frozen.update(generation=GEN, time=now(), source_generation=old['generation'],
              source_manifest_sha256=source_manifest_pin['sha256'],
              policy='CREATE_ONLY static preparation; no Go, no Go slot, no runtime watcher claimed.',
              inheritance='Exactly one frozen file row replaced by S408 image.go after-image including current stat; other 1,539 file rows and all 137 directory member sets exactly inherited from S406.')
prior_image = next(r for r in old['files'] if r['path'] == IMAGE)
frozen['files'] = [image if r['path'] == IMAGE else r for r in frozen['files']]
assert sum(r['bytes'] for r in frozen['files']) == 119092942
assert [r for r in frozen['files'] if r['path'] != IMAGE] == [r for r in old['files'] if r['path'] != IMAGE]
assert frozen['directory_membership'] == old['directory_membership']
save('frozen-inputs.json', frozen)
for source, target in [(source_manifest_path, 's406-source-frozen-inputs.json'),
                       (source_plan_path, 's406-source-execution-plan-frozen.json')]:
    with (OUT / target).open('xb') as stream:
        stream.write((ROOT / source).read_bytes())
save('generation-delta.json', dict(generation=GEN, source_generation=old['generation'],
     source_manifest_pin=source_manifest_pin, source_plan_pin=source_plan_pin,
     changed_frozen_file_count=1, changed_file=dict(before=prior_image, after=image),
     unchanged_file_count=1539, unchanged_file_rows_byte_equal=True,
     unchanged_directory_member_sets=137, added_frozen_paths=[], removed_frozen_paths=[],
     frozen_bytes=sum(r['bytes'] for r in frozen['files']),
     historic_caller_pin_policy='S401 caller-pins-check.json is retained unchanged as historical evidence. New startup checks use S409 caller-pins-check.json, whose image.go expectation alone is updated to S408.'))


def full_readback(label, spaced_from=None):
    start = now()
    tick = time.monotonic_ns()
    drift, unreadable, membership_drift, directory_unreadable = [], [], [], []
    for expected in frozen['files']:
        try:
            got = snapshot(expected['path'])
            if got != expected:
                drift.append(dict(path=expected['path'], expected=expected, actual=got))
        except Exception as exc:
            unreadable.append(dict(path=expected['path'], error=repr(exc)))
    for expected in frozen['directory_membership']:
        try:
            path = ROOT / expected['path']
            assert path.is_dir() and not path.is_symlink()
            got = sorted(p.name for p in path.iterdir())
            if got != expected['children']:
                membership_drift.append(dict(path=expected['path'], expected=expected['children'], actual=got))
        except Exception as exc:
            directory_unreadable.append(dict(path=expected['path'], error=repr(exc)))
    end_tick = time.monotonic_ns()
    result = dict(generation=GEN, label=label, started_utc=start, completed_utc=now(),
                  started_monotonic_ns=tick, completed_monotonic_ns=end_tick,
                  duration_seconds=(end_tick-tick)/1e9,
                  gap_from_previous_completion_seconds=None if spaced_from is None else (tick-spaced_from)/1e9,
                  files_checked=len(frozen['files']), directories_checked=len(frozen['directory_membership']),
                  drift=drift, unreadable=unreadable, membership_drift=membership_drift,
                  directory_unreadable=directory_unreadable,
                  zero_drift=not (drift or unreadable or membership_drift or directory_unreadable),
                  Go_invoked=False, Go_slot_held=False,
                  scope='Static read-only preparation; neither held-lock nor runtime evidence.')
    save(label + '.json', result)
    assert result['zero_drift'], result
    return result


first = full_readback('freeze-readback-01')
time.sleep(5)  # Spaced static readback only; not a future runtime guard schedule.
second = full_readback('freeze-readback-02', first['completed_monotonic_ns'])
assert second['gap_from_previous_completion_seconds'] >= 5

# Recheck the existing declaration sets as source text, never via Go discovery.
def names(rel):
    return re.findall(r'^func (Test\w+)\(', (ROOT / rel).read_text(encoding='utf-8'), re.M)


def identity(package, name):
    return 'levnote.local/native/' + package + '::' + name


target = 'native/app/source_language_rename_tab_a15_test.go'
declared = [identity(pkg, name) for pkg, path in [('ui/editor', 'native/ui/editor/tab_navigation_a15_test.go'), ('app', target)] for name in names(path)]
assert len(declared) == 22 and set(declared) == set(old_plan['stages'][0]['roots'])
design = read('.localtools/bodhi-continuation/a15-tabfix-design-successor-r39-20261129/test-cases.json')
assert set(declared) == {r['identity'] for r in design['cases']}
assert all('t.Run(' not in (ROOT / p).read_text(encoding='utf-8') for p in [target, 'native/ui/editor/tab_navigation_a15_test.go'])
related_files = ['source_language_rename_test.go', 'source_language_rename_controls_test.go',
                 'source_language_rename_lifecycle_test.go', 'source_language_lifecycle_test.go',
                 'command_palette_test.go', 'workbench_theme_test.go']
related = [identity('app', name) for path in related_files for name in names('native/app/' + path)]
related.append(identity('app', 'TestSyntaxPalettesMeetContrastAndFollowTheme'))
editor = [identity('ui/editor', name) for path in sorted((ROOT / 'native/ui/editor').glob('*_test.go')) for name in names(str(path.relative_to(ROOT))) if not name.startswith('TestA15Tabfix')]
assert len(related) == 55 and set(related) == set(old_plan['stages'][1]['roots'])
assert len(editor) == 166 and set(editor) == set(old_plan['stages'][2]['roots'])
excluded = old_plan['excluded_identities']
assert len(excluded) == len(set(excluded)) == 9
for stage in old_plan['stages']:
    assert len(stage['roots']) == len(set(stage['roots']))
    assert len(stage['expected']) == len(set(stage['expected']))
    assert not set(excluded).intersection(stage['roots'] + stage['expected'])
    assert stage['planned_argv_only'][-2:] == ['-run', stage['run_regex']]
    assert stage['run_regex'].startswith('^(') and stage['run_regex'].endswith(')$')
    assert {r for r in stage['expected'] if '/' not in r.split('::')[1]} == set(stage['roots'])
assert [len(s['expected']) for s in old_plan['stages']] == [22, 168, 525]
assert [s['allowed_skips'] for s in old_plan['stages']] == [[], [], ['levnote.local/native/ui/editor::TestRenderAcceptance']]

# The new caller-pins record replaces only the image.go expectation. Historical
# S401/S406 pin records remain unchanged and are not mistaken for current pins.
caller = []
for row in read('tasks/s401-evidence/caller-pins-check.json')['files']:
    expected_bytes = 31147 if row['path'] == IMAGE else row['expected_bytes']
    expected_hash = IMAGE_HASH if row['path'] == IMAGE else row['expected_sha256']
    got = snapshot(row['path'])
    match = got['bytes'] == expected_bytes and got['sha256'] == expected_hash
    caller.append(dict(**got, expected_bytes=expected_bytes, expected_sha256=expected_hash,
                       match=match, basis='S408 consumed after-image' if row['path'] == IMAGE else row['basis']))
assert len(caller) == 5 and all(r['match'] for r in caller)
save('caller-pins-check.json', dict(generation=GEN, files=caller, all_match=True))
checks = {}
for name, count in [('inputs-28-check.json', 28), ('four-stopped-check.json', 4), ('s374-after-check.json', 8)]:
    rows = []
    for row in read('tasks/s401-evidence/' + name):
        assert row['path'] != IMAGE
        got = snapshot(row['path'])
        match = got['sha256'] == row['expected']
        rows.append(dict(**got, expected=row['expected'], match=match))
    assert len(rows) == count and all(r['match'] for r in rows)
    save(name, rows)
    checks[name] = dict(checked=count, all_match=True)
for row in read('tasks/s374-evidence/after.json')['files']:
    for name in row['added_top_level_names']:
        assert names(row['path']).count(name) == 1
save('s374-excluded-identities.json', excluded)
scenario_path = 'tasks/s401-evidence/scenario-contract-s399-as-registered.json'
assert snapshot(scenario_path)['sha256'] == old_plan['scenario_contract_sha256']
with (OUT / 'scenario-contract-s399-as-registered.json').open('xb') as stream:
    stream.write((ROOT / scenario_path).read_bytes())

cadence = dict(
    mode='BACK_TO_BACK_SEQUENTIAL',
    full_guard='全量守卫背靠背连续执行：上一轮完成并追加收据后立即启动下一轮，不设固定一秒启动周期、不为凑整秒而 sleep、不丢轮、不重叠启动多个全量轮次。OS 调度或 I/O 导致的实际延迟照录，不能把目标当作已达频率。',
    required_round_fields=['round', 'started_utc', 'completed_utc', 'started_monotonic_ns',
                           'completed_monotonic_ns', 'duration_seconds', 'start_interval_seconds',
                           'gap_from_previous_completion_seconds', 'files_checked',
                           'directories_checked', 'drift', 'unreadable', 'membership_drift', 'zero_drift'],
    interval_definition='start_interval_seconds = current start minus preceding start; duration = completion minus own start; completion-to-next-start gap is separately logged. First interval/gap is null. Keep UTC and monotonic timestamps.',
    proc_target_seconds=0.25,
    proc_cadence='独立 /proc 辅助扫描维持 250ms 启动目标。逐轮记录同样的实际启动/完成、耗时、启动间隔与完成后空档；超目标如实登记，不宣称严格 250ms。不可读字段记 not_visible。',
    liveness='A guard/proc monitor exception, death, unreadable frozen input, or incomplete join/wait stops the generation; stalled rounds are not represented as completed or zero drift.',
    boundaries='Startup, before each stage, between stages, after final child wait, and post-monitor-join final full guard are retained under the same uninterrupted supervisor-held lock.',
    detection='完整扫描同一 1,540 文件的大小/SHA-256/inode/mode/mtime_ns/ctime_ns 与 137 目录精确成员集合；任何漂移必须在下一轮全量守卫检出并 STOP，阶段间和末次守卫不变。这里的下一轮是下一次覆盖该条目的完整守卫，不是固定一秒的实时截止承诺。',
    equivalence='未缩小输入、比较字段或任何边界守卫；取消不可达的固定一秒启动声明及人为等待，上一轮完成即续下一轮，因此完整守卫的漂移检出覆盖保证不弱于原顺序全量方案。不把它扩张为原子文件系统快照或对已完全恢复且不留可观测痕迹的瞬时变化的保证。',
    observed_basis=dict(source='tasks/s406-evidence/run-01/post-stop-evidence-audit.json',
                        max_full_guard_start_interval_seconds=2.3214039770000454,
                        max_full_guard_duration_seconds=2.2113220669998555,
                        max_proc_start_interval_seconds=0.30482279599982576,
                        strict_one_second_achieved=False, strict_250ms_achieved=False))
reviewer = 'X134（星驰），由控制方 Bodhi 在 S409 本简报预先任命；本代重新前置核定 PENDING，未来原始结果独立审查 PENDING；S406/X134d 历史核定不跨代复用。'
run_gate = 'ALL PENDING: X141（星驰）对 A9 批次①（含 S408 修复）独立复审 PASS；X134（星驰，Bodhi 在 S409 简报预先任命）对本代实际后像/计划重新前置核定 PASS；控制方另行具名唯一执行席位；启动时完整 pin/锁/选择器守卫通过。S409 不运行 Go、不持有 Go 槽。'
plan = copy.deepcopy(old_plan)
plan.update(generation=GEN, time=now(), writer='S409 星驰',
            future_executor='One future exclusive execution seat; pending Control assignment; S407 is not automatically resumed.',
            independent_reviewer=reviewer,
            authority='S409 caller brief based on S407 stopped run and S408 minimal image.go fix; inherit S406 with only frozen-content and truthful guard-cadence changes.',
            dedicated_output='tasks/s409-evidence/run-01/', run_gate=run_gate,
            x134_preflight_status='PENDING; ' + reviewer,
            x141_batch01_review_status='PENDING; batch 01 including S408; PASS required before this generation can launch.',
            invalidation='If X141 requires any further image.go change, this generation automatically becomes INVALID and must be recompiled as a fresh generation with new paths and spaced full readbacks. Do not patch this frozen manifest or run it. Any other frozen drift also STOPs/invalidates it.',
            scenario_contract_source='tasks/s399-evidence/scenario-contract-preflight.json; exact copy retained at tasks/s409-evidence/scenario-contract-s399-as-registered.json',
            freeze_gate='Two spaced full readbacks completed at preparation; future held-lock startup repeats all 1,540 file hash/stat rows and 137 directory member sets, then before/between stages, back-to-back during execution, and final guards. Never infer runtime continuity from these static readbacks.',
            source_generation=old['generation'], source_manifest_sha256=source_manifest_pin['sha256'],
            source_plan_sha256=source_plan_pin['sha256'],
            consumed_inputs='tasks/s409-evidence/consumed-inputs.json: original S406/S407/S408 preparation, stop and single-package build inputs are consumed read-only; no inherited test results.',
            monitoring_cadence=cadence)
plan.pop('s406_initial_full_recheck')
plan['s409_static_full_rechecks'] = ['tasks/s409-evidence/freeze-readback-01.json', 'tasks/s409-evidence/freeze-readback-02.json']
plan['slot_protocol']['scope'] = 'S409 only prepares. It did not open/acquire the Go slot. A future Control-assigned executor may launch only after X141 PASS and X134 actual-generation preflight PASS. Mutual exclusion scope remains compliant shared-flock project runs only.'
plan['executor_seat']['separation'] = 'S409 preparer neither executes nor holds the slot; X134 is separately appointed for pending preflight/result independent review.'
plan['executor_seat']['seat'] = 'One future exclusive execution seat; assignee PENDING_CONTROL_ASSIGNMENT; do not resume S407 implicitly.'
plan['proc_scan']['during'] = cadence['proc_cadence'] + ' Preserve the exact wrapper/Go/compiler/link/test identities when readable, from before wrapper start through final child wait; namespace-visible/readable auxiliary scope is unchanged.'
plan['input_guards']['startup'] = 'First prove supervisor own-fd flock, same inode/path and independently opened child EAGAIN/EWOULDBLOCK; then fully rehash/stat all 1,540 frozen files and compare all 137 exact directory memberships. Use NEW S409 caller-pins-check.json (5/5, image.go=S408); retain R37 28/28, stopped 4/4, S374 after-image 8/8, exact stage identities and zero S374 intersections. Recheck consumed-input and S409 manifest/plan pins; historical S401 image.go caller pin is not the current expectation.'
plan['input_guards']['during'] = cadence['full_guard'] + ' ' + cadence['detection'] + ' ' + cadence['liveness'] + ' Also retain periodic fd/path inode checks and independent child contention checks; mismatch or failed proof STOPs and preserves evidence.'
plan['input_guards']['output'] = 'Create-only append under tasks/s409-evidence/run-01/. Never reuse/overwrite tasks/s406-evidence/run-01/ or any S407 partial outcomes. Never rewrite this manifest/plan or old evidence.'
plan['input_guards']['final'] = cadence['boundaries']
plan['proof_equivalence']['no_overlap_equivalence'] = 'Every compliant project Go invocation uses the sole wrapper and same exclusive flock; a supervisor holding its own fd continuously excludes a second compliant invocation. /proc remains auxiliary and partial. Full frozen-file/hash/stat and exact directory guards remain startup/before/between/back-to-back/final hard input evidence. ' + cadence['equivalence']
plan['proof_equivalence']['guard_cadence_equivalence'] = cadence['detection'] + ' ' + cadence['equivalence']
assert plan['stages'] == old_plan['stages']
assert plan['excluded_identities'] == old_plan['excluded_identities']
assert plan['slot_protocol']['acquisition'] == old_plan['slot_protocol']['acquisition']
assert plan['slot_protocol']['hold'] == old_plan['slot_protocol']['hold']
assert plan['slot_protocol']['independent_contender'] == old_plan['slot_protocol']['independent_contender']
save('execution-plan-frozen.json', plan)

old_md = (ROOT / 'tasks/s406-evidence/execution-plan.md').read_text(encoding='utf-8')
unchanged_commands_tail = '## Ordered test commands\n' + old_md.split('## Ordered test commands\n', 1)[1]
prefix = f'''# S409 第三冻结代执行计划

Generation: `{GEN}`。本文件仅编制；没有运行 Go、没有打开或取得 Go 槽，没有运行期监视器。三阶段全部 NOT_RUN。唯一新增冻结后像是 S408 image.go（31,147 B / `{IMAGE_HASH}`）；其余 1,539 文件行与 137 目录成员集合逐项沿用 Freeze-02。另一处变化是以下明文守卫节奏；其余命令、选择器、预期身份、唯一允许 SKIP、九禁跑及证明纪律不变。

## 开跑前置条件与席位

- {run_gate}
- X134 已被预先任命，不等于已完成核定；X141 复审、X134 本代前置核定、正式实跑、X134 原始结果独审及 Root 片级接受目前均未完成。控制方必须另行任命唯一执行席位，S407 不自动恢复。
- X141 若要求再改 image.go，本代自动作废，另编新代、新证据目录与两次间隔回读，绝不原地换 pin。其他冻结漂移亦停止，不放宽守卫。
- 唯一 Go 入口仍为 `bash .localtools/native-go.sh`，只允许下文三阶段依次执行；本计划不是启动授权。

## 持锁自证与无重叠主证（继承 Freeze-02）

- supervisor 自己打开 `/tmp/levnote-native-go.slot.lock`，确认普通文件，在自己的 fd 上 `flock(LOCK_EX|LOCK_NB)` 成功；失败立即停止，不排队。保留同一 fd 与锁，覆盖启动守卫、所有阶段、监视、子孙等待、末次守卫及封存；中途不得释放重抢。
- 启动及周期复核 `fstat(fd)` 与 `stat(path)` 的设备/inode，路径缺失、换 inode 或非常规文件即 STOP。同命名空间短命子进程不继承锁 fd，独立打开同路径试抢；必须同设备/inode 且因 EAGAIN/EWOULDBLOCK 被拒，完整保存并等待收据。不得使用 `/proc/locks` PID 匹配。
- 所有遵守项目纪律的 Go 执行必须取得同一独占 flock，持续持锁据此保证合规运行不重叠。`/proc` 仅辅助记录本命名空间可见且可读身份；不可读字段和原因记 `not_visible`，不能据残缺扫描宣称全系统无 Go。可见外部 Go/wrapper/test/compiler 仍触发停止，不杀外部进程。

## 守卫节奏与等价保证

S407 原始审计记录：全量守卫最长启动间隔 2.321403977 秒、最长轮次 2.211322067 秒；/proc 最长实际启动间隔 0.304822796 秒。严格每秒启动在本机不可达，不能将目标写成达成结果。原件消费登记见 `consumed-inputs.json`。

{cadence['full_guard']}

逐轮字段：`{', '.join(cadence['required_round_fields'])}`。{cadence['interval_definition']}

{cadence['proc_cadence']} 每轮同时保留 UTC 与单调时钟，报告实际最小/最大间隔与超目标轮数。{cadence['liveness']}

{cadence['detection']} {cadence['equivalence']} 因此继承的是下一完整轮的检出覆盖保证，而非固定一秒的时限保证。持续持锁的无重叠主证不依赖扫描频率。

启动前、每阶段前、阶段间、最终子进程完整等待后，以及监视器 join 后的末次全量守卫不变，均在同一连续锁下执行。逐项核对 1,540 文件（119,092,942 B）、137 目录；调用方 pin 5/5 中 image.go 唯一换 S408，R37 28/28、停写 4/4、S374 后像 8/8 及九禁跑空交集不变。历史 S401 调用方 pin 原件保留旧后像作为历史证据；启动时必须使用本代 `caller-pins-check.json` 的新后像，不能执行旧 pin 期望。

## 证据目录、停止与结果纪律

- 新证据 `tasks/s409-evidence/`；新预留运行目录 `tasks/s409-evidence/run-01/`，当前空目录。不复用 S406/run-01；S407 停止、12 PASS/10 NOT_RUN 及所有原件原地保留。S408 单包 build 只作已消费输入，不替代本代任一阶段，不计测试 PASS。
- `frozen-inputs.json` 的源冻结范围仍是 1,540/137；`consumed-inputs.json` 是另列的历史输入原件 pin，不混入 1,540 计数。未来启动核对这些原件及本代 manifest/plan pin；任何变化须停止并保全。
- 输入/hash/stat/成员漂移、不可读冻结项、锁自证失败、inode 替换、可见外部相关运行、wrapper/argv 不符、非零退出/包构建失败、超时、监视器异常、未完整 wait/join 均 STOP。保全原始 stdout/stderr/JSONL、真实退出/信号、子孙与监视器等待记录；后续 NOT_RUN，同代不重试、不补跑拼接、不覆盖旧证据。
- 每阶段启动 argv 内带下文完整锚定选择器，先排除九禁跑，再启动；不允许宽跑后过滤 JSONL。所有预期身份必须各一次 run、一次 terminal；只允许 Editor 的既有 `TestRenderAcceptance` SKIP。app 全包 DEFERRED，A15-K12-TAB-001 OPEN。
- X134 结果独审仍读取原始双流、JSONL、退出/完整等待、fd/独立试抢收据、辅助进程记录及前/间/中/末次守卫，再提交 Root。不得用本次静态回读补作运行期证明。

'''
write_text(OUT / 'execution-plan.md', prefix + unchanged_commands_tail)
assert (OUT / 'execution-plan.md').read_text(encoding='utf-8').split('## Ordered test commands\n', 1)[1] == old_md.split('## Ordered test commands\n', 1)[1]

save('source-contract-check.json', dict(generation=GEN, time=now(), stages_deep_equal_to_s406=True,
     stage_contract_sha256=digest_object(plan['stages']),
     stage_root_counts=[22, 55, 166], stage_full_depth_counts=[22, 168, 525],
     actual_source_root_sets_match=True, stage_command_markdown_tail_equal=True,
     allowed_skips=[s['allowed_skips'] for s in plan['stages']],
     S374_excluded_count=9, S374_intersections_empty=True,
     scenario_contract_sha256=plan['scenario_contract_sha256'],
     owner_fd_and_independent_contender_protocol_unchanged=True,
     expected_descendants_basis='Inherited EXPECTED identities, not runtime results; all frozen relevant source hashes/stat checked twice.'))
save('startup-and-pin-guards.json', dict(generation=GEN, time=now(), caller_pins=dict(checked=5, all_match=True, image_go_basis='S408'),
     inherited_pin_groups=checks, S374_excluded=dict(count=9, disjoint_from_all_stages=True),
     full_readback_01_zero_drift=True, full_readback_02_zero_drift=True,
     Go_invoked=False, Go_slot_held=False))
save('execution-status.json', dict(generation=GEN, time=now(),
     basis='Preparation only. No Go invoked, slot opened/held, or tests executed. S407 PASS and S408 build PASS are consumed history only.',
     cases=[dict(identity=i, status='NOT_RUN', run_count=0, terminal_count=0, jsonl=None) for i in plan['stages'][0]['expected']],
     stages=[dict(stage=s['name'], roots=len(s['roots']), planned_all_depth=len(s['expected']),
                  status='NOT_RUN', executed=0, pass_count=0, fail_count=0, skip_count=0,
                  identities=[dict(identity=i, status='NOT_RUN', run_count=0, terminal_count=0, jsonl=None) for i in s['expected']]) for s in plan['stages']],
     s374_executed=0, Go_invoked=False, Go_slot_held=False,
     app_full_package='DEFERRED', A15_K12_TAB_001='OPEN',
     X141_batch01_including_S408_review='PENDING', X134_re_preflight='PENDING',
     formal_run='NOT_RUN', X134_result_review='PENDING', Root_slice_acceptance='PENDING',
     future_execution_seat='PENDING_CONTROL_ASSIGNMENT'))

# Verify consumed originals still have exactly the initial bytes/stat identities.
assert [snapshot(row['path']) for row in consumed] == consumed
save('consumed-inputs.json', dict(generation=GEN, time=now(), files=consumed,
     scope='Read-only consumed originals, separate from the inherited 1,540-file/137-directory freeze count. Verify these pins and S409 plan/manifest pins again at future startup.',
     s408_build=dict(status='CONSUMED_INPUT_ONLY', command_path='tasks/s408-evidence/build-command.json',
                    receipt_path='tasks/s408-evidence/build-receipt.json', exit_code=0, wait_completed=True,
                    started_utc=receipt['started_utc'], finished_utc=receipt['finished_utc'],
                    stdout='tasks/s408-evidence/build.stdout.raw', stderr='tasks/s408-evidence/build.stderr.raw',
                    stdout_bytes=0, stderr_bytes=0, counts_as_S409_test_result=False),
     s407_history=dict(status='STOPPED_ORIGINAL_PRESERVED', runtime_path='tasks/s406-evidence/run-01/',
                       prior_passes=12, passes_imported_into_S409=0),
     existing_originals_rechecked_unchanged=True))
save('preparation-checks.json', dict(generation=GEN, time=now(),
     source_generation=old['generation'], changed_frozen_file_count=1,
     inherited_unchanged_files=1539, unchanged_directory_member_sets=137,
     files=1540, frozen_bytes=119092942, two_spaced_full_readbacks_zero_drift=True,
     actual_readback_gap_seconds=second['gap_from_previous_completion_seconds'],
     stage_contract_deep_equal=True, stages_NOT_RUN=True, old_passes_imported=0,
     monitoring_mode='BACK_TO_BACK_SEQUENTIAL', proc_target_seconds=0.25,
     X141_batch01_including_S408_review='PENDING',
     X134_preflight='PENDING; Control Bodhi pre-appointed X134（星驰）in this S409 brief; no completed approval claimed.',
     formal_run='NOT_RUN', X134_result_review='PENDING', Root_slice_acceptance='PENDING',
     Go_invoked=False, Go_slot_held=False, runtime_directory_empty=True))

frozen_pin = snapshot('tasks/s409-evidence/frozen-inputs.json')
plan_pin = snapshot('tasks/s409-evidence/execution-plan-frozen.json')
report = f'''**S409（星驰）｜已编制第三冻结代 `{GEN}`：冻结 1,540 文件 / 137 目录、119,092,942 B，清单 SHA-256 `{frozen_pin['sha256']}`。两处变化均已落实：① image.go 唯一换为 S408 后像 31,147 B / `{IMAGE_HASH}`，其余 1,539 文件及 137 目录完整沿用 Freeze-02 并经两次间隔全量回读零漂移，S408 单包 build 验证原件已登记为已消费输入；② 全量守卫改为背靠背连续执行、逐轮记录实际启动/完成与耗时，/proc 保持 250ms 目标并照录实际间隔，不再宣称固定每秒启动。仍缺 X141 对批次①（含 S408）的复审 PASS、X134 本代重新前置核定、正式实跑、原始结果独审与 Root 片级接受；本代全部 NOT_RUN，未运行 Go、未打开或持有 Go 槽。**

依据为 [S407 实跑停止报告](s407-result.md) 与 [S408 最小修复报告](s408-result.md)。前者首阶段因 A9 批次① image.go 类型缺陷停止；其 12 PASS/10 NOT_RUN 与包级构建 FAIL 均留在 `tasks/s406-evidence/run-01/` 原件中，不移入本代成绩。后者唯一目标包 build exit 0、完整 wait、原始 stdout/stderr 各 0 B，仅作为本代已消费输入，不代替 A15 或 A9 正式测试，不宣称 app 已通过。原始 build 命令、启动/等待收据、空双流、pin 与锁收据均逐件登记在 [已消费输入清单](s409-evidence/consumed-inputs.json)。本轮只写新 S409 证据与报告。

冻结材料为 [新冻结清单](s409-evidence/frozen-inputs.json)、[唯一文件变化](s409-evidence/generation-delta.json)、[完整执行计划](s409-evidence/execution-plan.md) 与 [机器可读计划](s409-evidence/execution-plan-frozen.json)。直接继承的 S406 manifest SHA-256 为 `{source_manifest_pin['sha256']}`；其源文件数组中仅 image.go 一行更新了 bytes/hash/实际 stat，其余 1,539 行精确相等，137 目录成员集合精确相等。新计划 SHA-256 为 `{plan_pin['sha256']}`。历史调用方 pin 原件保留旧 image.go 值，本代 [caller-pins-check.json](s409-evidence/caller-pins-check.json) 明确只替换该项期待，未来启动必须使用新期待，不能照旧 pin 误判。

两次完整回读如下；二次开始距一次完成实际间隔 **{second['gap_from_previous_completion_seconds']:.6f} 秒**。每次均从磁盘重读所有文件并重算 SHA-256、核对 bytes/inode/mode/mtime_ns/ctime_ns、比较目录精确成员集合；无文件漂移、无成员漂移、无不可读项。这是静态编制证据，不冒充运行期或持锁证明。

| 回读 | UTC 开始 | UTC 完成 | 文件 / 目录 | 结果 |
|---|---|---|---:|---|
| [01](s409-evidence/freeze-readback-01.json) | {first['started_utc']} | {first['completed_utc']} | 1,540 / 137 | 零漂移 |
| [02](s409-evidence/freeze-readback-02.json) | {second['started_utc']} | {second['completed_utc']} | 1,540 / 137 | 零漂移 |

五个调用方 pin（仅 image.go 换 S408）、R37 的 28 输入、4 停写文件、S374 的 8 后像均重新核对匹配。三阶段对象（含完整 argv、包、参数顺序、锚定选择器、根/全深度预期身份、父级预算、允许 SKIP）与 S406 逐字段深相等；Markdown 的三阶段命令与九禁跑及结果审查部分原样保留。当前源声明集合也重新比对为 22/55/166，无 Go 测试发现命令。见 [源与计划等值检查](s409-evidence/source-contract-check.json) 和 [pin 守卫核对](s409-evidence/startup-and-pin-guards.json)。

| 顺序 | 阶段 | 根 / 全深度预期身份 | 本代状态 |
|---|---|---:|---|
| 01 | 完整 A15 | 22 / 22 | 全部 NOT_RUN，0 PASS |
| 02 | app 相关回归、T02、主题/颜色 | 55 / 168 | 全部 NOT_RUN，0 PASS |
| 03 | 既有 Editor 回归 | 166 / 525 | 全部 NOT_RUN，0 PASS |

[执行状态](s409-evidence/execution-status.json) 按阶段逐条列出全部 715 个预期身份，每项 run/terminal 都为 0，JSONL 为 null。唯一预先允许 SKIP 仍是 Editor 的 `TestRenderAcceptance`，本代自身仍 NOT_RUN；S374 九禁跑与三阶段的根及全深度身份集合交集均为空。app 全包 DEFERRED，`A15-K12-TAB-001` OPEN。新证据目录为 `tasks/s409-evidence/`，新 run 输出目录为 `tasks/s409-evidence/run-01/`，当前为空；绝不复用或覆盖 S406/run-01，不并入 S407 的 12 PASS。

守卫口径按 S407 原始审计改实：旧实测最长全量守卫启动间隔 **2.321404 秒**，最长单轮 **2.211322 秒**；/proc 最长启动间隔 **0.304823 秒**，不能再把每秒/250ms 目标冒充严格达成。本代明文要求全量守卫上一轮完成并追加收据后立即续下一轮，不设一秒等待、不丢轮；每轮保存轮次、UTC/单调时钟起止、耗时、启动间隔及完成至下次启动的实际空档。独立 /proc 扫描保留 250ms 目标，同样登记实际间隔、超目标轮数与不可见字段。没有在本轮运行任何监视器，因此这些是冻结计划而非实测频率。

检出保证继承原全量守卫的同一覆盖：1,540 文件的 hash/stat 与 137 目录成员全部检查，任何漂移必须在下一轮完整全量守卫检出并 STOP；不缩小范围、不减少比较字段。背靠背安排取消人为等待，阶段间及最终子进程 wait 后、监视器 join 后末次守卫均不变，因此该检出覆盖保证不弱于原计划。这里的“下一轮”不是一秒的实时上界；顺序轮询与原方案一样不构成原子文件系统快照，也不额外声称能发现已完全恢复且不留可观测痕迹的瞬时变化。完整节奏字段、停机条件和等价论证见执行计划。

持锁自证、无重叠主证完全沿用 Freeze-02：未来 supervisor 自己打开锁文件、在自己的 fd 成功取得非阻塞独占 flock 并全程保留；周期核对 fd/路径设备与 inode，以同命名空间、不继承锁 fd 的独立开锁子进程试抢，要求同 inode 的 EAGAIN/EWOULDBLOCK 拒绝及完整 wait。禁止 `/proc/locks` PID 匹配。无重叠以所有合规项目 Go 执行必经同一独占 flock 为主证；/proc 只记录可见可读身份，不宣称全系统无 Go。漂移、不可读冻结项、锁自证失败、可见外部相关运行、非零/超时/未完整等待等均停止本代、保全双流及原始 JSONL、后续 NOT_RUN，同代不重试。未来唯一执行席位仍待控制方具名，唯一入口仍为 `bash .localtools/native-go.sh`。

**预先具名如实登记**：控制方 **Bodhi 在 S409 本简报预先任命 X134（星驰）执行本代重新前置核定**；当前为 **PENDING**，没有自称已核定，也不借用 Freeze-02 的 X134d 历史结论。**X141 对批次①（含 S408 修复）独立复审 PASS 是本代开跑前置条件之一**；当前 PENDING。若 X141 要求再次修改 image.go，本代自动作废，必须换新代、新目录、重算清单并做两次间隔回读，不能原地修 pin 后继续。之后仍须 X134 本代前置核定 PASS、控制方任命唯一执行席位、同代三阶段正式实跑、X134 原始结果独审及 Root 片级接受。

完整编制索引见 [artifact-manifest.json](s409-evidence/artifact-manifest.json)、[准备检查](s409-evidence/preparation-checks.json)；S409 编制器见 [prepare-only.py](s409-evidence/prepare-only.py)。本轮未执行 Go/test/vet/build/gofmt、未打开 Go 锁、未申请执行槽、未重启 S407、未改产品源码/测试/旧证据，也未提交或推送。
'''
write_text(ROOT / 'tasks/s409-result.md', report)

assert not list((OUT / 'run-01').iterdir())
artifacts = [snapshot(str(p.relative_to(ROOT))) for p in sorted(OUT.iterdir()) if p.is_file()]
artifacts.append(snapshot('tasks/s409-result.md'))
save('artifact-manifest.json', dict(generation=GEN, time=now(), files=artifacts,
     scope='Create-only preparation index; excludes itself and subsequent final-verification.json. No execution evidence claimed.',
     reserved_empty_runtime_directory='tasks/s409-evidence/run-01/', runtime_directory_entries=0,
     Go_invoked=False, Go_slot_held=False))
print(json.dumps(dict(generation=GEN, frozen_manifest=frozen_pin, execution_plan=plan_pin,
                     readback_01=first, readback_02=second,
                     report='tasks/s409-result.md', Go_invoked=False, Go_slot_held=False), ensure_ascii=False, indent=2))
