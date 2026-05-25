from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from .routes import router as drone_router
from .config import settings

app = FastAPI(
    title=settings.APP_NAME,
    description="林业无人机数据接收服务",
    version="1.0.0"
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(drone_router)


@app.get("/")
async def root():
    return {
        "service": settings.APP_NAME,
        "version": "1.0.0",
        "status": "running"
    }


@app.get("/health")
async def health():
    return {"status": "healthy"}
