# BUG_REPRO

## Bug 是什么
导入事务的 defer commit 覆盖了行级错误，错误路径仍提交部分数据。

## 如何触发
导入包含 ok、bad、late 的明细。

## 错误信息
返回 nil 或隐藏 line invalid，事务 committed=true，已导入行数增加。
