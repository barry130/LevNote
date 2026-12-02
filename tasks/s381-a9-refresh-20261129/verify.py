#!/usr/bin/env python3
"""Read-only S381 preparation verification. Prints JSON; invokes no subprocess/Go."""
from pathlib import Path
import hashlib
import json
import re
import stat
import datetime

ROOT = Path(__file__).resolve().parents[2]
PACK = Path(__file__).resolve().parent
checks = []


def check(name, condition, detail=None):
    checks.append({'check': name, 'pass': bool(condition), 'detail': detail})


def load(path):
    return json.loads(path.read_text(encoding='utf-8'))


def resolve(path):
    p = Path(path)
    return p if p.is_absolute() else ROOT / p


def current(path):
    p = resolve(path)
    try:
        info = p.lstat()
    except FileNotFoundError:
        return {'exists': False, 'type': 'absent', 'bytes': None, 'sha256': None}
    result = {'exists': True, 'type': 'regular' if stat.S_ISREG(info.st_mode) else 'symlink' if stat.S_ISLNK(info.st_mode) else 'other', 'bytes': info.st_size, 'nlink': info.st_nlink, 'dev': info.st_dev, 'ino': info.st_ino}
    if stat.S_ISREG(info.st_mode):
        result['sha256'] = hashlib.sha256(p.read_bytes()).hexdigest()
    return result


def equivalent(a, b):
    return all(a.get(k) == b.get(k) for k in ['exists', 'type', 'bytes', 'sha256'])


batches = load(PACK / 'batches.json')
live = load(PACK / 'live-pins.json')
inputs = load(PACK / 'inputs.json')
original = load(resolve(batches['source_oracle']))
s328 = load(ROOT / '.localtools/bodhi-continuation/a10a11-firstbatch-20261128/INPUTS-AND-DOMAINS.json')
all_files = [x for b in batches['batches'] for x in b['files']]
all_ids = [x for b in batches['batches'] for x in b['identities']]
check('batch_file_distribution', [len(x['files']) for x in batches['batches']] == [3, 2, 3, 2])
check('batch_identity_distribution', [len(x['identities']) for x in batches['batches']] == [4, 6, 16, 7])
check('10_unique_paths', len(all_files) == len({x['path'] for x in all_files}) == 10)
check('scope_exact_s328_order_and_operations', [(x['path'], x['operation']) for x in all_files] == [(x['path'], x['operation']) for x in s328['a9_source_scope']])
check('7_modify_3_create_only', [sum(x['operation'] == name for x in all_files) for name in ['modify', 'create-only']] == [7, 3])
check('33_unique_full_keys', len(all_ids) == len({x['key'] for x in all_ids}) == 33)
check('33_original_oracles_preserved', all({k: x[k] for k in old if k != 'status'} == {k: old[k] for k in old if k != 'status'} for x, old in zip(all_ids, original['identities'])) and len(all_ids) == len(original['identities']))
check('oracle_numbers_exact_and_sequential', [x['oracle_id'] for x in all_ids] == ['O%02d' % n for n in range(1, 34)])
check('zero_new_subtests', all(x['level'] == 'top-level' and x['parent'] is None and x['nested'] == [] for x in all_ids))
check('all_unregistered_not_run', not batches['registered'] and not batches['go_executed'] and all(not x['registered'] and x['actual_terminal'] == 'NOT_RUN' for x in all_ids))
check('identity_source_file_in_own_batch', all(x['source_file'] in {f['path'] for f in b['files']} for b in batches['batches'] for x in b['identities']))
check('no_h9_h10_inclusion', not batches['optional_H9_10_included'])
for f in all_files:
    now = current(f['path'])
    check('current_target:' + f['path'], equivalent(f['live'], now), now)
    if f['operation'] == 'create-only':
        check('lstat_absent:' + f['path'], not now['exists'])
    else:
        check('regular_nonhardlinked:' + f['path'], now['type'] == 'regular' and now['nlink'] == 1)
check('all_targets_freshly_equal_old_content_or_absence', all(x['same_content_or_absence'] for x in all_files))
ro_changes = [x['path'] for x in live['read_only_dependencies'] if not x['same_content_or_absence']]
check('only_direct_readonly_change_editor', ro_changes == ['native/ui/editor/editor.go'])
check('readonly_dependency_count', len(live['read_only_dependencies']) == 26, len(live['read_only_dependencies']))
old_count = len(live['product_files']) - sum(x['state'] == 'new' for x in live['historical_delta']) + sum(x['state'] == 'deleted' for x in live['historical_delta'])
check('563_live_548_old', len(live['product_files']) == 563 and old_count == 548)
check('27_delta_12_changed_15_new_0_deleted', [sum(x['state'] == name for x in live['historical_delta']) for name in ['changed', 'new', 'deleted']] == [12, 15, 0])
for s in inputs['sources']:
    check('source_material_unchanged:' + s['path'], equivalent(s, current(s['path'])))
for fixture in batches['fixture_pins']:
    location = resolve(str(Path(batches['source_oracle']).parent / fixture['path']))
    now = current(str(location))
    check('fixture:' + fixture['path'], now.get('bytes') == fixture['bytes'] and now.get('sha256') == fixture['sha256'], now)
for f in ['parse.go', 'complex_shapes_test.go', 'drawio_shapes_test.go']:
    p = ROOT / ('native/modules/graphview/' if f == 'drawio_shapes_test.go' else 'native/formats/drawio/') / f
    check('s378_exact_after:' + f, p.read_bytes() == (ROOT / 'tasks/s378-evidence' / (f + '.after')).read_bytes())
forbidden = batches['a8_forbidden_identities']
check('a8_forbidden_9_unique', len(forbidden) == len({x['key'] for x in forbidden}) == 9)
check('a8_distribution_3_app_6_scene', [sum(x['package'] == p for x in forbidden) for p in ['levnote.local/native/app', 'levnote.local/native/modules/graphview']] == [3, 6])
for x in forbidden:
    check('a8_still_declared_once:' + x['key'], len(re.findall(r'^func\s+' + re.escape(x['name']) + r'\s*\(', resolve(x['source_file']).read_text(), re.M)) == 1)
check('a9_no_static_declaration_collision', not live['a9_existing_identity_declaration_collisions'])
commands = (PACK / 'execution-and-review.md').read_text()
for x in all_ids:
    check('command_named:' + x['oracle_id'], x['name'] in commands)
check('commands_exclude_named_a8_list', all(x['key'] in commands for x in forbidden))
for fragment in ['-vet=off', '-p=1', '-parallel=1', './app/ ./cmd/... ./core/... ./formats/... ./modules/... ./ui/...', '/tmp/levnote-native-go.slot.lock', 'test→review→vet→review→build', 'UNASSIGNED']:
    check('execution_discipline:' + fragment, fragment in commands)
report = (ROOT / 'tasks/s381-result.md').read_text()
check('first_paragraph_status_differences_missing', all(x in report.split('\n\n')[0] for x in ['刷新已完成', 'S328', '仍缺', 'HOLD']))
for fragment in ['S382', 'S241', 'X85', 'X86', 'HOLD', '宿主']:
    check('report_boundary:' + fragment, fragment in report)
for p in [ROOT / 'tasks/s381-result.md', *PACK.glob('*.md')]:
    for target in re.findall(r'\]\((/[^)]+)\)', p.read_text()):
        # Future manifest/result are created directly after the first verification.
        if Path(target).name in ['manifest.json', 'verification.json'] and not Path(target).exists():
            continue
        check('local_link:' + target, Path(target).exists())
actual_products = []
for rr in live['six_roots']:
    actual_products.extend(str(p.relative_to(ROOT)) for p in (ROOT / 'native' / rr).rglob('*') if p.is_file() or p.is_symlink())
check('six_root_membership_unchanged_since_observation', sorted(actual_products) == sorted(x['path'] for x in live['product_files']))
drifts = []
for x in live['product_files']:
    n = current(x['path'])
    if not equivalent(x, n):
        drifts.append({'path': x['path'], 'observation': x, 'now': n})
# Concurrent writers are recorded as drift; no actor or write operation is inferred.
check('product_content_matches_observation', not drifts, drifts)
for x in live['tools_and_manifests']:
    check('tool_pair_or_manifest_unchanged:' + x['path'], equivalent(x, current(x['path'])))
manifest_path = PACK / 'manifest.json'
manifest_checked = manifest_path.exists()
if manifest_checked:
    manifest = load(manifest_path)
    for x in manifest['files']:
        n = current(x['path'])
        check('sealed_artifact:' + x['path'], n.get('bytes') == x['bytes'] and n.get('sha256') == x['sha256'])
print(json.dumps({'schema': 's381-readonly-verification-v1', 'checked_at': datetime.datetime.now(datetime.timezone.utc).isoformat(), 'status': 'STATIC_MATERIAL_CHECK_PASS' if all(x['pass'] for x in checks) else 'NEEDS_REVIEW', 'checks_pass': sum(x['pass'] for x in checks), 'checks_fail': sum(not x['pass'] for x in checks), 'go_executed': False, 'product_tests_run': 0, 'implementation_authorized': False, 'manifest_checked': manifest_checked, 'product_drifts': drifts, 'checks': checks}, ensure_ascii=False, indent=2))
