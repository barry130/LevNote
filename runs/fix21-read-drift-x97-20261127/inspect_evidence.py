#!/usr/bin/env python3
"""Read only FIX21-W02 evidence; never import or execute witness code."""
import collections
import datetime
import hashlib
import json
import os
from pathlib import Path
import stat

ROOTS = [
    Path('/evidence/FIX21-W02-20261126T235208Z-f367b407adaf'),
    Path('/evidence/FIX21-W02-20261126T235548Z-bfb41cda8b82'),
]
ADAPTER = Path('/run/levnote-fix21-witness-02')
SOURCE = Path('/home/hatch/workspace/projects/LevNote/.localtools/bodhi-continuation/'
              'a7-validation6-fix6-20261125-02/receipts/corrections/FIX21-ENTRY-WIRING-02')
FIELDS = ('dev', 'ino', 'mode', 'uid', 'gid', 'mtime_ns', 'ctime_ns', 'size', 'atime_ns')


def snapshot(s):
    return {k: getattr(s, 'st_' + k) for k in FIELDS}


def names(p):
    fd = os.open(p, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW | os.O_NOATIME)
    try:
        return sorted(os.listdir(fd))
    finally:
        os.close(fd)


def observed_read(p):
    fd = os.open(p, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK | os.O_NOATIME)
    try:
        before = os.fstat(fd)
        with os.fdopen(os.dup(fd), 'rb') as f:
            raw = f.read()
        after, current = os.fstat(fd), os.lstat(p)
    finally:
        os.close(fd)
    row = {'path': str(p), 'read_flags_include_O_NOATIME': True,
           'before': snapshot(before), 'after': snapshot(after),
           'path_after': snapshot(current), 'bytes': len(raw),
           'sha256': hashlib.sha256(raw).hexdigest()}
    row['stat_differences'] = {k: [getattr(s, 'st_' + k) for s in (before, after, current)]
                               for k in FIELDS
                               if len({getattr(s, 'st_' + k) for s in (before, after, current)}) > 1}
    row['pin'] = {'path': str(p), 'bytes': len(raw), 'sha256': row['sha256'],
                  'mode': format(stat.S_IMODE(after.st_mode), '04o'),
                  **{k: getattr(after, 'st_' + k)
                     for k in ('uid', 'gid', 'mtime_ns', 'dev', 'ino')}}
    return raw, row


def maybe_read(p, *, include_content=False):
    try:
        raw, row = observed_read(p)
        if include_content:
            try:
                row['json'] = json.loads(raw)
            except (ValueError, UnicodeDecodeError):
                row['text'] = raw.decode('utf-8', 'replace')
        return raw, row
    except OSError as e:
        return None, {'path': str(p), 'errno': e.errno, 'error': str(e)}


def main():
    report = {'observer': 'X97', 'generated_utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
              'pid': os.getpid(), 'uid': os.geteuid(),
              'constraints': {'witness_cells_run': False, 'Go_run': False,
                              'published_files_written': False, 'evidence_files_written': False,
                              'note': 'Current O_NOATIME reads do not reconstruct incident-time stat values.'},
              'sources': [], 'batches': [], 'access_errors': [],
              'observer_status': Path('/proc/self/status').read_text(),
              'observer_mountinfo': Path('/proc/self/mountinfo').read_text(),
              'visible_ancestor_stats': {str(p): snapshot(p.lstat()) for p in
                                         (Path('/'), Path('/evidence'), *ROOTS)}}
    for name in ('entry_wiring.py', 'host-witness.py', 'witness-run.py',
                 'generate-instance.py', 'launch-runtime.py', 'static-selection.json'):
        _, row = maybe_read(ADAPTER / name)
        original = SOURCE / ('static-selection-proposal-01.json' if name == 'static-selection.json' else name)
        _, source = maybe_read(original)
        row['repository_source'] = source
        row['raw_source_equal'] = row.get('sha256') == source.get('sha256')
        report['sources'].append(row)
    static = json.loads(observed_read(ADAPTER / 'static-selection.json')[0])
    for name in ('e6-host-controller.py', 'e6-external-adopter.py', 'e6-external-parent.py',
                 'external_wait_record.py', 'pa_common.py', 'pa_harness.py'):
        _, row = maybe_read(Path('/pa3') / name)
        row['approved_bytes_and_sha256_equal'] = all(
            row.get(k) == static['pa_six'][name][k] for k in ('bytes', 'sha256'))
        report['sources'].append(row)
    for root in ROOTS:
        batch = {'root': str(root), 'cells': [], 'positive_details': []}
        for cellname in names(root):
            case = root / cellname
            row = {'cell': cellname, 'files': names(case), 'records': []}
            for name in ('controller.stderr.raw', 'invocation-result.json', 'H-accepted.json',
                         'native-H-return.json'):
                _, item = maybe_read(case / name, include_content=True)
                row['records'].append(item)
            for name in ('m-evidence', 'pa-output'):
                try:
                    row[name + '_names'] = names(case / name)
                except OSError as e:
                    report['access_errors'].append({'path': str(case / name),
                                                    'errno': e.errno, 'error': str(e)})
            batch['cells'].append(row)
            if cellname != 'M-positive':
                continue
            for name in ('layout.json', 'layout.json.before-host-setup', 'entry/dependencies.json',
                         'entry/dependencies.json.before-host-setup', 'entry/pa-contract.json',
                         'entry/pa-contract.json.before-host-setup',
                         'pa-output/roles.stderr.raw', 'pa-output/raw-stream-pins.json',
                         'pa-output/pre-janitor-result.json', 'pa-output/janitor.json'):
                raw, item = maybe_read(case / name, include_content=not name.endswith('dependencies.json')
                                      and 'pa-contract' not in name)
                if raw is not None and name.endswith('dependencies.json'):
                    dep = json.loads(raw)
                    item['inventory_file_count'] = len(dep['files'])
                    item['version'] = dep['version']
                if raw is not None and name == 'entry/pa-contract.json':
                    contract = json.loads(raw)
                    w = contract['entry_wiring']
                    item['selected_bindings'] = {k: w[k] for k in (
                        'dependency_inventory_pin', 'runtime_selection_pin', 'probe_contract_pin')}
                    diffs = []
                    for expected in contract['dependencies']:
                        if expected['path'].startswith(str(case) + '/'):
                            _, actual = maybe_read(expected['path'])
                            diffs.append({'path': expected['path'], 'expected': expected,
                                          'actual': actual.get('pin'),
                                          'different_fields': [k for k in expected
                                                               if expected[k] != actual.get('pin', {}).get(k)]})
                    item['case_dependency_pin_comparisons'] = diffs
                batch['positive_details'].append(item)
        report['batches'].append(batch)
    for batch in report['batches']:
        counters = collections.Counter()
        for cell in batch['cells']:
            for record in cell['records']:
                if record['path'].endswith('invocation-result.json') and 'json' in record:
                    counters['invocation_exit_' + str(record['json']['real_exit'])] += 1
                if record['path'].endswith('controller.stderr.raw') and 'text' in record:
                    counters['read_drift_in_saved_controller_stderr'] += 'READ_DRIFT:' in record['text']
        batch['readback_counts_not_acceptance'] = dict(counters)
    print(json.dumps(report, ensure_ascii=False, indent=2, sort_keys=True))


if __name__ == '__main__':
    main()
