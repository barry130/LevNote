"""Create A13 development evidence only; never edit product source."""
import datetime
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[2]
OUT = Path(__file__).resolve().parent
COPY = ROOT / '.localtools/bodhi-continuation/s369-a13-dev-20261129'
PACK = ROOT / '.localtools/bodhi-continuation/a13-execpack-20261127'

def digest(p):
    return hashlib.sha256(p.read_bytes()).hexdigest()

def emit(name, value):
    with (OUT / name).open('x') as f:
        json.dump(value, f, ensure_ascii=False, indent=2)
        f.write('\n')

spec = json.loads((PACK / 'TEST-REGISTRY.json').read_bytes())
before = json.loads((OUT / 'before.json').read_bytes())
copied = []
for entry in before['files']:
    p = ROOT / entry['path']
    assert digest(p) == entry['sha256'], p
    q = COPY / entry['path']
    if q.exists():
        assert digest(q) == entry['sha256'], q
        assert (p.stat().st_dev, p.stat().st_ino) != (q.stat().st_dev, q.stat().st_ino), q
        copied.append({'path': entry['path'], 'sha256': digest(q), 'bytes': q.stat().st_size,
                       'device': q.stat().st_dev, 'inode': q.stat().st_ino,
                       'mode': oct(q.stat().st_mode & 0o777)})

new = []
for entry in spec['new_tests']:
    p = ROOT / entry['file']
    text = p.read_text()
    line = text[:text.index('func ' + entry['test'] + '(')].count('\n') + 1
    assert p.read_bytes() == (COPY / entry['file']).read_bytes()
    for suffix in [''] + ['/' + s for s in entry['children']]:
        new.append({'package': entry['package'], 'test': entry['test'] + suffix,
                    'file': entry['file'], 'line': line, 'expected_terminal': ['PASS'],
                    'platform': 'Linux headless development; not Windows qualification',
                    'capture': [], 'group': 'A13 successor; not validation6 G1/G2'})
    copied.append({'path': entry['file'], 'sha256': digest(p), 'bytes': p.stat().st_size,
                   'device': (COPY / entry['file']).stat().st_dev,
                   'inode': (COPY / entry['file']).stat().st_ino})
assert len(new) == 17

# Descendants independently read from the frozen sources, not discovered by
# executing tests. Map iteration order is immaterial; identity membership is exact.
schema = (ROOT / 'native/core/plugins/schema3_test.go').read_text()
case_block = schema.split('func TestSchema3StrictAdmission', 1)[1].split('baseFields :=', 1)[0]
strict = re.findall(r'^\s*"([^"]+)":\s*`', case_block, re.M)
assert len(strict) == 41
strict += ['null-' + s for s in ['schema', 'id', 'name', 'version', 'apiVersion',
                               'extensions', 'nativeRoute', 'lineComment', 'blockStart', 'blockEnd', 'keywords']]
strict += ['missing-"' + s + '"' for s in ['schema', 'id', 'name', 'extensions', 'nativeRoute']]
children = {
    'TestSchema3StrictAdmission': strict,
    'TestFormatRoutingNativeModesOutlineRoundTripAndSaveAs': ['markdown', 'mindmap'],
    'TestFormatRoutingNewFlushReceiptAndInstallModalRecheck': [
        'conflict', 'recovery', 'replacement', 'route-change', 'success-edit', 'post-modal-new-draft'],
    'TestFormatRoutingSaveAsPostDialogNativeDraftAndOwner': [
        'native-note', 'native-tag-refusal', 'replacement', 'closed', 'recovery', 'reconfigure'],
    'TestFormatRoutingPostSaveLoadFailureReconcilesButPersistenceFailureRetains': ['removed', 'corrupt', 'settings'],
    'TestFormatRoutingSameIDRefreshRejectsLateSceneAndExport': ['scene', 'export'],
    'TestFormatRoutingPluginWorkflowCaptures': ['light', 'dark'],
    'TestPluginPublicationResultReconfiguresPublishedTabs': ['enabled=false', 'enabled=true'],
    'TestDrawioWorkerRefusesBeforePreparationWithoutRunner': ['source', 'nil-view', 'group', 'oversize', 'flush'],
    'TestDrawioWorkerRefusesPreparationReentryWithoutRunner': ['buffer', 'version', 'view'],
    'TestDrawioWorkerRejectsStalePageViewAndSourceBeforePublish': [
        'B-A-B', 'same-index-reparse', 'release', 'post-dialog-page', 'post-dialog-view',
        'post-dialog-version', 'post-dialog-editor', 'post-dialog-name'],
}
skip_allowed = {'TestDrawioRouteReadonlySaveAsCreatesWritableExactCopy',
                'TestFormatRoutingReadonlySceneSaveAsAndDisabledFallback'}
legacy = []
for entry in spec['legacy_selectors']:
    p = ROOT / entry['file']
    source = p.read_text()
    line = source[:source.index('func ' + entry['test'] + '(')].count('\n') + 1
    for suffix in [''] + ['/' + s for s in children.get(entry['test'], [])]:
        legacy.append({'package': entry['package'], 'test': entry['test'] + suffix,
                       'file': entry['file'], 'line': line,
                       'expected_terminal': ['PASS', 'SKIP'] if entry['test'] in skip_allowed else ['PASS'],
                       'platform': 'Linux headless; existing filesystem-readonly skip retained' if entry['test'] in skip_allowed else 'Linux headless',
                       'capture': ['routing-plugins-light-760x480.png', 'routing-plugins-dark-760x480.png',
                                   'routing-document-taskmd-760x480.png'] if entry['test'] == 'TestFormatRoutingPluginWorkflowCaptures' else [],
                       'group': 'A13 development regression; no validation6 attribution'})
union = new + legacy
assert len({(e['package'], e['test']) for e in union}) == len(union)
names = [s['test'] for s in spec['new_tests'] + spec['legacy_selectors']]
pattern = '^(' + '|'.join(names) + ')$'
argv = ['bash', '.localtools/native-go.sh', 'test', '-json', '-p', '1', '-parallel', '1',
        '-count=1', '-timeout=300s', '-run', pattern,
        './app/', './cmd/...', './core/...', './formats/...', './modules/...', './ui/...']
emit('identity-registry.json', {'schema': 's369.a13.development.v1',
     'frozen_utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
     'new_count': len(new), 'legacy_count': len(legacy), 'union_count': len(union),
     'top_level_count': len(names), 'identities': union,
     'package_terminal_rule': 'Account for every emitted package terminal separately; packages with no selected tests do not prove full suites.',
     'evidence_classes': {'REAL_VIEW_SVG': 'new native SVG test log segment',
                          'FAKE_HOST_PUBLICATION': 'same parent, separate fake publication log segment',
                          'REAL_WORKER_WINDOWS': 'OUT_OF_SCOPE_NOT_RUN'},
     'acceptance': 'deferred; no independent runtime review or production signoff',
     'validation6': 'unchanged; G1=73/G2=5369; no new identities added',
     'argv': argv, 'cwd': str(COPY),
     'env_additions': {'LEVNOTE_FORMAT_ROUTING_CAPTURE_DIR': str(OUT / 'captures')}})
emit('copy-freeze.json', {'git_head': before['git_head'], 'files': copied,
     'non_hardlinked': True,
     'copy_note': 'cp -a reported ownership preservation EINVAL in sandbox; every copied input byte verified and distinct inodes checked. Ownership is not used as a test oracle. No source rewrite.',
     'shared_readonly_toolchain': str((COPY / '.localtools/go1.27.3').resolve()),
     'shared_build_cache': str((COPY / '.localtools/linux-cache').resolve()),
     'core_contract_sha256': digest(ROOT / 'native/ui/editor/contract.go'),
     'a9_host_dependency': 'unchanged live Core contract/reference; no A9 implementation imported',
     'a11_geometry': 'unchanged live graphview/formats source; original independent rectangle oracle retained'})
print(json.dumps({'new': len(new), 'legacy': len(legacy), 'union': len(union),
                  'copied_files_checked': len(copied)}))
