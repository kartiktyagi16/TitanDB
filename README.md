# TitanDB

A small, persistent key-value database built in Go. Run it as one WAL-backed store or a static group of three or five Raft voters. Each process owns its log and table files. The Go code uses only the standard library.

## Run the demo

On macOS or Linux install Go 1.23 or newer, Make and Python 3.9+. The race detector also needs a C compiler. The ZIP includes the built web assets. A fresh source checkout additionally needs Node 22+ and npm to build them. Check your shell with the commands below.

```sh
go version
python3 --version
make demo
```

Open http://127.0.0.1:8080 and allow a few seconds for the election. The three local nodes use loopback ports 7801–7803. Ctrl+C stops the launcher. Data persists in data/local-3. Use a fresh folder for a new experiment. Keep every port private and use test data only.

1. In Explorer, SET key `robot/7` to `ready`. GET it.
2. In Overview, note the leader and term. Isolate the leader, leaving two peers connected.
3. Wait for a new leader. GET the same key, then SET it to `charging`.
4. Rejoin the old leader. Watch its applied index catch up. A brief election or a 503 is possible during transitions.
5. Stop and restart the demo. GET the stored key again.

The isolation control blocks Raft traffic on the selected node while preserving its monitoring endpoint. The separate smoke tests actually kill processes. Benchmarks shows recorded standalone results. The overview polls roughly once a second, counts successful client operations and displays cumulative mean service latency and Go heap allocation for connected members. Server restarts reset counters. Node roles are self-reported. A role alone does not establish quorum.

## Other ways to run

```sh
make build
bin/titan -dir data/single serve
# From a second terminal
bin/titan SET robot/7 ready
bin/titan GET robot/7
bin/titan EXISTS robot/7
bin/titan DELETE robot/7
```

To run five nodes with the same console, stop any other local cluster first, then run `make build console` and `python3 scripts/cluster.py --size 5 --console`. Run `make ui` first if web/dist is absent. To use Docker Compose instead, run `docker compose up --build` and later `docker compose down`. Three named volumes retain state. Container execution is pending verification.

## Wire contract

```sh
curl -sS http://127.0.0.1:7801/status
# Use the elected leader's port for clustered client operations
curl -sS -H 'Content-Type: application/json' -d '{"Op":"SET","Key":"robot/7","Value":"ready"}' http://127.0.0.1:7801/kv
```

POST /kv accepts uppercase GET, EXISTS, SET or DELETE, a nonempty text key up to 1,024 bytes and a SET value up to 65,536 bytes. Empty values are allowed. The JSON reply has Found and Value. Only GET returns stored text. DELETE reports whether the key previously existed. Invalid commands return 400. A 503 can mean a follower, lost leadership, storage failure or a timeout with unknown outcome. Check the leader and actual state before retrying. GET /metrics exposes per-process counters. Only clustered servers expose GET /status and POST /raft. Peer addresses and the zero-based ID are fixed across restarts. Run bin/titan -h for flags.

## Verification

| Command | Scope |
| --- | --- |
| make check | Format, vet, race detector, storage and Raft tests |
| make smoke | Real process kills and restarts with three and five voters on free ports 7801–7805 |
| make bench | Standalone microbenchmarks with allocation data |
| make compare | Rebuild baseline from Git history, overwrite local benchmark reports and profiles |
| make ui | Reinstall locked web packages, type-check and rebuild assets including benchmark data |
| make mac | Cross-build both programs for Apple Silicon |
| python3 scripts/ui_test.py | Browser test with built binaries, assets and Python Playwright with Chromium installed |

Use `make build ui` before the first browser test on a fresh checkout. For a system browser, set CHROMIUM to its executable. The test uses temporary data. The Go module has no external dependencies. No hosted service is needed for native operation with the bundled UI.

Read [architecture](ARCHITECTURE.md), [failure boundaries](docs/LIMITS.md), [measurements](docs/BENCHMARKS.md), [interview guide](docs/INTERVIEW.md) and [checkpoint log](PROGRESS.md). This is a local educational database intended for small datasets and trusted clients.
