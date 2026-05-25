# forest-drone

无人机数据接收服务，用于接收无人机巡检发回的带有GPS坐标的病树照片。

## 技术栈
- Python 3.10
- FastAPI
- Pillow (图片处理)
- httpx (HTTP客户端)

## 快速开始

```bash
pip install -r requirements.txt
uvicorn app.main:app --reload --host 0.0.0.0 --port 8000
```

## API

### 上传数据
```
POST /api/v1/drone/upload
Content-Type: multipart/form-data

参数:
- image: 图片文件 (必填)
- drone_id: 无人机编号 (必填)
- latitude: 纬度坐标 (必填)
- longitude: 经度坐标 (必填)
- disease_type: 病害类型 (可选，默认other)
- severity: 严重程度 1-5 (可选，默认1)
- mission_id: 任务编号 (可选)
```

### 健康检查
```
GET /health
```

## 环境变量

```env
HOST=0.0.0.0
PORT=8000
UPLOAD_DIR=uploads
FOREST_CORE_URL=http://localhost:8080
```
