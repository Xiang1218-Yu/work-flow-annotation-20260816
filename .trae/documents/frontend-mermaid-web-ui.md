# 前端表单 + Mermaid 可视化页面

## Context

当前项目只输出 Mermaid **文本**到 stdout，没有任何 Web UI（`grep net/http` 无命中）。用户希望能在浏览器里通过表单录入节点和连线，实时看到渲染后的流程图，而不是把 Mermaid 文本复制到外部 Markdown 容器里再看图。

目标：在不破坏现有 CLI 与 benzhi 验收（`go build ./...` + `go run ./cmd/workflow-view ./examples/release.json` 输出以 `flowchart LR` 开头）的前提下，新增一个独立的 HTTP 入口 + 单页前端，复用已有的 `Load → Compile → Mermaid` 调用链。

## 复用现有代码

下列函数/类型直接复用，不修改：
- [internal/domain/workflow.go](file:///Users/tog/Desktop/code/go标注/我的go/work-flow/internal/domain/workflow.go) — `Workflow{Name, Nodes, Edges}`、`Node{ID, Label}`、`Edge{From, To}`，JSON tag 由 `encoding/json` 默认字段名匹配（首字母大写 → 与 release.json 的 `"Name"`/`"Nodes"` 一致）
- [internal/domain/validate.go](file:///Users/tog/Desktop/code/go标注/我的go/work-flow/internal/domain/validate.go) — `Workflow.Validate()` 由 Compile 内部调用
- [internal/service/compile.go](file:///Users/tog/Desktop/code/go标注/我的go/work-flow/internal/service/compile.go) — `service.Compile(domain.Workflow) (Diagram, error)`，节点按 ID 排序
- [internal/render/mermaid.go](file:///Users/tog/Desktop/code/go标注/我的go/work-flow/internal/render/mermaid.go) — `render.Mermaid(Diagram) string`

不修改：`cmd/workflow-view/main.go`、`internal/store/json_file.go`、`benzhi.Dockerfile`、`build_benzhi_docker.sh`、`examples/release.json`、任何现有测试。

## 新增文件（共 3 个）

### 1. internal/web/server.go
- 包 `web`
- 用 `//go:embed static/index.html` 嵌入前端单页
- 导出 `Server` 类型，字段 `mux *http.ServeMux`，构造函数 `New() *Server`，方法 `ListenAndServe(addr string) error`（内部 `http.ListenAndServe(addr, s.mux)`）
- Handler：
  - `GET /` → 返回嵌入的 HTML，`Content-Type: text/html; charset=utf-8`
  - `POST /api/render` → 读取请求体 JSON 反序列化为 `domain.Workflow`，调用 `service.Compile` + `render.Mermaid`；成功返回 JSON `{"mermaid": "...", "title": "...", "nodes": N, "edges": M}`；失败（校验/编译错误）返回 HTTP 400 + `{"error": "..."}`。统一用 `encoding/json`，不引入第三方库
- 注册路由：`s.mux.HandleFunc("GET /", ...)`、`s.mux.HandleFunc("POST /api/render", ...)`（Go 1.21 支持 method+path 模式）

### 2. internal/web/static/index.html
单文件 HTML，结构：
- `<head>`：引入 `https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js`，初始化 `mermaid.initialize({startOnLoad: false})`
- `<body>` 两栏布局：
  - 左栏表单：workflow name 输入框；节点列表（id+label 两列，每行一个删除按钮 + 底部「+ Add Node」）；边列表（from+to 两列，每行一个删除按钮 + 底部「+ Add Edge」）；「Render」按钮；「Load example」按钮（预填 release.json 内容：name=release，节点 build/deploy，边 build→deploy）；「Export JSON」按钮（下载当前表单为 .json）；错误显示区 `<pre id="error">`
  - 右栏渲染区：`<div id="diagram" class="mermaid"></div>` + Mermaid 文本回显区 `<pre id="raw">`
- 行为：
  - Render 点击 → 收集表单组装 `{name, nodes:[{id,label}], edges:[{from,to}]}` → `fetch('/api/render', {method:'POST', body: JSON.stringify(...)})` → 解析响应；成功则把 `mermaid` 文本塞进 `#diagram`，调用 `mermaid.run({nodes: [...]})` 重新渲染；失败把 `error` 显示到 `#error`
  - 节点/边增删用纯 DOM 操作，不依赖任何前端框架
- 样式内联 `<style>`，不引入外部 CSS

### 3. cmd/workflow-web/main.go
- 包 `main`
- 启动流程：
  ```go
  addr := ":8080"
  if v := os.Getenv("WORKFLOW_WEB_ADDR"); v != "" { addr = v }
  fmt.Fprintln(os.Stderr, "listening on http://localhost"+addr)
  log.Fatal(web.New().ListenAndServe(addr))
  ```
- 独立入口，与 `cmd/workflow-view` 互不影响

## 不做的事

- 不给 `FileStore` 加 `Save` 方法（用户选择只渲染不保存）
- 不引入任何第三方 Go 依赖（保持 go.mod 零外部 require）
- 不改 benzhi 验收路径相关文件
- 不写 Docker 镜像里启动 server 的逻辑（容器内的 server 需要浏览器访问，超出 benzhi 验收范围；用户本地用 `go run` 启动）

## 验证步骤

1. `go build ./...` — 编译通过，新增 cmd 入口可构建
2. `go test ./...` — 现有 `TestCompileSortsNodes`、`TestMermaidRendersNodesAndEdges` 不受影响
3. `go run ./cmd/workflow-view ./examples/release.json` — 仍输出 `flowchart LR ...`，确认未破坏 CLI
4. `go run ./cmd/workflow-web` 启动 server（后台运行）
5. `curl -s http://localhost:8080/ | head -1` — 返回 `<!doctype html>` 之类
6. 渲染 API：
   ```sh
   curl -s -X POST http://localhost:8080/api/render \
     -H 'Content-Type: application/json' \
     -d '{"Name":"demo","Nodes":[{"ID":"a","Label":"A"},{"ID":"b","Label":"B"}],"Edges":[{"From":"a","To":"b"}]}'
   ```
   期望返回 `{"mermaid":"flowchart LR\n  a[A]\n  b[B]\n  a --> b\n","title":"workflow: demo","nodes":2,"edges":1}`
7. 校验 API：发一个缺 name 的请求，期望 HTTP 400 + `{"error":"workflow name is required"}`
8. 浏览器打开 http://localhost:8080 → 看到「Load example」预填后点 Render → 右栏渲染出 build→deploy 流程图

## 验收口径

go build + go test 全绿、CLI 输出未变、curl + 浏览器可视化生效即可。无新增第三方依赖、无 Save 方法、无 Docker 改动。
