# forest-core

后端服务，提供REST API和WebSocket实时推送功能。

## 技术栈
- Go 1.21
- Gin (Web框架)
- GORM (ORM)
- Gorilla WebSocket (实时通信)
- PostgreSQL + PostGIS (数据库)

## 快速开始

```bash
go mod tidy
go run cmd/main.go
```

## API

### 病树记录

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/trees | 获取病树列表（分页） |
| GET | /api/v1/trees/all | 获取所有病树记录 |
| GET | /api/v1/trees/:id | 获取单棵病树详情 |
| POST | /api/v1/trees | 创建病树记录 |
| PUT | /api/v1/trees/:id | 更新病树信息 |
| DELETE | /api/v1/trees/:id | 删除病树记录 |

### 实时通信

```
GET /api/v1/trees/realtime
WebSocket连接，接收实时推送消息

消息格式:
{
  "type": "new_tree" | "update_tree" | "delete_tree",
  "data": { ... },
  "timestamp": "2024-01-01T00:00:00Z"
}
```

### 数据接收

```
POST /api/v1/upload
接收forest-drone转发的数据
```

### 统计

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/stats/overview | 数据概览统计 |
| GET | /api/v1/stats/trend?days=30 | 趋势数据 |

## 环境变量

```env
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=forest_monitor
DB_SSLMODE=disable
```
