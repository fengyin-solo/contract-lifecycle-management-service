# BUG_REPRO

## Bug 是什么
业务拒绝错误被归一化成普通错误后被当成临时错误重试，拒绝路径还留下提交记录。

## 如何触发
让 Adapter 返回 RejectError，调用 Submit 并读取调用次数、提交行数和公开状态。

## 错误信息
调用次数为 2，Rows 大于 0，PublicStatus 显示 retrying。
