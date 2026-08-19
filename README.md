# 合同管理（contracts）

企业合同全生命周期管理：签约方、合同、附件、审批与履约节点；合同经提交-审批-履行状态机流转，支持履约进度统计。

纯 Go 标准库实现（`net/http` + 标准库），零第三方依赖，内存存储。

## 运行

```bash
go run ./cmd/server
# 或
go build -o server ./cmd/server && ./server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `PORT` | `8080` | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（覆盖 PORT） |
| `MAX_PAGE_SIZE` | `100` | 分页最大条数 |
| `LOG_LEVEL` | `info` | 日志级别（debug/info/warn/error） |


## API 一览

| 方法 路径 | 说明 |
|-----------|------|
| `POST /api/parties` | 创建签约方 |
| `GET /api/parties` | 分页查询签约方列表 |
| `GET /api/parties/{id}` | 查询单个签约方 |
| `PUT /api/parties/{id}` | 更新签约方 |
| `DELETE /api/parties/{id}` | 删除签约方 |
| `POST /api/contracts` | 创建合同 |
| `GET /api/contracts` | 分页查询合同列表 |
| `GET /api/contracts/{id}` | 查询单个合同 |
| `PUT /api/contracts/{id}` | 更新合同 |
| `DELETE /api/contracts/{id}` | 删除合同 |
| `POST /api/contracts/{id}/transition` | 合同状态流转 |
| `POST /api/attachments` | 创建附件 |
| `GET /api/attachments` | 分页查询附件列表 |
| `GET /api/attachments/{id}` | 查询单个附件 |
| `PUT /api/attachments/{id}` | 更新附件 |
| `DELETE /api/attachments/{id}` | 删除附件 |
| `POST /api/approvals` | 创建审批 |
| `GET /api/approvals` | 分页查询审批列表 |
| `GET /api/approvals/{id}` | 查询单个审批 |
| `PUT /api/approvals/{id}` | 更新审批 |
| `DELETE /api/approvals/{id}` | 删除审批 |
| `POST /api/milestones` | 创建履约节点 |
| `GET /api/milestones` | 分页查询履约节点列表 |
| `GET /api/milestones/{id}` | 查询单个履约节点 |
| `PUT /api/milestones/{id}` | 更新履约节点 |
| `DELETE /api/milestones/{id}` | 删除履约节点 |
| `POST /api/contracts/{id}/submit` | 提交审批（draft→pending） |
| `POST /api/contracts/{id}/review` | 审批（pending→active/draft） |
| `POST /api/contracts/{id}/terminate` | 终止合同 |
| `GET /api/contracts/{id}/progress` | 履约进度统计 |

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误时 `code` 非 0 且 `message` 说明原因。

## 目录结构

```
origin/
├── cmd/server/        # 入口
├── internal/
│   ├── app/           # 依赖装配
│   ├── config/        # 环境变量配置
│   ├── model/         # 领域模型
│   ├── store/         # 数据访问（内存实现）
│   ├── service/       # 业务逻辑
│   └── handler/       # HTTP 处理器
└── pkg/
    ├── httpx/         # 统一响应与分页
    ├── idgen/         # ID 生成
    └── logger/        # 分级日志
```
