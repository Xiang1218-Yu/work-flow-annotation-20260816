# Bug reproduction

## What is wrong
1、文件与位置：internal/render/mermaid.go 的 Mermaid 函数，节点循环之后的边循环被省略。
2、符号或调用链：service.Compile 将工作流边复制到 Diagram.Edges，CLI 和 HTTP handler 均调用 render.Mermaid 生成最终文本。
3、失效机制：渲染器只写入 flowchart 头和节点行，没有把 Diagram.Edges 转成 from --> to 行，所以合法工作流的拓扑关系在公开输出中消失。

## How to trigger
Run the task-specific public test from the task prompt in the initial bug environment.

## Observed failure
The public behavior described in the prompt is incorrect or the diagnosis target is silently accepted.
