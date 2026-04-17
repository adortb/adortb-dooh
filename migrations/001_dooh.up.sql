-- DOOH 屏幕台账
CREATE TABLE IF NOT EXISTS screens (
    id VARCHAR(64) PRIMARY KEY,
    network_id VARCHAR(64),
    name VARCHAR(255) NOT NULL,
    venue_type VARCHAR(50),
    latitude DECIMAL(10,7) NOT NULL,
    longitude DECIMAL(10,7) NOT NULL,
    country VARCHAR(2),
    city VARCHAR(100),
    resolution VARCHAR(30),
    orientation VARCHAR(20),
    loop_duration_seconds INT DEFAULT 60,
    operating_hours JSONB,
    audience_estimate_hourly JSONB,
    operator VARCHAR(255),
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_screens_geo ON screens(latitude, longitude);
CREATE INDEX IF NOT EXISTS idx_screens_venue ON screens(venue_type, status);
CREATE INDEX IF NOT EXISTS idx_screens_city ON screens(city, status);

-- DOOH 广告活动
CREATE TABLE IF NOT EXISTS dooh_campaigns (
    id BIGSERIAL PRIMARY KEY,
    advertiser_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    creative_id BIGINT,
    day_parting JSONB,
    geo_targeting JSONB,
    venue_types TEXT[],
    total_budget DECIMAL(15,2),
    daily_budget DECIMAL(15,2),
    bid_cpm DECIMAL(10,4),
    start_date DATE,
    end_date DATE,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_campaigns_status ON dooh_campaigns(status, start_date, end_date);
CREATE INDEX IF NOT EXISTS idx_campaigns_advertiser ON dooh_campaigns(advertiser_id);

-- DOOH 播放日志
CREATE TABLE IF NOT EXISTS dooh_play_logs (
    id BIGSERIAL PRIMARY KEY,
    screen_id VARCHAR(64) NOT NULL,
    campaign_id BIGINT NOT NULL,
    played_at TIMESTAMPTZ NOT NULL,
    duration_sec INT,
    impression_count INT,
    cost DECIMAL(10,4)
);

CREATE INDEX IF NOT EXISTS idx_playlog_time ON dooh_play_logs(played_at, screen_id);
CREATE INDEX IF NOT EXISTS idx_playlog_campaign ON dooh_play_logs(campaign_id, played_at);
