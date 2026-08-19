# BUG_REPRO

## Bug 是什么
提交后的合同草稿快照继续持有调用方传入的指针，后续修改会污染详情、导出和审批统计。

## 如何触发
提交一批 approved 草稿后，修改原始 Draft 的 Party 和 Status，再读取 Result。

## 错误信息
详情显示 Beta/draft，导出混入 Beta，Approved 从 1 变成 0。
