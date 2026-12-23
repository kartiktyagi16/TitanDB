# Design record
One Go binary will run as client or server. HTTP keeps the wire protocol inspectable. A single command interface separates transport, consensus and the state machine. A standalone store owns its WAL. A clustered store receives only committed commands. A fixed voter set avoids unsafe live membership changes. A single writer and synchronous disk operations simplify reasoning about crash boundaries on a small laptop.

## Recovery
TDB1 frames contain magic, big-endian uint32 payload length, IEEE CRC32 of the first eight bytes and CRC32 of the payload. KV payloads have a delete byte, uint16 key length, key and remaining value. The standalone writer holds an exclusive file lock and syncs before replying. Recovery truncates a partial final frame and rejects bad checksums. A failed or timed-out write has unknown outcome. Guarantees assume durable filesystem sync and intact storage. Tests cover process crashes, not power loss.

## Tables
A 1 MiB encoded-write threshold flushes the map to a sorted immutable file with a mandatory end frame. Startup rebuilds a Bloom filter and one offset per 32 keys. Newer files win. Every fifth flush merges all generations in memory and retains tombstones so a crash during cleanup cannot resurrect data. The new file is synced and renamed before WAL reset. Full merges pause requests and require memory proportional to the dataset.

## Transport
Nodes use the same ordered list of three or five host:port addresses and zero-based IDs. HTTP requests carry membership, term and log coordinates. Empty AppendEntries serves as a heartbeat. This protocol assumes trusted peers.

## Consensus
Persistent deltas in raft.log record node identity, term, vote, commit watermark and any suffix replacement. Send acknowledgments after sync. A leader advances commit by majority only for its term. A follower bounds commit by the prefix checked in that RPC. One worker per peer serializes appends. Elections use a randomized 480–899 ms timeout, checked every 80 ms. The network model excludes malicious senders.

## Client ordering
Only the leader accepts operations. Every GET and EXISTS is itself a log entry, applied in order after quorum confirmation in its term. This supplies a linearization point without clocks or leases. A stale leader cannot commit a new read alone. A 503 may mean the operation committed without a reply. Clients have no exactly-once guarantee. The durable Raft commit watermark drives replay of the complete committed prefix on startup before serving. Reapplying all absolute sets and deletes to the private state directory reconstructs final state. This assumes intact logs and exclusive access. Never mix standalone and cluster directories. Snapshots are deferred. Log storage, startup work and in-memory log grow with total operations.
