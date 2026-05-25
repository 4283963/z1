import os
from pydantic import BaseModel
from dotenv import load_dotenv

load_dotenv()


class Settings:
    APP_NAME: str = "forest-drone"
    HOST: str = os.getenv("HOST", "0.0.0.0")
    PORT: int = int(os.getenv("PORT", 8000))
    
    UPLOAD_DIR: str = os.getenv("UPLOAD_DIR", "uploads")
    MAX_UPLOAD_SIZE: int = int(os.getenv("MAX_UPLOAD_SIZE", 50 * 1024 * 1024))
    
    FOREST_CORE_URL: str = os.getenv("FOREST_CORE_URL", "http://localhost:8080")
    FOREST_CORE_UPLOAD_ENDPOINT: str = "/api/v1/upload"
    
    @property
    def full_upload_url(self) -> str:
        return f"{self.FOREST_CORE_URL}{self.FOREST_CORE_UPLOAD_ENDPOINT}"


settings = Settings()
