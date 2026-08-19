# BUG_REPRO

## Bug 是什么
重试成功后的合同任务没有用版本保护终态，首轮延迟回调能覆盖成功状态，副作用也重复执行。

## 如何触发
Start 后调用 RetrySuccess，再触发 FireStale，查看详情、列表和通知次数。

## 错误信息
详情/列表退回 running，通知次数为 2。
