# 可视化工作流引擎

该项目读取本地 JSON 工作流定义，校验节点和连线，并输出 Mermaid 流程图文本；运行不依赖数据库或网络服务。

```sh
go build ./...
go run ./cmd/workflow-view ./examples/release.json
go test ./...
./build_benzhi_docker.sh linux/amd64
./build_benzhi_docker.sh linux/arm64
```

`go.mod` 固定 Go 1.21，`benzhi.Dockerfile` 设置 `GOTOOLCHAIN=local`，先执行 `go mod download`，再从源码运行 `go build ./...`。脚本为指定平台构建镜像、启动容器，并通过 `docker exec` 在容器内编译和运行实际入口。退出码为 0 且输出以 `flowchart LR` 开头即通过。
