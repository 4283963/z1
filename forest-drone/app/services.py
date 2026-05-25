import os
import httpx
from typing import Optional

from .config import settings


class ForwardService:
    def __init__(self):
        self.forward_url = settings.full_upload_url

    async def forward_to_core(
        self,
        image_path: str,
        drone_id: str,
        latitude: float,
        longitude: float,
        disease_type: str,
        severity: int,
        mission_id: Optional[str] = None
    ) -> dict:
        try:
            async with httpx.AsyncClient(timeout=30.0) as client:
                with open(image_path, "rb") as f:
                    files = {"image": (os.path.basename(image_path), f, "image/jpeg")}
                    data = {
                        "drone_id": drone_id,
                        "latitude": str(latitude),
                        "longitude": str(longitude),
                        "disease_type": disease_type,
                        "severity": str(severity),
                    }
                    if mission_id:
                        data["mission_id"] = mission_id
                    
                    response = await client.post(
                        self.forward_url,
                        files=files,
                        data=data
                    )
                    response.raise_for_status()
                    return response.json()
        except httpx.HTTPError as e:
            return {
                "success": False,
                "message": f"转发失败: {str(e)}",
                "tree_id": None
            }


forward_service = ForwardService()
