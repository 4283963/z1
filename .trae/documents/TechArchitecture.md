# 林业松树病害监控系统 - 技术架构文档

## 1. 架构设计

```mermaid
flowchart TB
    subgraph Frontend["forest-ui 前端"]
        A["Vue3 + Vite"]
        B["Leaflet 地图"]
        C["ECharts 图表"]
        D["WebSocket客户端"]
    end

    subgraph Backend["forest-core 后端"]
        E["Go (Gin框架)"]
        F["REST API"]
        G["WebSocket服务"]
        H["数据验证层"]
    end

    subgraph DataService["forest-drone 数据接收"]
        I["Python (FastAPI)"]
        J["照片存储"]
        K["数据转发"]
    end

    subgraph Database["数据库"]
        L["PostgreSQL 15"]
        M["PostGIS空间索引"]
    end

    subgraph Storage["文件存储"]
        N["本地文件系统"]
        O["照片原始文件"]
    end

    A --> B
    A --> C
    A --> D
    D --> G
    B --> F
    F --> H
    H --> L
    I --> J
    J --> O
    I --> K
    K --> F
    G --> L
```

## 2. 技术说明

### 2.1 前端技术栈 (forest-ui)
- **框架**: Vue 3 + Vite 5
- **UI组件库**: Element Plus
- **地图**: Leaflet + OpenStreetMap
- **图表**: ECharts 5
- **状态管理**: Pinia
- **HTTP客户端**: Axios
- **WebSocket**: 原生WebSocket API
- **样式**: SCSS + CSS变量

### 2.2 后端技术栈 (forest-core)
- **语言**: Go 1.21
- **Web框架**: Gin
- **ORM**: GORM
- **数据库**: PostgreSQL 15 + PostGIS
- **实时通信**: Gorilla WebSocket
- **配置**: Viper
- **日志**: Zap

### 2.3 数据接收服务 (forest-drone)
- **语言**: Python 3.10
- **框架**: FastAPI
- **文件处理**: Pillow
- **HTTP客户端**: httpx

## 3. 路由定义

### 3.1 forest-core API路由
| 路由 | 方法 | 用途 |
|------|------|------|
| /api/v1/trees | GET | 获取病树列表（分页、筛选） |
| /api/v1/trees/:id | GET | 获取单棵病树详情 |
| /api/v1/trees | POST | 创建病树记录 |
| /api/v1/trees/:id | PUT | 更新病树信息 |
| /api/v1/trees/:id | DELETE | 删除病树记录 |
| /api/v1/trees/realtime | GET | WebSocket实时推送 |
| /api/v1/stats/overview | GET | 数据概览统计 |
| /api/v1/stats/trend | GET | 趋势数据 |
| /api/v1/upload | POST | 接收forest-drone转发的数据 |

### 3.2 forest-drone路由
| 路由 | 方法 | 用途 |
|------|------|------|
| /api/v1/drone/upload | POST | 无人机数据上传入口 |
| /health | GET | 健康检查 |

### 3.3 forest-ui 前端路由
| 路由 | 用途 |
|------|------|
| / | 地图监控主页 |
| /trees | 病树数据列表 |
| /trees/:id | 病树详情 |
| /stats | 数据统计 |

## 4. API定义

### 4.1 病树记录数据结构
```typescript
interface TreeRecord {
  id: string;
  image_url: string;
  latitude: number;
  longitude: number;
  disease_type: DiseaseType;
  severity: number;
  status: TreeStatus;
  drone_id: string;
  created_at: string;
}

enum DiseaseType {
  PINE_WOOD_NEMATODE = 'pine_wood_nematode',
  PINE_BARK_BEETLE = 'pine_bark_beetle',
  PINE_WILT = 'pine_wilt',
  OTHER = 'other'
}

enum TreeStatus {
  PENDING = 'pending',
  PROCESSING = 'processing',
  TREATED = 'treated',
  REMOVED = 'removed'
}

interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
}
```

### 4.2 WebSocket消息格式
```typescript
interface WebSocketMessage {
  type: 'new_tree' | 'update_tree' | 'delete_tree';
  data: TreeRecord;
  timestamp: string;
}
```

### 4.3 统计数据结构
```typescript
interface StatsOverview {
  total_trees: number;
  today_new: number;
  by_severity: Record<number, number>;
  by_disease: Record<DiseaseType, number>;
}

interface TrendPoint {
  date: string;
  count: number;
}
```

## 5. 服务端架构图

```mermaid
flowchart TD
    A["Gin Router"] --> B["Handler层"]
    B --> C["Service层"]
    C --> D["Repository层"]
    D --> E["PostgreSQL"]
    C --> F["WebSocket Hub"]
    F --> G["前端客户端"]
    H["forest-drone"] --> A
```

## 6. 数据模型

### 6.1 数据模型定义

```mermaid
erDiagram
    TREE_RECORDS {
        uuid id PK
        varchar image_url
        decimal latitude
        decimal longitude
        varchar disease_type
        int severity
        varchar status
        varchar drone_id
        timestampt created_at
        timestampt updated_at
    }

    DRONE_LOGS {
        uuid id PK
        varchar drone_id
        varchar mission_id
        decimal latitude
        decimal longitude
        timestampt created_at
    }

    USERS {
        uuid id PK
        varchar username
        varchar password_hash
        varchar role
        timestampt created_at
    }
```

### 6.2 数据定义语言

```sql
-- 启用PostGIS扩展
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS postgis_topology;

-- 病树记录表
CREATE TABLE IF NOT EXISTS tree_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    image_url VARCHAR(500) NOT NULL,
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    location GEOGRAPHY(POINT, 4326),
    disease_type VARCHAR(50) NOT NULL DEFAULT 'other',
    severity INT NOT NULL DEFAULT 1 CHECK (severity BETWEEN 1 AND 5),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    drone_id VARCHAR(50),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 创建空间索引
CREATE INDEX idx_tree_records_location 
ON tree_records USING GIST(location);

-- 创建普通索引
CREATE INDEX idx_tree_records_created_at 
ON tree_records(created_at DESC);

CREATE INDEX idx_tree_records_status 
ON tree_records(status);

CREATE INDEX idx_tree_records_disease_type 
ON tree_records(disease_type);

-- 自动更新location字段
CREATE OR REPLACE FUNCTION update_tree_location() 
RETURNS TRIGGER AS $$
BEGIN
    NEW.location = ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_tree_location
    BEFORE INSERT OR UPDATE OF latitude, longitude
    ON tree_records
    FOR EACH ROW
    EXECUTE FUNCTION update_tree_location();

-- 无人机日志表
CREATE TABLE IF NOT EXISTS drone_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    drone_id VARCHAR(50) NOT NULL,
    mission_id VARCHAR(50),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    location GEOGRAPHY(POINT, 4326),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_drone_logs_created_at 
ON drone_logs(created_at DESC);

-- 用户表
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 插入初始管理员用户 (密码: admin123)
INSERT INTO users (username, password_hash, role) 
VALUES ('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', 'admin')
ON CONFLICT (username) DO NOTHING;
```
