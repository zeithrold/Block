import base64, hashlib, json, os, pathlib, re, shlex, subprocess, sys

D = pathlib.Path(__file__).resolve().parent
B = '31ec17b848c7f1605c8a28f2883c2ac18fea90fa'
H = '4b3b845fc7da39ed162ef666538d3b10784df395'
sha = lambda data: hashlib.sha256(data).hexdigest()
ENV = dict(os.environ, GIT_MASTER='1', GIT_OPTIONAL_LOCKS='0', GIT_NO_LAZY_FETCH='1', GIT_NO_REPLACE_OBJECTS='1')

def git(*args):
    return subprocess.check_output(['git', '-c', 'core.fsmonitor=false', *args], env=ENV)

manifest = (D/'task-7-native-patch-provenance.md').read_bytes()
assert sha(manifest) == 'bbbdadac47831075f0fd73f31741b2b97104cd2860f0d0cfa5ef49694dc7260e'
rows = re.findall(r'^\| `(block-(?:launcher|ui)/[^`]+)` \| ([\d,]+) \| `([a-f0-9]{64})` \|$', manifest.decode(), re.M)
assert len(rows) == 14
scope, patch, count = {}, b'', 0
pat = rb'^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@[^\n]*\n'
for p, starts, want in rows:
    p = 'crates/'+p
    base = git('cat-file', 'blob', B+':'+p)
    head = git('cat-file', 'blob', H+':'+p).splitlines(keepends=True)
    diff = git('diff','--no-color','--no-ext-diff','--no-textconv','--full-index','-U3',H,'--',p)
    hs = list(re.finditer(pat, diff, re.M))
    patch += f'diff --git a/{p} b/{p}\n--- a/{p}\n+++ b/{p}\n'.encode()
    output, last, delta = b'', 0, 0
    for st in map(int, starts.split(',')):
        i, = (i for i,m in enumerate(hs) if int(m[1]) == st)
        m = hs[i]
        body = diff[m.end():hs[i+1].start() if i+1<len(hs) else len(diff)]
        lines = body.splitlines(keepends=True)
        assert all(l[:1] in (b' ',b'+',b'-') for l in lines)
        old = [l[1:] for l in lines if l[:1] != b'+']
        new = [l[1:] for l in lines if l[:1] != b'-']
        assert head[st-1:st-1+len(old)] == old and len(old) == int(m[2] or 1) and len(new) == int(m[4] or 1)
        offsets = [m.start() for m in re.finditer(rb'^'+re.escape(b''.join(old)), base, re.M)]
        pos, = offsets
        assert pos >= last
        start = base[:pos].count(b'\n')+1
        patch += f'@@ -{start},{len(old)} +{start+delta},{len(new)} @@\n'.encode()+body
        output += base[last:pos]+b''.join(new)
        last = pos+sum(map(len, old))
        delta += len(new)-len(old)
        count += 1
    assert sha(output+base[last:]) == want
    scope[p] = [sha(base), want]
assert count == 53
assert sha(patch) == "ac27beabdf5aa1ba6c027036b5572c34533d9966bccfc32ca6a89dab72b34198"
print('reviewed_patch_sha256',sha(patch),'hunks',count,'paths',len(scope),flush=True)
remote = r'''
import base64, fcntl, hashlib, json, os, pathlib, re, shutil, signal, stat, subprocess, sys, tempfile

def emit(*args): print(*args,flush=True)
def require(expr,msg):
    if not expr: raise RuntimeError(msg)
def sha(data): return hashlib.sha256(data).hexdigest()
def stop(sig, frame): raise InterruptedError('received signal '+str(sig))
for sig in (signal.SIGINT,signal.SIGTERM,signal.SIGHUP): signal.signal(sig,stop)
BASE='31ec17b848c7f1605c8a28f2883c2ac18fea90fa'
root=(pathlib.Path.home()/'block-test-src').resolve(strict=True)
os.chdir(root)
genv=dict(os.environ,GIT_MASTER='1',GIT_OPTIONAL_LOCKS='0',GIT_NO_LAZY_FETCH='1',GIT_NO_REPLACE_OBJECTS='1')
def git(*args, input=None):
    return subprocess.check_output(['git','-c','core.fsmonitor=false',*args],input=input,env=genv,stderr=subprocess.STDOUT)
def ensure_base():
    require(git('rev-parse','--verify','HEAD').decode().strip()==BASE,'HEAD mismatch')
    require(git('status','--porcelain=v1','--untracked-files=all')==b'','checkout not clean')
    require(not (root/'.git/index.lock').exists(),'index lock present')
    for p in pathlib.Path('/proc').iterdir():
        if not p.name.isdecimal() or int(p.name) in (os.getpid(),os.getppid()): continue
        for attr in ('cwd','exe'):
            try: v=os.readlink(p/attr)
            except (FileNotFoundError,ProcessLookupError,PermissionError): continue
            require(not (v==str(root) or v.startswith(str(root)+'/')),f'checkout occupied: PID {p.name}')
fd=os.open(root,os.O_RDONLY); fcntl.flock(fd,fcntl.LOCK_EX|fcntl.LOCK_NB)
ensure_base()
# Revalidate the already-approved desktop route without opening a second probe window.
require(subprocess.check_output(['uname','-sm'],text=True).strip()=='Linux aarch64','wrong host platform')
sessions=[]
for line in subprocess.check_output(['loginctl','list-sessions','--no-legend'],text=True).splitlines():
    sid=line.split()[0]
    data=dict(x.split('=',1) for x in subprocess.check_output(['loginctl','show-session',sid,'-p','Type','-p','Remote','-p','Active','-p','LockedHint'],text=True).splitlines() if '=' in x)
    if data=={'Type':'wayland','Remote':'no','Active':'yes','LockedHint':'no'}: sessions.append(sid)
require(len(sessions)==1,'no unique unlocked local Wayland session')
require(shutil.which('spectacle') and shutil.which('xdotool') and 'org.kde.KWin.ScreenShot2' in pathlib.Path('/usr/share/applications/org.kde.spectacle.desktop').read_text(),'approved desktop helpers unavailable')
xwayland=[]
for p in pathlib.Path('/proc').iterdir():
    if not p.name.isdecimal(): continue
    try:
        if p.stat().st_uid!=os.getuid() or (p/'comm').read_text().strip()!='Xwayland': continue
        a=(p/'cmdline').read_bytes().decode().split('\0')
        display=next(x for x in a if x.startswith(':') and x[1:].isdigit()); xwayland.append((display,a[a.index('-auth')+1]))
    except (FileNotFoundError,PermissionError,ProcessLookupError): continue
require(len(xwayland)==1,'no unique Xwayland display')
display,auth=xwayland[0]
geometry=subprocess.check_output(['xdotool','getdisplaygeometry'],env=dict(os.environ,DISPLAY=display,XAUTHORITY=auth),text=True,timeout=5).strip()
emit('LIVE_DESKTOP_ROUTE', 'unlocked_local_wayland', 'approved_spectacle_registration', 'Xwayland_display',display,'geometry',geometry)
require(sha(PATCH)==PATCH_HASH,'patch transport digest')
emit('GIT_MASTER=1 git -c core.fsmonitor=false apply --check --whitespace=nowarn < exact patch')
git('apply','--check','--whitespace=nowarn',input=PATCH)
parts=re.split(rb'^diff --git ',PATCH,flags=re.M); require(parts[0]==b'' and len(parts)==15,'patch file inventory')
paths={}; total=0
for part in parts[1:]:
    hdr,oldname,newname,body=part.split(b'\n',3)
    p=hdr.split(b' ')[0][2:].decode(); path=root/p
    require(p in SCOPE and p not in paths and oldname==b'--- a/'+p.encode() and newname==b'+++ b/'+p.encode(),'path scope mismatch')
    require(path.resolve(strict=True)==path and path.is_file() and not path.is_symlink() and os.access(path.parent,os.W_OK|os.X_OK),f'nonstandard or unwritable path {p}')
    f=os.open(path,os.O_RDWR|os.O_NOFOLLOW); fcntl.flock(f,fcntl.LOCK_EX|fcntl.LOCK_NB)
    info=os.fstat(f); ident=(info.st_dev,info.st_ino,info.st_mode,info.st_uid,info.st_gid)
    require(stat.S_ISREG(info.st_mode) and info.st_nlink==1 and info.st_uid==os.getuid() and not (info.st_mode&0o7111),f'nonstandard inode {p}')
    def read(fd):
        os.lseek(fd,0,os.SEEK_SET)
        return b''.join(iter(lambda:os.read(fd,1<<20),b''))
    pre=read(f); require(sha(pre)==SCOPE[p][0],f'bad live preimage {p}')
    ls=pre.splitlines(keepends=True); post=[]; ops=[]; end=0
    matches=list(re.finditer(rb'^@@ -(\d+),(\d+) \+(\d+),(\d+) @@\n',body,re.M)); require(matches and matches[0].start()==0,'missing hunk')
    for i,m in enumerate(matches):
        a,n,b,k=map(int,m.groups()); a-=1; b-=1
        lines=body[m.end():matches[i+1].start() if i+1<len(matches) else len(body)].splitlines(keepends=True)
        require(all(x[:1] in (b' ',b'+',b'-') for x in lines),'unexpected patch content')
        old=[x[1:] for x in lines if x[:1]!=b'+']; new=[x[1:] for x in lines if x[:1]!=b'-']
        require(a>=end and len(old)==n and len(new)==k and ls[a:a+n]==old,'hunk does not match exact live offset')
        post+=ls[end:a]; require(len(post)==b,'wrong post offset'); post+=new; end=a+n
        ops.append((b,old,new)); total+=1
    post.extend(ls[end:]); result=b''.join(post); require(sha(result)==SCOPE[p][1],f'bad result hash {p}')
    for b,old,new in reversed(ops):
        require(post[b:b+len(new)]==new,'bad reverse hunk'); post[b:b+len(new)]=old
    require(b''.join(post)==pre,f'bad live rollback {p}')
    paths[p]=(f,ident,pre,result)
    emit('LIVE_REVERSIBLE',p,SCOPE[p][0],SCOPE[p][1],oct(stat.S_IMODE(info.st_mode)))
require(total==53,'unexpected hunk count')
ensure_base()
if PREFLIGHT:
    emit('LIVE_DRY_RUN_PASS',total,len(paths)); sys.exit(0)
# Task-owned target only: protect the checkout's ignored target and existing binaries.
qa=pathlib.Path(tempfile.mkdtemp(prefix='block-r7-a3-',dir='/var/tmp'))
app=None; attempted=[]; keep=False; child=None
emit('OWNED_ROOT',qa)
def replace(f,data):
    os.lseek(f,0,os.SEEK_SET)
    rem=memoryview(data)
    while rem: rem=rem[os.write(f,rem):]
    os.ftruncate(f,len(data)); os.fsync(f)
def same_inode(p,ident):
    s=(root/p).lstat(); return (s.st_dev,s.st_ino,s.st_mode,s.st_uid,s.st_gid)==ident and s.st_nlink==1
try:
    try:
        for p,(f,ident,pre,result) in paths.items():
            require(same_inode(p,ident) and read(f)==pre,'concurrent change before writing '+p)
            replace(f,result); attempted.append(p)
            require(same_inode(p,ident) and read(f)==result,'forward postcondition '+p)
        require(set(git('diff','--name-only','HEAD').decode().splitlines())==set(paths),'unexpected tracked difference')
        require(all(same_inode(p,i) and read(f)==r for p,(f,i,_,r) in paths.items()),'prebuild bytes changed')
        emit('APPLIED_EXACT_53_HUNKS_14_HASHES')
        for sig in (signal.SIGTERM,signal.SIGHUP,signal.SIGINT): signal.signal(sig,stop)
        home=str(pathlib.Path.home()); cenv={'HOME':home,'PATH':home+'/.cargo/bin:/usr/local/bin:/usr/bin:/bin','CARGO_NET_OFFLINE':'true','CARGO_TARGET_DIR':str(qa/'target'),'CARGO_BUILD_JOBS':'2'}
        args=['cargo','build','--locked','--offline','-p','block-app','--bin','block']
        emit('BUILD_INVOCATION','CARGO_NET_OFFLINE=true CARGO_BUILD_JOBS=2 CARGO_TARGET_DIR='+cenv['CARGO_TARGET_DIR'],*args)
        child=subprocess.Popen(args,env=cenv,start_new_session=True)
        rc=child.wait(timeout=900); emit('BUILD_EXIT',rc); require(rc==0,'ordinary locked build failed')
        app=qa/'target/debug/block'; require(app.is_file() and os.access(app,os.X_OK),'ordinary executable absent')
        emit('BUILD_FILE',subprocess.check_output(['file',str(app)],text=True).strip())
        digest=hashlib.file_digest(app.open('rb'),'sha256').hexdigest(); emit('BUILD_SHA256',digest)
    finally:
        if child is not None and child.poll() is None:
            os.killpg(child.pid,signal.SIGTERM)
            try: child.wait(timeout=8)
            except subprocess.TimeoutExpired: os.killpg(child.pid,signal.SIGKILL); child.wait(timeout=8)
            emit('BUILD_CHILD_REAPED',child.returncode)
        conflicts=[]
        for p in reversed(attempted):
            f,ident,pre,result=paths[p]
            if not same_inode(p,ident) or read(f)!=result:
                conflicts.append(p); continue
            replace(f,pre)
            if not same_inode(p,ident) or read(f)!=pre: conflicts.append(p)
        require(not conflicts,'rollback refused divergent files '+str(conflicts))
        ensure_base()
        require(all(same_inode(p,i) and read(f)==pre for p,(f,i,pre,_) in paths.items()),'restore verification failed')
        emit('CHECKOUT_RESTORED',BASE,len(paths),'clean_and_exact_bytes_and_mode')
    # Preserve only the newly built executable for the independently controlled desktop phase.
    app.rename(qa/'block'); shutil.rmtree(qa/'target'); keep=True
    emit('OWNED_BINARY_READY',qa/'block',digest)
finally:
    if not keep:
        shutil.rmtree(qa)
        emit('OWNED_TEMP_REMOVED',not qa.exists())
'''
endpoint = os.environ.get('LINUX_ARM64_SSH')
if not endpoint:
    values = [l.partition('=')[2].strip() for l in open('.env') if re.match(r'^\s*(?:export\s+)?LINUX_ARM64_SSH\s*=',l)]
    tokens = shlex.split(values[0], comments=True) if len(values)==1 else []
    endpoint = tokens[0] if len(tokens)==1 else None
assert endpoint and re.fullmatch(r'[A-Za-z0-9_.@-]+',endpoint) and not endpoint.startswith('-')
assert sys.argv[1:] in (['check'],['build'])
preflight = sys.argv[1]=='check'
header = 'import base64\nPATCH=base64.b64decode('+repr(base64.b64encode(patch))+')\nPATCH_HASH='+repr(sha(patch))+'\nSCOPE='+repr(scope)+'\nPREFLIGHT='+repr(preflight)+'\n'
args = ['ssh','-T','-oBatchMode=yes','-oStrictHostKeyChecking=yes','-oUpdateHostKeys=no','-oClearAllForwardings=yes','-oForwardAgent=no','-oForwardX11=no','-oConnectTimeout=6','-oServerAliveInterval=5','-oServerAliveCountMax=3',endpoint,'timeout --kill-after=25s '+('30s' if preflight else '960s')+' python3 -u -']
print('$ ssh [strict, noninteractive options] "$LINUX_ARM64_SSH"',args[-1],'< exact scoped script',flush=True)
res = subprocess.run(args, input=header+remote, text=True)
print('REMOTE_TERMINAL_EXIT',res.returncode,flush=True)
sys.exit(res.returncode)
