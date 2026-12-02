#!/usr/bin/env python3
"""Resume only the uncompleted S419 sealing suffix after a recorded read failure.

Never reruns completed freeze/readback stages, Go, or lock operations. Preserve
the original compiler and its valid outputs; write remaining new artifacts once.
"""
import json
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
compiler = HERE / 'prepare-only.py'
source = compiler.read_text(encoding='utf-8')
context = {'__file__': str(compiler), '__name__': '__s419_sealing_recovery__'}
# Load only imports/constants/function definitions, before its first operation.
definitions = source.split("assert sorted(p.name for p in OUT.iterdir())", 1)[0]
exec(compile(definitions, str(compiler), 'exec'), context)
ROOT, OUT = context['ROOT'], context['OUT']
read, save, snap, now = (context[k] for k in ['read', 'save', 'snapshot', 'now'])
assert not (OUT / 'preparation-recovery.json').exists(), 'create-only recovery already used'
assert not (OUT / 'delivery-pins.json').exists()
assert not (ROOT / 'tasks/s419-result.md').exists()

# A fresh read in the preceding tool call observed stable bytes and all stat
# fields three times. Do not attribute the earlier stat transition to a cause
# that was not captured by the assertion.
original_md = snap('tasks/s419-evidence/execution-plan.md')
assert original_md['sha256'] == '45f650468a434c2cdfe22d81186df28fc09d495fda2bbb6a6ee1e8b5b9c647f6'
retained = OUT / 'preparation-attempt-01'
retained.mkdir()
with (retained / 'execution-plan.md.before-sealing-correction').open('xb') as stream:
    stream.write((OUT / 'execution-plan.md').read_bytes())
traceback = '''Traceback (most recent call last):
  File "/home/hatch/workspace/projects/LevNote/tasks/s419-evidence/prepare-only.py", line 416, in <module>
    md_pin = snapshot('tasks/s419-evidence/execution-plan.md')
             ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  File "/home/hatch/workspace/projects/LevNote/tasks/s419-evidence/prepare-only.py", line 61, in snapshot
    assert all(getattr(before, key) == getattr(after, key) for key in fields), str(path)
           ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
AssertionError: /home/hatch/workspace/projects/LevNote/tasks/s419-evidence/execution-plan.md
'''
with (retained / 'prepare.stderr.raw').open('x', encoding='utf-8') as stream:
    stream.write(traceback)
with (retained / 'prepare.stdout.raw').open('xb'):
    pass

md_path = OUT / 'execution-plan.md'
text = md_path.read_text(encoding='utf-8')
wrong = 'Markdown 命令尾部仅把既有 S402 席位字样替为 S420，实际命令及身份无变化。'
correct = 'Markdown 从 Ordered test commands 起的命令、身份及结果审查尾部与 Freeze-03 逐字节相同；S420 席位绑定只登记于本代前言及机器计划。'
assert text.count(wrong) == 1
old_tail = (ROOT / 'tasks/s409-evidence/execution-plan.md').read_text().split('## Ordered test commands\n', 1)[1]
assert text.split('## Ordered test commands\n', 1)[1] == old_tail
with md_path.open('w', encoding='utf-8') as stream:
    stream.write(text.replace(wrong, correct))
time.sleep(0.1)  # Allow new-file metadata to settle before strict pinning, no input guard relaxation.
assert md_path.read_text().split('## Ordered test commands\n', 1)[1] == old_tail
new_md = snap('tasks/s419-evidence/execution-plan.md')
save('preparation-recovery.json', dict(generation=context['GEN'], time=now(),
     first_attempt=dict(command=['python3', 'tasks/s419-evidence/prepare-only.py'],
                        exit_code=1, stopped_at='strict read-before/after stat assertion while pinning the newly written execution-plan.md',
                        before_after_stat_values='Not returned by original assertion; cause not determined.',
                        stdout='preparation-attempt-01/prepare.stdout.raw',
                        stderr='preparation-attempt-01/prepare.stderr.raw',
                        reconstructed_from='Exact traceback and empty stdout returned by the execution tool; original compiler preserved.'),
     completed_stages_preserved=['frozen-inputs.json', 'generation-delta.json',
                                'freeze-readback-01.json', 'freeze-readback-02.json',
                                'execution-plan-frozen.json', 'consumed-inputs.json'],
     original_unsealed_md=original_md, corrected_unsealed_md=new_md,
     correction='Only unsealed S419 prose corrected: inherited command tail actually had no S402 label and was already byte-equal to Freeze-03. Source freeze, machine plan and readbacks unchanged.',
     recovery='Fresh targeted readback confirmed stable file. Resume only the remaining new sealing/report writes; no completed stage replay, no historical evidence rewrite.',
     Go_invoked=False, Go_slot_held=False))

# Reconstruct state exclusively from completed, persisted artifacts.
context.update(old=read('tasks/s409-evidence/frozen-inputs.json'),
               old_plan=read('tasks/s409-evidence/execution-plan-frozen.json'))
frozen = read('tasks/s419-evidence/frozen-inputs.json')
delta = read('tasks/s419-evidence/generation-delta.json')
consumed = read('tasks/s419-evidence/consumed-inputs.json')
context.update(files=frozen['files'], dirs=frozen['directory_membership'],
               file_changes=delta['file_changes'], pin_delta=delta['pin_expectation_changes'],
               base_manifest_pin=delta['source_manifest_pin'], base_plan_pin=delta['source_plan_pin'],
               consumed=consumed['files'], consumed_members=consumed['directory_membership'],
               first=read('tasks/s419-evidence/freeze-readback-01.json'),
               second=read('tasks/s419-evidence/freeze-readback-02.json'),
               plan=read('tasks/s419-evidence/execution-plan-frozen.json'),
               frozen_pin=snap('tasks/s419-evidence/frozen-inputs.json'),
               plan_pin=snap('tasks/s419-evidence/execution-plan-frozen.json'),
               regression_rows=read('tasks/s401-evidence/regression-current-source-check.json'))
# A full no-write input/consumed check before continuing; do not regenerate the
# two original spaced readback receipts or change their times.
for row in frozen['files'] + consumed['files']:
    assert snap(row['path']) == row, row['path']
for row in frozen['directory_membership'] + consumed['directory_membership']:
    assert context['membership'](row['path']) == row, row['path']
assert context['first']['zero_drift'] and context['second']['zero_drift']

suffix = "md_pin = snapshot('tasks/s419-evidence/execution-plan.md')" + source.split(
    "md_pin = snapshot('tasks/s419-evidence/execution-plan.md')", 1)[1]
suffix = suffix.replace(
    'S402 seat label -> S420 (3 occurrences); actual commands and identity lists unchanged.',
    'Ordered test commands tail exactly byte-equal to Freeze-03; S420 binding is only in the new preamble and machine plan.')
suffix = suffix.replace('Markdown 仅三处旧 S402 席位说明替为 S420；命令无变化。',
                        'Markdown 的 Ordered test commands 及其后全部文字与 Freeze-03 逐字节相同；S420 绑定只在新前言和机器计划登记。')
suffix = suffix.replace("assert not list((OUT / 'run-01').iterdir())\nartifacts =", "assert not list((OUT / 'run-01').iterdir())\ntime.sleep(0.1)\nartifacts =")
suffix = suffix.replace('## 保存位置与写域\n',
    '## 编制封存恢复记录\n\n首次编制在两次有效全量回读完成后，为新写可读计划计算 pin 时因读取前后 stat 不一致而退出 1；未继续伪称成功。已保留原编制器、失败 traceback 和未封存计划副本，重新定向读取确认稳定后仅续接未完成的封存/报告阶段。另纠正新前言中一处无根据的 S402 尾部替换描述，实际命令尾部与 Freeze-03 原本已逐字节一致。冻结清单、机器计划和两次原始回读均未改写或重跑；见 [恢复记录](s419-evidence/preparation-recovery.json)。此为静态编制恢复，不涉及 Go 实跑重试。\n\n## 保存位置与写域\n')
exec(compile(suffix, str(compiler) + ':sealing-suffix', 'exec'), context)
