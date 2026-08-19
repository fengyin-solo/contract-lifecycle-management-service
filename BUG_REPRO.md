# BUG_REPRO

## Bug 是什么
合同确认在事务提交前发布成功事件并写审计，提交失败后成功痕迹仍保留。

## 如何触发
用 fail=true 的 Repo 调用 Confirm。

## 错误信息
返回 commit failed，同时 EventCount/AuditCount 大于 0。
