#!/usr/bin/env python3
"""S380 create-only evidence collector. No commit/push/staging/helper/credential reads.
Uses only the environment git entry for authorized read-only config queries after
static wrapper preflight. Runtime inspection uses readelf, never ldd/exec trace.
Re-running against this output directory intentionally fails closed.
"""
import os,sys,re,json,stat,struct,hashlib,pathlib,subprocess,datetime,platform,glob,shutil
ROOT=pathlib.Path('/home/hatch/workspace/projects/LevNote')
OUT=ROOT/'tasks/s380-evidence'
os.chdir(ROOT)
STAMP=lambda:datetime.datetime.now(datetime.timezone.utc).isoformat()
ND='NOT_DETERMINED'
commands=[]
def digest(b):return hashlib.sha256(b).hexdigest()
def pin(p,content=False):
 p=pathlib.Path(p);r={'path':str(p)}
 try:
  s=p.lstat();r.update(type='symlink' if p.is_symlink() else 'directory' if p.is_dir() else 'file',mode=oct(stat.S_IMODE(s.st_mode)),uid=s.st_uid,gid=s.st_gid,device=s.st_dev,inode=s.st_ino,nlink=s.st_nlink,lstat_bytes=s.st_size,mtime_ns=s.st_mtime_ns)
  if p.is_symlink():
   b=os.readlink(p);r.update(link_text=b,link_text_sha256=digest(os.fsencode(b)),resolved=str(p.resolve()))
  r['acl_xattrs']={n:os.getxattr(p,n,follow_symlinks=False).hex() for n in os.listxattr(p,follow_symlinks=False) if n.startswith('system.posix_acl')}
  if p.is_file():
   b=p.read_bytes();r.update(bytes=len(b),sha256=digest(b))
   if content:r['content_utf8']=b.decode('utf-8',errors='replace')
 except FileNotFoundError:r['type']='absent'
 except OSError as e:r['read_error']=type(e).__name__
 return r
def safe(b):
 s=b.decode('utf-8',errors='replace') if isinstance(b,bytes) else b
 s=re.sub(r'(?i)(github_pat_|gh[pousr]_)[A-Za-z0-9_]+','<SECRET_REDACTED>',s)
 s=re.sub(r'(https?://)[^/@\s]+:[^/@\s]+@',r'\1<USERINFO_REDACTED>@',s)
 return s
def cmd(a,env=None,timeout=25,keep=True):
 r=subprocess.run(a,capture_output=True,timeout=timeout,env=env)
 d={'argv':a,'cwd':str(ROOT),'exit':r.returncode,'stdout':safe(r.stdout),'stderr':safe(r.stderr),'observed_utc':STAMP()}
 if keep:commands.append(d)
 return r,d
def put(name,x):
 p=OUT/name;b=(json.dumps(x,ensure_ascii=False,indent=2)+'\n').encode() if not isinstance(x,str) else x.encode()
 assert b'github_pat_' not in b and re.search(rb'gh[pousr]_[A-Za-z0-9_]{15,}',b) is None
 with p.open('xb') as f:f.write(b)
 assert p.read_bytes()==b
 return pin(p)
base=ROOT/'.localtools/bodhi-continuation'
policies=[base/'a7-candidate/root-ruling-r37-20261129.md',base/'a7-candidate/root-ruling-r2-20261126.md',pathlib.Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/s372-result-full.md'),pathlib.Path('/home/hatch/workspace/goals/levnote/hidden_files/tasks/x123-result.md'),pathlib.Path('/home/hatch/workspace/goals/levnote/hidden_files/session-ledger.md'),base/'a7-candidate/promotion-manifest-20261126.md',base/'a14-convergence-20261127/successor/s372-20261129-01/git/objects-and-runtime.json',base/'a14-convergence-20261127/successor/s372-20261129-01/selection.json']
protected=[ROOT/'.git/HEAD',ROOT/'.git/config',ROOT/'.git/index',ROOT/'.git/packed-refs',ROOT/'.git/config.worktree',pathlib.Path('/etc/gitconfig'),pathlib.Path('/var/lib/hatch/git/config'),pathlib.Path('/home/hatch/.gitconfig'),pathlib.Path('/usr/lib/git-core/hatch-git'),pathlib.Path('/usr/lib/git-core/git.real'),pathlib.Path('/usr/bin/git.real')]+policies
for d in ['.git/refs','.git/logs','.git/hooks']:
 if (ROOT/d).exists():protected+=sorted(p for p in (ROOT/d).rglob('*') if p.is_file() or p.is_symlink())
# Product-wide observation is not a global filesystem audit. No restoration on drift.
protected+=sorted(p for p in (ROOT/'native').rglob('*') if p.is_file() and 'vendor' not in p.relative_to(ROOT/'native').parts)
before=[pin(p) for p in protected]
start=STAMP()
# Credential metadata only: no bytes, digest, line count, URL, user or value.
cred=pathlib.Path('/home/hatch/.git-credentials-levnote');s=cred.lstat()
credential={'path':str(cred),'type':'regular_file' if stat.S_ISREG(s.st_mode) else 'other','mode':oct(stat.S_IMODE(s.st_mode)),'uid':s.st_uid,'gid':s.st_gid,'symlink':stat.S_ISLNK(s.st_mode),'content_read':False,'content_hashed':False,'format_claim':'Git credential-store plaintext URL records (historical config contract); actual content/type/host/token validity NOT_DETERMINED without reading','qualification':ND}
# Preflight the actual wrapper paths before read-only config invocation.
assert shutil.which('git')=='/usr/bin/git'
assert not pathlib.Path('/var/lib/hatch/git/config').exists() and not pathlib.Path('/home/hatch/.gitconfig').exists()
assert not (ROOT/'.git/config.worktree').exists() and not (ROOT/'.git/modules').exists()
assert not (ROOT/'.git/hooks').is_symlink()
assert all(p.name.endswith('.sample') and not p.is_symlink() for p in (ROOT/'.git/hooks').iterdir())
for k in os.environ:
 assert k not in ['GIT_CONFIG','GIT_CONFIG_GLOBAL','GIT_CONFIG_SYSTEM','GIT_CONFIG_COUNT','GIT_CONFIG_PARAMETERS','GIT_CONFIG_NOSYSTEM','GIT_DIR','GIT_WORK_TREE','GIT_COMMON_DIR','GIT_EXEC_PATH','LD_PRELOAD','LD_LIBRARY_PATH','LD_AUDIT','GIT_ATTR_NOSYSTEM'] and not k.startswith(('GIT_CONFIG_KEY_','GIT_CONFIG_VALUE_'))
expected_config='''[core]\n\trepositoryformatversion = 0\n\tfilemode = true\n\tbare = false\n\tlogallrefupdates = true\n[remote "origin"]\n\turl = https://github.com/barry130/LevNote.git\n\tfetch = +refs/heads/*:refs/remotes/origin/*\n[branch "main"]\n\tremote = origin\n\tmerge = refs/heads/main\n[user]\n\tname = canace\n\temail = 2358196372@qq.com\n'''
assert (ROOT/'.git/config').read_text()==expected_config
assert pathlib.Path('/etc/gitconfig').read_text()=='[safe]\n\tdirectory = /home/hatch\n'
b=(ROOT/'.git/index').read_bytes();magic,ver,n=struct.unpack('>4sII',b[:12]);assert magic==b'DIRC' and ver in [2,3]
off=12;gitlinks=[]
for i in range(n):
 begin=off;mode=struct.unpack('>I',b[off+24:off+28])[0];fl=struct.unpack('>H',b[off+60:off+62])[0];off+=62
 if fl&0x4000:off+=2
 end=b.index(b'\0',off);name=b[off:end].decode(errors='replace')
 if mode==0o160000:gitlinks.append(name)
 off=begin+((end+1-begin+7)//8)*8
assert not gitlinks
preflight={'result':'PASS_STATIC_PRECONDITIONS','index_version':ver,'index_entries':n,'gitlinks':gitlinks,'global_config_absent':True,'home_gitconfig_absent':True,'repo_config_exact_allowlist_only':True,'hooks_samples_only':True,'worktree_config_and_modules_absent':True,'note':'Wrapper can mutate in other states; this is an observation of this one query window, not generic purity.'}
e=os.environ.copy();e['GIT_OPTIONAL_LOCKS']='0'
variants=[('environment-default',['git','config','--list','--show-origin','--show-scope','--null']),('selected-network-command-overlay',['git','-c','credential.helper=','-c','credential.helper=store --file=/home/hatch/.git-credentials-levnote','config','--list','--show-origin','--show-scope','--null'])]
configs=[]
for label,a in variants:
 r,d=cmd(a,env=e);assert r.returncode==0,d['stderr']
 parts=r.stdout.split(b'\0');assert parts[-1]==b'';parts=parts[:-1];assert len(parts)%3==0
 records=[]
 for i in range(0,len(parts),3):
  scope,origin,kv=map(lambda x:x.decode('utf8',errors='replace'),parts[i:i+3]);key,sep,value=kv.partition('\n')
  if re.search(r'password|token|secret|authorization|extraheader',key,re.I):value='<VALUE_REDACTED>'
  else:value=safe(value)
  records.append({'scope':scope,'origin':safe(origin),'key':key,'value':value,'value_present':bool(sep)})
 configs.append({'label':label,'argv':a,'exit':r.returncode,'records':records,'record_count':len(records),'raw_saved':False,'note':'All returned entries are retained in order; only sensitive values are redacted. Empty helper resets helper list.'})
# No ls-remote: not required to establish source/argv; avoid invoking credentials/TLS.
old=json.loads(policies[-2].read_text())
nodepaths=['/usr/bin/git','/usr/lib/git-core/git','/usr/lib/git-core/hatch-git','/usr/lib/git-core/git.real','/usr/bin/git.real','/bin/bash','/bin/sh','/usr/lib/git-core/git-credential-store','/usr/lib/git-core/git-remote-https','/usr/lib/git-core/git-remote-http','/usr/lib/git-core/git-pack-objects','/usr/lib/git-core/git-index-pack','/usr/bin/env','/usr/bin/sed','/usr/bin/find','/usr/bin/head','/usr/bin/date','/usr/bin/rm','/usr/bin/mv','/usr/bin/mkdir','/usr/bin/logger','/usr/bin/grep','/usr/bin/cat']
nodes=[pin(p,content=(p=='/usr/lib/git-core/hatch-git')) for p in nodepaths]
parents=sorted({str(p) for q in nodepaths+['/home/hatch/.git-credentials-levnote',str(ROOT/'.git/config')] for p in pathlib.Path(q).parents if str(p)!='/'})
runtimes=[]
for oldnode in old['runtime_static_members']:
 p=oldnode['path'];cur=pin(p);cur['s372_sha256']=oldnode.get('sha256');cur['matches_s372_bytes']=cur.get('sha256')==oldnode.get('sha256');cur['historical_static_elf']=oldnode.get('elf_static');cur['historical_dependency_candidates']=oldnode.get('dependency_search_candidates');cur['actual_runtime_selection']=ND;runtimes.append(cur)
elf=[]
for p in sorted({os.path.realpath(p) for p in nodepaths if pathlib.Path(p).is_file()}):
 if pathlib.Path(p).read_bytes()[:4]==b'\x7fELF':
  r,d=cmd(['/usr/bin/readelf','-l','-d',p]);elf.append({'path':p,'exit':r.returncode,'readelf_output':d['stdout'],'pin':pin(p)})
runtime={'schema':'LEVNOTE_S380_CHAIN_RUNTIME_V1','observed_utc':STAMP(),'qualification':ND,'nodes':nodes,'parent_permissions':[pin(p) for p in parents],'credential_metadata_only':credential,'static_runtime_candidates':runtimes,'elf_observations':elf,'actual_exec_or_loader_trace':'NOT_RUN','wrapper_static_entry':'#!/bin/bash -p; REAL=/usr/lib/git-core/git.real; run resets PATH to original and execs REAL; dashed helpers re-enter wrapper','runtime_form':{'uname':platform.uname()._asdict(),'os_release':pin('/etc/os-release',True),'uid':os.getuid(),'euid':os.geteuid(),'gid':os.getgid(),'groups':os.getgroups(),'cwd':str(ROOT),'path_git_resolution':shutil.which('git'),'path_resolution': [{'path':p,'exists':pathlib.Path(p).exists(),'is_directory':pathlib.Path(p).is_dir()} for p in os.environ['PATH'].split(':')],'loader_config':[pin('/etc/ld.so.cache'),pin('/etc/ld.so.conf',True)]+[pin(p,True) for p in sorted(glob.glob('/etc/ld.so.conf.d/*'))],'container_markers':{'dockerenv':pathlib.Path('/.dockerenv').exists(),'containerenv':pathlib.Path('/run/.containerenv').exists()},'namespace_links':{p.name:os.readlink(p) for p in pathlib.Path('/proc/self/ns').iterdir()},'maps_collector_only':pin('/proc/self/maps',True)},'limits':['Runtime candidates and package databases are unauthenticated local evidence.','No statement that Python collector mappings equal future Git mappings.','Shell tools, TLS/DNS/proxy modules and dynamic loads may extend the static list; closure NOT_DETERMINED.']}
# Effective environment: key names only, plus deliberately public path/key assertions.
envkeys=sorted(k for k in os.environ if any(x in k.upper() for x in ['GIT','TOKEN','CRED','ASKPASS','PROXY','CERT','SSH','PAT','SSL','TLS','LD_','BASH_FUNC_']) or k in ['HOME','XDG_CONFIG_HOME','PATH','SHELL','LANG','LC_ALL','LANGUAGE','BASH_ENV','ENV','CURL_HOME'])
attrs=[ROOT/'.git/info/attributes',pathlib.Path('/etc/gitattributes'),pathlib.Path('/home/hatch/.config/git/attributes'),pathlib.Path('/home/hatch/.gitattributes')]+sorted(p for p in ROOT.rglob('.gitattributes') if '.git' not in p.parts and '.localtools' not in p.parts and 'node_modules' not in p.parts)
configdata={'schema':'LEVNOTE_S380_EFFECTIVE_CONFIG_V1','observed_utc':STAMP(),'preflight':preflight,'effective_configs':configs,'config_source_pins':[pin(p,True) for p in [ROOT/'.git/config',ROOT/'.git/config.worktree',pathlib.Path('/etc/gitconfig'),pathlib.Path('/var/lib/hatch/git/config'),pathlib.Path('/home/hatch/.gitconfig'),pathlib.Path('/home/hatch/.config/git/config')]],'environment_related_keys_only':envkeys,'environment_values_not_collected':True,'caller_overlay':{'GIT_OPTIONAL_LOCKS':'0 (collection only)','credential.helper':['','store --file=/home/hatch/.git-credentials-levnote'],'GIT_TERMINAL_PROMPT':'0 (proposed future network template, not current environment)'},'hooks':{'effective_core_hookspath':'/dev/null via wrapper command-scope injection','samples':[pin(p) for p in sorted((ROOT/'.git/hooks').iterdir())],'caller_override_remains_possible':True},'attributes':[pin(p,True) for p in attrs],'include_filter_eol':{'all_effective_include_filter_autocrlf_eol_safecrlf_keys':[x for c in configs for x in c['records'] if re.search(r'include|filter\.|autocrlf|\.eol|safecrlf|attributes',x['key'],re.I)],'note':'Empty configured-key list is not a claim of no Git defaults or no attributes. Future add/commit exact path list and CLI/env/config must be frozen again; index/worktree and attributes are not accepted as final here.'},'network':'NOT_RUN; no credential helper, credential fill/reject, PAT read, auth or ls-remote executed by S380','queries_authorization':'User S380 expressly permits read-only Git inspection; policy does not authorize commit/push. No alternate git.real entry selected.'}
# Package ownership and licenses: retain exact local documents, do not infer authenticated provenance.
status=pathlib.Path('/var/lib/dpkg/status').read_text();stanzas={}
for para in status.split('\n\n'):
 fields={}
 for l in para.splitlines():
  if l and not l[0].isspace() and ': ' in l:
   k,v=l.split(': ',1);fields[k]=v
 if 'Package' in fields:stanzas[fields['Package']]=fields
owners={};neededpackages={'git','git-man','bash','dash','libc6'}
for p in sorted({q['path'] for q in nodes+runtimes}):
 rr,dd=cmd(['dpkg-query','-S',p]);owners[p]=dd
 for line in dd['stdout'].splitlines():
  if ': /' in line and not line.startswith('local diversion'):
   pkg=line.split(': /',1)[0].split(':')[0];neededpackages.add(pkg)
licenses=[]
for pkg in sorted(neededpackages):
 fields=stanzas.get(pkg,{})
 cp=pathlib.Path('/usr/share/doc')/pkg/'copyright'
 licenses.append({'package':pkg,'local_package_claim':{k:fields.get(k) for k in ['Package','Version','Architecture','Source','Status','Homepage']},'copyright_document':pin(cp,True),'authenticated_distribution_binding':ND,'applicable_license_acceptance':ND})
common=[pin(p,True) for p in ['/usr/share/common-licenses/GPL-2','/usr/share/common-licenses/GPL-3','/usr/share/common-licenses/LGPL-2.1','/usr/share/common-licenses/LGPL-3','/usr/share/common-licenses/BSD','/usr/share/common-licenses/Apache-2.0']]
md5rows=[]
md5file=pathlib.Path('/var/lib/dpkg/info/git.md5sums');md5map={l[34:]:l[:32] for l in md5file.read_text().splitlines()}
for orig,cur in [('usr/bin/git','/usr/bin/git.real'),('usr/lib/git-core/git','/usr/lib/git-core/git.real'),('usr/lib/git-core/git-remote-http','/usr/lib/git-core/git-remote-http')]:
 b=pathlib.Path(cur).read_bytes();md5rows.append({'package_original_path':'/'+orig,'current_path':cur,'expected_local_db_md5':md5map.get(orig),'actual_md5':hashlib.md5(b).hexdigest(),'matches':md5map.get(orig)==hashlib.md5(b).hexdigest(),'binding':'local metadata only, not signed provenance'})
source={'schema':'LEVNOTE_S380_PROVENANCE_LICENSE_V1','observed_utc':STAMP(),'qualification':ND,'ownership_queries':owners,'packages':licenses,'common_license_texts':common,'dpkg_evidence':[pin('/var/lib/dpkg/status'),pin('/var/lib/dpkg/diversions',True),pin(md5file),pin('/var/lib/dpkg/info/git.list')],'md5_local_binding':md5rows,'git_version_source':'Installed dpkg status claims 1:2.43.0-1ubuntu7.4; upstream version 2.43.0 inferred from package version, not observed executable version output. No git --version was run.','release_notes':pin('/usr/share/doc/git/RelNotes/2.43.0.txt',True),'cached_deb_search':{'glob':'/var/cache/apt/archives/git_*.deb','matches':glob.glob('/var/cache/apt/archives/git_*.deb'),'scope':'only this cache location, not all filesystems'},'wrapper':{'path':'/usr/lib/git-core/hatch-git','local_package_owner':owners.get('/usr/lib/git-core/hatch-git'),'origin':ND,'version':ND,'license':ND,'no_inference':'Git GPL license does not establish wrapper license.'},'credential_pat':{'helper':'git credential-store is Git packaged builtin through wrapper; see exact helper symlink chain','PAT_source':'User-supplied PAT historical claim only; issuance, owner, scopes, current validity NOT_DETERMINED','PAT_license':'NOT_APPLICABLE as access secret; not a software license grant','storage_content_copied':False,'credential_file_metadata':credential},'all_origins_authentication':'NOT_DETERMINED: no signed Release/InRelease + Packages + matching deb/offline extraction and wrapper delivery attestation supplied. No internet lookup.'}
# Offline policy/history excerpts, exact pins and source line locations.
policytext=['# S380 · Policy and historical evidence\n\nAll passages are local primary evidence. Pins refer to original full files; copied excerpts below do not replace originals.\n']
for p in policies:
 p=pathlib.Path(p);meta=pin(p);lines=p.read_text().splitlines();selected=[]
 if 'r37-' in p.name:selected=list(range(0,6))
 elif 'r2-' in p.name:
  begin=next(i for i,l in enumerate(lines) if l.startswith('### R2-23'));end=next((i for i in range(begin+1,len(lines)) if lines[i].startswith('### ')),len(lines));selected=list(range(begin,end))
 elif p.name in ['s372-result-full.md','x123-result.md']:selected=list(range(len(lines)))
 elif p.name=='session-ledger.md':selected=[i for i,l in enumerate(lines) if 'V6C36' in l]
 elif 'promotion-manifest' in p.name:selected=[i for i,l in enumerate(lines) if 205<=i+1<=215]
 policytext.append('\n## '+str(p)+'\n\n'+json.dumps(meta,ensure_ascii=False)+'\n')
 for i in selected:policytext.append(f'{i+1}: {safe(lines[i])}\n')
after=[pin(p) for p in protected];diff=[{'before':a,'after':b} for a,b in zip(before,after) if a!=b]
verification={'schema':'LEVNOTE_S380_COLLECTION_VERIFY_V1','started_utc':start,'finished_utc':STAMP(),'protected_before':before,'protected_after':after,'changed_objects':diff,'protected_count':len(before),'scope':'Named metadata/refs/hooks, local policy/source evidence and native files excluding vendor; not a whole-machine/kernel write audit. Active parallel product changes, if any, stay disclosed.','commands':commands,'write_operations':'Only new tasks/s380-evidence payloads; no git write commands, no tool/control/product changes. Initial authorized read-only git status/rev-parse occurred before this baseline and cannot be covered by it.','secret_policy':'Credential path lstat only. No secret file bytes/hash, no credential helper, no auth. Environment values omitted. Sensitive config values redacted in normalized table.','pre_manifest_result':'PASS' if not diff else 'DRIFT_DISCLOSED','initial_read_commands_before_baseline':[['git','status','--short','--branch'],['git','rev-parse','--show-toplevel'],['git','rev-parse','HEAD']],'goals_output_permission':'Outside allowed writable roots. No goals write attempted; collector only writes project tasks directory.','not_run':['commit','push','add','reset','checkout','fetch','ls-remote','credential helper','ldd','git.real direct invocation','Go','product tests','signing']}
for name,data in [('01-policy-and-history.md',''.join(policytext)),('02-chain-runtime.json',runtime),('03-source-license.json',source),('04-config-environment.json',configdata),('07-verification.json',verification)]:
 pp=put(name,data);print(json.dumps({'created':str(OUT/name),'bytes':pp['bytes'],'sha256':pp['sha256']},ensure_ascii=False))
print(json.dumps({'protected_count':len(before),'changed_count':len(diff),'config_records':[len(c['records']) for c in configs],'runtime_candidates':len(runtimes),'packages':len(licenses),'commands':len(commands)},ensure_ascii=False))
