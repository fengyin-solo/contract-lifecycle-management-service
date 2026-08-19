# BUG_REPRO

## Bug 是什么
摘要构建 panic 被恢复成错误，但半初始化 Summary 仍写入缓存。

## 如何触发
调用 Generate 后再从缓存读取同一合同编号。

## 错误信息
缓存中存在 Title=half 的半成品。
