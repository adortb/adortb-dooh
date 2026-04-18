# adortb-dooh

> adortb 平台的户外数字广告（DOOH）服务，基于 OpenOOH 协议扩展，管理实体广告屏、投放活动、地理围栏竞拍和受众播放日志。

## 架构定位

```
┌─────────────────────────────────────────────────────────────────┐
│                      adortb 平台整体架构                         │
│                                                                  │
│  数字广告屏设备                                                  │
│       │ 心跳/竞拍请求                                           │
│       ▼                                                         │
│  ★ adortb-dooh (DOOH Service)                                  │
│       │                                                         │
│  ┌────┼────────────────────────────────────┐                    │
│  │    ▼                                    │                    │
│  │  [Screen Registry]  屏幕台账            │                    │
│  │       ↓                                 │                    │
│  │  [GeoSearch]        地理半径搜索         │                    │
│  │       ↓                                 │                    │
│  │  [SlotAuction]      时段竞拍            │                    │
│  │       ↓                                 │                    │
│  │  [Scheduler]        播放日志记录         │                    │
│  └─────────────────────────────────────────┘                    │
│                                                                  │
│       PostgreSQL（屏幕/活动数据）                                │
└─────────────────────────────────────────────────────────────────┘
```

DOOH 服务是平台中**线下户外广告投放链路**，支持地理围栏选屏、受众估算和播出核销。

## 目录结构

```
adortb-dooh/
├── go.mod                          # Go 1.25.3，依赖 lib/pq、prometheus
├── cmd/dooh/
│   └── main.go                     # 主程序：DB 连接、服务组装、优雅关闭（端口 8099）
├── migrations/                     # PostgreSQL 迁移 SQL
└── internal/
    ├── api/
    │   ├── handler.go              # HTTP 路由：screens/campaigns/auction/playout
    │   └── server.go               # HTTP Server 封装
    ├── screen/
    │   ├── registry.go             # 屏幕台账（Screen 模型、Register/Get/FindByCity）
    │   └── playlist.go             # 屏幕播放列表管理
    ├── campaign/
    │   └── dooh_campaign.go        # DOOH 活动模型（BidCPM/GeoTargeting/Performance）
    ├── auction/
    │   └── slot_auction.go         # 时段竞拍：活跃活动 × 屏幕营业时间 → 竞价胜出
    ├── geo/
    │   ├── radius.go               # 地理半径搜索（Haversine 公式）
    │   └── audience_data.go        # 受众数据（每小时人流量估算）
    ├── openooh/
    │   ├── request.go              # OpenOOH BidRequest/BidResponse（OpenRTB 扩展）
    │   └── impression_multiplier.go # 展示数倍增器（屏幕数 × 受众数）
    ├── playout/
    │   └── scheduler.go            # 播放日志记录与查询
    └── store/
        └── db.go                   # PostgreSQL 连接
```

## 快速开始

### 环境要求

- Go 1.25.3
- PostgreSQL

```bash
export PATH="$HOME/.goenv/versions/1.25.3/bin:$PATH"
```

### 运行服务

```bash
cd adortb-dooh

export DATABASE_URL="postgres://postgres:postgres@localhost:5432/adortb_dooh?sslmode=disable"
export DOOH_PORT=8099

go run cmd/dooh/main.go
```

### 运行测试

```bash
go test ./... -cover -race
```

## HTTP API

### 屏幕管理

#### POST /v1/screens — 注册广告屏

```json
{
  "id": "screen-001",
  "name": "上海南京路 A 屏",
  "venue_type": "retail",
  "latitude": 31.2304,
  "longitude": 121.4737,
  "country": "CN",
  "city": "Shanghai",
  "resolution": "1920x1080",
  "orientation": "landscape",
  "loop_duration_seconds": 60,
  "operating_hours": {
    "mon": {"start": "08:00", "end": "22:00"},
    "sat": {"start": "09:00", "end": "23:00"}
  },
  "audience_estimate_hourly": {"10": 500, "14": 1200}
}
```

#### GET /v1/screens/search?lat=31.23&lon=121.47&radius_km=2&city=Shanghai

返回指定地理范围内的活跃屏幕列表。

### 活动管理

#### POST /v1/campaigns/dooh — 创建 DOOH 活动

```json
{
  "advertiser_id": 1001,
  "name": "Q2 品牌推广",
  "bid_cpm": 15.0,
  "creative_url": "https://cdn.example.com/creative.mp4",
  "geo_targeting": ["Shanghai", "Beijing"]
}
```

#### GET /v1/campaigns/{id}/performance — 查询活动效果

### 竞拍与播出

#### POST /v1/auction — 时段竞拍

```json
{
  "screen_id": "screen-001",
  "time_slot": "2024-06-15T14:00:00Z",
  "loop_position": 2
}
```

#### POST /v1/playout/log — 记录播出

```json
{
  "screen_id": "screen-001",
  "campaign_id": 42,
  "played_at": "2024-06-15T14:05:00Z"
}
```

## 配置说明

| 环境变量 | 默认值 | 说明 |
|---------|--------|------|
| `DATABASE_URL` | — | PostgreSQL 连接串 |
| `DOOH_PORT` | `8099` | 监听端口 |

## 核心概念

### OpenOOH 协议

`internal/openooh/request.go` 定义基于 OpenRTB 2.5 扩展的 BidRequest，含：
- `venue_type`：场所类型（retail/transit/outdoor/office...）
- `audience_count`：受众人数估算
- `dpid`：DOOH Place ID

### 屏幕营业时间

`Screen.OperatingHours.IsOpen(t)` 判断某 UTC 时刻是否在营业时段内，支持按星期几设置。

### 印象数倍增

DOOH 广告投放一次展示给多人，`ImpressionMultiplier` 根据屏幕数和受众估算计算真实展示量。

## 相关项目

| 项目 | 说明 |
|------|------|
| [adortb-adx](https://github.com/adortb/adortb-adx) | 核心竞价引擎 |
| [adortb-common](https://github.com/adortb/adortb-common) | 公共工具库 |
| [adortb-infra](https://github.com/adortb/adortb-infra) | 基础设施 |
