import base64, json, os, pathlib, re, shlex, subprocess, sys

D=pathlib.Path(__file__).resolve().parent
build=(D/'task-7-linux-arm64-attempt-3-build.txt').read_text()
(owned,digest),=re.findall(r'^OWNED_BINARY_READY (/var/tmp/block-r7-a3-[a-zA-Z0-9_]+/block) ([0-9a-f]{64})$',build,re.M)
assert 'CHECKOUT_RESTORED 31ec17b848c7f1605c8a28f2883c2ac18fea90fa 14 clean_and_exact_bytes_and_mode' in build
endpoint=os.environ.get('LINUX_ARM64_SSH')
if not endpoint:
    values=[l.partition('=')[2].strip() for l in open('.env') if re.match(r'^\s*(?:export\s+)?LINUX_ARM64_SSH\s*=',l)]
    tokens=shlex.split(values[0],comments=True) if len(values)==1 else []
    endpoint=tokens[0] if len(tokens)==1 else None
assert endpoint and re.fullmatch(r'[A-Za-z0-9_.@-]+',endpoint) and not endpoint.startswith('-')

remote=r'''
import base64, hashlib, json, os, pathlib, re, shutil, signal, socket, socketserver, subprocess, sys, threading, time, tomllib
qa=pathlib.Path(BIN).parent
assert qa.resolve(strict=True)==qa and qa.stat().st_uid==os.getuid() and re.fullmatch(r'block-r7-a3-[a-zA-Z0-9_]+',qa.name)
def emit(*a):print(*a,flush=True)
def check(v,m):
    if not v: raise RuntimeError(m)
def run(a,e,n=5):
    emit('+',*a)
    o=subprocess.run(a,env=e,capture_output=True,text=True,timeout=n)
    check(o.returncode==0,f'{a[0]} exit {o.returncode}: {o.stderr.strip()}')
    return o.stdout.strip()
def sha(p):
    with open(p,'rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def stop(signum,frame):raise InterruptedError('signal '+str(signum))
for s in (signal.SIGINT,signal.SIGHUP,signal.SIGTERM):signal.signal(s,stop)
if CMD=='client':
    with socket.socket(socket.AF_UNIX) as c:
        c.settimeout(18); c.connect(str(qa/'control.sock')); c.sendall((json.dumps(ARG)+'\n').encode()); c.shutdown(socket.SHUT_WR)
        f=c.makefile('rb'); line=f.readline(8_000_000); check(bool(line),'empty native control receipt'); print(line.decode().strip())
    sys.exit(0)
app=None; listener=None; proxy=None; finished=threading.Event(); seen=threading.Event(); requests=[]
try:
    check({p.name for p in qa.iterdir()}=={'block'} and sha(BIN)==DIGEST,'unverified binary or scratch root')
    found=[]; uid=os.getuid()
    for p in pathlib.Path('/proc').iterdir():
        if not p.name.isdecimal():continue
        try:
            if p.stat().st_uid!=uid or (p/'comm').read_text().strip()!='Xwayland':continue
            a=(p/'cmdline').read_bytes().decode().split('\0'); display=next(x for x in a if x.startswith(':') and x[1:].isdigit()); auth=a[a.index('-auth')+1]; found.append((display,auth))
        except (FileNotFoundError,PermissionError,ProcessLookupError):continue
    (display,auth),=found
    rt=f'/run/user/{uid}'; wl,=[p.name for p in pathlib.Path(rt).glob('wayland-*') if p.is_socket()]
    xenv={'PATH':'/usr/bin:/bin','HOME':os.environ['HOME'],'DISPLAY':display,'XAUTHORITY':auth,'XDG_RUNTIME_DIR':rt,'DBUS_SESSION_BUS_ADDRESS':'unix:path='+rt+'/bus','LANG':'C.UTF-8'}
    senv=dict(xenv,QT_QPA_PLATFORM='wayland',WAYLAND_DISPLAY=wl,XDG_SESSION_TYPE='wayland')
    class Reject(socketserver.StreamRequestHandler):
        def handle(self):
            self.connection.settimeout(8)
            first=self.rfile.readline(2048).split()
            if len(first)!=3 or first[0]!=b'CONNECT':return
            target=first[1].decode('ascii','replace')
            label='Mojang_version_catalog' if target=='piston-meta.mojang.com:443' else 'other_target_blocked'
            while self.rfile.readline(2048) not in (b'\r\n',b'\n',b''):pass
            requests.append(label); emit('OFFLINE_FIXTURE_CONNECT',label)
            if label=='Mojang_version_catalog':seen.set()
            self.wfile.write(b'HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n'); self.wfile.flush()
            emit('OFFLINE_FIXTURE_REPLIED_403_NO_UPSTREAM',label)
    class Proxy(socketserver.ThreadingTCPServer):daemon_threads=True
    proxy=Proxy(('127.0.0.1',0),Reject)
    worker=threading.Thread(target=proxy.serve_forever,daemon=True); worker.start()
    url='http://127.0.0.1:'+str(proxy.server_address[1]); data=qa/'data'; library=data/'games'; cache=data/'qa-cache'; home=qa/'home'; tmp=qa/'tmp'
    for p in (data,library,cache,home,tmp,home/'config',home/'cache',home/'data',home/'state'):p.mkdir()
    (data/'block.toml').write_text('[storage]\nlibrary = '+json.dumps(str(library))+'\ncache = '+json.dumps(str(cache))+'\n')
    (data/'block-global.toml').write_text('[preferences]\nonboarding_complete = false\n[preferences.downloads]\nmax_retries = 0\n[preferences.downloads.proxy]\nmode = "http"\nurl = '+json.dumps(url)+'\n')
    def disk(label):
        receipt=inspect_disposable(data,library,cache)
        emit('ISOLATED_DISK',label,json.dumps({k:v for k,v in receipt.items() if k!='raw_block_toml'},sort_keys=True))
        return receipt
    disk('before_launch')
    env=dict(xenv,HOME=str(home),TMPDIR=str(tmp),XDG_SESSION_TYPE='x11',XDG_CONFIG_HOME=str(home/'config'),XDG_CACHE_HOME=str(home/'cache'),XDG_DATA_HOME=str(home/'data'),XDG_STATE_HOME=str(home/'state'),HTTP_PROXY=url,HTTPS_PROXY=url,ALL_PROXY=url,http_proxy=url,https_proxy=url,all_proxy=url)
    with open(qa/'block.log','wb') as log:
        argv=[BIN,'--data-dir',str(data)]; emit('ORDINARY_LAUNCH',*argv)
        app=subprocess.Popen(argv,env=env,cwd=qa,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
    emit('APP_PID',app.pid)
    xid,=run(['xdotool','search','--sync','--onlyvisible','--pid',str(app.pid)],xenv,21).split()
    def target():
        check(app.poll() is None,'owned process exited')
        check(run(['xdotool','getwindowpid',xid],xenv)==str(app.pid),'window does not belong to verified PID')
        check(run(['xdotool','getactivewindow'],xenv)==xid,'target is no longer active; stop without input')
    check(sha('/proc/'+str(app.pid)+'/exe')==DIGEST,'running executable hash mismatch'); emit('RUNNING_SHA256_MATCH',DIGEST,xid)
    run(['xdotool','windowactivate','--sync',xid],xenv); target()
    check(seen.wait(10),'ordinary app did not hit offline fixture through validated storage and proxy')
    check((data/'storage.lock').is_file() and (cache/'metadata').is_dir(),'app storage acquire/cache path lacked expected disk evidence')
    emit('APP_STORAGE_ACQUIRE_AND_FIXTURE_OBSERVED',str(cache/'metadata'))
    pre=disk('live_before_pointer_input')
    clicks=[]
    frames=[]
    def snapshot(tag):
        target()
        check(re.fullmatch(r'[a-z0-9-]{1,36}',tag),'bad evidence label')
        geo=run(['xdotool','getwindowgeometry','--shell',xid],xenv)
        p=qa/f'{tag}.png'; check(not p.exists(),'snapshot label already used')
        run(['spectacle','-b','-n','-a','-e','-S','-o',str(p)],senv,8); target()
        raw=p.read_bytes(); check(raw[:8]==bytes.fromhex('89504e470d0a1a0a'),'not PNG')
        dims=(int.from_bytes(raw[16:20],'big'),int.from_bytes(raw[20:24],'big'))
        fields=dict(x.split('=',1) for x in geo.splitlines() if '=' in x)
        emit('SCREENSHOT',tag,'png',dims,'x11_geometry',fields)
        return {'png':base64.b64encode(raw).decode(),'dimensions':dims,'geometry':fields}
    class Requests(socketserver.StreamRequestHandler):
        def handle(self):
            try:
                a=json.loads(self.rfile.readline(2048)); op=a[0]; ans={}
                if op=='shot':
                    check(a[1] == ('overview','game-choice','unsaved-draft')[len(frames)] and len(clicks)==len(frames),'out-of-order capture')
                    ans=snapshot(a[1]); frames.append(a[1])
                elif op=='click':
                    target(); x,y=map(int,a[1:]); check(len(clicks)<2 and len(frames)==len(clicks)+1,'only the two observed pointer steps are authorized')
                    allowed=(((40,360),(275,355)),((40,360),(166,223)))[len(clicks)]
                    check(allowed[0][0]<=x<=allowed[0][1] and allowed[1][0]<=y<=allowed[1][1],'pointer outside scoped control region')
                    run(['xdotool','mousemove','--window',xid,str(x),str(y),'click','1'],xenv); clicks.append((x,y))
                elif op=='finish':
                    target(); check(len(clicks)==2 and frames==['overview','game-choice','unsaved-draft'],'native evidence sequence incomplete')
                    post=disk('live_after_unsaved_draft')
                    ans={'pre_disk':pre,'post_disk':post,'byte_identical':pre['raw_block_toml']==post['raw_block_toml']}
                    emit('OFFLINE_FIXTURE_REQUESTS',requests); finished.set()
                else:raise RuntimeError('unknown control request')
                self.wfile.write((json.dumps({'ok':True,**ans})+'\n').encode())
            except Exception as e:
                emit('ABORT_NATIVE_CONTROL',repr(e)); self.wfile.write((json.dumps({'ok':False,'error':str(e)})+'\n').encode()); finished.set()
    with socketserver.UnixStreamServer(str(qa/'control.sock'),Requests) as listener:
        listener.timeout=1.0; emit('CONTROL_READY',xid,'first action must be shot on exact window')
        deadline=time.monotonic()+180
        while not finished.is_set() and time.monotonic()<deadline:listener.handle_request()
        check(finished.is_set(),'native action deadline exhausted')
finally:
    if app is not None:
        if app.poll() is None:app.terminate()
        try:app.wait(timeout=6)
        except subprocess.TimeoutExpired:app.kill(); app.wait(timeout=6)
        emit('OWNED_APP_REAPED',app.returncode)
    if proxy is not None:proxy.shutdown(); proxy.server_close(); emit('FIXTURE_STOPPED')
    if (qa/'block.log').exists():
        # Keep stdout/Stderr out of the report unless sanitized. Report only byte count.
        emit('OWNED_APP_LOG_BYTES',(qa/'block.log').stat().st_size)
    shutil.rmtree(qa); emit('OWNED_ROOT_ABSENT',not qa.exists())
'''
assert len(sys.argv)>1
start=sys.argv[1]=='start'
probe_text=(D/'task-7-linux-arm64-attempt-3-disk-probe.py').read_text()
probe_definitions=probe_text.split("\nif __name__ == '__main__':",1)[0]
head='BIN='+repr(owned)+'\nDIGEST='+repr(digest)+'\nCMD='+repr('start' if start else 'client')+'\nARG='+repr(sys.argv[1:])+'\n'
args=['ssh','-T','-oBatchMode=yes','-oStrictHostKeyChecking=yes','-oUpdateHostKeys=no','-oClearAllForwardings=yes','-oForwardAgent=no','-oForwardX11=no','-oConnectTimeout=6','-oServerAliveInterval=4','-oServerAliveCountMax=2',endpoint,'timeout --kill-after=10s '+('230s' if start else '20s')+' python3 -u -']
print('$ bounded strict ssh "$LINUX_ARM64_SSH" < exact native desktop runner, mode:',*sys.argv[1:],flush=True)
if start:
    r=subprocess.run(args,input=head+probe_definitions+remote,text=True); print('DESKTOP_TERMINAL_EXIT',r.returncode); sys.exit(r.returncode)
r=subprocess.run(args,input=head+probe_definitions+remote,text=True,capture_output=True)
if r.returncode:print(r.stderr.replace(endpoint,'<named endpoint>')); sys.exit(r.returncode)
result=json.loads(r.stdout); image=result.pop('png',None)
for label in ('pre','post'):
    record=result.get(label+'_disk')
    if record:
        import hashlib
        raw=record.pop('raw_block_toml').encode('utf-8')
        assert hashlib.sha256(raw).hexdigest()==record['block_toml_sha256']
        path=D/('task-7-linux-arm64-attempt-3-'+label+'-block.toml')
        with path.open('xb') as f:f.write(raw)
        record['artifact']=path.name
print(json.dumps(result,sort_keys=True))
if image:
    dest=D/('task-7-linux-arm64-attempt-3-'+sys.argv[2]+'.png'); assert not dest.exists(); dest.write_bytes(base64.b64decode(image,validate=True)); print('wrote',dest.name,dest.stat().st_size)
sys.exit(0 if result['ok'] else 1)
