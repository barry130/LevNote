#!/usr/bin/env python3
import datetime,errno,fcntl,hashlib,json,os,pathlib,signal,stat,subprocess,sys,threading,time,traceback
R=pathlib.Path('/home/hatch/workspace/projects/LevNote'); E=R/'tasks/s423-evidence'; O=E/'run-02/recovery-01'
L=pathlib.Path('/tmp/levnote-native-go.slot.lock'); X=pathlib.Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x134l-result.md')
A=pathlib.Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/s424-brief.txt')
G='S423-A15-Tab-Freeze-05'; MH='41bce6d8a9b659d2f1b6b4f2a35cac281d9f4ea11eef6f1c17ea1ba68270bd17'
PH='36b73972511d6fe116af1c28af78ec5c5e819299e0068bf072dc06b7873a547f'; AMH='71f28ab1c920636a8f63a2306ec36969900ebb4895423e3be51a1b78dc5fe46c'; TARGET=.25
XH='4e37ae276f475cf5edb849f1f429e6ef97f792ec4a6c6d2a8380f188620a63a5'; AH='9330ade3f9c5d6feb33da7df767a2b87ddc114c65fe6c6b8939f1a39b74be429'
def utc():return datetime.datetime.now(datetime.timezone.utc).isoformat()
def hfile(p):
 h=hashlib.sha256()
 with open(p,'rb') as f:
  for b in iter(lambda:f.read(1048576),b''):h.update(b)
 return h.hexdigest()
def dump(p,x):pathlib.Path(p).write_text(json.dumps(x,ensure_ascii=False,indent=2)+'\n')
def append(p,x,lk=None):
 line=json.dumps(x,ensure_ascii=False,separators=(',',':'))+'\n'
 if lk:
  with lk:
   with open(p,'a',encoding='utf8') as f:f.write(line);f.flush()
 else:
  with open(p,'a',encoding='utf8') as f:f.write(line);f.flush()
def sf(s):return {'bytes':s.st_size,'inode':s.st_ino,'mode':s.st_mode,'mtime_ns':s.st_mtime_ns,'ctime_ns':s.st_ctime_ns}
class Stop(Exception):pass
class S:
 def __init__(self):
  self.namespace_pid=os.getpid()
  self.pid=int(pathlib.Path('/proc/self/stat').read_text().split(' ',1)[0])
  self.start=self.ps(self.pid)['starttime'];self.ns={}
  for n in ('pid','mnt','user'):
   try:self.ns[n]=os.readlink('/proc/self/ns/'+n)
   except Exception as e:self.ns[n]={'not_visible':repr(e)}
  self.p=json.loads((E/'execution-plan-frozen.json').read_text());self.f=json.loads((E/'frozen-inputs.json').read_text())
  self.c=json.loads((E/'consumed-inputs.json').read_text());self.a=json.loads((E/'artifact-manifest.json').read_text())
  self.d=json.loads((E/'delivery-pins.json').read_text());self.v=json.loads((E/'final-verification.json').read_text())
  self.x=X.read_bytes();self.assign=A.read_bytes();self.assignment_text=self.assign.decode('utf-8')
  self.xpin=sf(os.stat(X,follow_symlinks=False))|{'sha256':hfile(X)}
  self.apin=sf(os.stat(A,follow_symlinks=False))|{'sha256':hfile(A)}
  ampath=E/'artifact-manifest.json';ams=os.stat(ampath,follow_symlinks=False)
  self.artifact_manifest_pin=sf(ams)|{'sha256':hfile(ampath)}
  self.fd=None;self.ident=None;self.reason=None;self.merr=None
  self.halt=threading.Event();self.cv=threading.Condition();self.pause=False;self.busy=False
  self.gt=None;self.pt=None;self.prevgs=None;self.prevge=None;self.prevps=None;self.prevpe=None;self.ng=0;self.np=0
  self.lk=threading.Lock();self.plk=threading.Lock();self.results=[]
 def ps(self,pid):
  s=pathlib.Path('/proc',str(pid),'stat').read_text();j=s.rfind(')');q=s[j+2:].split()
  return {'pid':int(s[:s.find(' ')]),'comm':s[s.find('(')+1:j],'state':q[0],'ppid':int(q[1]),'pgid':int(q[2]),'sid':int(q[3]),'starttime':q[19]}
 def lockcheck(self):
  f=os.fstat(self.fd);p=os.stat(L,follow_symlinks=False)
  if not stat.S_ISREG(f.st_mode) or not stat.S_ISREG(p.st_mode) or (f.st_dev,f.st_ino)!=self.ident or (p.st_dev,p.st_ino)!=self.ident:raise Stop('lock fd/path identity changed')
  return {'fd_device':f.st_dev,'fd_inode':f.st_ino,'path_device':p.st_dev,'path_inode':p.st_ino}
 def probe(self,label):
  before=self.lockcheck()
  code="""import errno,fcntl,json,os,sys
f=os.open(sys.argv[1],os.O_RDWR|os.O_CLOEXEC);s=os.fstat(f);r='';n=None
try: fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB);r='ACQUIRED'
except BlockingIOError as e:r='BLOCKED';n=e.errno
print(json.dumps({'dev':s.st_dev,'ino':s.st_ino,'result':r,'errno':n}))
sys.exit(0 if r=='BLOCKED' and n in (errno.EAGAIN,errno.EWOULDBLOCK) else 3)
"""
  a=time.monotonic_ns();z=subprocess.run([sys.executable,'-c',code,str(L)],capture_output=True,text=True,close_fds=True,timeout=10);b=time.monotonic_ns()
  after=self.lockcheck()
  try:o=json.loads(z.stdout.strip())
  except Exception as e:o={'parse_error':repr(e),'stdout':z.stdout}
  row={'label':label,'started_utc':utc(),'started_monotonic_ns':a,'completed_monotonic_ns':b,'duration_seconds':(b-a)/1e9,
   'exit_code':z.returncode,'wait_complete':True,'result':o,'stderr':z.stderr,'before':before,'after':after,
   'same_inode':o.get('dev')==before['fd_device'] and o.get('ino')==before['fd_inode'],
   'denied_eagain':o.get('result')=='BLOCKED' and o.get('errno') in (errno.EAGAIN,errno.EWOULDBLOCK)}
  append(O/'lock-probes.jsonl',row)
  if z.returncode or not row['same_inode'] or not row['denied_eagain']:raise Stop('independent lock contender failed: '+label)
 def checkfile(self,row,cat,errors,count):
  p=pathlib.Path(row['path']);p=p if p.is_absolute() else R/p
  try:
   x=os.stat(p,follow_symlinks=False)
   if not stat.S_ISREG(x.st_mode):raise OSError('not regular file')
   h=hfile(p);y=os.stat(p,follow_symlinks=False);count[cat]+=1
   want={k:row[k] for k in ('bytes','inode','mode','mtime_ns','ctime_ns')};got=sf(y)
   if want!=got or h!=row['sha256'] or sf(x)!=got:errors.append({'category':cat,'path':row['path'],'expected':want|{'sha256':row['sha256']},'actual':got|{'sha256':h},'changed_during_read':sf(x)!=got})
  except Exception as e:errors.append({'category':cat,'path':row['path'],'unreadable':True,'reason':repr(e)})
 def checkdir(self,row,cat,errors,count):
  p=pathlib.Path(row['path']);p=p if p.is_absolute() else R/p
  try:
   got=sorted(os.listdir(p));count[cat]+=1
   if got!=sorted(row['children']):errors.append({'category':cat,'path':row['path'],'expected_children':sorted(row['children']),'actual_children':got})
  except Exception as e:errors.append({'category':cat,'path':row['path'],'unreadable':True,'reason':repr(e)})
 def guard(self,label):
  wall=utc();a=time.monotonic_ns();self.ng+=1;err=[];c={'sf':0,'sd':0,'cf':0,'cd':0,'af':0,'gate':0}
  for x in self.f['files']:self.checkfile(x,'sf',err,c)
  for x in self.f['directory_membership']:self.checkdir(x,'sd',err,c)
  for x in self.c['files']:self.checkfile(x,'cf',err,c)
  for x in self.c['directory_membership']:self.checkdir(x,'cd',err,c)
  for x in self.a['files']:self.checkfile(x,'af',err,c)
  self.checkfile({'path':str(X),**self.xpin},'gate',err,c)
  self.checkfile({'path':str(A),**self.apin},'gate',err,c)
  pins=[]
  for p,row in [(E/'frozen-inputs.json',self.d['frozen_manifest']),(E/'execution-plan-frozen.json',self.d['machine_plan']),
    (E/'execution-plan.md',self.d['readable_plan']),(E/'artifact-manifest.json',self.artifact_manifest_pin)]:
   try:
    s=os.stat(p,follow_symlinks=False);got=sf(s)|{'sha256':hfile(p)}
    want={k:row[k] for k in ('bytes','inode','mode','mtime_ns','ctime_ns')}|{'sha256':row['sha256']}
    pins.append({'path':str(p),'matches':got==want,'actual':got,'expected':want})
    if got!=want:err.append({'category':'generation_pin','path':str(p),'actual':got,'expected':want})
   except Exception as e:err.append({'category':'generation_pin','path':str(p),'unreadable':True,'reason':repr(e)})
  li=self.lockcheck();self.probe('guard-%04d-%s'%(self.ng,label));b=time.monotonic_ns()
  row={'round':self.ng,'label':label,'started_utc':wall,'completed_utc':utc(),'started_monotonic_ns':a,'completed_monotonic_ns':b,
   'duration_seconds':(b-a)/1e9,'start_interval_seconds':None if self.prevgs is None else (a-self.prevgs)/1e9,
   'gap_from_previous_completion_seconds':None if self.prevge is None else (a-self.prevge)/1e9,
   'files_checked':c['sf'],'directories_checked':c['sd'],'consumed_files_checked':c['cf'],
   'consumed_directories_checked':c['cd'],'sealed_artifacts_checked':c['af'],'gate_files_checked':c['gate'],
   'drift':[e for e in err if not e.get('unreadable') and 'actual_children' not in e],
   'unreadable':[e for e in err if e.get('unreadable')],'membership_drift':[e for e in err if 'actual_children' in e],
   'pin_checks':pins,'errors':err,'lock_identity':li,'zero_drift':not err,
   'complete':c=={'sf':len(self.f['files']),'sd':len(self.f['directory_membership']),
   'cf':len(self.c['files']),'cd':len(self.c['directory_membership']),'af':len(self.a['files']),'gate':2}}
  self.prevgs=a;self.prevge=b;append(O/'input-monitor.jsonl',row,self.lk)
  if not row['complete'] or err:raise Stop('full guard failed/incomplete at '+label)
  return row
 def contract(self):
  if self.p['generation']!=G or hashlib.sha256((E/'frozen-inputs.json').read_bytes()).hexdigest()!=MH or hashlib.sha256((E/'execution-plan-frozen.json').read_bytes()).hexdigest()!=PH:raise Stop('manifest/plan pin mismatch')
  if hashlib.sha256(self.x).hexdigest()!=XH or 'PREFLIGHT_PASS' not in self.x.decode() or 'Freeze-05' not in self.x.decode():raise Stop('X134 Freeze-05 preflight gate failed')
  if hashlib.sha256(self.assign).hexdigest()!=AH or 'S424-ONLY' not in self.assignment_text:raise Stop('Control S424 assignment gate failed')
  if self.artifact_manifest_pin['sha256']!=AMH:raise Stop('artifact manifest pin mismatch')
  if len(self.p['stages'])!=3:raise Stop('stage count mismatch')
  ex=set(self.p['excluded_identities']);nums={'01-full-twenty-two':(22,22),'02-app-related-t02-color':(55,168),'03-editor-existing':(166,525)}
  for s in self.p['stages']:
   if (len(s['roots']),len(s['expected']))!=nums[s['name']] or (set(s['roots'])|set(s['expected']))&ex:raise Stop('identity/exclusion mismatch')
   allowed=['levnote.local/native/ui/editor::TestRenderAcceptance'] if s['name']=='03-editor-existing' else []
   if s['allowed_skips']!=allowed:raise Stop('allowed SKIP mismatch')
  return {'x134':'PREFLIGHT_PASS','x134_result_path':str(X),'x134_sha256':hashlib.sha256(self.x).hexdigest(),
   'assignment_source_path':str(A),'assignment_text':self.assignment_text,'assignment_sha256':hashlib.sha256(self.assign).hexdigest(),
   'executor_seat':'S424-ONLY','executor_identity':'caller-designated Xingchi execution seat','pid':self.pid,'namespace_pid':self.namespace_pid,'starttime':self.start,'namespace':self.ns,'generation':G,
   'manifest_sha256':MH,'plan_sha256':PH,'stage_counts':nums,'S374':len(ex),'app_full_package':'DEFERRED'}
 def snapshot(self):
  es=[]
  for it in os.scandir('/proc'):
   if not it.name.isdigit():continue
   pid=int(it.name);x={'pid':pid};miss={}
   try:x.update(self.ps(pid))
   except Exception as e:miss['stat']=repr(e)
   for k,fn in [('argv',lambda:pathlib.Path('/proc',str(pid),'cmdline').read_bytes()),('status',lambda:pathlib.Path('/proc',str(pid),'status').read_text(errors='replace')),('exe',lambda:os.readlink('/proc/%d/exe'%pid)),('cwd',lambda:os.readlink('/proc/%d/cwd'%pid))]:
    try:
     v=fn()
     if k=='argv':v=[q.decode('utf8','surrogateescape') for q in v.rstrip(b'\0').split(b'\0')] if v else []
     x[k]=v
    except Exception as e:miss[k]=repr(e)
   if miss:x['not_visible']=miss
   es.append(x)
  by={x['pid']:x for x in es};rel=[]
  for x in es:
   av=x.get('argv',[]);cm=x.get('comm','');ex=pathlib.PurePosixPath(x.get('exe','')).name
   wrap=len(av)>=3 and pathlib.PurePosixPath(av[0]).name in ('bash','sh') and av[1].endswith('.localtools/native-go.sh') and av[2]=='test'
   if not (ex=='go' or cm=='go' or ex in ('compile','link','asm','pack') or cm in ('compile','link','asm','pack') or ex.endswith('.test') or cm.endswith('.test') or wrap):continue
   cur=x['pid'];own=cur==self.pid;seen=set()
   while not own and cur in by and cur not in seen:
    seen.add(cur);pa=by[cur].get('ppid')
    if pa==self.pid:own=True;break
    cur=pa
    if cur is None:break
   rel.append({'pid':x['pid'],'comm':cm,'exe':x.get('exe'),'argv':av,'ppid':x.get('ppid'),'starttime':x.get('starttime'),'owned':own})
  return {'visible_count':len(es),'entries':es,'relevant':rel,'external_relevant':[x for x in rel if not x['owned']]}
 def procs(self,label):
  w=utc();a=time.monotonic_ns();self.np+=1;s=self.snapshot();b=time.monotonic_ns();gap=None if self.prevps is None else (a-self.prevps)/1e9
  row={'round':self.np,'label':label,'started_utc':w,'completed_utc':utc(),'started_monotonic_ns':a,'completed_monotonic_ns':b,
   'duration_seconds':(b-a)/1e9,'start_interval_seconds':gap,'gap_from_previous_completion_seconds':None if self.prevpe is None else (a-self.prevpe)/1e9,
   'target_seconds':TARGET,'target_met':None if gap is None else gap<=TARGET,'visible_process_count':s['visible_count'],
   'relevant':s['relevant'],'external_relevant':s['external_relevant'],
   'not_visible_count':sum(bool(x.get('not_visible')) for x in s['entries']),
   'not_visible':[{'pid':x['pid'],'fields':x['not_visible']} for x in s['entries'] if x.get('not_visible')]}
  self.prevps=a;self.prevpe=b;append(O/'proc-monitor.jsonl',row,self.plk);return row,s
 def guardloop(self):
  try:
   while not self.halt.is_set():
    with self.cv:
     while self.pause and not self.halt.is_set():self.cv.wait(.1)
     if self.halt.is_set():return
     self.busy=True
    try:self.guard('continuous')
    finally:
     with self.cv:self.busy=False;self.cv.notify_all()
  except Exception as e:self.merr='input guard monitor: '+repr(e);self.reason=self.merr;self.halt.set()
 def procloop(self):
  try:
   while not self.halt.is_set():
    r,_=self.procs('continuous')
    if r['external_relevant']:raise Stop('external visible Go/wrapper/compiler/test process')
    self.halt.wait(max(0,TARGET-r['duration_seconds']))
  except Exception as e:self.merr='proc monitor: '+repr(e);self.reason=self.merr;self.halt.set()
 def boundary(self,label):
  with self.cv:
   self.pause=True
   while self.busy:self.cv.wait(.1)
  try:
   if self.merr:raise Stop(self.merr)
   return self.guard(label)
  finally:
   with self.cv:self.pause=False;self.cv.notify_all()
 def classify(self,s,p,exitc,timed,waited):
  ev=[];bad=[]
  for n,line in enumerate(p.read_text(errors='replace').splitlines(),1):
   try:ev.append(json.loads(line))
   except Exception as e:bad.append({'line':n,'error':repr(e),'raw':line})
  ids={x:{'identity':x,'run_count':0,'terminal_count':0,'status':'NOT_RUN'} for x in s['expected']}
  ex=set(self.p['excluded_identities']);xr=[];xt=[];unexpected=[];term={'pass':'PASS','fail':'FAIL','skip':'SKIP'}
  for e in ev:
   n=(e.get('Package','')+'::'+e.get('Test','')) if e.get('Test') else None
   if not n:continue
   if n in ex:
    if e.get('Action')=='run':xr.append(n)
    if e.get('Action') in term:xt.append(n)
   if n not in ids:
    if e.get('Action')=='run' or e.get('Action') in term:unexpected.append({'identity':n,'action':e.get('Action')})
    continue
   if e.get('Action')=='run':ids[n]['run_count']+=1
   if e.get('Action') in term:ids[n]['terminal_count']+=1;ids[n]['status']=term[e['Action']]
  vals=list(ids.values());counts={k:sum(x['status']==k for x in vals) for k in ('PASS','FAIL','SKIP','NOT_RUN')}
  allowed=set(s['allowed_skips']);badskip=[x['identity'] for x in vals if x['status']=='SKIP' and x['identity'] not in allowed]
  incomplete=[x['identity'] for x in vals if x['run_count']!=1 or x['terminal_count']!=1]
  good=not bad and not unexpected and not xr and not xt and not incomplete
  passed=exitc==0 and not timed and waited and good and counts['FAIL']==0 and counts['NOT_RUN']==0 and not badskip
  return {'stage':s['name'],'counts':counts,'identities':vals,'exit_code':exitc,'timed_out':timed,'wait_complete':waited,
   'stage_pass':passed,'unauthorized_skips':badskip,'incomplete':incomplete,'unexpected':unexpected,
   'S374_runs':sorted(set(xr)),'S374_terminals':sorted(set(xt)),'invalid_jsonl':bad}
 def stage(self,i,s):
  self.boundary('before-stage-%02d'%i)
  if self.merr:raise Stop(self.merr)
  av=s['planned_argv_only'];want=['bash','.localtools/native-go.sh','test','-json','-p','1','-parallel','1','-count=1','-timeout=300s','-shuffle=off','-failfast']+s['packages']+['-run',s['run_regex']]
  if av!=want:raise Stop('exact argv mismatch')
  pfx=O/('%02d-%s'%(i,s['name']));jp=pathlib.Path(str(pfx)+'.jsonl');sp=pathlib.Path(str(pfx)+'.stdout.raw');ep=pathlib.Path(str(pfx)+'.stderr.raw')
  dump(str(pfx)+'.command.json',{'argv':av,'cwd':str(R),'selector_at_process_start':s['run_regex'],'generation':G})
  t=utc();a=time.monotonic_ns();timed=False
  with open(ep,'wb') as err:
   ch=subprocess.Popen(av,cwd=R,stdout=subprocess.PIPE,stderr=err,start_new_session=True,close_fds=True,bufsize=0)
   dump(str(pfx)+'.launch.json',{'pid':ch.pid,'stage':s['name'],'started_utc':t,'argv':av,'supervisor_pid':self.pid})
   caperr=[]
   def copy():
    try:
     with open(jp,'wb') as jf,open(sp,'wb') as rf:
      while True:
       b=ch.stdout.read(65536)
       if not b:break
       jf.write(b);rf.write(b)
      jf.flush();rf.flush()
    except Exception as e:caperr.append(repr(e))
   th=threading.Thread(target=copy);th.start();deadline=time.monotonic()+s['parent_budget_seconds']
   while ch.poll() is None:
    if self.merr or (self.halt.is_set() and self.reason):
     self.reason=self.reason or self.merr
     try:os.killpg(ch.pid,signal.SIGTERM)
     except OSError:pass
     try:ch.wait(timeout=5)
     except subprocess.TimeoutExpired:os.killpg(ch.pid,signal.SIGKILL);ch.wait()
     break
    if time.monotonic()>=deadline:
     timed=True
     try:os.killpg(ch.pid,signal.SIGTERM)
     except OSError:pass
     try:ch.wait(timeout=5)
     except subprocess.TimeoutExpired:os.killpg(ch.pid,signal.SIGKILL);ch.wait()
     break
    time.sleep(.05)
   exitc=ch.wait();th.join(30);done=time.monotonic_ns();waited=not th.is_alive()
  dump(str(pfx)+'.descendant-waits.json',{'pid':ch.pid,'wait_complete':waited,'exit_code':exitc,'timed_out':timed,'completed_monotonic_ns':done})
  res=self.classify(s,jp,exitc,timed,waited)
  res.update({'started_utc':t,'completed_utc':utc(),'duration_seconds':(done-a)/1e9,'argv':av,
   'jsonl':str(jp.relative_to(R)),'jsonl_sha256':hfile(jp),'stdout_raw':str(sp.relative_to(R)),
   'stdout_sha256':hfile(sp),'stderr_raw':str(ep.relative_to(R)),'stderr_sha256':hfile(ep),'capture_errors':caperr})
  self.results.append(res);dump(str(pfx)+'.receipt.json',res)
  self.boundary('after-stage-%02d'%i)
  if not res['stage_pass']:raise Stop('stage failed/incomplete; later stages NOT_RUN')
 def stopjoin(self):
  self.halt.set()
  with self.cv:self.pause=False;self.cv.notify_all()
  a=[]
  for th in (self.gt,self.pt):
   if th:
    th.join(30);a.append({'thread':th.name,'joined':not th.is_alive()})
  dump(O/'monitor-waits.json',{'time_utc':utc(),'threads':a,'complete':all(x['joined'] for x in a),'monitor_error':self.merr})
  if any(not x['joined'] for x in a) or self.merr:raise Stop('monitor join failed '+str(self.merr))
  return a
 def execute(self):
  entries=sorted(x.name for x in O.iterdir())
  if set(entries)-{'s424-supervisor.py'}:raise Stop('unexpected preexisting run entries '+repr(entries))
  self.fd=os.open(L,os.O_CREAT|os.O_RDWR|os.O_CLOEXEC,0o600);z=os.fstat(self.fd)
  if not stat.S_ISREG(z.st_mode):raise Stop('lock path not regular')
  try:fcntl.flock(self.fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
  except BlockingIOError as e:
   os.close(self.fd);self.fd=None
   raise Stop('own-fd flock unavailable '+repr(e))
  self.ident=(z.st_dev,z.st_ino);self.lockcheck()
  dump(O/'lock-acquired.json',{'path':str(L),'fd':self.fd,'device':z.st_dev,'inode':z.st_ino,'mode':z.st_mode,
    'flock':'LOCK_EX|LOCK_NB own supervisor fd','pid':self.pid,'namespace_pid':self.namespace_pid,'starttime':self.start,'namespace':self.ns,
    'proc_locks_pid_matching':'DISABLED','time_utc':utc()})
  contract=self.contract()
  dump(O/'seat-binding.json',{'time_utc':utc(),'assignment_source_path':str(A),'assignment_text':self.assignment_text,
   'assignment_sha256':hashlib.sha256(self.assign).hexdigest(),'executor_identity':'caller-designated Xingchi execution seat',
   'seat':'S424-ONLY','supervisor_pid':self.pid,'namespace_pid':self.namespace_pid,'starttime':self.start,'namespace':self.ns,
   'generation':G,'frozen_manifest_sha256':MH,'frozen_plan_sha256':PH,'run_root':str(O)})
  dump(O/'supervisor-launch.json',{'time_utc':utc(),'contract':contract,'initial_run_entries':entries,'run_root':str(O)})
  self.probe('startup');first=self.guard('startup')
  pr,snap=self.procs('pre-stage-01-baseline')
  dump(O/'proc-baseline.json',{'time_utc':utc(),'visible_count':snap['visible_count'],'processes':snap['entries'],
    'relevant':snap['relevant'],'external_relevant':snap['external_relevant'],'proc_locks_pid_matching':'DISABLED'})
  if snap['external_relevant']:raise Stop('external same-name process before stage 01')
  self.gt=threading.Thread(target=self.guardloop,name='input-guard',daemon=True);self.pt=threading.Thread(target=self.procloop,name='proc-monitor',daemon=True)
  self.gt.start();self.pt.start()
  for i,s in enumerate(self.p['stages'],1):self.stage(i,s)
  return first,snap
 def reportseal(self,first,baseline,final,waits):
  bystage={x['stage']:x for x in self.results};allrows=[]
  for stage in self.p['stages']:
   prior={x['identity']:x for x in bystage.get(stage['name'],{}).get('identities',[])}
   for identity in stage['expected']:
    allrows.append(prior.get(identity,{'identity':identity,'run_count':0,'terminal_count':0,'status':'NOT_RUN','stage':stage['name']}))
  totals={k:sum(x['status']==k for x in allrows) for k in ('PASS','FAIL','SKIP','NOT_RUN')}
  status={'generation':G,'executor_seat':'S424-ONLY','executor_identity':'caller-designated Xingchi execution seat',
   'assignment_source_path':str(A),'assignment_text':self.assignment_text,'assignment_sha256':hashlib.sha256(self.assign).hexdigest(),
   'x134':'PREFLIGHT_PASS','x134_result_path':str(X),'x134_sha256':hashlib.sha256(self.x).hexdigest(),'pid':self.pid,'namespace_pid':self.namespace_pid,'starttime':self.start,
   'namespace':self.ns,'manifest_sha256':MH,'plan_sha256':PH,'lock_identity':self.ident,'lock_path':str(L),
   'proc_locks_pid_matching':'DISABLED','stages':self.results,'all_identity_counts':totals,'all_identities':allrows,
   'later_stages_NOT_RUN':[x['name'] for x in self.p['stages'][len(self.results):]],
   'stop_reason':self.reason,'startup_guard':first,'final_guard':final,'monitor_waits':waits,
   'baseline_external_relevant':baseline.get('external_relevant',[]),'app_full_package':'DEFERRED',
   'old_results_imported':0,'Freeze04_passes_imported':0,'Freeze03_passes_imported':0,'S374_intersections':0}
  dump(O/'execution-result.json',status)
  if self.np:
   snap=self.snapshot();dump(O/'proc-final.json',{'time_utc':utc(),'visible_count':snap['visible_count'],'processes':snap['entries'],
    'relevant':snap['relevant'],'external_relevant':snap['external_relevant']})
  files=[]
  for p in sorted(O.iterdir()):
   if p.name=='evidence-seal.json' or not p.is_file():continue
   s=p.stat();files.append({'path':str(p.relative_to(R)),'bytes':s.st_size,'sha256':hfile(p),'inode':s.st_ino,'mode':s.st_mode,'mtime_ns':s.st_mtime_ns,'ctime_ns':s.st_ctime_ns})
  dump(O/'evidence-seal.json',{'generation':G,'sealed_utc':utc(),'files':files,
   'lock_held_at_seal':self.lockcheck(),'post_monitor_join_final_guard':final is not None,
   'final_guard_round':final['round'] if final else None,'report_path':'tasks/s424b-result.md'})
def main():
 s=S();first=None;base={};waits=[];final=None
 try:first,base=s.execute()
 except Exception as e:
  s.reason=s.reason or repr(e)
  dump(O/'supervisor-error.json',{'time_utc':utc(),'error':repr(e),'traceback':traceback.format_exc(),'stop_reason':s.reason})
 finally:
  try:waits=s.stopjoin()
  except Exception as e:
   s.reason=s.reason or repr(e);dump(O/'monitor-join-error.json',{'error':repr(e),'traceback':traceback.format_exc()})
  if s.fd is not None:
   try:final=s.guard('post-monitor-join-final');dump(O/'final-full-guard.json',final)
   except Exception as e:
    s.reason=s.reason or repr(e);dump(O/'final-guard-error.json',{'error':repr(e),'traceback':traceback.format_exc()})
   try:s.reportseal(first,base,final,waits)
   except Exception as e:dump(O/'evidence-seal-error.json',{'error':repr(e),'traceback':traceback.format_exc()})
   os.close(s.fd)
 print(json.dumps({'generation':G,'completed_stages':len(s.results),'stop_reason':s.reason,'all_pass':len(s.results)==3 and all(x['stage_pass'] for x in s.results)}))
 return 0 if len(s.results)==3 and all(x['stage_pass'] for x in s.results) else 1
if __name__=='__main__':sys.exit(main())

