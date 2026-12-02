from pathlib import Path
import datetime
import fcntl
import hashlib
import json
import os
import stat
import subprocess
import time
import traceback

ROOT = Path('/home/hatch/workspace/projects/LevNote')
E = ROOT / 'tasks/s391-evidence'
RUN = E / 'run01'
REPORT = ROOT / 'tasks/s391-result.md'
SLOT = '/tmp/levnote-native-go.slot.lock'
ROOTS = ['./app/', './cmd/...', './core/...', './formats/...', './modules/...', './ui/...']
BASELINE = ROOT / 'tasks/s383-evidence/source-frozen.json'
BASELINE_HASH = 'a1ea8e8616ac933c2d2738f9869e80e66dd3e7f1196a142dde63d6e1d490f8c8'
INVENTORY_PIN = (17316, '3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062')
GOALS = Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks')


def now():
    return datetime.datetime.now(datetime.timezone.utc).isoformat()


def save(path, value):
    with path.open('x', encoding='utf-8') as f:
        json.dump(value, f, indent=2, ensure_ascii=False)
        f.write('\n')


def digest(path):
    s = path.lstat()
    if not stat.S_ISREG(s.st_mode):
        raise RuntimeError('not a regular file: ' + str(path))
    b = path.read_bytes()
    return {'bytes': len(b), 'sha256': hashlib.sha256(b).hexdigest(), 'regular': True, 'nlink': s.st_nlink}


def snapshot(paths):
    return [{'path': str(p.relative_to(ROOT)), **digest(p)} for p in sorted(paths)]


def product_paths():
    paths = []
    for directory in ['app', 'cmd', 'core', 'formats', 'modules', 'ui', 'vendor', 'dependency-patches']:
        paths.extend(p for p in (ROOT / 'native' / directory).rglob('*') if p.is_file() or p.is_symlink())
    paths.extend(ROOT / p for p in ['native/go.mod', 'native/go.sum', '.localtools/native-go.sh', '.localtools/env.sh'])
    return sorted(set(paths))


def processes():
    rows = []
    names = {'go', 'go.exe', 'compile', 'link', 'asm', 'cgo', 'gofmt', 'gccgo', 'vet'}
    for p in Path('/proc').glob('[0-9]*'):
        try:
            comm = (p / 'comm').read_text().strip()
            if comm in names:
                rows.append({'pid': int(p.name), 'comm': comm,
                             'cmdline': (p / 'cmdline').read_bytes().replace(b'\0', b' ').decode(errors='replace')})
        except (FileNotFoundError, ProcessLookupError):
            continue
    return sorted(rows, key=lambda r: r['pid'])


def emit(kind, **data):
    row = {'time': now(), 'event': kind, **data}
    events.write(json.dumps(row, ensure_ascii=False) + '\n')
    events.flush()
    return row


def scan(phase):
    found = processes()
    emit('proc-scan', phase=phase, conflicts=found)
    return found


def guard(label):
    live = snapshot(product_paths())
    equal = live == frozen
    save(RUN / (label + '-inputs.json'), {'time': now(), 'equal': equal, 'inputs': live})
    if not equal:
        raise RuntimeError('input drift at ' + label + '; no further build permitted')


RUN.mkdir(exist_ok=False)
if REPORT.exists():
    raise RuntimeError('create-only report already exists')
events = (RUN / 'events.jsonl').open('x', encoding='utf-8')
results = []
waits = []
fd = None
locked = False
problem = None
stage_started = now()
pin_ok = False
frozen = []
try:
    save(E / 'run-plan.json', {
        'created': now(), 'executor': '星驰，S391', 'stage': 'A15-S1 i18n build',
        'reviewer': 'X137（星驰）', 'reviewer_appointed_by': 'Bodhi',
        'appointment_timing': '本任务简报已在运行前预先具名', 'review_status': 'PENDING',
        'sequence': 'test（S379+S383，85 PASS）→ review（X132 PASS）→ vet（S386 PASS）→ review（X133 PASS）→ build（本次）→ review（X137 待执行）→ 控制方登记',
        'cwd': str(ROOT), 'commands': [['bash', '.localtools/native-go.sh', 'build', r] for r in ROOTS],
        'slot': SLOT, 'slot_protocol': 'flock exclusive + /proc scans; conflict waits logged every 2 seconds',
        'stop_rule': 'any nonzero build exit or input drift: preserve originals, stop immediately, do not change code or retry; all pass: stop for X137',
        'report_actual': str(REPORT), 'report_requested': str(GOALS / 's391-result.md'),
        'goals_status': 'NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT',
        'scope_limits': 'build only; no test/vet/source edits/package/UI/Windows/release acceptance',
    })
    if digest(BASELINE)['sha256'] != BASELINE_HASH:
        raise RuntimeError('S383 frozen manifest pin mismatch')
    baseline = json.loads(BASELINE.read_text())['inputs']
    pins = [p for p in baseline if p['path'].startswith('native/core/i18n/')]
    if len(pins) != 8:
        raise RuntimeError('expected exactly eight i18n pins')
    observed = []
    for expected in pins:
        actual = {'path': expected['path'], **digest(ROOT / expected['path'])}
        actual['match'] = all(actual[k] == expected[k] for k in ['bytes', 'sha256', 'regular', 'nlink'])
        if expected['path'].endswith('/inventory_test.go'):
            actual['match'] = actual['match'] and (actual['bytes'], actual['sha256']) == INVENTORY_PIN
        observed.append(actual)
    pin_ok = all(p['match'] for p in observed)
    save(E / 'pin-check.json', {'time': now(), 'baseline': str(BASELINE.relative_to(ROOT)),
                              'baseline_sha256': BASELINE_HASH, 'count': len(observed), 'all_match': pin_ok, 'inputs': observed})
    if not pin_ok:
        raise RuntimeError('i18n opening pin mismatch; stop before Go')
    for p in baseline:
        if p['path'] in {'.localtools/native-go.sh', '.localtools/env.sh'}:
            actual = digest(ROOT / p['path'])
            if any(actual[k] != p[k] for k in ['bytes', 'sha256', 'regular', 'nlink']):
                raise RuntimeError('wrapper/env pin drift: ' + p['path'])
    prerequisites = [BASELINE, ROOT / 'tasks/s383-result.md', ROOT / 'tasks/s386-result.md',
                     GOALS / 'x132-result.md', GOALS / 'x133-result.md']
    save(E / 'prerequisites.json', [{'path': str(p), **digest(p)} for p in prerequisites])
    save(E / 'toolchain-go.json', {'path': '.localtools/go1.27.3/bin/go', **digest(ROOT / '.localtools/go1.27.3/bin/go')})
    frozen = snapshot(product_paths())
    save(E / 'product-inputs-frozen.json', {'time': now(), 'count': len(frozen), 'inputs': frozen})
    emit('pin-check-pass', count=8, product_input_count=len(frozen))
    requested = time.monotonic()
    save(RUN / 'lock-requested.json', {'time': now(), 'pid': os.getpid(), 'path': SLOT})
    fd = os.open(SLOT, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    if not stat.S_ISREG(os.fstat(fd).st_mode):
        raise RuntimeError('slot is not a regular file')
    while True:
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            locked = True
            break
        except BlockingIOError:
            waits.append(emit('flock-busy', wait_seconds=2, observed_go_processes=processes()))
            time.sleep(2)
    lock_wait = time.monotonic() - requested
    save(RUN / 'lock-acquired.json', {'time': now(), 'path': SLOT, 'pid': os.getpid(),
                                     'wait_seconds': lock_wait, 'busy_observations': len(waits)})
    print(json.dumps({'event': 'lock-acquired', 'wait_seconds': lock_wait, 'busy_observations': len(waits)}, ensure_ascii=False), flush=True)
    for index, scope in enumerate(ROOTS, 1):
        name = f'{index:02d}-' + ['app', 'cmd', 'core', 'formats', 'modules', 'ui'][index - 1]
        while True:
            found = scan(name + '-pre')
            if not found:
                break
            waits.append(emit('go-process-conflict', phase=name, processes=found, wait_seconds=2))
            time.sleep(2)
        guard(name + '-pre')
        directory = RUN / name
        directory.mkdir(exist_ok=False)
        command = ['bash', '.localtools/native-go.sh', 'build', scope]
        save(directory / 'command.json', {'created': now(), 'cwd': str(ROOT), 'argv': command, 'ordinal': index, 'scope': scope})
        started = now()
        print(json.dumps({'event': 'build-start', 'scope': scope, 'time': started}), flush=True)
        with (directory / 'stdout.txt').open('xb') as stdout, (directory / 'stderr.txt').open('xb') as stderr:
            result = subprocess.run(command, cwd=ROOT, stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr, check=False)
        ended = now()
        with (directory / 'exit.txt').open('x') as f:
            f.write(str(result.returncode) + '\n')
        row = {'scope': scope, 'command': command, 'started': started, 'ended': ended, 'exit': result.returncode,
               'stdout': digest(directory / 'stdout.txt'), 'stderr': digest(directory / 'stderr.txt')}
        save(directory / 'completion.json', row)
        results.append(row)
        print(json.dumps({'event': 'build-end', **row}, ensure_ascii=False), flush=True)
        scan(name + '-post')
        guard(name + '-post')
        if result.returncode != 0:
            raise RuntimeError('build FAIL at ' + scope + '; stopped, no retry or code changes')
    guard('final')
except Exception as exc:
    problem = str(exc)
    save(E / 'failure.json', {'time': now(), 'problem': problem, 'traceback': traceback.format_exc()})
finally:
    if locked:
        scan('stage-final-before-unlock')
        fcntl.flock(fd, fcntl.LOCK_UN)
        save(RUN / 'lock-released.json', {'time': now(), 'path': SLOT})
    if fd is not None:
        os.close(fd)
    save(RUN / 'slot-wait.json', {'wait_events': waits,
                                'flock_busy_observations': sum(w['event'] == 'flock-busy' for w in waits),
                                'process_conflict_observations': sum(w['event'] == 'go-process-conflict' for w in waits),
                                'scheduled_wait_seconds': sum(w['wait_seconds'] for w in waits)})
    emit('stage-ended', problem=problem, completed_roots=len(results))
    events.close()

passed = problem is None and len(results) == 6 and all(r['exit'] == 0 for r in results)
summary = {'started': stage_started, 'ended': now(), 'build_execution_result': 'PASS' if passed else 'STOPPED',
           'opening_pins_match': pin_ok, 'completed_roots': len(results), 'results': results, 'problem': problem,
           'reviewer': 'X137（星驰）', 'review_status': 'PENDING', 'slice_acceptance': 'NOT_CLAIMED',
           'goals_status': 'NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT'}
save(E / 'summary.json', summary)
busy = sum(w['event'] == 'flock-busy' for w in waits)
conflicts = sum(w['event'] == 'go-process-conflict' for w in waits)
outcomes = []
for scope in ROOTS:
    row = next((r for r in results if r['scope'] == scope), None)
    outcomes.append(f"`{scope}` " + (f"{'PASS' if row['exit'] == 0 else 'FAIL'}（exit {row['exit']}）" if row else 'NOT_RUN'))
text = f"""**S391 build 执行结果：{'六根全部 PASS' if passed else 'STOPPED'}。** {'；'.join(outcomes)}。开工 i18n 八件 pin {'8/8 全部匹配 S383 冻结清单' if pin_ok else '未全部通过，已停线'}；`inventory_test.go` 指定 pin 为 17,316 B / `3f35ac47a65e78af6dc16b02b3fccee0559dd8f8b75b6cf916423c20c08c9062`。Go 槽实际记录 {busy} 次 flock busy、{conflicts} 次 `/proc` 冲突等待，计划等待合计 {sum(w['wait_seconds'] for w in waits)} 秒；精确取锁耗时见 lock-acquired.json。仍缺 X137 独立复审与控制方登记；指定 goals 落点超出当前可写根，尚缺控制方归档交接，本报告只在项目 tasks/ 落盘。{'六根完成后已停手，未宣布片级接受。' if passed else '停线原因：' + str(problem)}

## 计划与身份

执行者：星驰，S391。独立复审者：**X137（星驰）**，由控制方 **Bodhi** 在本任务简报中、任何本次 build 运行前预先任命；已先登记于 [run-plan.json](s391-evidence/run-plan.json)。X137 本阶段复审状态为 **PENDING**，本执行者没有自称完成复审。

阶段顺序：test（S379+S383，85 PASS）→ review（X132 PASS）→ vet（S386 PASS）→ review（X133 PASS）→ build（本次）→ review（X137 待执行）→ 控制方登记。已只读核读 X132/X133 原报告，前序证据身份见 [prerequisites.json](s391-evidence/prerequisites.json)。本轮不重复 test/vet，不修改工程代码，任一根非零或输入漂移即保全停线、不修码重试。

## Pin、输入与槽

[pin-check.json](s391-evidence/pin-check.json) 保存八件逐项 bytes / 完整 SHA-256 / 普通文件 / nlink 的实际核验；冻结基准为 `tasks/s383-evidence/source-frozen.json`（SHA-256 `{BASELINE_HASH}`）。wrapper/env 也核对 S383 冻结值。六个产品根、vendor、dependency-patches、go.mod/go.sum 与 wrapper/env 共 {len(frozen)} 项的运行初始输入见 [product-inputs-frozen.json](s391-evidence/product-inputs-frozen.json)，每根前后及最终均另存独立输入守卫原件；不将当前树等同于其他片的冻结清单。

唯一入口为 `bash .localtools/native-go.sh`，仓库根 cwd 为 `{ROOT}`；wrapper 切入 native，使用本地 Go 1.27.3、vendor/offline/telemetry-off 设置。Go 可执行文件身份见 toolchain-go.json。唯一槽路径 `{SLOT}`，以 flock 排他锁贯穿所有已执行根、后扫及输入复核。[events.jsonl](s391-evidence/run01/events.jsonl) 完整保存 `/proc/[0-9]*/comm` 扫描、已观测 Go 工具进程与冲突等待事件；仅凭 busy 不归因给 S382b 或任何他片。锁申请、取得、释放及等待汇总均在 run01/。这些记录证明观测窗口内的槽与进程状态，不扩大为全系统无外部写者承诺。

## 逐根命令与原件

| 产品根 | 命令（仓库根 cwd） | exit | stdout B | stderr B | 原件 |
|---|---|---:|---:|---:|---|
"""
for index, scope in enumerate(ROOTS, 1):
    row = next((r for r in results if r['scope'] == scope), None)
    name = f'{index:02d}-' + ['app', 'cmd', 'core', 'formats', 'modules', 'ui'][index - 1]
    if row:
        text += f"| `{scope}` | `{' '.join(row['command'])}` | {row['exit']} | {row['stdout']['bytes']} | {row['stderr']['bytes']} | [原件目录](s391-evidence/run01/{name}/) |\n"
    else:
        text += f"| `{scope}` | `bash .localtools/native-go.sh build {scope}` | NOT_RUN | — | — | 未运行，无伪终态 |\n"
text += """
每根独立保留 `command.json`、原始 `stdout.txt`、原始 `stderr.txt`、`exit.txt`、`completion.json`（开始/结束 UTC 与输出完整 SHA-256）。空输出同样保留零字节原文件。没有合并覆盖、截断、过滤原始输出或将编译替代测试。`summary.json` 是机械汇总，不是独立复审结论；`evidence-manifest.json` 登记本轮新证据与报告的字节/哈希，不自含自身。

## 停点与落点

本轮授权工作到 build 结果与证据保存为止，后续交由 X137 独立复审与 Bodhi 登记。没有自行签署片级、A15/UI、A17、Windows、IME、PE、WM_CLOSE 或发行接受，也没有打包或运行产品。

本轮所有证据采用 create-only，新建目录 `tasks/s391-evidence/`；报告以 x 模式新建。报告实际路径 `/home/hatch/workspace/projects/LevNote/tasks/s391-result.md`。指定 `/home/hatch/workspace/goals/levnote/hidden_files/tasks/s391-result.md` 超出本执行环境写入权限且审批策略为 never，因此 **NOT_WRITTEN_OUTSIDE_ALLOWED_ROOT**；未尝试越权写入，也不声称已送达 goals。请控制方将本报告连同 s391-evidence/ 按 manifest create-only 归档并回读。
"""
with REPORT.open('x', encoding='utf-8') as f:
    f.write(text)
files = sorted(p for p in E.rglob('*') if p.is_file()) + [REPORT]
save(E / 'evidence-manifest.json', {'created': now(), 'files': snapshot(files), 'self_included': False})
print(json.dumps(summary, ensure_ascii=False), flush=True)
raise SystemExit(0 if passed else 1)
