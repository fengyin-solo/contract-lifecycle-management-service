# BUG_REPRO

## Bug 是什么
首个请求的 context 被存进结构体并复用，取消状态污染后续正常合同校验。

## 如何触发
先用已取消 context 调用 Process，再用 context.Background 发起第二次 Process。

## 错误信息
第二次返回 context canceled，下游调用数没有增加。
