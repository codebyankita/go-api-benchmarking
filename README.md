# Go API Benchmarking: HTTP/1, HTTPS, gRPC + MongoDB

This repository benchmarks Go APIs across HTTP/1, HTTPS, gRPC, and HTTP/2 with MongoDB integration. It showcases Go's benchmarking power in 2025, with a focus on HTTPS for secure APIs.

## Why This Project?
- Demonstrates Go’s performance with `testing.B.Loop` (Go 1.24, Apr 2025).
- Measures TLS overhead (~20-30%) and gRPC efficiency.
- Optimizes MongoDB queries for real-world scenarios.
- Reproducible with Dockerized MongoDB.

## Quick Start
See `commands.txt` for details:
1. `go mod tidy`
2. `docker run -d -p 27017:27017 mongo`
3. `protoc --go_out=. --go-grpc_out=. proto/feature.proto`
4. `openssl req -x509 -newkey rsa:4096 -nodes -out cert.pem -keyout key.pem -days 365 -subj "/CN=localhost"`
5. `go run server.go`
6. `go test -bench=. -benchtime=30s`

## Structure
- `proto/feature.proto`: gRPC schema.
- `server.go`: Unified server for all protocols.
- `client_benchmark.go`: Benchmarks with HTTPS focus.
- `go.mod`: Dependencies.
- `commands.txt`: Setup/run commands.

## Sample Results
| Protocol | Req/sec | Latency (µs) |
|----------|---------|--------------|
| HTTP/1   | ~24k    | 49           |
| HTTPS    | ~17k    | 71           |
| gRPC     | ~20k    | 57           |

## License
MIT