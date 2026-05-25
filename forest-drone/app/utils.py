import os
import uuid
from datetime import datetime
from typing import Optional

from PIL import Image


def save_upload_file(file, upload_dir: str, drone_id: str) -> tuple[str, str]:
    date_str = datetime.now().strftime("%Y%m%d")
    file_dir = os.path.join(upload_dir, date_str)
    os.makedirs(file_dir, exist_ok=True)
    
    file_ext = os.path.splitext(file.filename)[1] or ".jpg"
    unique_id = str(uuid.uuid4())[:8]
    filename = f"{drone_id}_{unique_id}_{datetime.now().strftime('%H%M%S')}{file_ext}"
    filepath = os.path.join(file_dir, filename)
    
    with open(filepath, "wb") as buffer:
        buffer.write(file.file.read())
    
    return filepath, filename


def validate_image(filepath: str) -> bool:
    try:
        with Image.open(filepath) as img:
            img.verify()
        return True
    except Exception:
        return False


def get_image_info(filepath: str) -> Optional[dict]:
    try:
        with Image.open(filepath) as img:
            return {
                "width": img.width,
                "height": img.height,
                "format": img.format,
                "mode": img.mode
            }
    except Exception:
        return None
