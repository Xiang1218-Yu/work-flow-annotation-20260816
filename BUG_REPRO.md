# Bug reproduction

## What is wrong
1、文件与位置：internal/web/server.go 的 handleRender，构造 renderResponse 时 Edges 字段错误地取了 len(diagram.Nodes)。
2、符号或调用链：POST /api/render 解码请求后调用 service.Compile，随后 handleRender 将 Diagram.Nodes 和 Diagram.Edges 映射为 JSON 统计字段。
3、失效机制：节点数和边数是两个独立集合，但响应把节点切片长度重复写入 edges，因此 2 节点 1 边的请求被报告为 edges=2。

## How to trigger
Run the task-specific public test from the task prompt in the initial bug environment.

## Observed failure
The public behavior described in the prompt is incorrect or the diagnosis target is silently accepted.
