"""S432 non-Go lexical/text evidence only; never edits engineering files."""
import collections
import difflib
import hashlib
import json
import pathlib
import re
import stat
import subprocess

ROOT = pathlib.Path(__file__).resolve().parents[2]
OUT = ROOT / 'tasks/s432-evidence'
TARGET = 'native/app/markdown_image_reference_app_test.go'
BEFORE = OUT / 'before/markdown_image_reference_app_test.go'
before_bytes = BEFORE.read_bytes()
after_bytes = (ROOT / TARGET).read_bytes()
assert len(before_bytes) == 106256
assert hashlib.sha256(before_bytes).hexdigest() == 'bd3094c0cbd0307413590aa46c48f89adb08e01210054c7dc90dccab59e7655e'
before, after = before_bytes.decode(), after_bytes.decode()

TOKEN = re.compile(r'//[^\n]*|/\*[\s\S]*?\*/|"(?:\\[\s\S]|[^"\\])*"|`[^`]*`|\'(?:\\[\s\S]|[^\'\\])*\'|[A-Za-z_][A-Za-z_0-9]*|\d+|[^\s]')
def lex(source):
    result, stack, pairs = [], [], {}
    for match in TOKEN.finditer(source):
        value = match.group()
        if value.startswith(('//', '/*')):
            continue
        index = len(result)
        result.append((value, match.start(), match.end()))
        if value in ('(', '[', '{'):
            stack.append(index)
        elif value in (')', ']', '}'):
            assert stack, ('unmatched close', match.start())
            opening = stack.pop()
            assert result[opening][0] == {')': '(', ']': '[', '}': '{'}[value]
            pairs[opening] = index
    assert not stack, 'unclosed delimiters'
    return result, pairs

def values(source):
    return [item[0] for item in lex(source)[0]]

def line(source, offset):
    return source.count('\n', 0, offset) + 1

old_tokens, old_pairs = lex(before)
new_tokens, new_pairs = lex(after)
old_positions = {v[1]: i for i, v in enumerate(old_tokens)}
new_positions = {v[1]: i for i, v in enumerate(new_tokens)}
old_calls = list(re.finditer(r'(?m)^[ \t]*t\.Run\([^\n]*$', before))[1:]
new_blocks = list(re.finditer(r'(?m)^[ \t]*(\{) // Unnamed[^\n]*$', after))
assert len(old_calls) == len(new_blocks) == 11
assert [line(before, m.start()) for m in old_calls] == [886, 932, 1336, 1379, 1408, 1434, 1458, 1621, 1640, 1686, 1732]

specs = [
    ('O14', ['destination-stat', 'remove-stage', 'destination-stat-and-remove-stage']),
    ('O14', ['publish-unknown/clean', 'publish-unknown/stage-failure', 'publish-receipt-error/clean', 'publish-receipt-error/stage-failure', 'publish-receipt-error/final-failure']),
    ('O18', ['joint-positive-original-mount']),
    ('O18', ['joint-aba/' + x for x in ['operation', 'target', 'mount', 'input', 'policy']]),
    ('O18', ['joint-missing/' + x for x in ['coverage', 'coverage-operation', 'coverage-target', 'coverage-mount', 'coverage-input', 'coverage-policy', 'policy-lease', 'issue', 'current', 'watch', 'retire']]),
    ('O18', ['joint-payload-16MiB-1', 'joint-payload-16MiB+0', 'joint-payload-16MiB+1']),
    ('O18', ['joint-read-finished-policy-revoked-before-publication']),
    ('O22', ['real-view-success-duplicates']),
    ('O22', ['real-cancel-late-duplicates-and-successor']),
    ('O23', ['cancel-worker-and-held-result-barriers']),
    ('O23', ['deadline-at-boundary-late-completion-and-successor']),
]
cleanup_lines = {
    'for _, run := range f.provider.runs { run.stopWork() }',
    'f.a.Shutdown()', 'failureApp.Shutdown()', 'receiptApp.Shutdown()',
    'if err := os.RemoveAll(filepath.Dir(f.path)); err != nil { t.Fatal(err) }',
    'if err := os.RemoveAll(filepath.Dir(failurePath)); err != nil { t.Fatal(err) }',
    'if err := os.RemoveAll(filepath.Dir(receiptPath)); err != nil { t.Fatal(err) }',
}

def normalized_new_body(body, index):
    body = ''.join(s for s in body.splitlines(keepends=True) if s.strip() not in cleanup_lines)
    body = body.replace('failureApp, failureTab,', '_, failureTab,').replace('receiptApp, receiptTab,', '_, receiptTab,')
    if index == 5:
        body, count = re.subn(r'(?m)^([ \t]*)continue$', r'\1return', body)
        assert count == 1
    return body

old_spans, new_spans, mapping, scenes = [], [], [], []
for index, (old, new, (oracle, names)) in enumerate(zip(old_calls, new_blocks, specs)):
    old_open = old.start() + old.group().rfind('{')
    old_close_i = old_pairs[old_positions[old_open]]
    old_close = old_tokens[old_close_i][1]
    assert old_tokens[old_close_i + 1][0] == ')'
    new_open = new.start(1)
    new_close = new_tokens[new_pairs[new_positions[new_open]]][1]
    old_body = before[old_open + 1:old_close]
    new_body = after[new_open + 1:new_close]
    normalized_body = normalized_new_body(new_body, index)
    assert values(old_body) == values(normalized_body), ('scene assertion/body drift', index)
    assert ('a9AssetAppFixture(t, false)' in new_body) if index < 2 else ('f := a9NewJointFixture(t)' in new_body)
    assert 'Shutdown()' in new_body and 'os.RemoveAll' in new_body
    if index >= 2:
        assert 'for _, run := range f.provider.runs { run.stopWork() }' in new_body
    digest = hashlib.sha256(json.dumps(values(old_body), ensure_ascii=False, separators=(',', ':')).encode()).hexdigest()
    fatal_sites = len(re.findall(r'\bt\.Fatal(?:f|ln)?\s*\(', old_body))
    helper_sites = re.findall(r'\b(a9Assert\w+)\(', old_body)
    row = {'oracle': oracle, 'oldRunLine': line(before, old.start()), 'newBlockLine': line(after, new_open), 'newEndLine': line(after, new_close),
           'scenarioCountBefore': len(names), 'scenarioCountAfter': len(names), 'scenarioLabelsForEvidenceOnly': names,
           'bodyTokensPreserved': True, 'normalizedBodyTokenSHA256': digest,
           'originalDirectFatalCallSitesPerTemplate': fatal_sites, 'originalAssertionHelperCallsPerTemplate': helper_sites,
           'fixtureRebuiltInsideBlock': True, 'explicitTeardownAfterAssertions': True}
    mapping.append(row)
    for name in names:
        scenes.append({'number': len(scenes) + 1, 'oracle': oracle, 'formerSubtestLabelEvidenceOnly': name,
                       'oldRunLine': row['oldRunLine'], 'newBlockLine': row['newBlockLine'], 'assertionGroupPreserved': True,
                       'freshFixture': True, 'normalizedBodyTokenSHA256': digest})
    old_spans.append((old.start(), old_tokens[old_close_i + 1][2], old_body))
    new_spans.append((new.start(), new_close + 1, normalized_body))

def collapse(source, spans):
    for start, end, replacement in reversed(spans):
        source = source[:start] + replacement + source[end:]
    return source
assert values(collapse(before, old_spans)) == values(collapse(after, new_spans)), 'change outside approved wrappers/teardown/control flow'
assert len(scenes) == 33
assert dict(collections.Counter(row['oracle'] for row in scenes)) == {'O14': 8, 'O18': 21, 'O22': 2, 'O23': 2}

history_end = before.index('const a9AssetSource')
assert before[:history_end] == after[:history_end]
assert re.findall(r'\bt\.Run\s*\(', after) == ['t.Run(']
assert not re.search(r'\b(?:Run|RunTests|RunBenchmarks|Parallel|Skip|Skipf|SkipNow)\s*\(', after[history_end:])
assert re.findall(r'(?m)^func .*', before) == re.findall(r'(?m)^func .*', after), 'function declaration drift'

plan = json.loads((ROOT/'tasks/s381-a9-refresh-20261129/batches.json').read_text())
assert (plan['total_identities'], plan['top_level'], plan['nested'], plan['registered'], plan['go_executed']) == (33, 33, 0, False, False)
identities = [i for batch in plan['batches'] for i in batch['identities']]
assert len(identities) == 33
identity_rows = []
for identity in identities:
    source = (ROOT/identity['source_file']).read_text()
    names = re.findall(r'(?m)^func (TestA9\w+)\(t \*testing\.T\)', source)
    expected = [i['name'] for i in identities if i['source_file'] == identity['source_file']]
    assert names == expected
    assert not identity['registered'] and identity['actual_terminal'] == 'NOT_RUN' and identity['nested'] == []
    start = source.index('func ' + identity['name'] + '(')
    opening = source.index('{', start)
    ts, ps = lex(source)
    pos = {x[1]: n for n, x in enumerate(ts)}
    closing = ts[ps[pos[opening]]][1]
    assert not re.search(r'\.\s*Run\s*\(', source[opening:closing])
    assert not any(i['name'] in source[opening:closing] for i in plan['a8_forbidden_identities'])
    identity_rows.append({'oracle': identity['oracle_id'], 'name': identity['name'], 'sourceFile': identity['source_file'],
                          'line': line(source, start), 'registration': 'NOT_REGISTERED', 'execution': 'NOT_RUN', 'nested': 0})
app_names = re.findall(r'(?m)^func (TestA9\w+)\(', after)
assert len(app_names) == 16 and app_names == re.findall(r'(?m)^func (TestA9\w+)\(', before)

baseline = json.loads((OUT/'before-manifest.json').read_text())
after_manifest = []
for row in baseline['files']:
    path = ROOT/row['path']; raw = path.read_bytes(); info = path.lstat()
    current = {'path': row['path'], 'bytes': len(raw), 'sha256': hashlib.sha256(raw).hexdigest(),
               'regular': stat.S_ISREG(info.st_mode), 'symlink': path.is_symlink(), 'nlink': info.st_nlink}
    assert current['regular'] and not current['symlink'] and current['nlink'] == 1
    current['changed'] = (current['bytes'], current['sha256']) != (row['bytes'], row['sha256'])
    assert current['changed'] == (row['path'] == TARGET), ('protected image drift', row['path'])
    after_manifest.append(current)

check = subprocess.run(['git', 'diff', '--check', '--', TARGET], cwd=ROOT, text=True, capture_output=True)
assert check.returncode == 0, check.stdout + check.stderr
(OUT/'whitespace-check.txt').write_text('git diff --check -- ' + TARGET + '\nexit=' + str(check.returncode) + '\nstdout=' + check.stdout + '\nstderr=' + check.stderr + '\n')
full_diff = ''.join(difflib.unified_diff(before.splitlines(keepends=True), after.splitlines(keepends=True), fromfile='a/'+TARGET, tofile='b/'+TARGET))
(OUT/'full.diff').write_text(full_diff)
(OUT/'after').mkdir(exist_ok=True)
(OUT/'after/markdown_image_reference_app_test.go').write_bytes(after_bytes)
(OUT/'after-manifest.json').write_text(json.dumps(after_manifest, ensure_ascii=False, indent=2)+'\n')
(OUT/'scene-mapping.json').write_text(json.dumps({'templates': mapping, 'scenarios': scenes}, ensure_ascii=False, indent=2)+'\n')
report = {'kind': 'STATIC_ONLY_NOT_GO_VALIDATION', 'task': 'S432', 'reviewer': 'X148', 'review': 'continuation',
          'scopeChanged': [TARGET], 'preflight12Of12Matched': True, 'protected11Of11Unchanged': True,
          'wholeFileTokensEquivalentAfterExplicitNormalization': True,
          'normalizations': ['remove exactly 11 subtest call wrappers versus ordinary block braces', 'remove only explicit end-of-scene stopWork/Shutdown/RemoveAll teardown',
                             'bind formerly discarded O14 App values for cleanup', 'payload overflow: subtest-local return becomes enclosing-loop continue'],
          'historyPrefixByteIdentical': True, 'historyPrefixBytes': len(before[:history_end].encode()),
          'historyPrefixSHA256': hashlib.sha256(before[:history_end].encode()).hexdigest(),
          'a9RunSitesBefore': 11, 'a9RunSitesAfter': 0, 'historyRunSitesBeforeAndAfter': 1,
          'scenarioGroupsBefore': 33, 'scenarioGroupsAfter': 33, 'groupsByOracle': {'O14': 8, 'O18': 21, 'O22': 2, 'O23': 2},
          'topLevelA9AllFiles': 33, 'topLevelAppBeforeAndAfter': 16, 'appNameOrderUnchanged': True,
          'noAddedFunctionOrHelperDeclaration': True, 'all33A9BodiesHaveZeroRunCalls': True,
          'appIdentities': [i for i in identity_rows if i['sourceFile'] == TARGET], 'allA9Identities': identity_rows,
          'noGoGofmtTestVetBuildWorkerInvoked': True, 'identityRegistrationChanged': False,
          'whitespaceCheckExit': check.returncode,
          'limitation': 'Python lexical/text/delimiter comparison only; not a Go parser, compiler, runtime test, or independent acceptance.'}
(OUT/'static-checks.json').write_text(json.dumps(report, ensure_ascii=False, indent=2)+'\n')
print(json.dumps({'status': 'STATIC_COMPARISON_PASS_NOT_GO_VALIDATION', 'groups': len(scenes), 'mappings': [{k:r[k] for k in ['oracle','oldRunLine','newBlockLine','newEndLine','scenarioCountAfter','originalDirectFatalCallSitesPerTemplate']} for r in mapping],
                  'topLevelA9': 33, 'topLevelApp': 16, 'a9RunSites': 0, 'protectedFilesUnchanged': 11,
                  'afterBytes': len(after_bytes), 'afterSHA256': hashlib.sha256(after_bytes).hexdigest()}, indent=2))
