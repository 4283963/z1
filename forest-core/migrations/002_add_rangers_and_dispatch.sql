-- 护林员表
CREATE TABLE IF NOT EXISTS rangers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    area VARCHAR(200),
    area_center_lat DECIMAL(10,8),
    area_center_lng DECIMAL(11,8),
    area_radius DECIMAL(10,2) DEFAULT 5000,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_rangers_status ON rangers(status);
CREATE INDEX IF NOT EXISTS idx_rangers_area ON rangers(area);

-- 派单记录表
CREATE TABLE IF NOT EXISTS dispatch_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tree_id UUID NOT NULL REFERENCES tree_records(id) ON DELETE CASCADE,
    ranger_id UUID NOT NULL REFERENCES rangers(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'dispatched',
    message VARCHAR(500),
    dispatched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dispatch_orders_tree_id ON dispatch_orders(tree_id);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_ranger_id ON dispatch_orders(ranger_id);
CREATE INDEX IF NOT EXISTS idx_dispatch_orders_status ON dispatch_orders(status);

-- 病树记录表添加新字段
ALTER TABLE tree_records ADD COLUMN IF NOT EXISTS ranger_id UUID REFERENCES rangers(id);
ALTER TABLE tree_records ADD COLUMN IF NOT EXISTS dispatched_at TIMESTAMPTZ;

-- 插入示例护林员数据
INSERT INTO rangers (name, phone, area, area_center_lat, area_center_lng, area_radius, status) VALUES
('张护林', '13800138001', '东北林区', 45.8038, 126.5350, 10000, 'active'),
('李森林', '13800138002', '西南林区', 25.0438, 102.7100, 8000, 'active'),
('王林业', '13800138003', '华东林区', 30.2741, 120.1551, 7000, 'active'),
('赵青松', '13800138004', '华北林区', 39.9042, 116.4074, 9000, 'active'),
('刘守林', '13800138005', '华南林区', 23.1291, 113.2644, 6000, 'active')
ON CONFLICT DO NOTHING;
