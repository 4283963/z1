from pydantic import BaseModel, Field
from typing import Optional


class DroneUploadRequest(BaseModel):
    drone_id: str = Field(..., description="无人机编号")
    latitude: float = Field(..., ge=-90, le=90, description="纬度坐标")
    longitude: float = Field(..., ge=-180, le=180, description="经度坐标")
    disease_type: Optional[str] = Field("other", description="病害类型")
    severity: Optional[int] = Field(1, ge=1, le=5, description="严重程度")
    mission_id: Optional[str] = Field(None, description="任务编号")


class ForwardResponse(BaseModel):
    success: bool
    message: str
    tree_id: Optional[str] = None
