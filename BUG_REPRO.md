# Bug reproduction

## What is wrong
1、文件与位置：internal/store/json_file.go 的 FileStore.Load，json.Unmarshal 出错后被转换成 return domain.Workflow{}, nil。
2、符号或调用链：workflow-view 先调用 FileStore.Load，再把无错误返回的空 Workflow 交给 service.Compile；web 侧若复用该存储层也会得到同样语义。
3、失效机制：解析错误没有原样返回，调用方无法区分“文件读不到”“JSON 损坏”和“合法但业务校验失败”，于是错误在后续 Validate 才以缺少工作流名称的形式出现。

## How to trigger
Run the task-specific public test from the task prompt in the initial bug environment.

## Observed failure
The public behavior described in the prompt is incorrect or the diagnosis target is silently accepted.
