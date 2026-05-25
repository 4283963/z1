-- 启用PostGIS扩展
CREATE EXTENSION IF NOT EXISTS postgis;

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
CREATE INDEX IF NOT EXISTS idx_tree_records_location 
ON tree_records USING GIST(location);

-- 创建普通索引
CREATE INDEX IF NOT EXISTS idx_tree_records_created_at 
ON tree_records(created_at DESC);

CREATE INDEX IF NOT EXISTS idx_tree_records_status 
ON tree_records(status);

CREATE INDEX IF NOT EXISTS idx_tree_records_disease_type 
ON tree_records(disease_type);

-- 自动更新location字段
CREATE OR REPLACE FUNCTION update_tree_location() 
RETURNS TRIGGER AS $$
BEGIN
    NEW.location = ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_update_tree_location ON tree_records;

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

CREATE INDEX IF NOT EXISTS idx_drone_logs_created_at 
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
