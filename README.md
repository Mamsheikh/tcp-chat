# tcp-chat

A production-grade TCP chat server built from scratch in Go — no HTTP, no WebSockets, no frameworks. Raw TCP connections, a custom binary protocol, and real concurrency primitives.

Built as a deep dive into how real-time communication works at the network layer.

---

## Features

- **Custom binary protocol** — messages encoded as raw bytes, not JSON or text
- **Multi-room support** — clients join named rooms, messages broadcast to room members only
- **1000+ concurrent connections** — goroutine-per-connection model with zero goroutine leaks
- **Per-connection rate limiting** — token bucket limiter, 429 response when exceeded
- **Graceful shutdown** — context cancellation propagates cleanly through all goroutines
- **pprof profiling** — built-in endpoint for goroutine, heap, and CPU profiling
- **Load tested** — verified with 1000 simultaneous connections

---

## Architecture

```
cmd/
  server/       → Entry point, signal handling, graceful shutdown
  client/       → Interactive CLI client
  loadtest/     → 1000 concurrent connection load tester

internal/
  protocol/     → Binary message encoding/decoding
  server/       → TCP listener, client management, room broadcasting
  ratelimit/    → Token bucket rate limiter per connection
```

### How it works

```
Client connects via TCP
       ↓
Sends TypeJoin (name + room)
       ↓
Server creates Client with send channel + writePump goroutine
       ↓
Server adds client to Room (sync.Map)
       ↓
readPump goroutine reads incoming messages
       ↓
TypeMsg → rate check → Room.Broadcast() → all other clients' send channels
TypeLeave → remove from room → cleanup
```

Each client has two goroutines:
- **readPump** — reads from TCP connection, decodes binary messages
- **writePump** — drains the send channel, writes to TCP connection

This separation means broadcasting is non-blocking — the server drops messages into send channels and moves on immediately.

---

## Binary Protocol

Every message is a structured byte sequence:

```
+--------+----------+------------------+------------------+------------------+
| 1 byte | 1 byte   | 2 bytes          | N bytes          | M bytes          |
| Type   | RoomLen  | PayloadLen       | Room             | Payload          |
+--------+----------+------------------+------------------+------------------+
```

Message types:
```
0x01  TypeJoin   → join a room (payload = client name)
0x02  TypeMsg    → send a message to the room
0x03  TypeLeave  → leave the room and disconnect
```

No delimiters, no string parsing — just fixed positions and length prefixes.

---

## Getting Started

### Prerequisites

- Go 1.21+

### Clone

```bash
git clone https://github.com/Mamsheikh/tcp-chat
cd tcp-chat
```

### Run the server

```bash
go run cmd/server/main.go
```

Server starts on `:8080`. pprof available at `http://localhost:6060/debug/pprof/`

### Connect a client

```bash
go run cmd/client/main.go
```

Type messages and press Enter to send. Commands:
```
/quit    → leave the room and disconnect
```

### Multi-client chat

Open multiple terminals and run `go run cmd/client/main.go` in each. All clients join the `test` room and see each other's messages in real time.

---

## Load Testing

Run 1000 concurrent connections against the server:

```bash
# Terminal 1 - start server
go run cmd/server/main.go

# Terminal 2 - run load test
go run cmd/loadtest/main.go
```

Watch goroutine count during the test:
```
http://localhost:6060/debug/pprof/goroutine?debug=1
```

---

## Rate Limiting

Each connection gets its own token bucket rate limiter — 100 messages per second by default. Exceed the limit and you get a `429 - Too Many Requests` message back on your connection only. Other clients are unaffected.

Configurable in `internal/server/server.go`:
```go
ratelimiter := ratelimit.NewRateLimiter(100, time.Second)
```

---

## Profiling

pprof is exposed at `http://localhost:6060/debug/pprof/` while the server is running.

Useful endpoints:
```
/debug/pprof/goroutine   → all running goroutines (watch this during load test)
/debug/pprof/heap        → memory allocations
/debug/pprof/profile     → 30s CPU profile
```

Run a CPU profile:
```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=10
```

---

## Running Tests

```bash
go test ./...

# with race detector
go test -race ./...
```

---

## What I Learned

- TCP connections are just bidirectional byte streams — framing and protocol design is your responsibility
- Goroutine leaks are invisible without a profiler — pprof caught a ticker goroutine leak that `time.Ticker.Stop()` alone doesn't fix (you need a done channel + `sync.Once`)
- `sync.Map` for room management, `sync.RWMutex` inside rooms — right tool for each job
- The send channel pattern (one writer goroutine per connection) eliminates mutex contention on writes entirely
- Binary protocols are faster to parse and smaller on the wire than text protocols

---

## Tech Stack

- `net` — raw TCP connections
- `sync` — Mutex, RWMutex, Map, Once, WaitGroup  
- `context` — graceful shutdown propagation
- `encoding/binary` — big-endian packet encoding
- `net/http/pprof` — profiling