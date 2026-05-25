# 林业松树病害监控系统

一个用于林业局监控松树病害的完整系统，包含无人机数据接收、后端服务和前端监控界面。

## 系统架构

```
无人机巡检 → forest-drone (Python) → forest-core (Go) → PostgreSQL
                                              ↓
                                        WebSocket推送
                                              ↓
                                        forest-ui (Vue3) → 地图展示
```

## 项目结构

```
z1/
├── forest-drone/          # 无人机数据接收服务 (Python + FastAPI)
├── forest-core/           # 后端服务 (Go + Gin)
├── forest-ui/             # 前端监控界面 (Vue3 + Leaflet)
└── docker-compose.yml     # Docker 编排配置
```

## 快速开始

### 使用 Docker Compose (推荐)

```bash
docker-compose up -d
```

访问地址:
- 前端界面: http://localhost:3000
- 后端API: http://localhost:8080
- 无人机数据接收: http://localhost:8000

### 本地开发

#### 1. 启动数据库

```bash
# 安装 PostgreSQL + PostGIS
# 创建数据库并执行初始化脚本
psql -U postgres -d forest_monitor -f forest-core/migrations/001_init.sql
```

#### 2. 启动后端服务

```bash
cd forest-core
cp .env.example .env
go mod tidy
go run cmd/main.go
```

#### 3. 启动无人机数据接收

```bash
cd forest-drone
pip install -r requirements.txt
uvicorn app.main:app --reload
```

#### 4. 启动前端

```bash
cd forest-ui
npm install
npm run dev
```

## 功能模块

### forest-drone (数据接收)
- 接收无人机上传的病树照片及GPS坐标
- 图片验证与存储
- 数据转发至后端服务
- API: `POST /api/v1/drone/upload`

### forest-core (后端服务)
- 病树记录CRUD接口
- WebSocket实时推送
- 数据统计与分析
- PostgreSQL + PostGIS空间索引
- API文档见 `TechArchitecture.md`

### forest-ui (前端界面)
- 地图实时监控 (Leaflet + OpenStreetMap)
- 红色标记标注病树位置
- 病树数据列表管理
- 数据统计图表 (ECharts)
- 实时告警通知

## API 使用示例

### 无人机数据上传

```bash
curl -X POST http://localhost:8000/api/v1/drone/upload \
  -F "image=@sick_tree.jpg" \
  -F "drone_id=DRONE001" \
  -F "latitude=35.123456" \
  -F "longitude=105.654321" \
  -F "disease_type=pine_wood_nematode" \
  -F "severity=3"
```

### 获取病树列表

```bash
curl http://localhost:8080/api/v1/trees?page=1&page_size=20
```

### WebSocket 连接

```javascript
const ws = new WebSocket('ws://localhost:8080/api/v1/trees/realtime')
ws.onmessage = (event) => {
  const message = JSON.parse(event.data)
  console.log(message.type, message.data)
}
```

## 默认登录

- 用户名: `admin`
- 密码: `admin123`

## 技术栈

| 模块 | 技术 |
|------|------|
| 前端 | Vue 3, Vite, Element Plus, Leaflet, ECharts |
| 后端 | Go, Gin, GORM, Gorilla WebSocket |
| 数据接收 | Python, FastAPI, Pillow |
| 数据库 | PostgreSQL 15, PostGIS |

## 许可证

MIT
