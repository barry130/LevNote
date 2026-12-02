from pathlib import Path
import os,sys,json,hashlib,datetime,time,subprocess,fcntl,signal,collections,shlex,traceback
ROOT=Path.cwd(); OUT=ROOT/'tasks/s382-evidence'
FROZEN=json.loads((OUT/'frozen-inputs.json').read_text())
WL=json.loads((OUT/'graphview-whitelist-frozen.json').read_text())
PREFIX='levnote.local/native/'; GRAPH=PREFIX+'modules/graphview'
STAGE=sys.argv[1]
D=OUT/STAGE;D.mkdir()
def now():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def save(name,data):
 with (D/name).open('x') as f:json.dump(data,f,ensure_ascii=False,indent=2);f.write('\n')
def append(name,data):
 with (D/name).open('a') as f:f.write(json.dumps(data,ensure_ascii=False)+'\n');f.flush()
def pin(p):
 b=p.read_bytes();s=p.lstat();return {'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest(),'mode':s.st_mode,'nlink':s.st_nlink,'symlink':p.is_symlink()}
def inputs():
 current={str(p.relative_to(ROOT)) for root in FROZEN['roots'] for p in (ROOT/root).rglob('*') if p.is_file()}
 expected_roots={p for p in FROZEN['files'] if any(p.startswith(r+'/') for r in FROZEN['roots'])}
 diff=[{'path':p,'change':'added'} for p in sorted(current-expected_roots)]
 for p,want in FROZEN['files'].items():
  try:actual=pin(ROOT/p)
  except FileNotFoundError:actual=None
  if actual!=want:diff.append({'path':p,'expected':want,'actual':actual})
 return {'time':now(),'count':len(FROZEN['files']),'equal':not diff,'differences':diff}
def scan():
 found=[];errors=[];ppids={}
 for p in Path('/proc').iterdir():
  if not p.name.isdigit():continue
  try:
   argv=[os.fsdecode(a) for a in (p/'cmdline').read_bytes().split(b'\0') if a]
   raw=(p/'stat').read_text();tail=raw[raw.rfind(')')+2:].split();ppids[int(p.name)]=int(tail[1])
   exe=os.path.basename(argv[0]) if argv else ''
   if exe in ('go','go.exe','compile','link','gofmt','test2json','asm','cgo','vet') or exe.endswith(('.test','.test.exe')):found.append({'pid':int(p.name),'ppid':int(tail[1]),'argv':argv})
  except (FileNotFoundError,ProcessLookupError):pass
  except Exception as e:errors.append({'pid':p.name,'error':str(e)})
 return {'time':now(),'processes':found,'errors':errors,'ppids':ppids}
def lockinfo():return {'time':now(),'pid':os.getpid(),'fd':lock.fileno(),'target':os.readlink('/proc/self/fd/'+str(lock.fileno())),'fdinfo':Path('/proc/self/fd/'+str(lock.fileno())+'info').read_text() if False else Path('/proc/self/fdinfo/'+str(lock.fileno())).read_text()}
def briefscan(s):return {k:v for k,v in s.items() if k!='ppids'}
def fail(reason,data):
 save('STOP.json',{'time':now(),'reason':reason,'data':data});raise RuntimeError(reason)
def guard(label):
 g=inputs();save(label+'-inputs.json',g)
 if not g['equal']:fail('INPUT_DRIFT',g)
def run(label,args,jsonl=False):
 guard(label+'-before')
 s=scan();save(label+'-proc-before.json',briefscan(s))
 if s['processes'] or s['errors']:fail('GO_SLOT_NOT_EXCLUSIVE',briefscan(s))
 cmd=['bash','.localtools/native-go.sh']+args
 save(label+'-command.json',{'time':now(),'cwd':str(ROOT),'argv':cmd,'shellDisplay':shlex.join(cmd),'lock':lockinfo()})
 stdout=D/(label+('.jsonl' if jsonl else '.stdout'));stderr=D/(label+'.stderr')
 with stdout.open('xb') as out,stderr.open('xb') as err:
  p=subprocess.Popen(cmd,cwd=ROOT,stdout=out,stderr=err,start_new_session=True,pass_fds=(lock.fileno(),))
  save(label+'-launch.json',{'time':now(),'pid':p.pid,'processGroup':p.pid,'lock':lockinfo()})
  interrupted=None;last=0
  while p.poll() is None:
   s=scan();owned={os.getpid(),p.pid};changed=True
   while changed:
    changed=False
    for pid,ppid in s['ppids'].items():
     if ppid in owned and pid not in owned:owned.add(pid);changed=True
   foreign=[x for x in s['processes'] if x['pid'] not in owned]
   append('proc-monitor.jsonl',{'command':label,**briefscan(s),'foreign':foreign,'lock':lockinfo()})
   if foreign or s['errors']:interrupted={'reason':'GO_SLOT_OVERLAP','scan':briefscan(s),'foreign':foreign}
   if time.monotonic()-last>=2:
    g=inputs();last=time.monotonic()
    if not g['equal']:interrupted={'reason':'INPUT_DRIFT','guard':g}
   if interrupted:
    os.killpg(p.pid,signal.SIGTERM)
    try:p.wait(timeout=5)
    except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL)
    break
   time.sleep(.25)
  code=p.wait()
 with (D/(label+'.exit')).open('x') as f:f.write(str(code)+'\n')
 save(label+'-wait.json',{'time':now(),'pid':p.pid,'exit':code,'rawStreams':{'stdout':pin(stdout),'stderr':pin(stderr)},'interrupted':interrupted,'lock':lockinfo()})
 guard(label+'-after')
 s=scan();save(label+'-proc-after.json',briefscan(s))
 if interrupted:fail(interrupted['reason'],interrupted)
 if s['processes'] or s['errors']:fail('GO_POST_SCAN_NOT_EMPTY',briefscan(s))
 if code:fail('REAL_COMMAND_FAILURE',{'command':label,'exit':code,'stdout':str(stdout),'stderr':str(stderr)})
 return [json.loads(l) for l in stdout.read_text().splitlines()] if jsonl else stdout.read_text()
def ledger(label,events,expected):
 rows=collections.defaultdict(list)
 for e in events:
  if e.get('Test'):rows[(e['Package'],e['Test'])].append(e)
 entries=[]
 for (pkg,name),es in sorted(rows.items()):
  runs=[i for i,e in enumerate(es) if e['Action']=='run'];terms=[(i,e['Action']) for i,e in enumerate(es) if e['Action'] in ('pass','fail','skip')]
  entries.append({'package':pkg,'test':name,'level':'nested' if '/' in name else 'top','runs':len(runs),'terminals':len(terms),'result':terms[0][1].upper() if len(terms)==1 else 'NOT_RUN','ordered':len(runs)==len(terms)==1 and runs[0]<terms[0][0]})
 actual={x['test'] for x in entries if x['runs']};actual_top={x for x in actual if '/' not in x}
 exact=(actual==set(expected)) if label=='graphview' else (actual_top==set(expected))
 result={'time':now(),'entries':entries,'counts':dict(collections.Counter(x['result'] for x in entries)),'top':sum(x['level']=='top' for x in entries),'nested':sum(x['level']=='nested' for x in entries),'expectedCount':len(expected),'expectedKind':'full' if label=='graphview' else 'top','actualFull':len(actual),'actualTop':len(actual_top),'setEqual':exact,'missing':sorted(set(expected)-(actual if label=='graphview' else actual_top)),'extra':sorted((actual if label=='graphview' else actual_top)-set(expected)),'packageTerminals':[e for e in events if not e.get('Test') and e['Action'] in ('pass','fail','skip')]}
 save(label+'-ledger.json',result)
 if not exact or any(not x['ordered'] or x['result'] not in ('PASS','SKIP') for x in entries):fail('IDENTITY_OR_TERMINAL_MISMATCH',result)
 if any(n.split('/')[0] in WL['excluded'] for n in actual):fail('FORBIDDEN_A8_IDENTITY_EXECUTED',sorted(actual))
 print(json.dumps({'command':label,'counts':result['counts'],'top':result['top'],'nested':result['nested'],'setEqual':exact}),flush=True)
 return result
lock=open('/tmp/levnote-native-go.slot.lock','a+')
save('lock-requested.json',{'time':now(),'pid':os.getpid()})
try:
 try:fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 except BlockingIOError:fail('LOCK_BUSY_NO_GO_LAUNCH',{})
 save('lock-acquired.json',lockinfo())
 guard('stage-start')
 if STAGE=='test':
  events=run('00-enumerate',['test','-json','-list','.','-run','^$','-vet=off','-p=1','./formats/...','./modules/...'],True)
  inventory=collections.defaultdict(list);packages=set()
  for e in events:
   if e.get('Action')=='run':fail('ENUMERATION_EXECUTED_TEST',e)
   if e.get('Package'):packages.add(e['Package'])
   line=e.get('Output','').strip()
   if e.get('Package') and line.startswith(('Test','Example','Fuzz','Benchmark')) and ' ' not in line:inventory[e['Package']].append(line)
  inv={p:sorted(n for n in inventory[p] if not n.startswith('Benchmark')) for p in sorted(packages)}
  assert set(inv[GRAPH])==set(WL['allSourceTop'])
  save('enumerated-all-identities.json',{'time':now(),'packages':inv,'benchmarks':{p:[n for n in inventory[p] if n.startswith('Benchmark')] for p in sorted(packages)}})
  plan=[('formats-'+pkg.rsplit('/',1)[-1],pkg,inv[pkg],None) for pkg in sorted(packages) if pkg.startswith(PREFIX+'formats/')]
  plan+=[('graphview',GRAPH,WL['full'],WL['runRegex'])]
  plan+=[('modules-'+pkg[len(PREFIX):].replace('/','-'),pkg,inv[pkg],None) for pkg in sorted(packages) if pkg.startswith(PREFIX+'modules') and pkg!=GRAPH]
  save('execution-plan-frozen.json',{'time':now(),'commands':plan,'noAppUiCoreTests':True})
  results=[]
  for label,pkg,expected,regex in plan:
   args=['test','-json','-vet=off','-p=1','-parallel=1','-count=1','-timeout=300s']
   if regex:args+=['-run',regex]
   args+=['./'+pkg[len(PREFIX):]+'/']
   ev=run(label,args,True)
   results.append({'command':label,'package':pkg,'ledger':ledger(label,ev,expected)})
  save('stage-review.json',{'time':now(),'result':'PASS','kind':'EXECUTOR_MECHANICAL_REVIEW_NOT_INDEPENDENT_ACCEPTANCE','results':results,'graphWhitelistExact':True,'A8Executed':0})
 elif STAGE=='vet':
  assert json.loads((OUT/'test/stage-review.json').read_text())['result']=='PASS'
  run('vet-formats-modules',['vet','-p=1','./formats/...','./modules/...'])
  save('stage-review.json',{'time':now(),'result':'PASS','commandCount':1,'kind':'COMMAND_LEVEL_NO_PER_ITEM_TERMINALS','independentAcceptance':False})
 elif STAGE=='build':
  assert json.loads((OUT/'vet/stage-review.json').read_text())['result']=='PASS'
  roots=['./app/','./cmd/...','./core/...','./formats/...','./modules/...','./ui/...']
  for i,r in enumerate(roots):run(f'build-{i+1:02d}', ['build','-p=1',r])
  save('stage-review.json',{'time':now(),'result':'PASS','roots':roots,'rootCount':6,'kind':'COMMAND_LEVEL_PER_ROOT','independentAcceptance':False})
 else:raise ValueError(STAGE)
except Exception as e:
 if not (D/'STOP.json').exists():save('STOP.json',{'time':now(),'reason':'RUNNER_ERROR','error':str(e),'traceback':traceback.format_exc()})
 print('STOP: '+str(e),flush=True);sys.exit(1)
finally:
 save('lock-release-requested.json',lockinfo())
 fcntl.flock(lock,fcntl.LOCK_UN);lock.close()
 save('lock-released.json',{'time':now(),'pid':os.getpid()})
