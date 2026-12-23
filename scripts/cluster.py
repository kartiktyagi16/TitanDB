"""Launch local nodes. The smoke test uses disposable data and actual SIGKILL."""
import argparse, json, tempfile, pathlib, subprocess, time, urllib.request, urllib.error, socket
parser=argparse.ArgumentParser()
parser.add_argument('--size',type=int,choices=[3,5],default=3)
parser.add_argument('--test',action='store_true')
parser.add_argument('--console',action='store_true')
parser.add_argument('--base',type=int,default=7801)
a=parser.parse_args()
tmp=tempfile.TemporaryDirectory() if a.test else None
root=pathlib.Path(tmp.name if tmp else 'data/local-'+str(a.size))
peers=['127.0.0.1:'+str(a.base+i) for i in range(a.size)]
procs={}
console=None
def start(i):
    procs[i]=subprocess.Popen(['bin/titan','-addr',peers[i],'-peers',','.join(peers),'-id',str(i),'-dir',str(root/str(i)),'-demo','serve'])
def request(i,path,cmd=None):
    data=json.dumps(cmd).encode() if cmd else None
    with urllib.request.urlopen('http://'+peers[i]+path,data,timeout=4) as response:
        return json.load(response)
def leader():
    for _ in range(120):
        for i,p in procs.items():
            if p.poll() is not None: continue
            try:
                if request(i,'/status')['Role']=='leader':return i
            except OSError: pass
        time.sleep(.05)
    raise RuntimeError('election timeout')
def kill(i):
    procs[i].kill()
    procs[i].wait()
def stop():
    for p in procs.values():
        if p.poll() is None:p.terminate()
    for p in procs.values():p.wait()
try:
    for peer in peers:
        with socket.socket() as s:
            s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
            s.bind(('127.0.0.1',int(peer.split(':')[1])))
    for i in range(a.size):start(i)
    l=leader()
    print('Leader',peers[l],flush=True)
    if a.test:
        get=dict(Op='GET',Key='robot')
        request(l,'/kv',dict(Op='SET',Key='robot',Value='online'))
        kill(l)
        assert request(leader(),'/kv',get)['Value']=='online'
        start(l)
        time.sleep(.6)
        stop()
        for i in range(a.size):start(i)
        l=leader()
        assert request(l,'/kv',get)['Value']=='online'
        request(l,'/kv',dict(Op='DELETE',Key='robot'))
        assert not request(l,'/kv',get)['Found']
        print('PASS',a.size,'processes, leader kill, restart, delete')
    else:
        if a.console:
            if not pathlib.Path('web/dist/index.html').exists():
                raise RuntimeError('Build the dashboard with make ui first')
            console=subprocess.Popen(['bin/console','-peers',','.join(peers)])
            print('Open http://127.0.0.1:8080 in a browser. Ctrl+C stops the demo.',flush=True)
        while True:
            if console and console.poll() is not None:raise RuntimeError('console exited')
            time.sleep(1)
except KeyboardInterrupt: pass
finally:
    if console:
        console.terminate()
        console.wait()
    stop()
    if tmp:tmp.cleanup()
