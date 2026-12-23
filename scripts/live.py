"""Probe a running three-node console using a unique, temporary key."""
import json, time, urllib.request, uuid
def call(path,data=None):
    with urllib.request.urlopen('http://127.0.0.1:8080/node/'+path,json.dumps(data).encode() if data else None,timeout=4) as r:
        return json.load(r)
for _ in range(30):
    try:
        nodes=[call(str(i)+'/status') for i in range(3)]
        leaders=[s for s in nodes if s['Role']=='leader']
        if len(leaders)==1:break
    except OSError:pass
    time.sleep(.5)
else:raise RuntimeError('no stable leader')
target=str(leaders[0]['ID'])+'/kv'
key='test/'+str(uuid.uuid4())
assert call(target,dict(Op='SET',Key=key,Value='1'))['Found']
assert call(target,dict(Op='GET',Key=key))['Value']=='1'
assert call(target,dict(Op='DELETE',Key=key))['Found']
