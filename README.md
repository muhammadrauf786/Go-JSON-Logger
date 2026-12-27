# Go JSON Logger: Structured HTTP Access Log Middleware

A small Go middleware that wraps http.ResponseWriter, captures status code and response size, measures latency, and emits one structured JSON log entry per request with time, method, uri, remote address, user agent, status, size_bytes, and latency_ms.

Full write-up: https://muhammadrauf.com/go-json-logger-middleware-structured-logging/

## Features

- Standard middleware shape: JSONLogger(next http.Handler) http.Handler
- ResponseWriter wrapper records status and body byte count
- Eight explicit JSON fields, RFC3339 UTC start time, float latency in milliseconds
- Standard library only: net/http, encoding/json, log, time
- Never logs request bodies or authorization headers

## Installation

Requires Go 1.20 or newer. Note: go.mod module path is the local name json_logger, so clone and copy the logger package or use a replace directive until the module path is updated.

```bash
git clone https://github.com/muhammadrauf786/Go-JSON-Logger.git
cd Go-JSON-Logger
go test ./logger/... -v
```

## Usage

```go
mux := http.NewServeMux()
mux.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusCreated)
    w.Write([]byte("Hello, World"))
})

log.Fatal(http.ListenAndServe(":8080", logger.JSONLogger(mux)))
```

Log entry fields:

```json
{"time":"2026-12-27T08:30:00Z","method":"POST","uri":"/api/test","remote_ip":"192.168.1.1:12345","user_agent":"TestAgent/1.0","status":201,"size_bytes":12,"latency_ms":0.084}
```

## Configuration

No environment variables and no options. Output uses the standard log package. Clear its flags or inject a dedicated logger if your aggregator needs pure JSON lines, and see the limitations below before production use.

## Testing

```bash
go test ./logger/... -v
```

One test covers a POST returning 201 with a 12 byte body and asserts method, status, uri, and size_bytes substrings in the log output. It does not parse the line as JSON.

## Limitations

- log.Println adds the standard logger date and time prefix, so printed lines are not pure JSON unless flags are cleared
- A second WriteHeader call overwrites the recorded status, so the log can claim a status the client never received
- The wrapper hides http.Flusher, http.Hijacker, http.Pusher, and io.ReaderFrom, and has no Unwrap method for http.ResponseController
- uri logs the raw query string, so tokens in query parameters are written to the log
- remote_ip is RemoteAddr including port, and behind a proxy it is the proxy address
- A panicking handler produces no log line, and marshal errors are silently dropped
- No level, request ID, route pattern, health check skip, sampling, or logger injection
- time has second precision only, size_bytes counts body bytes only

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
