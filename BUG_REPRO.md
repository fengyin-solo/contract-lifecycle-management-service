# BUG_REPRO

## Bug 是什么
空批次 producer 在错误分支直接返回，没有关闭结果 channel，collector 一直等待。

## 如何触发
调用 Sync(nil)。

## 错误信息
等待到超时后返回 waited for close，而不是快速返回 empty batch。
