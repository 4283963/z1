from fastapi import APIRouter, UploadFile, File, Form, HTTPException
from typing import Optional

from .schemas import DroneUploadRequest, ForwardResponse
from .utils import save_upload_file, validate_image
from .services import forward_service
from .config import settings

router = APIRouter(prefix="/api/v1/drone", tags=["drone"])


@router.post("/upload", response_model=ForwardResponse)
async def upload_drone_data(
    image: UploadFile = File(...),
    drone_id: str = Form(...),
    latitude: float = Form(...),
    longitude: float = Form(...),
    disease_type: Optional[str] = Form("other"),
    severity: Optional[int] = Form(1),
    mission_id: Optional[str] = Form(None)
):
    if not image.filename:
        raise HTTPException(status_code=400, detail="未上传图片文件")
    
    allowed_types = ["image/jpeg", "image/png", "image/jpg"]
    if image.content_type not in allowed_types:
        raise HTTPException(status_code=400, detail=f"不支持的图片类型: {image.content_type}")
    
    filepath, filename = save_upload_file(image, settings.UPLOAD_DIR, drone_id)
    
    if not validate_image(filepath):
        import os
        os.remove(filepath)
        raise HTTPException(status_code=400, detail="图片文件无效或损坏")
    
    result = await forward_service.forward_to_core(
        image_path=filepath,
        drone_id=drone_id,
        latitude=latitude,
        longitude=longitude,
        disease_type=disease_type,
        severity=severity,
        mission_id=mission_id
    )
    
    return ForwardResponse(**result)


@router.get("/health")
async def health_check():
    return {"status": "healthy", "service": "forest-drone"}
