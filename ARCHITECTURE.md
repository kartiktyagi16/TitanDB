# Design record
One Go binary will run as client or server. HTTP keeps the wire protocol inspectable. A single command interface separates transport, consensus and the state machine. A standalone store owns its WAL. A clustered store receives only committed commands. A fixed voter set avoids unsafe live membership changes. A single writer and synchronous disk operations simplify reasoning about crash boundaries on a small laptop.

## Recovery
TDB1 frames contain magic, big-endian uint32 payload length, IEEE CRC32 of the first eight bytes and CRC32 of the payload. KV payloads have a delete byte, uint16 key length, key and remaining value. The standalone writer holds an exclusive file lock and syncs before replying. Recovery truncates a partial final frame and rejects bad checksums. A failed or timed-out write has unknown outcome. Guarantees assume durable filesystem sync and intact storage. Tests cover process crashes, not power loss.

## Tables
A 1 MiB encoded-write threshold flushes the map to a sorted immutable file with a mandatory end frame. Startup rebuilds a Bloom filter and one offset per 32 keys. Newer files win. Every fifth flush merges all generations in memory and retains tombstones so a crash during cleanup cannot resurrect data. The new file is synced and renamed before WAL reset. Full merges pause requests and require memory proportional to the dataset.

## Transport
Nodes use the same ordered list of three or five host:port addresses and zero-based IDs. HTTP requests carry membership, term and log coordinates. Empty AppendEntries serves as a heartbeat. This protocol assumes trusted peers.
