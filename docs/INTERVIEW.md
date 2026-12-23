# Interview guide

## Resume draft
Use these lines only for components you have reviewed, reproduced and can explain. Describe AI assistance accurately when discussing authorship.

- Built a Go key-value database with a checksummed write-ahead log, sorted immutable tables, sparse indexes, Bloom filters and tombstone-preserving compaction.
- Implemented fixed-membership Raft over HTTP and exercised leader termination and full restart across three- and five-process clusters. Added a React console for replication, throughput and controlled partition tests.

## Questions to rehearse

**Where is a read ordered?** GET occupies a replicated log index. The state machine reads that key after all earlier commands and before later ones. This makes stale-leader reads wait for a majority but costs a durable log entry per read.

**What if the leader dies after commit but before answering?** The client sees an ambiguous outcome. A new leader preserves committed entries. Retrying a DELETE can change its Found result. A stronger API would replicate request IDs and prior responses.

**Why retain tombstones?** Older files can survive a crash during cleanup. A newer tombstone masks an older value. Reclaiming tombstones safely requires proving that no earlier copy can reappear.

**How are divergent logs repaired?** The new leader sends the term at the preceding index. On mismatch it backs up. A follower replaces conflicting uncommitted entries only after the shared prefix matches. The leader commits a current-term entry by majority before relying on the older prefix.

**Why two logs?** Raft persists consensus state, including proposals that may never become visible. The store WAL records applied mutations. This simplifies reuse of the standalone engine but adds write amplification.

**What would you change for a larger deployment?** Start with durable snapshots that include the last applied index and term, atomic snapshot installation and recovery tests. Then add streaming compaction, bounded admission, authenticated transport and a history-based linearizability checker.

**What evidence is available?** Show the process-kill test, quorum timeout test, browser failover workflow and measurement driver. Distinguish a local benchmark from replicated performance. Tests sample executions. They cannot prove correctness for every schedule.
