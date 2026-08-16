# Bug reproduction

## What is wrong
1、文件与位置：internal/service/compile.go 的 Compile 函数，nodes 副本排序的 sort.Slice 比较器使用了反向 ID 比较。
2、符号或调用链：workflow-view 和 web.handleRender 都调用 service.Compile，Compile 决定 Diagram.Nodes 的顺序，随后 render.Mermaid 按该顺序输出节点。
3、失效机制：比较器把较大的 ID 放在前面，故输入 b、a 会得到 b、a；公开排序测试要求稳定的字典序 a、b。

## How to trigger
Run the task-specific public test from the task prompt in the initial bug environment.

## Observed failure
The public behavior described in the prompt is incorrect or the diagnosis target is silently accepted.
