# Redis Clone in Go

A production-quality Redis clone built from scratch in Go, implementing the RESP (Redis Serialization Protocol) v2. Fully compatible with redis-cli and standard Redis client libraries. Zero external dependencies.

## Architecture

The system follows a 4-layer architecture where each layer has a single responsibility and communicates only with the layer directly below it.

The **TCP Server** sits at the top and manages client connections using a goroutine-per-connection model. Each incoming connection is handled in its own goroutine, allowing thousands of concurrent clients. The server handles graceful shutdown through OS signal interception (SIGINT, SIGTERM) and waits for all active clients to finish before exiting.

The **RESP Protocol Layer** handles parsing and serialization of the Redis Serialization Protocol v2. The Reader supports both binary RESP arrays (used by client libraries) and inline commands (used by telnet and debugging). The Writer uses buffered I/O with 64KB buffers to minimize system calls and maximize throughput.

The **Command Registry** acts as the dispatch layer. It maps command names to handler functions, validates argument counts (arity checking), and routes execution to the appropriate handler. Commands are registered at startup and looked up in constant time via a hash map. The registry supports 60+ commands across strings, lists, sets, hashes, sorted sets, pub/sub, and server management.

The **In-Memory Storage Engine** provides thread-safe data storage using sync.RWMutex to maximize read concurrency. It supports 16 independent databases (matching Redis default), and implements two expiration strategies. Lazy expiration checks TTL on every key access and removes expired keys on the spot. Active expiration runs a background goroutine that sweeps all databases every 100ms, using a two-phase locking approach (read lock to collect expired keys, then write lock to delete them) to minimize lock contention.

Two additional subsystems run alongside the main layers. The **Pub/Sub Broker** manages channel subscriptions and message fan-out using buffered channels (256 messages per subscriber). Messages are delivered non-blocking to prevent slow subscribers from impacting system performance. The **AOF Persistence** module provides write-ahead logging by appending every write command in RESP format to an append-only file. On startup, the server replays the AOF file to restore state from the previous session.

## Supported Commands

**Connection and Server** - PING, ECHO, QUIT, SELECT, DBSIZE, FLUSHDB, COMMAND, INFO, CONFIG GET/SET, CLIENT SETNAME/GETNAME/ID

**Strings** - SET (with EX, PX, NX, XX options), GET, MSET, MGET, INCR, DECR, INCRBY, DECRBY, APPEND, STRLEN

**Keys** - DEL, EXISTS, EXPIRE, PEXPIRE, TTL, PTTL, TYPE, KEYS, RENAME, PERSIST

**Lists** - LPUSH, RPUSH, LPOP, RPOP, LLEN, LRANGE, LINDEX

**Sets** - SADD, SREM, SISMEMBER, SMEMBERS, SCARD, SUNION, SINTER, SDIFF

**Hashes** - HSET, HGET, HDEL, HEXISTS, HGETALL, HLEN, HKEYS, HVALS

**Sorted Sets** - ZADD, ZREM, ZSCORE, ZRANK, ZRANGE (with WITHSCORES), ZCARD, ZCOUNT

**Pub/Sub** - SUBSCRIBE, UNSUBSCRIBE, PUBLISH

**Persistence** - SAVE, BGSAVE

## Project Structure

The project follows the standard Go project layout. The cmd directory contains the two entry points. cmd/server/main.go is the server binary that starts the TCP listener, prints the startup banner, and handles OS signals for graceful shutdown. cmd/cli/main.go is an interactive REPL client that connects over TCP and supports quoted string parsing for arguments with spaces.

The internal directory contains all business logic, organized by responsibility. internal/config/config.go manages server configuration with defaults and environment variable overrides. internal/server/server.go implements the TCP server, connection lifecycle, pub/sub message delivery loop, and AOF replay on startup. internal/protocol contains the RESP parser (reader.go), serializer (writer.go), and value types (types.go). internal/command has one file per command category (string_commands.go, list_commands.go, set_commands.go, hash_commands.go, sorted_set_commands.go, pubsub_commands.go, server_commands.go, persistence_commands.go) plus the central registry.go for dispatch. internal/storage contains the Engine interface (engine.go), the in-memory implementation (memory.go), data entry types (entry.go), and the background expiration manager (expiry.go). internal/pubsub/broker.go handles channel subscriptions and message delivery. internal/persistence/aof.go manages the append-only file for durability.

## Quick Start

Build the server and CLI binaries by running make build. Start the server with make run. Connect using redis-cli in another terminal, or use the built-in client with make run-cli. The server listens on port 6379 by default.

For Docker, run make docker-up to build and start the container, make docker-logs to follow output, and make docker-down to stop it.

## Configuration

The server reads configuration from environment variables. REDIS_PORT (default 6379) sets the TCP listening port. REDIS_HOST (default 0.0.0.0) sets the bind address. REDIS_AOF_ENABLED (default false) enables append-only file persistence when set to true or 1.

## Testing

The project includes 270 tests across all packages with race detection enabled. Run make test for a quick pass/fail summary, make test-verbose for detailed output, or make test-cover to generate an HTML coverage report.

## License

MIT
