#!/usr/bin/env python3
"""Exercise only unmodified W.create/read/pin in a new temporary scratch tree.

No witness module is imported and no H/A/P/M/F process is started. Selected
function ASTs are compiled without top-level statements. require() and Path.lstat
are observed in memory; the original equality and short-circuit behavior remain.
The output records whether lstat was actually evaluated, not a later substitute.
"""
import argparse
import ast
import datetime
import hashlib
import json
import os
from pathlib import Path
import stat
import sys
import tempfile

FIELDS = ('dev', 'ino', 'mode', 'uid', 'gid', 'mtime_ns', 'ctime_ns', 'size', 'atime_ns')
SELECTED = {'require', 'encode', 'directory', 'read', 'pin', 'create'}


def snap(s):
    return {k: getattr(s, 'st_' + k) for k in FIELDS}


def noatime_bytes(path):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NOATIME)
    try:
        with os.fdopen(os.dup(fd), 'rb') as f:
            return f.read()
    finally:
        os.close(fd)


def fsinfo(path):
    path = str(Path(path).resolve())
    candidates = []
    for line in Path('/proc/self/mountinfo').read_text().splitlines():
        a = line.split()
        mount = a[4].replace('\\040', ' ')
        if path == mount or path.startswith(mount.rstrip('/') + '/'):
            candidates.append((len(mount), line))
    longest = max((n for n, _ in candidates), default=0)
    return {'dev': os.stat(path).st_dev,
            'applicable_mountinfo': [line for n, line in candidates if n == longest]}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--scratch-parent', type=Path, required=True)
    p.add_argument('--source', type=Path, default=Path('/run/levnote-fix21-witness-02/entry_wiring.py'))
    p.add_argument('--iterations', type=int, default=8)
    p.add_argument('--sizes', type=int, nargs='+', default=[851, 5208, 16824485])
    args = p.parse_args()
    parent = args.scratch_parent.resolve(strict=True)
    if (parent == Path('/evidence') or Path('/evidence') in parent.parents
            or parent == Path('/pa3') or Path('/pa3') in parent.parents
            or parent == args.source.parent.resolve() or args.source.parent.resolve() in parent.parents):
        p.error('Scratch must be a new diagnostic domain outside original evidence and publication.')
    if not 1 <= args.iterations <= 64 or any(n < 0 or n > 20 * 1024 * 1024 for n in args.sizes):
        p.error('Bounded filesystem-only probe requires 1..64 iterations and sizes <= 20 MiB.')
    raw = noatime_bytes(args.source)
    tree = ast.parse(raw, filename=str(args.source))
    defs = [n for n in tree.body if isinstance(n, ast.FunctionDef) and n.name in SELECTED]
    if {n.name for n in defs} != SELECTED:
        raise RuntimeError('Expected exact six helper functions.')
    rows, latest_path_stat = [], {}

    class ObservedPath(type(Path())):
        def lstat(self, *a, **kw):
            s = super().lstat(*a, **kw)
            latest_path_stat[str(self)] = s
            return s

    ns = {'__name__': 'x97_filesystem_only_helpers', 'os': os, 'stat': stat,
          'json': json, 'hashlib': hashlib, 'Path': ObservedPath}
    exec(compile(ast.Module(body=defs, type_ignores=[]), str(args.source), 'exec'), ns)
    original_require = ns['require']

    def observed_require(ok, reason):
        if reason.startswith('READ_DRIFT:'):
            frame = sys._getframe(1)
            loc = frame.f_locals
            path = str(loc['p'])
            before, after = snap(loc['before']), snap(loc['after'])
            path_stat = latest_path_stat.get(path)
            path_after = snap(path_stat) if path_stat is not None else None
            row = {'path': path, 'ok': bool(ok), 'reason_if_false': reason,
                   'before': before, 'after': after, 'path_after': path_after,
                   'path_lstat_evaluated': path_stat is not None,
                   'bytes_read': len(loc['raw']), 'sha256_read': hashlib.sha256(loc['raw']).hexdigest(),
                   'fd_diff': {k: [before[k], after[k]] for k in FIELDS if before[k] != after[k]},
                   'path_diff': ({k: [after[k], path_after[k]] for k in FIELDS
                                  if after[k] != path_after[k]} if path_after is not None else None),
                   'pid': os.getpid(), 'euid': os.geteuid(), 'egid': os.getegid()}
            rows.append(row)
            del frame
        original_require(ok, reason)

    ns['require'] = observed_require
    original_read = ns['read']

    def observed_read(path):
        latest_path_stat.pop(str(path), None)
        return original_read(path)

    ns['read'] = observed_read
    outcomes = []
    with tempfile.TemporaryDirectory(prefix='x97-read-probe-', dir=parent) as scratch:
        filesystem = fsinfo(scratch)
        for size in args.sizes:
            for iteration in range(args.iterations):
                path = str(Path(scratch) / ('sample-%s-%s' % (size, iteration)))
                payload = (b'X97_READ_PROBE\n' * (size // 15 + 2))[:size]
                start = len(rows)
                try:
                    created = ns['create'](path, payload)
                    reread = ns['pin'](path)
                    outcomes.append({'size': size, 'iteration': iteration,
                                     'operation': 'unchanged_original_create_then_pin',
                                     'pins_equal': created == reread, 'exception': None,
                                     'observations': [start, len(rows)]})
                except Exception as error:
                    outcomes.append({'size': size, 'iteration': iteration,
                                     'operation': 'unchanged_original_create_then_pin',
                                     'exception': type(error).__name__ + ':' + str(error),
                                     'observations': [start, len(rows)]})
                finally:
                    if os.path.lexists(path):
                        os.unlink(path)
    report = {'diagnostic_only': True, 'witness_cells_run': False, 'Go_run': False,
              'source_path': str(args.source), 'source_sha256': hashlib.sha256(raw).hexdigest(),
              'source_functions_AST_unmodified': sorted(SELECTED),
              'observation_hooks': 'require observer delegates original require; Path.lstat returns original stat',
              'filesystem': filesystem, 'scratch_parent': str(parent),
              'scratch_removed': True, 'iterations': args.iterations, 'sizes': args.sizes,
              'generated_utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
              'outcomes': outcomes, 'reads': rows,
              'summary': {'operations': len(outcomes), 'reads': len(rows),
                          'read_drift': sum(not r['ok'] for r in rows),
                          'read_atime_changes': sum('atime_ns' in r['fd_diff'] for r in rows),
                          'exceptions': sum(o['exception'] is not None for o in outcomes)}}
    print(json.dumps(report, ensure_ascii=False, indent=2, sort_keys=True))
    return 1 if report['summary']['exceptions'] else 0


if __name__ == '__main__':
    raise SystemExit(main())
