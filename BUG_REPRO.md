# Bug reproduction

## What is wrong
1、文件与位置：internal/domain/validate.go 的 Workflow.Validate，边校验条件把两个端点的未知判断用 && 连接。
2、符号或调用链：service.Compile 先调用 Workflow.Validate；Validate 通过后 Diagram 和 render.Mermaid 才会接收这条边。
3、失效机制：当 From 存在而 To 不存在时，!ids[e.From] 为 false、!ids[e.To] 为 true，&& 整体为 false，函数错误地返回 nil；这里应当任一端未知就报错。

## How to trigger
Run the task-specific public test from the task prompt in the initial bug environment.

## Observed failure
The public behavior described in the prompt is incorrect or the diagnosis target is silently accepted.
