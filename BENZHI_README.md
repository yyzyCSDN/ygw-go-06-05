# Docker verification

The image retains the complete Go toolchain for the report scheduler, deadline-aware pipeline, worker, progress log, result cache, and JSON job export.

```bash
./build_benzhi_docker.sh ygw-go-06-05:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-06-05:arm64 linux/arm64
docker run --rm -it ygw-go-06-05:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/report-demo
```
