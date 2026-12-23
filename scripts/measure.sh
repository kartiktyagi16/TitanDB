#!/bin/sh
set -eu
export GOMAXPROCS=4
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git archive 4f2c6c3 | tar -x -C "$tmp"
cp -R cmd/measure "$tmp/cmd/"
(cd "$tmp" && go run ./cmd/measure) > "$tmp/base.json"
go run ./cmd/measure > "$tmp/new.json"
python3 - "$tmp" <<'PY'
import json,sys,platform
path=sys.argv[1]
d=dict(machine=platform.system()+" / "+platform.machine(),baseline=json.load(open(path+'/base.json')),current=json.load(open(path+'/new.json')))
json.dump(d,open('docs/bench.json','w'),indent=2)
PY
go tool pprof -top -nodecount=8 cpu.prof > docs/cpu.txt
go tool pprof -top -alloc_space -nodecount=8 heap.prof > docs/alloc.txt
