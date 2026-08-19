# BUG_REPRO

## Bug 是什么
默认审批配置返回 typed-nil 校验器，调用方以为校验器存在，随后向 nil map 写规则。

## 如何触发
NewService(nil) 后调用 Apply。

## 错误信息
出现 assignment to entry in nil map panic，未返回缺配置错误。
