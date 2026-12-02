from pathlib import Path
import datetime, hashlib, json

ROOT=Path.cwd()
D=ROOT/'tasks/s396-evidence'

def read(name): return json.loads((D/name).read_text())
def pin(path):
    p=ROOT/path
    data=p.read_bytes(); s=p.lstat()
    return dict(bytes=len(data),sha256=hashlib.sha256(data).hexdigest(),mode=s.st_mode,nlink=s.st_nlink,symlink=p.is_symlink())

checks={}
plan=read('execution-plan.json')
stage=read('stage-result.json')
acquired=read('lock-acquired.json')
released=read('lock-released.json')
lockline=[x for x in acquired['fdinfo'].splitlines() if 'FLOCK' in x]
assert len(lockline)==1 and 'WRITE' in lockline[0]
assert not any('FLOCK' in x for x in released['fdinfo'].splitlines())
assert plan['independentReviewer']==dict(name='星驰',id='X139',appointedBy='Bodhi in S396 brief',status='PENDING')
assert plan['time'] < acquired['time'] < released['time']
checks['reviewerPreappointedAndPending']=True
assert stage['verdict']=='PASS' and len(stage['commands'])==2
for c,result in zip(plan['commands'],stage['commands']):
    label=c['label']; argv=c['argv']
    assert argv==['bash','.localtools/native-go.sh','build','-p=1', './formats/...' if label=='01-formats' else './modules/...']
    command=read(label+'-command.json'); launch=read(label+'-launch.json'); completion=read(label+'-completion.json')
    assert completion==result and command['argv']==completion['argv']==argv
    assert completion['exit']==0 and completion['verdict']=='PASS' and completion['interrupted'] is None
    assert (D/(label+'.exit')).read_bytes()==b'0\n'
    assert acquired['time'] < command['time'] < launch['time'] < completion['time'] < released['time']
    assert lockline[0] in launch['fdinfo'].splitlines()
    for stream in ['stdout','stderr']:
        assert pin(D/(label+'.'+stream))==completion[stream]
        assert completion[stream]['bytes']==0
checks['twoBuildCommandsExitsAndOriginalOutputs']=True
assert lockline[0] in read('lock-release-requested.json')['fdinfo'].splitlines()
checks['exclusiveFlockCoversBothCommandsAndFinalGuard']=True
guards=sorted(D.glob('*-inputs.json'))
assert len(guards)==7
exception='native/app/source_language_rename_tab_a15_test.go'
for path in guards:
    g=json.loads(path.read_text())
    assert g['count']==g['actualCount']==1417 and g['rootSetEqual']
    assert not g['equal'] and g['a11RelevantEqual'] and not g['blockingDifferences']
    assert len(g['differences'])==1 and g['differences']==g['acceptedS395Differences']
    assert g['differences'][0]['path']==exception
    assert g['differences'][0]['actual']==plan['exceptionPin']
assert read('stage-final-inputs.json')['time'] < read('lock-release-requested.json')['time']
checks['sevenGuardsHonestOneExceptionZeroRelevantDrift']=True
assessment=read('s395-exception-assessment.json')
assert set(assessment['changedFunctions'])=={'TestA15TabfixReadyButtonsAndListSequence','TestA15TabfixForeignInputsBlockTraversal'}
assert assessment['observedPin']==plan['exceptionPin']
for file,key in [('s395-app-test.before','frozenPin'),('s395-app-test.observed','observedPin')]:
    p=pin(D/file)
    assert all(p[k]==assessment[key][k] for k in ['bytes','sha256'])
assert not read('dependency-scope-check.json')['reverseAppOrCmdImportHits']
checks['s395SourceScopeAndDependencyRecord']=True
assert read('a11-pin-check.json')['allFiveMatch']
assert all(read('a11-pin-check.json')['matches'].values())
for p,w in read('baseline-consumption.json')['sources'].items(): assert pin(p)==w
checks['fivePinsAndConsumedBaselinesUnchanged']=True
events=[json.loads(x) for x in (D/'slot-events.jsonl').read_text().splitlines()]
monitor=[json.loads(x) for x in (D/'proc-monitor.jsonl').read_text().splitlines()]
assert len(events)==4 and all(not r['processes'] and not r['errors'] for r in events)
assert len(monitor)==9 and all(not r['foreign'] and not r['errors'] for r in monitor)
assert stage['waits']==[] and acquired['waitCount']==released['waitCount']==0
for c in plan['commands']:
    observations=[p for r in monitor if r['command']==c['label'] for p in r['processes'] if Path(p['argv'][0]).name=='go']
    assert observations
    assert all(p['argv'][1:]==c['argv'][2:] and p['ppid']==acquired['procPID'] for p in observations)
checks['procScansNoOverlapNoErrorsNoConflictWait']=True
assert not (D/'STOP.json').exists() and not (D/'PRELAUNCH-STOP.json').exists()
with (D/'mechanical-check.json').open('x') as f:
    json.dump(dict(time=datetime.datetime.now(datetime.timezone.utc).isoformat(),
        kind='EXECUTOR_MECHANICAL_CHECK_NOT_INDEPENDENT_REVIEW',verdict='PASS',checks=checks,
        guards=len(guards),outsideScans=len(events),monitorRows=len(monitor),independentReview='X139 PENDING'),f,ensure_ascii=False,indent=2)
    f.write('\n')
files=[*sorted(D.iterdir()),ROOT/'tasks/s396-result.md']
entries={str(p.relative_to(ROOT)):pin(p) for p in files if p.is_file()}
with (D/'artifact-manifest.json').open('x') as f:
    json.dump(dict(time=datetime.datetime.now(datetime.timezone.utc).isoformat(),count=len(entries),files=entries,
        excludesSelf=True),f,ensure_ascii=False,indent=2)
    f.write('\n')
print(json.dumps(dict(verdict='PASS',checks=checks,artifactCount=len(entries)),ensure_ascii=False))
