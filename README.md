# raft-kv

A distributed key-value store built on top of the [etcd/raft](https://github.com/etcd-io/raft) consensus library. It implements a fault-tolerant KV service using the Raft protocol, providing linearizable reads and writes across a cluster of nodes.

## Architecture

```
Client (HTTP)
     │
     ▼
┌──────────┐
│  api/    │  HTTP handlers for GET / PUT / DELETE
└────┬─────┘
     │ Propose / ReadIndex
     ▼
┌──────────────┐
│  raftnode/   │  Drives etcd/raft state machine (ready loop, tick, propose)
└──┬───────┬───┘
   │       │
   ▼       ▼
┌────────┐ ┌────────────┐
│storage/│ │ transport/ │  WAL + Snapshot │ HTTP peer messaging
└────────┘ └────────────┘
               │
               ▼
          Other Nodes
               │
               ▼
┌──────┐
│ fsm/ │  In-memory KV state machine (map[string]string)
└──────┘
```

## Project Layout

```
raft-kv/
├── cmd/
│   ├── node/       # raft-kv server entry point
│   └── kvctl/      # command-line client
├── internal/
│   ├── api/        # HTTP server and KV request handlers
│   ├── raftnode/   # raft node lifecycle, ready loop, propose
│   ├── transport/  # HTTP-based inter-node message transport
│   ├── storage/    # raft.Storage implementation (WAL + snapshot)
│   ├── fsm/        # key-value state machine and command encoding
│   ├── cluster/    # membership management and fault injection
│   └── checker/    # linearizability verifier for chaos tests
└── docs/
    ├── architecture.md
    ├── consistency.md
    └── failure-test.md
```

## Getting Started

### Prerequisites

- Go 1.21+

### Build

```bash
# Build the node server
go build -o bin/node ./cmd/node

# Build the CLI client
go build -o bin/kvctl ./cmd/kvctl
```

### Run a 3-node cluster locally

```bash
# Node 1
./bin/node --id=1 --peers="1=localhost:9001,2=localhost:9002,3=localhost:9003" --port=8080 --data-dir=./data/node1

# Node 2
./bin/node --id=2 --peers="1=localhost:9001,2=localhost:9002,3=localhost:9003" --port=8081 --data-dir=./data/node2

# Node 3
./bin/node --id=3 --peers="1=localhost:9001,2=localhost:9002,3=localhost:9003" --port=8082 --data-dir=./data/node3
```

### Use the client

```bash
./bin/kvctl --endpoint=localhost:8080 put foo bar
./bin/kvctl --endpoint=localhost:8080 get foo
./bin/kvctl --endpoint=localhost:8080 delete foo
```

## Key Design Decisions

| Concern | Choice |
|---|---|
| Consensus | etcd/raft v3 (algorithm only, no I/O) |
| Transport | HTTP/1.1 (simple, debuggable) |
| Storage | Append-only WAL file + periodic snapshots |
| State machine | In-memory `map[string]string` |
| Read consistency | ReadIndex (linearizable reads without going through leader log) |
| Consistency verification | porcupine / Wing-Gong linearizability checker |

## Fault Tolerance

- **Leader crash**: a new leader is elected within one election timeout (~150–300 ms configurable).
- **Follower crash**: cluster continues as long as a majority (≥2 of 3) of nodes are alive.
- **Network partition**: minority partition rejects writes; majority partition continues normally.
- **Chaos testing**: `cluster/fault.go` supports kill/restart nodes and inject network partitions, verified by `checker/linearizability.go`.

## License

MIT
