# Measurement notes

The saved [raw results](bench.json) compare Git commit 4f2c6c3 and the Phase 7 changes in 45b528e. Each binary ran once on the same shared Linux amd64 workspace with Go 1.27.5 and GOMAXPROCS=4. The host reported an Intel Xeon Platinum 8573C. Results include scheduler noise and filesystem caching. They do not predict Mac latency or cluster throughput.

| Workload | Baseline ops/s | Optimized ops/s | Optimized p50 / p95 / p99 in μs |
| --- | ---: | ---: | --- |
| Hot reads | 13,657 | 36,623 | 0.176 / 38.023 / 447.024 |
| Sync writes | 39,948 | 51,889 | 1.673 / 4.804 / 52.401 |
| Groups of 16 | 38,630 | 65,742 | 32.247 / 839.930 / 3,631.555 |

Each workload starts in its own directory with 1,100 seeded 1 KiB values, then runs 16,000 operations from a single client. Reads cycle over 64 flushed keys. Writes cycle over 256 keys. Group latency is for all 16 operations. Baseline groups issue 16 synchronous writes. The optimized standalone Batch method syncs once per group and permits partial replay after a crash. It is internal and does not change Raft or HTTP acknowledgments. Throughput includes request construction while latencies time the store call. Percentiles use nearest rank.

The bounded 256-slot cache and skipped SET lookup changed together. Individual effects were not isolated. The optimized batch run retained 3,244,658 bytes versus 1,486,694 bytes at baseline because flush timing changed. Allocated in the JSON is cumulative Go allocation in bytes during the timed workload. Bytes is the final sum of file lengths. Neither is peak RSS. See [sampled CPU](cpu.txt), [allocation profile](alloc.txt) and [earlier microbenchmarks](storage.txt).

Run make compare from the repository root with full local Git history. The script extracts only the baseline in a temporary folder and copies in the matching measurement driver. Inspect profiles with go tool pprof cpu.prof or go tool pprof -alloc_space heap.prof. Rebuild the dashboard after recording new data. For a report, repeat on the target machine, alternate revision order and report dispersion.
