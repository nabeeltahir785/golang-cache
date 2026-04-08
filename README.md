# Redis Clone in Go

A production-quality Redis clone built from scratch in Go, implementing the RESP (Redis Serialization Protocol) v2. Fully compatible with `redis-cli` and standard Redis client libraries.

## Features

### Supported Commands (60+)

| Category | Commands |
|---|---|
| **Connection** | `PING`, `ECHO`, `QUIT`, `SELECT`, `COMMAND`, `DBSIZE`, `FLUSHDB` |
| **Strings** | `SET` (EX/PX/NX/XX), `GET`, `MSET`, `MGET`, `INCR`, `DECR`, `INCRBY`, `DECRBY`, `APPEND`, `STRLEN` |
| **Keys** | `DEL`, `EXISTS`, `EXPIRE`, `PEXPIRE`, `TTL`, `PTTL`, `TYPE`, `KEYS`, `RENAME`, `PERSIST` |
| **Lists** | `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LLEN`, `LRANGE`, `LINDEX` |
| **Sets** | `SADD`, `SREM`, `SISMEMBER`, `SMEMBERS`, `SCARD`, `SUNION`, `SINTER`, `SDIFF` |
| **Hashes** | `HSET`, `HGET`, `HDEL`, `HEXISTS`, `HGETALL`, `HLEN`, `HKEYS`, `HVALS` |
| **Sorted Sets** | `ZADD`, `ZREM`, `ZSCORE`, `ZRANK`, `ZRANGE`, `ZCARD`, `ZCOUNT` |
| **Pub/Sub** | `SUBSCRIBE`, `UNSUBSCRIBE`, `PUBLISH` |
| **Persistence** | `SAVE`, `BGSAVE` |
| **Server** | `INFO`, `CONFIG GET/SET`, `CLIENT` |

### Architecture

```
┌──────────────────────────────────────────────────┐
│                    TCP Server                     │
│               (goroutine-per-conn)                │
├──────────────────────────────────────────────────┤
│              RESP Protocol Layer                  │
│           (reader.go / writer.go)                 │
├──────────────────────────────────────────────────┤
│               Command Registry                    │
│        (dispatch + arity validation)              │
├──────────────────────────────────────────────────┤
│             In-Memory Storage                     │
│   (RWMutex · 16 databases · lazy+active expiry)  │
├────────────────────┬─────────────────────────────┤
│   Pub/Sub Broker   │    AOF Persistence           │
│  (channel fan-out) │ (write-ahead log + replay)   │
└────────────────────┴─────────────────────────────┘
```

## Quick Start

```bash
# Build
make build

# Run the server
make run

# Connect with redis-cli (in another terminal)
redis-cli -p 6379

# Or use the built-in CLI client
make run-cli
```

## Usage Examples

```bash
# Strings
127.0.0.1:6379> SET greeting "Hello, World!" EX 60
OK
127.0.0.1:6379> GET greeting
"Hello, World!"
127.0.0.1:6379> TTL greeting
(integer) 59

# Lists
127.0.0.1:6379> RPUSH tasks "write code" "review PR" "deploy"
(integer) 3
127.0.0.1:6379> LRANGE tasks 0 -1
1) "write code"
2) "review PR"
3) "deploy"

# Sets
127.0.0.1:6379> SADD languages go python rust
(integer) 3
127.0.0.1:6379> SMEMBERS languages
1) "go"
2) "python"
3) "rust"

# Hashes
127.0.0.1:6379> HSET user:1 name "Alice" email "alice@example.com"
(integer) 2
127.0.0.1:6379> HGETALL user:1
1) "name"
2) "Alice"
3) "email"
4) "alice@example.com"

# Sorted Sets
127.0.0.1:6379> ZADD leaderboard 100 alice 200 bob 150 charlie
(integer) 3
127.0.0.1:6379> ZRANGE leaderboard 0 -1 WITHSCORES
1) "alice"
2) "100"
3) "charlie"
4) "150"
5) "bob"
6) "200"

# Pub/Sub
127.0.0.1:6379> SUBSCRIBE notifications
# In another terminal:
127.0.0.1:6379> PUBLISH notifications "system update!"
```

## Configuration

| Environment Variable | Default | Description |
|---|---|---|
| `REDIS_PORT` | `6379` | TCP listening port |
| `REDIS_HOST` | `0.0.0.0` | Bind address |
| `REDIS_AOF_ENABLED` | `false` | Enable append-only file persistence |

## Project Structure

```
├── cmd/
│   ├── server/main.go         # Server entry point
│   └── cli/main.go            # Interactive CLI client
├── internal/
│   ├── config/config.go       # Server configuration
│   ├── server/server.go       # TCP server + connection handler
│   ├── protocol/              # RESP parser & serializer
│   ├── command/               # All command handlers (one file per type)
│   ├── storage/               # In-memory engine + expiration
│   ├── pubsub/broker.go       # Pub/Sub message broker
│   └── persistence/aof.go     # AOF write-ahead logging
├── Makefile
└── README.md
```

## Development

```bash
make test    # Run tests with race detector
make vet     # Static analysis
make fmt     # Format code
make clean   # Remove build artifacts
```

## License

MIT
