# 消息队列（mq）

轻量消息队列服务：主题、消息、订阅者与消费组管理，支持生产-投递-确认、失败重试与死信队列，并提供主题消息统计。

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
| `POST /api/topics` | 创建主题 |
| `GET /api/topics` | 分页查询主题列表 |
| `GET /api/topics/{id}` | 查询单个主题 |
| `PUT /api/topics/{id}` | 更新主题 |
| `DELETE /api/topics/{id}` | 删除主题 |
| `POST /api/messages` | 创建消息 |
| `GET /api/messages` | 分页查询消息列表 |
| `GET /api/messages/{id}` | 查询单个消息 |
| `PUT /api/messages/{id}` | 更新消息 |
| `DELETE /api/messages/{id}` | 删除消息 |
| `POST /api/subscribers` | 创建订阅者 |
| `GET /api/subscribers` | 分页查询订阅者列表 |
| `GET /api/subscribers/{id}` | 查询单个订阅者 |
| `PUT /api/subscribers/{id}` | 更新订阅者 |
| `DELETE /api/subscribers/{id}` | 删除订阅者 |
| `POST /api/groups` | 创建消费组 |
| `GET /api/groups` | 分页查询消费组列表 |
| `GET /api/groups/{id}` | 查询单个消费组 |
| `PUT /api/groups/{id}` | 更新消费组 |
| `DELETE /api/groups/{id}` | 删除消费组 |
| `POST /api/deliveries` | 创建投递记录 |
| `GET /api/deliveries` | 分页查询投递记录列表 |
| `GET /api/deliveries/{id}` | 查询单个投递记录 |
| `PUT /api/deliveries/{id}` | 更新投递记录 |
| `DELETE /api/deliveries/{id}` | 删除投递记录 |
| `POST /api/dead-letters` | 创建死信 |
| `GET /api/dead-letters` | 分页查询死信列表 |
| `GET /api/dead-letters/{id}` | 查询单个死信 |
| `PUT /api/dead-letters/{id}` | 更新死信 |
| `DELETE /api/dead-letters/{id}` | 删除死信 |
| `POST /api/topics/{id}/messages` | 生产消息 |
| `POST /api/messages/{id}/deliver` | 投递消息 |
| `POST /api/messages/{id}/ack` | 确认消费 |
| `POST /api/deliveries/{id}/retry` | 投递重试（超限入死信） |
| `GET /api/topics/{id}/stats` | 主题消息统计 |
| `POST /api/groups/{id}/offset` | 推进消费位点 |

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
