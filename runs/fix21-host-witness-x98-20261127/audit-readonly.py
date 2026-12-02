#!/usr/bin/env python3
"""X98 receipt audit. Never import/execute a candidate or launch a process.

Reads immutable witness receipts and selected preparation sources; writes only
new, create-only report files beside this auditor. No chmod/chown or repairs.
"""
from pathlib import Path
import collections
import datetime
import hashlib
import json
import os
import stat

ROOT = Path('/home/hatch/workspace/projects/LevNote')
RECEIPTS = ROOT / '.localtools/bodhi-continuation/a7-validation6-fix6-20261125-02/receipts'
BATCH = RECEIPTS / 'controller-evidence/witness-batches-20261127/FIX21-W02-20261127T002349Z-f71b04bdaec0'
PREP = RECEIPTS / 'corrections/FIX21-ENTRY-WIRING-02'
OUT = Path(__file__).resolve().parent
SOURCE_NAMES = ['HOST-EXECUTION-PLAN-FINAL.json', 'HOST-PUBLICATION-MANIFEST-FINAL.json',
                'CONTROLLER-WITNESS-CHECKLIST.md', 'host-witness.py', 'entry_wiring.py',
                'generate-instance.py', 'witness-run.py', 'witness-launcher.py',
                'witness-f.py', 'launch-runtime.py', 'entry-controller.py']


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as f:
        for block in iter(lambda: f.read(1024 * 1024), b''):
            h.update(block)
    return h.hexdigest()


def load(path):
    return json.loads(path.read_text())


def dump(name, value):
    with (OUT / name).open('x', encoding='utf-8') as f:
        f.write(json.dumps(value, ensure_ascii=False, indent=2) + '\n')


def snapshot():
    entries, errors = {}, []

    def visit(path):
        s = path.lstat()
        row = {'mode': format(stat.S_IMODE(s.st_mode), '04o'), 'uid': s.st_uid,
               'gid': s.st_gid, 'dev': s.st_dev, 'ino': s.st_ino,
               'size': s.st_size, 'mtime_ns': s.st_mtime_ns, 'ctime_ns': s.st_ctime_ns}
        if stat.S_ISLNK(s.st_mode):
            row.update(type='symlink', target=os.readlink(path))
        elif stat.S_ISREG(s.st_mode):
            row.update(type='file', sha256=digest(path))
        elif stat.S_ISDIR(s.st_mode):
            row['type'] = 'directory'
            try:
                children = sorted(path.iterdir())
            except PermissionError as e:
                children = []
                errors.append({'path': str(path), 'error': str(e)})
            for child in children:
                visit(child)
        else:
            row['type'] = 'other'
        entries[str(path)] = row

    visit(BATCH)
    for name in SOURCE_NAMES:
        visit(PREP / name)
    return {'entries': entries, 'unreadable_directories': errors,
            'atime_excluded': True, 'symlinks_followed': False}


def differences(a, b, path=''):
    if type(a) is not type(b):
        return [{'path': path, 'before': a, 'after': b}]
    if isinstance(a, dict):
        result = []
        for k in sorted(a.keys() | b.keys()):
            if k not in a or k not in b:
                result.append({'path': path + '/' + k, 'before': a.get(k), 'after': b.get(k)})
            else:
                result.extend(differences(a[k], b[k], path + '/' + k))
        return result
    if isinstance(a, list):
        if len(a) != len(b):
            return [{'path': path, 'before': a, 'after': b}]
        return [r for i, (x, y) in enumerate(zip(a, b)) for r in differences(x, y, path + '/' + str(i))]
    return [] if a == b else [{'path': path, 'before': a, 'after': b}]


def check_mutation(cell, contract):
    name = cell.name.split('-', 1)[1]
    if name == 'positive':
        return True, '无 mutation'
    if name == 'missing-authority':
        return (not (cell / 'authority/current-control.json').exists()
                and (cell / 'authority/current-control.missing-negative-original').is_file()), 'current-control 移走，原件单留'
    fresh = load(cell / 'authority/current-control.json')
    old_path = cell / 'authority/current-control.json.before-negative-control'
    old = load(old_path) if old_path.exists() else None
    fields = {
        'expired-authority': ('expires_monotonic', None),
        'wrong-call-authority': ('call_id', 'OTHER-WITNESS-CALL'),
        'wrong-signer': ('signer', 'GENERATOR_CANNOT_SIGN'),
        'wrong-launch-day': ('launch_date_utc', '2000-01-01'),
    }
    if name in fields:
        key, value = fields[name]
        good = old is not None and old[key] != fresh[key]
        if name == 'expired-authority':
            good = good and fresh[key] < old[key]
        else:
            good = good and fresh[key] == value
        return good, key + ' 已按指定方式改变'
    authority = {'wrong-contract-authority': ('contract_pin', '0'),
                 'wrong-static-authority': ('static_selection_pin', '1'),
                 'wrong-D-authority': ('deadline_source_pin', '2')}
    if name in authority:
        key, digit = authority[name]
        return old is not None and fresh[key]['sha256'] == digit * 64 and fresh[key] != old[key], key + '.sha256 已篡改'
    if name == 'wrong-launcher':
        f = cell / 'control/host-witness.py'
        return f.read_bytes() == f.with_name(f.name + '.before-negative-control').read_bytes() + b'\n# corrupt witness copy\n', 'launcher 副本追加 corrupt 注释'
    if name == 'wrong-dependency':
        return ((cell / 'dependency.txt').read_bytes() == b'WRONG DEPENDENCY\n'
                and (cell / 'dependency.txt.before-negative-control').read_bytes() == b'FIX21 WITNESS DEPENDENCY\n'), 'dependency.txt 25 bytes 原文改为 WRONG DEPENDENCY'
    if name in ('wrong-D', 'fixture-D'):
        before = load(cell / 'authority/original-deadline.json.before-negative-control')
        after = load(cell / 'authority/original-deadline.json')
        if name == 'wrong-D':
            return after['bounds'][0]['D'] == before['bounds'][0]['D'] + 123.0, 'D bound +123，合同/能力同步绑定'
        token = 'FIX20_PA_5_6_2_5_SECOND_FIXTURE_NOT_FORMAL_AUTHORITY'
        return after['origin'] == after['bounds'][0]['origin'] == token, 'D origin 改 fixture，合同/能力同步绑定'
    if name in ('consumed-output', 'symlink-output'):
        f = cell / 'runtime/supervisor-output-fix8'
        if name == 'symlink-output':
            return f.is_symlink() and os.readlink(f) == '/nonexistent-fix21-witness-target', 'finalizer 输出为悬空 symlink'
        return f.is_dir() and not f.is_symlink(), 'finalizer 输出目录已存在'
    if name == 'wrong-purpose':
        return contract['entry_wiring']['purpose'] == 'FORMAL', 'bridge purpose FORMAL 与 layout WITNESS_ONLY 相斥'
    if name == 'wrong-argv':
        return contract['main_argv'][-1] == '--unapproved-extra-argument', 'main_argv 多出未授权参数'
    if name == 'wrong-probe-pin':
        probe = load(cell / 'entry/probe-contract.json')
        return probe['control_files']['launch-runtime.py']['sha256'] == '3' * 64, 'probe 反向 launcher pin sha256 改为 3×64'
    raise ValueError(name)


before = snapshot()
plan = load(PREP / 'HOST-EXECUTION-PLAN-FINAL.json')
controls = load(BATCH / 'CONTROL-RESULTS.json')
rows = []
program_checks = []
programs = ['host-witness.py', 'entry_wiring.py', 'launch-runtime.py', 'witness-run.py',
            'witness-launcher.py', 'witness-f.py', 'entry-controller.py']

for expected in plan['host_witness_cells']:
    cell = BATCH / expected['cell']
    invocation = load(cell / 'invocation-result.json')
    contract = load(cell / 'entry/pa-contract.json')
    inventory = load(cell / 'entry/dependencies.json')
    mutation_ok, mutation_description = check_mutation(cell, contract)
    backups = []
    for base in ('authority', 'entry', 'control'):
        for f in sorted((cell / base).glob('*.before-negative-control')):
            target = f.with_name(f.name.removesuffix('.before-negative-control'))
            if target.suffix == '.json':
                backups.append({'file': str(target.relative_to(cell)), 'differences': differences(load(f), load(target))})
            else:
                backups.append({'file': str(target.relative_to(cell)), 'before_sha256': digest(f), 'after_sha256': digest(target)})
    if (cell / 'dependency.txt.before-negative-control').exists():
        backups.append({'file': 'dependency.txt', 'before_sha256': digest(cell / 'dependency.txt.before-negative-control'),
                        'after_sha256': digest(cell / 'dependency.txt')})
    streams = {f: (cell / f).read_text() for f in ['controller.stdout.raw', 'controller.stderr.raw']}
    h_return_path = cell / 'native-H-return.json'
    native = load(h_return_path) if h_return_path.exists() else None
    events = sorted((cell / 'pa-output').glob('event-*.json'))
    token_locations = []
    for f in ('pa-output/roles.stdout.raw', 'pa-output/roles.stderr.raw'):
        if (cell / f).exists():
            streams[f] = (cell / f).read_text()
    for name, content in streams.items():
        if expected['expected_token'] in content:
            token_locations.append(name)
    for f in events:
        if expected['expected_token'] in f.read_text():
            token_locations.append(str(f.relative_to(cell)))
    if native is not None and expected['expected_token'] in h_return_path.read_text():
        token_locations.append('native-H-return.json')
    try:
        m_entries = [f.name for f in (cell / 'm-evidence').iterdir()]
        m_access = {'readable': True, 'entries': m_entries}
    except PermissionError as e:
        m_access = {'readable': False, 'error': str(e), 'absence_not_directly_verified': True}
    actual = {'invocation': invocation, 'controller_summary': controls['results'][expected['cell']],
              'H_accepted_exists': (cell / 'H-accepted.json').exists(), 'native_H': native,
              'actual_nested_M_exit': None, 'nested_M_wait_evidence': '未取得；不得由外层 exit=2 推导',
              'event_files': [f.name for f in events], 'expected_token_actual_receipt_locations': token_locations,
              'streams': streams, 'm_evidence_access': m_access,
              'F_entered_controller_record': invocation['F_entered']}
    if expected['cell'] == 'M-positive':
        verdict, reason = 'FAIL', '正控 H=2/UNKNOWN，A 配置路径权限失败；无 A_READY/P/M/exec 见证，F_entered=false'
    elif expected['cell'] == 'H-wrong-dependency':
        verdict, reason = 'FAIL', 'dependency.txt 不在宿主闭包；H 已接受并创建 A，随后 UNKNOWN；非预期 H 层 DEPENDENCY_PIN_MISMATCH/120'
    elif expected['phase'] == 'M':
        verdict, reason = 'FALSE_HIT', '外层2仅来自 native H UNKNOWN；A 尚未到 A_READY，未到 M；缺指定 token、M exit120 与 P wait M raw30720'
    else:
        assert invocation['real_exit'] == 120 and mutation_ok
        assert 'controller.stderr.raw' in token_locations
        assert not actual['H_accepted_exists'] and native is None and not invocation['F_entered']
        verdict, reason = 'PASS', 'H 桥在 native topology 前以匹配 mutation 的指定 token 拒绝/120；未创建 A/P/M'
    dep_path = f'/evidence/{BATCH.name}/{cell.name}/dependency.txt'
    dep_membership = {'inventory_files': len(inventory['files']),
                      'contract_inventory_equal': contract['dependencies'] == inventory['files'],
                      'sentinel_in_inventory': any(p['path'] == dep_path for p in inventory['files']),
                      'sentinel_in_contract': any(p['path'] == dep_path for p in contract['dependencies'])}
    native_checks = None
    if native is not None:
        config = load(cell / 'pa-output/run-config.json')
        started = load(cell / 'pa-output/H-started.json')
        bootstrap = load(cell / 'pa-output/H-created-A-bootstrap.json')
        readback = load(cell / 'pa-output/implementation-readback.json')
        raw_pins = load(cell / 'pa-output/raw-stream-pins.json')
        native_checks = {'native_return_equals_pre_janitor': native == load(cell / 'pa-output/pre-janitor-result.json'),
                         'implementation_unchanged_flag': readback['unchanged'],
                         'implementation_before_equals_after': readback['before'] == readback['after'],
                         'raw_hashes_match': {k: digest(cell / f'pa-output/roles.{k}.raw') == raw_pins[k]['sha256']
                                              and (cell / f'pa-output/roles.{k}.raw').stat().st_size == raw_pins[k]['bytes']
                                              for k in ('stdout', 'stderr')},
                         'H_boot_id': started['identity']['boot_id'], 'H_namespaces': started['identity']['namespaces'],
                         'H_getresuid': started['identity']['getresuid'],
                         'A_bootstrap_argv': bootstrap['argv'], 'A_bootstrap_identity': bootstrap['identity'],
                         'original_D': config['D'], 'original_issued_monotonic': config['deadline_document']['issued_monotonic'],
                         'bootstrap_observed_monotonic': bootstrap['creator']['observed_monotonic'],
                         'janitor': load(cell / 'pa-output/janitor.json')}
        for n, pin in readback['before'].items():
            assert digest(cell / 'pa' / n) == pin['sha256']
        if expected['mutation'] in ('wrong-D', 'fixture-D'):
            preserved = cell / 'authority/native-original-budget.json'
            native_checks['original_budget_preserved_byte_exact'] = preserved.read_bytes() == (cell / 'authority/original-deadline.json.before-negative-control').read_bytes()
            native_checks['PA_config_kept_original_D'] = config['D'] == load(preserved)['bounds'][0]['D']
    for name in programs:
        f = cell / 'control' / name
        if name == 'host-witness.py' and expected['mutation'] == 'wrong-launcher':
            f = f.with_name(f.name + '.before-negative-control')
        program_checks.append({'cell': cell.name, 'program': name, 'matches_preparation': digest(f) == digest(PREP / name)})
    for name, pin in load(cell / 'entry/static-selection.json')['pa_six'].items():
        program_checks.append({'cell': cell.name, 'program': 'pa/' + name, 'matches_static_bytes': digest(cell / 'pa' / name) == pin['sha256']})
    rows.append({'cell': expected['cell'], 'verdict': verdict, 'reason': reason, 'expected': expected,
                 'actual': actual, 'mutation_verified': mutation_ok, 'mutation_description': mutation_description,
                 'mutation_backups': backups, 'dependencies': dep_membership, 'native_checks': native_checks})

after = snapshot()
assert before == after, 'Input changed during audit; do not publish acceptance.'
assert len(rows) == 35 and all(r['mutation_verified'] for r in rows), [r['cell'] for r in rows if not r['mutation_verified']]
assert all(all(v for k, v in r.items() if k.startswith('matches_')) for r in program_checks)
counts = dict(collections.Counter(r['verdict'] for r in rows))
assert counts == {'FAIL': 2, 'PASS': 16, 'FALSE_HIT': 17}, counts
dump('INPUTS-BEFORE.json', before)
dump('INPUTS-AFTER.json', after)
dump('CELLS.json', rows)
dump('PROGRAM-BYTE-CHECKS.json', program_checks)
dump('AUDIT-SCOPE.json', {
    'auditor': '星驰 X98', 'utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
    'batch': str(BATCH), 'baseline': str(PREP / 'HOST-EXECUTION-PLAN-FINAL.json'),
    'counts': counts, 'gate': 'NOT_SATISFIED', 'input_snapshots_equal': True,
    'readable_input_file_count': sum(e['type'] == 'file' for e in before['entries'].values()),
    'unreadable_directory_count': len(before['unreadable_directories']),
    'candidate_imported_or_executed': False, 'witness_cells_run': False, 'go_run': False,
    'formal_chain_run': False, 'originals_chmod_chown_or_content_writes': False,
    'notes': ['atime 不作为不可变比较字段', 'm-evidence 读取 EACCES 已明确披露，不伪报直接验证不存在',
              '仅新建 X98 审计目录；不把归档 inode/mode 冒充运行时 pin',
              'FALSE_HIT 指只看 exit 会误判；不指控 CONTROL-RESULTS 自称语义验收通过']})

table = ['| 格 | 判定 | 预期 H/M | 实际 H/M | token 的实际执行收据层 |',
         '|---|---|---|---|---|']
for r in rows:
    e, a = r['expected'], r['actual']
    loc = '、'.join(a['expected_token_actual_receipt_locations']) or '未取得'
    expected_m = '—' if e['expected_nested_M_exit'] is None else str(e['expected_nested_M_exit'])
    actual_m = '—' if r['verdict'] == 'PASS' else '未取得'
    table.append(f"| {r['cell']} | {r['verdict']} | {e['expected_H_raw_exit']}/{expected_m} | {a['invocation']['real_exit']}/{actual_m} | {loc} |")
with (OUT / 'CELL-TABLE.md').open('x', encoding='utf-8') as f:
    f.write('\n'.join(table) + '\n')
print(json.dumps({'counts': counts, 'input_snapshots_equal': before == after,
                  'readable_files': sum(e['type'] == 'file' for e in before['entries'].values()),
                  'unreadable_directories': len(before['unreadable_directories']),
                  'program_byte_comparisons': len(program_checks), 'output': str(OUT)}, ensure_ascii=False))
