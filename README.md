# Work Flow

A small Go workflow visualization engine. It loads a JSON workflow, validates nodes and edges, compiles a stable diagram model, and renders Mermaid text or serves the same behavior over HTTP.

## Layout

- `cmd/workflow-view`: CLI renderer
- `cmd/workflow-web`: HTTP endpoint
- `internal/domain`: workflow entities and validation
- `internal/service`: compilation and diagram projection
- `internal/render`: Mermaid output
- `internal/store`: JSON file loading

## Run

```sh
go build ./...
go test ./...
go run ./cmd/workflow-view ./examples/release.json
```
