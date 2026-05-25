# forest-ui

林业松树病害监控系统前端界面。

## 技术栈
- Vue 3
- Vite
- Element Plus
- Leaflet (地图)
- ECharts (图表)
- Pinia (状态管理)

## 快速开始

```bash
npm install
npm run dev
```

## 页面

| 路由 | 说明 |
|------|------|
| / | 地图监控页面，实时显示病树位置 |
| /trees | 病树数据列表，支持筛选和搜索 |
| /trees/:id | 病树详情，显示照片、坐标和病害信息 |
| /stats | 数据统计，包含概览卡片和图表 |

## 功能特性

- 全屏暗色地图，红色标记标注病树位置
- WebSocket实时数据推送
- 数据筛选和搜索
- 统计图表展示
- 响应式设计

## 构建

```bash
npm run build
```

## Docker

```bash
docker build -t forest-ui .
docker run -p 3000:80 forest-ui
```
