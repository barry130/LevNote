#!/usr/bin/env python3
"""Read-only S373 document/source inventory verifier. No Go, CI or product run.

Run from any directory: python3 -B /absolute/path/to/verify.py
Before creating the three B03 targets only: add --preseal. Deferred targets
are explicitly listed, not represented as checked links or a final seal.
Prints a JSON receipt to stdout; never creates or rewrites an evidence file.
This is an integrity/document check, not independent review or release approval.
"""
import collections
import copy
import datetime
import hashlib
import json
import pathlib
import re
import stat
import sys
import zipfile

OUT = pathlib.Path(__file__).resolve().parent
ROOT = OUT.parents[1]
checks = []
PRESEAL = sys.argv[1:] == ['--preseal']

def read(name):
    return json.loads((OUT / name).read_text())

def path(p):
    p = pathlib.Path(p)
    return p if p.is_absolute() else ROOT / p

def digest(p):
    p = path(p)
    s = p.lstat()
    if not stat.S_ISREG(s.st_mode):
        raise ValueError('Nonregular file: ' + str(p))
    h = hashlib.sha256()
    with p.open('rb') as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b''):
            h.update(chunk)
    return {'bytes': s.st_size, 'sha256': h.hexdigest(), 'mode': oct(stat.S_IMODE(s.st_mode)), 'mtime_ns': s.st_mtime_ns, 'device': s.st_dev, 'inode': s.st_ino, 'nlink': s.st_nlink}

def equals(a, b):
    return a.get('sha256') is not None and a.get('bytes') == b.get('bytes') and a.get('sha256') == b.get('sha256')

def check(name, ok, detail=None):
    checks.append({'id': name, 'passed': bool(ok), 'detail': detail})

def witness_matches(w):
    lines = path(w['path']).read_text(errors='replace').splitlines()
    return lines[w['line'] - 1] == w.get('text', w.get('excerpt'))

def version_contract(chains, derived, physical=False):
    ids = [d['id'] for d in derived]
    if len(ids) != len(set(ids)):
        return False
    expected = set()
    for c in chains:
        if c['derived_source_id'] not in ids:
            return False
        if c['family'] == 'CLDR' and c['version'] == '48.2.0' and c['derived_source_id'] != 'L-D09':
            return False
        if c['family'] == 'CLDR' and c['version'] == '32' and c['derived_source_id'] != 'L-D04':
            return False
        for m in c['observed_members']:
            k = (c['family'], c['version'], m['path'])
            if k in expected or not equals(m['pin'], m['reference_observed']):
                return False
            expected.add(k)
            if physical:
                if not equals(digest(m['reference_observed']['path']), m['pin']):
                    return False
                for w in m['witnesses']:
                    ls = path(TREE + '/' + m['path']).read_text().splitlines()
                    if ls[w['line'] - 1] != w['text']:
                        return False
    if physical and expected != observed_versions():
        return False
    return True

def observed_versions():
    """Explicit local declarations only; not external release verification."""
    found = set()
    for base in ['native/vendor/github.com/egoist/mygo/i18n', 'native/vendor/golang.org/x/text', 'native/vendor/github.com/go-text/typesetting/internal/unicodedata']:
        for p in path(TREE + '/' + base).rglob('*.go'):
            text = p.read_text(errors='replace')
            rel = str(p.relative_to(path(TREE)))
            for ver in set(re.findall(r'CLDRVersion\s*=\s*"([^"]+)"', text) + re.findall(r'from CLDR ([0-9]+(?:\.[0-9]+)*)', text)):
                found.add(('CLDR', ver, rel))
            for ver in set(re.findall(r'Unicode version:\s*([0-9.]+)', text)):
                found.add(('Unicode', ver, rel))
    rel = 'native/vendor/golang.org/x/net/publicsuffix/table.go'
    for ver in re.findall(r'git revision ([0-9a-f]{40})', path(TREE + '/' + rel).read_text()):
        found.add(('PSL', ver, rel))
    return found

try:
    inputs = read('inputs.json')
    src = read('source-register.json')
    pkg = read('package-register.json')
    opened = read('open-items.json')
    TREE = inputs['protected_tree']
    before = inputs['protected_inputs']
    protected_mismatches = []
    for p in before:
        now = digest(p['path'])
        if any(now[k] != p[k] for k in ['bytes', 'sha256', 'mode', 'mtime_ns', 'device', 'inode', 'nlink']):
            protected_mismatches.append(p['path'])
    check('immutable-inputs-identity-and-content', not protected_mismatches, {'count': len(before), 'mismatches': protected_mismatches})
    expected_tree = {p['path'] for p in before if p['path'].startswith(TREE + '/')}
    actual_tree = {str(p.relative_to(ROOT)) for p in path(TREE).rglob('*') if p.is_file()}
    check('A7-reference-tree-exact-member-set', actual_tree == expected_tree, {'before': len(expected_tree), 'after': len(actual_tree), 'missing': sorted(expected_tree-actual_tree), 'extra': sorted(actual_tree-expected_tree)})

    allowed = {path(p['path']) for p in inputs['output_before']}
    actual_outputs = set(OUT.iterdir())
    check('new-files-create-only-no-hardlinks', all(p.is_file() and not p.is_symlink() and p.stat().st_nlink == 1 for p in actual_outputs) and actual_outputs <= allowed and all(p['state'] == 'ABSENT' for p in inputs['output_before']), {'output_count_at_check': len(actual_outputs), 'outputs': sorted(p.name for p in actual_outputs)})
    batches = inputs['batches']
    check('batch-lists-disjoint-and-at-most-ten', all(b['count'] == len(b['paths']) and b['count'] <= 10 for b in batches) and sum(b['count'] for b in batches) == len(inputs['output_before']) and len({p for b in batches for p in b['paths']}) == len(inputs['output_before']), [{'id': b['id'], 'count': b['count']} for b in batches])
    check('sufficiency-and-production-selection-stay-open', src['license_sufficiency'] == pkg['license_sufficiency'] == opened['license_sufficiency'] == 'NOT_DETERMINED' and src['sufficiency_accepted'] is False and src['final_selected_source'] is None and pkg['final_selected_package'] is None and pkg['future_payload_count'] is None and pkg['future_manifest_hash'] is None)

    ms = src['modules']
    check('module-versions-and-license-copies-per-module', len(ms) == 6 and len({m['module'] for m in ms}) == 6 and all(m['reference_matches_registered'] and m['workspace_copy_byte_equal'] and len(m['version_witnesses']) == 2 and all(witness_matches(w) for w in m['version_witnesses']) and equals(digest(m['source_license']), m['source_pin']) and equals(digest(m['copy']), m['copy_pin']) for m in ms))
    check('Go-license-origin-and-copy', equals(digest(src['go_runtime']['source']), src['go_runtime']['source_pin']) and equals(digest(src['go_runtime']['copy']), src['go_runtime']['copy_pin']), 'Go toolchain not executed; local license identity only.')

    native = src['reference_native_members']
    old_inventory = json.loads(path(native[0]['prior_inventory']['path']).read_text())
    old_by_path = {m['path']: m for m in old_inventory['members']}
    bad_native = [m['path'] for m in native if not equals(digest(m['reference_observed']['path']), m) or not equals(m, old_by_path[m['path']]) or not m['prior_pin_matches']]
    check('native-inventory-every-member-and-source-pointer', len(native) == len({m['path'] for m in native}) == len(old_by_path) and {m['path'] for m in native} == set(old_by_path) and not bad_native, {'count': len(native), 'mismatches': bad_native})
    check('native-each-row-has-origin-and-explicit-membership-boundary', all(m['origin']['kind'] and m['prior_inventory']['pointer'] and m['origin']['sufficiency'] == 'NOT_DETERMINED' and m['origin']['final_compile_link_distribution_membership'] == 'NOT_ESTABLISHED' for m in native))
    check('four-local-version-chains-exact-member-binding', version_contract(src['version_chains'], src['derived_sources'], True), {'chains': len(src['version_chains']), 'member_bindings': sum(len(c['observed_members']) for c in src['version_chains']), 'scan_scope': 'MyGo i18n + x/text CLDR const/header; typesetting unicodedata Unicode version header; PSL table revision; immutable local reference files only.'})
    d9 = next(d for d in src['derived_sources'] if d['id'] == 'L-D09')
    check('CLDR-48.2.0-separate-materials-and-NOT_DETERMINED', d9['license_review']['derived_data_license'] == 'NOT_DETERMINED' and d9['license_review']['sufficiency_accepted'] is False and len(d9['members']) == 3 and {m['id'] for m in d9['materials_required']} == {f'M09-{i:02}' for i in range(1,6)} and all(m['status'] == 'NOT_COLLECTED_REVIEW_OPEN' for m in d9['materials_required']) and all(m['registered_pin_matches_reference'] and all(path(TREE+'/'+m['path']).read_text().splitlines()[w['line']-1] == w['text'] for w in m['header_witnesses']) for m in d9['members']))
    negative = []
    cs, ds = src['version_chains'], src['derived_sources']
    negative.append(('delete-L-D09', not version_contract(cs, [d for d in ds if d['id'] != 'L-D09'])))
    duplicate = copy.deepcopy(ds); duplicate.append(copy.deepcopy(duplicate[0]))
    negative.append(('duplicate-source-id', not version_contract(cs, duplicate)))
    wrong = copy.deepcopy(cs); next(c for c in wrong if c['family']=='CLDR' and c['version']=='48.2.0')['derived_source_id']='L-D04'
    negative.append(('borrow-CLDR32-record', not version_contract(wrong, ds)))
    bad = copy.deepcopy(cs); bad[0]['observed_members'][0]['pin']['sha256'] = '0'*64
    negative.append(('member-hash-tamper', not version_contract(bad, ds)))
    missing = copy.deepcopy(cs); missing[0]['observed_members'].pop()
    negative.append(('missing-version-member', not version_contract(missing, ds, True)))
    missingboth = [c for c in cs if c['derived_source_id'] != 'L-D09']
    negative.append(('delete-record-and-version-index', not version_contract(missingboth, [d for d in ds if d['id']!='L-D09'], True)))
    check('six-in-memory-version-controls-rejected', all(ok for _,ok in negative), [{'case': n, 'rejected': ok} for n,ok in negative])

    embed = src['embed_expansion']
    check('embed-expansions-per-member-and-directive', all(e['witnesses'] and all(witness_matches(w) for w in e['witnesses']) and all(m['prior_pin_matches'] and equals(digest(m['reference_observed']['path']), m) for m in e['members']) for e in embed), {'directives': len(embed), 'expanded_members': sum(len(e['members']) for e in embed), 'platform_reachability_proved': False})
    icons = src['inline_workbench_icons']
    icontext = path(TREE+'/native/app/workbench_icons.go').read_text()
    iconok = True
    for i in icons:
        match = re.search(r'\b'+re.escape(i['name'])+r'\s*=\s*workbenchSVG\(`([^`]*)`\)', icontext)
        iconok &= bool(match) and hashlib.sha256(match[1].encode()).hexdigest() == i['body_sha256'] and len(match[1].encode()) == i['body_bytes']
    check('inline-SVG-bodies-exact-not-authorship', iconok and len({i['name'] for i in icons}) == len(icons), {'count': len(icons), 'provenance': 'NOT_DETERMINED'})
    fixtures = src['fixture_example_capture_members']
    check('fixture-example-capture-list-per-member', all(m['prior_pin_matches'] and equals(digest(m['reference_readback']['path']), m) and m['author_or_upstream_proof'] == 'NOT_DETERMINED' for m in fixtures), {'count': len(fixtures), 'literal-fixtures-exhaustive-origin-proof': False})

    patchok = True
    for p in src['patches']:
        text = path(TREE+'/'+p['path']).read_text()
        observed = set(re.findall(r'^diff --git a/[^\n]+ b/([^\n]+)$', text, re.M))
        patchok &= equals(digest(TREE+'/'+p['path']), p['pin']) and observed == set(p['changed_paths']) and all(equals(digest(m['reference']['path']), m['reference']) for m in p['member_readback'])
    check('three-patches-exact-diff-paths-and-file-pins', patchok and len(src['patches']) == 3)
    sets = []
    for m in src['patch_manifests']:
        sets.append({v['path'] for v in m['members']})
        check('patch-manifest-'+pathlib.Path(m['path']).name, equals(digest(TREE+'/'+m['path']), m['pin']) and all(digest(e['reference_readback']['path'])['sha256'] == e['expected_sha256'] for e in m['members']), {'members': len(m['members'])})
    check('patch-manifests-disjoint', len(sets)==2 and not (sets[0]&sets[1]), {'union_count': len(set.union(*sets)), 'intersection': sorted(sets[0]&sets[1])})

    historical = src['historical_capability_sources']
    check('historical-source-correspondence-per-file', all(m['prior_reference_pin_matches'] and equals(digest(m['reference_readback']['path']), m['candidate']) for m in historical), {'files': len(historical), 'same_as_first_batch': sum(equals(m['reference_readback'], m['historical_batch1_final']) for m in historical), 'workspace_same_as_reference_at_B01': sum(m['workspace_same_bytes_as_reference'] for m in historical)})
    lines = path('.localtools/bodhi-continuation/validation-2-live/run7/test.json').read_text().splitlines()
    events = [json.loads(line) for line in lines]
    identities = []
    runok = True
    for group in src['historical_groups']:
        for t in group['tests']:
            identities.append(t['package']+'::'+t['test'])
            for a in ['run','pass']:
                selected = [e for e in events if e.get('Package')==t['package'] and e.get('Test')==t['test'] and e.get('Action')==a]
                runok &= len(selected)==1
            for e in t['events']:
                item=events[e['line']-1]
                runok &= item.get('Package')==t['package'] and item.get('Test')==t['test'] and item.get('Action')==e['action'] and item.get('Time')==e['time']
    check('run7-historical-36-named-RUN-PASS-readback', runok and len(identities)==36 and len(set(identities))==36, {'identities': identities, 'new_go_execution': False})
    task130 = src['task130_record']
    ls = path(task130['path']).read_text().splitlines()
    oldok = equals(digest(task130['path']), task130['pin'])
    for t in task130['selected']:
        for e in t['events']:
            j=json.loads(ls[e['line']-1]); oldok &= j.get('Action')==e['action'] and j.get('Package')==t['package'] and j.get('Test')==t['test']
    check('Task130-three-historical-field-search-identities', oldok and len(task130['selected'])==3)

    zip_results = []
    zipok = True
    for a in pkg['archives']:
        zipok &= equals(digest(a['archive']['path']), a['archive'])
        with zipfile.ZipFile(path(a['archive']['path'])) as z:
            files = [e for e in z.infolist() if not e.is_dir()]
            reg = {m['archive_member_path']:m for m in a['members']}
            mfinfo = next(e for e in files if e.filename.endswith('/release-manifest.json'))
            mf = json.loads(z.read(mfinfo))
            by = {e['path']:e for e in mf['files']}
            paths = [e.filename for e in files]
            valid = len(paths)==len(set(paths)) and set(paths)==set(reg) and len(by)==len(mf['files']) and mf['excludes']==['release-manifest.json']
            relatives = set()
            for e in files:
                data=z.read(e); m=reg[e.filename]; h=hashlib.sha256(data).hexdigest()
                valid &= m['bytes']==len(data)==e.file_size and m['sha256']==h and m['source']['archive_sha256']==a['archive']['sha256']
                if m['path']!='release-manifest.json':
                    relatives.add(m['path']); expected=by.get(m['path'],{})
                    valid &= expected.get('size')==len(data) and expected.get('sha256')==h and m['manifest_match'] is True
            valid &= relatives==set(by) and a['manifest_matches_every_payload'] is True
            zipok &= valid
            zip_results.append({'archive':a['archive']['path'],'members':len(files),'payloads':len(by),'passed':bool(valid)})
    check('every-historical-ZIP-member-bytes-hash-manifest-set', zipok and len(zip_results)==7, zip_results)
    copyrows = pkg['current_static_copy_contract']
    check('fourteen-static-copy-mappings-individually-sourced', len(copyrows)==14 and len({m['destination'] for m in copyrows})==14 and all(m['mapping_evidence'] and all(witness_matches(w) for w in m['mapping_evidence']) and equals(digest(m['source_path']), m['source_observed']) for m in copyrows), 'Current contract only; not generation or legal approval.')
    check('third-patch-and-manifests-only-candidates', len(pkg['additional_source_candidates'])==3 and all(not e['selected'] and e['actual_future_member_bytes'] is None and e['actual_future_member_sha256'] is None and equals(digest(e['source']['path']),e['source']) for e in pkg['additional_source_candidates']))
    check('all-nine-A16-final-gates-remain-open', {i['id'] for i in opened['items']}=={f'A16-{i:02}' for i in range(1,10)} and all(i['status']=='OPEN_NOT_CLOSED_BY_S373' for i in opened['items']))

    broken = []
    deferred = []
    link_count = 0
    b03_targets = {ROOT/'tasks/s373-result.md', OUT/'verification.json', OUT/'artifact-manifest.json'}
    for name in ['HANDOFF.md','CAPABILITY-CROSSWALK.md','LICENSES-AND-SOURCES.md','PACKAGE-SOURCES.md']:
        text=(OUT/name).read_text()
        for target in re.findall(r'\]\(([^)]+)\)',text):
            if re.match(r'^(https?://|#)',target): continue
            target=target.split('#',1)[0]; link_count+=1
            if not (OUT/target).exists():
                if PRESEAL and (OUT/target).resolve() in b03_targets:
                    deferred.append({'document':name,'target':target,'state':'NEXT_BATCH_NOT_YET_CREATED_NOT_CHECKED'})
                else:
                    broken.append({'document':name,'target':target})
    check('new-entry-and-crosswalk-local-links', not broken, {'observed_existing':link_count-len(deferred)-len(broken),'broken':broken,'explicitly_deferred_B03_targets':deferred,'limits':'Inline local link existence only; no fragments, remote requests or semantic approval. --preseal permits only three declared next-batch targets to remain absent; default final mode permits none.'})

    optional_manifest = OUT/'artifact-manifest.json'
    if optional_manifest.exists():
        seal=json.loads(optional_manifest.read_text())
        check('S373-artifact-manifest-readback', all(equals(digest(m['path']),m) for m in seal['members']) and seal['excludes']==['tasks/s373-a16-20261129/artifact-manifest.json'], 'Manifest does not hash itself; this run does not write or replace the sealed receipt.')
    elif not PRESEAL:
        check('S373-artifact-manifest-readback', False, 'Final mode requires the actual sealed artifact manifest.')

    live_drift=[]
    for m in native:
        try:
            current=digest(m['path'])
            if not equals(current,m['workspace_observed']):live_drift.append(m['path'])
        except FileNotFoundError:
            if m['workspace_observed'].get('status')!='MISSING':live_drift.append(m['path'])
    result={'schema':'s373-a16-readonly-verification-v1','phase':'PRESEAL' if PRESEAL else 'FINAL_READONLY','recorded_at_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status':'PASS' if all(c['passed'] for c in checks) else 'FAIL','passed':sum(c['passed'] for c in checks),'total':len(checks),'explicitly_deferred_B03_targets':deferred,'scope':'Document and per-member static integrity checks only; S373 self-check, independent X review still pending; no legal, A7, A17/L5, Windows, CI or release approval.','checks':checks,'workspace_changes_since_B01_snapshot':live_drift,'workspace_observation_limit':'Changes by other slices do not rewrite frozen reference history; rebind to selected source before final use.','goals_report_archive':'HOST_COPY_REQUIRED_OUTSIDE_WRITABLE_ROOT','production_signing_or_formal_execution':False}
except Exception as e:
    result={'schema':'s373-a16-readonly-verification-v1','recorded_at_utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'status':'ERROR','checks':checks,'error':type(e).__name__+': '+str(e),'scope':'Verifier failure; not a product execution.'}

print(json.dumps(result,ensure_ascii=False,indent=2))
sys.exit(0 if result['status']=='PASS' else 1)
