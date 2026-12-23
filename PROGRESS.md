# Resume log
Read newest entry last. For the exact file list use git log --stat and git status --short. In this Linux workspace run export PATH="$PWD/.tools/go/bin:$PATH" then make check. On macOS use native Go. Do not commit local toolchains.
## Phase 0
Initialized Git, Go module, Makefile and working agreements. Linux amd64, private checksum-verified Go toolchain, Node and Chromium. No Docker runtime or direct Mac access. Next implement kv, CLI and HTTP. No database code yet.
Contract race test and vet passed.
## Working on Phase 1
CLI, POST /kv and concurrent map tests in progress.

## Phase 1
Concurrent map and CLI/HTTP implemented. Data is volatile. Next add WAL.
Vet and race suite passed. Files touched include PROGRESS.md cmd/titan/main.go internal/api/http.go internal/api/http_test.go internal/kv/store.go internal/kv/store_test.go
Phase 2 underway. Next verify WAL recovery and failure paths.

## Phase 2
WAL implemented, killed process and corrupt record tested. Next add tables.
Vet and race suite passed. Files touched include ARCHITECTURE.md PROGRESS.md cmd/titan/main.go internal/kv/crash_test.go internal/kv/disk.go internal/kv/store.go internal/record/frame.go
Phase 3 in progress. Testing flush, compaction and reopens.

## Phase 3
Tables and merge tested. Full compaction holds the dataset in RAM. Next implement peer networking.
Vet and race suite passed. Files touched include ARCHITECTURE.md PROGRESS.md internal/kv/disk.go internal/kv/store.go internal/kv/table.go internal/kv/table_test.go
Phase 4 underway. Static membership and HTTP peer transport.

## Phase 4
Real HTTP peer round trip with delay and isolation passed. CLI cluster wiring follows consensus. Next implement durable Raft.
Vet and race suite passed. Files touched include ARCHITECTURE.md PROGRESS.md docs/storage.txt internal/raft/transport.go internal/raft/transport_test.go
Phase 5 underway. Implementing Raft journal, elections and append handling.

## Phase 5
Persistent elections, log conflict repair, split votes, delayed traffic, isolation and five-voter failover tested. Next wire client operations and restart tests.
Vet and race suite passed. Files touched include ARCHITECTURE.md PROGRESS.md internal/raft/cluster_test.go internal/raft/journal.go internal/raft/node.go internal/raft/node_test.go
Phase 6 in progress. Wiring log-ordered reads and independent node processes.

## Phase 6
Quorum operations and restart replay implemented. Three- and five-process kill and restart tests passed. Snapshots deferred. Next measure and optimize.
Vet and race suite passed. Files touched include ARCHITECTURE.md PROGRESS.md cmd/titan/main.go internal/raft/cluster_test.go internal/raft/service.go scripts/cluster.py
Phase 7 underway. Compare cache and batch behavior with 4f2c6c3.

## Phase 7
Configurable direct-mapped cache, skipped SET lookup and sync grouping. Measured against 4f2c6c3. Next add dashboard.
Vet and race suite passed. Files touched include PROGRESS.md cmd/measure/main.go cmd/titan/main.go docs/alloc.txt docs/bench.json docs/cpu.txt internal/kv/disk.go internal/kv/optimize.go internal/kv/optimize_test.go internal/kv/store.go internal/kv/table.go scripts/measure.sh
Phase 8 underway. Building dashboard with live node telemetry and measured benchmark file.

## Phase 8
Typed UI built and Chromium passed live write, isolation, failover, read, rejoin and chart smoke checks. Both Go commands cross-compiled for darwin/arm64. Next container and CI.
Vet and race suite passed. Files touched include Makefile PROGRESS.md README.md cmd/console/main.go internal/api/http.go internal/api/metrics.go scripts/ui_test.py web/app.css web/app.tsx web/index.html web/package-lock.json web/package.json web/tsconfig.json
Phase 8 follow-up. Visual inspection exposed NaN from deferred state updates. Fixed sampling in web/app.tsx and verified a positive rate with scripts/ui_test.py.
Phase 9 in progress. No Docker socket. Validate config, native integration and race tests.

## Phase 9
Dockerfile, compose.yaml, .dockerignore, GitHub Actions, JSON node logging, demo launcher, live probe and docs/LIMITS.md. Fixed propagation of non-EOF read failures in internal/record. Vet, race tests, both process tests, mac cross-builds and Compose schema validation passed. Docker runtime absent and hosted CI has not run. Next verify the packaged demo and document evidence.
Phase 10 underway. Preparing source archive, architecture diagrams and interview guide.

## Phase 10 · local release
Completed README.md, ARCHITECTURE.md, docs/BENCHMARKS.md, docs/WEB-LICENSES.txt and docs/INTERVIEW.md. Final make check passed. The private archive contains Git history and built web assets. No remote publication.
Current limitations include an unbounded log, full-memory merges, trusted static peers, no exactly-once deduplication and no snapshot installation. Linux tests passed, macOS execution, Docker launch and hosted workflow are unverified.
To resume, read AGENTS.md and ARCHITECTURE.md, run git status --short and git log -3 --oneline, then make check smoke. For a demo run make demo. Next verify the container workflow on a Docker host, repeat measurements on the M1 and add snapshot installation tests before attempting to discard any log prefix.
