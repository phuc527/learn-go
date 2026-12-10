# TaskHub: học Go qua Laravel + Go (10/12/2026 → Tết 6/2/2027)

Laravel (`app/`) lo UI, auth, migration. Go (`gateway/`, `realtime/`, `worker/`) lo phần cần hiệu năng.

## Tuần 1 (10–16/12): Go cơ bản

Mỗi bài có sẵn test, làm TODO đến khi test pass.

| Ngày | Học | Bài | Kiểm tra |
|---|---|---|---|
| T5 10/12 | [Tour of Go](https://go.dev/tour): basics, flow control | — | — |
| T6 11/12 | slice (len/cap/append), map, range | `week1/01-slices-maps` | `go test ./week1/01-slices-maps` |
| T7 12/12 | struct, method, pointer vs value receiver, interface | `week1/02-structs-interfaces` | `go test ./week1/02-structs-interfaces` |
| CN 13/12 | error, `%w`, `errors.Is/As` | `week1/03-errors` | `go test ./week1/03-errors` |
| T2 14/12 | goroutine, channel, `select`, `sync.WaitGroup`, `context` | `week1/04-concurrency` | `go test -race ./week1/04-concurrency` |
| T3–T4 15–16/12 | Tổng hợp: package, JSON, file I/O, table-driven test | `week1/lab0-taskctl` | tự viết `store_test.go` |

Hoàn thành tuần 1 khi `go vet ./... && go test -race ./week1/...` đều sạch.

Tài liệu: Tour of Go, [Go by Example](https://gobyexample.com), [Effective Go](https://go.dev/doc/effective_go).

## Tuần 2 trở đi

| Tuần | Nội dung |
|---|---|
| 2 (17–23/12) | Tạo Laravel trong `app/` (bằng Docker, máy chưa có PHP), Breeze auth, CRUD task/team |
| 3 | Gateway Go đọc chung Postgres (pgx + sqlc), nginx route `/api/fast/*` |
| 4 | Go xác thực token Sanctum (SHA-256 hash) |
| 5 | Concurrency nâng cao + benchmark Go với Laravel (k6) |
| 6 | `realtime/`: Laravel publish Redis → Go WebSocket/SSE hub |
| 7 | `worker/`: Laravel đẩy job JSON vào Redis → Go worker pool, graceful shutdown |
| 8 | pprof, Docker multi-stage, CI |

Quy tắc: chỉ Laravel tạo migration, Go chỉ đọc schema. Job giữa hai bên dùng JSON thuần.
