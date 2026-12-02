"""Read-only reconciliation; does not launch Go or revise raw failures."""
from pathlib import Path
import hashlib, json
ROOT=Path('/home/hatch/workspace/projects/LevNote')
OUT=ROOT/'tasks/s384-evidence'
def save(name,value):
    with (OUT/name).open('x') as f: json.dump(value,f,ensure_ascii=False,indent=2);f.write('\n')
def sha(p): return hashlib.sha256(p.read_bytes()).hexdigest()
baseline=json.loads((OUT/'copy-baseline.json').read_text())
original_checks=[dict(path=r['path'],match=sha(ROOT/r['path'])==r['sha256']) for r in baseline]
assert all(r['match'] for r in original_checks)
copy_changes=[dict(path=r['path'],original_sha256=r['sha256'],diagnostic_sha256=sha(OUT/'tree'/r['path'])) for r in baseline if sha(OUT/'tree'/r['path'])!=r['sha256']]
assert [r['path'] for r in copy_changes]==['native/app/source_language_rename_tab_a15_test.go']
save('original-integrity-and-copy-delta.json',dict(original_checks=original_checks,copy_changes=copy_changes,new_copy_file='native/vendor/github.com/egoist/mygo/ui/s384_diagnostic.go'))
old=json.loads((ROOT/'tasks/s368b-evidence/run-03/frozen-inputs.json').read_text())['files']
old_checks=[dict(path=r['path'],match=sha(ROOT/r['path'])==r['sha256']) for r in old]
save('s368b-input-reconciliation.json',dict(total=len(old_checks),mismatches=[r for r in old_checks if not r['match']]))
raw=[]
for name in ['01-gap-nine','02-full-twenty-two']:
    p=ROOT/f'tasks/s368b-evidence/run-03/{name}.jsonl'
    for line,l in enumerate(p.read_text().splitlines(),1):
        r=json.loads(l)
        if r.get('Test') in ['TestA15TabfixReadyButtonsAndListSequence','TestA15TabfixForeignInputsBlockTraversal']:
            raw.append(dict(path=str(p.relative_to(ROOT)),line=line,event=r))
save('s368b-two-identities-extract.json',raw)
snapshots=[]
for p in sorted(OUT.glob('run-*-snapshots/*.json')):
    s=json.loads(p.read_text());k=s['toolkit'];at=k['at_tree']
    item={key:s.get(key) for key in ['test','phase','visible','presentation','presentation_current','activation','request','owner','rename','composition_generation','source_composing','source_version','source_selection_generation','source_input_error','original_valid_error','app_message','name_found']}
    item.update(snapshot=str(p.relative_to(ROOT)),toolkit_focused=k['focused'],at_focus=at['Focus'],at_focused_nodes=[n for n in at['Nodes'] if n['ID']==at['Focus']],focus_chain=k['focus_chain'])
    if s['phase']=='tab-after-文档编辑区':
        item['focus_order']=[dict(id=r['id'],label=r.get('access',{}).get('Label'),tab_stop=r['tab_stop'],group=r['group']) for r in k['focus_order']]
    snapshots.append(item)
save('snapshot-summary.json',snapshots)
monitor=[json.loads(l) for l in (OUT/'proc-monitor.jsonl').read_text().splitlines()]
launch={stage:json.loads((OUT/(stage+'-launch.json')).read_text())['host_pgrp'] for stage in ['run-01','run-02']}
foreign=[r for r in monitor if any(p['host_pgrp']!=launch[r['stage']] for p in r['processes'])]
save('slot-reconciliation.json',dict(samples=len(monitor),first=monitor[0]['time'],last=monitor[-1]['time'],foreign_samples=foreign,launch_groups=launch,competing_lock_exit=json.loads((OUT/'slot.json').read_text())['competing_lock_exit']))
assert not foreign
print('Originals unchanged:',len(original_checks),'S368b inputs:',len(old_checks),'mismatches:',len([r for r in old_checks if not r['match']]),'snapshots:',len(snapshots),'proc samples:',len(monitor))
