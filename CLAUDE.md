# adortb-dooh

> adortb 平台户外数字广告（DOOH）服务，管理实体广告屏台账、地理围栏选屏、OpenOOH 协议竞拍和播出核销。

## 快速理解

- **本项目做什么**：提供 DOOH 广告屏注册、地理半径搜索、活动管理、时段竞拍和播出日志的完整后台服务
- **架构位置**：DOOH 广告屏心跳/竞拍请求的直接处理方，独立于 adortb-adx 的线下广告链路
- **核心入口**：
  - 服务启动：`cmd/dooh/main.go`（端口 8099）
  - HTTP 路由：`internal/api/handler.go:Handler.RegisterRoutes`
  - 时段竞拍：`internal/auction/slot_auction.go:SlotAuction.Run`

## 目录结构

```
adortb-dooh/
├── cmd/dooh/main.go            # 主程序：DB 连接，组件组装，优雅关闭
└── internal/
    ├── api/
    │   ├── handler.go          # HTTP 路由（screens/campaigns/auction/playout/performance）
    │   └── server.go           # HTTP Server 封装
    ├── screen/
    │   ├── registry.go         # Screen 台账（CRUD + FindByCity，OperatingHours.IsOpen）
    │   └── playlist.go         # 屏幕播放列表管理
    ├── campaign/
    │   └── dooh_campaign.go    # DOOH 活动（BidCPM/GeoTargeting/Performance）
    ├── auction/
    │   └── slot_auction.go     # 时段竞拍（SlotAuction.Run：屏幕营业时间 × 活跃活动）
    ├── geo/
    │   ├── radius.go           # Haversine 地理半径搜索（RadiusSearcher）
    │   └── audience_data.go    # 每小时受众流量估算
    ├── openooh/
    │   ├── request.go          # OpenOOH BidRequest/BidResponse（OpenRTB 2.5 + DOOH ext）
    │   └── impression_multiplier.go # 展示数倍增（屏幕数 × 受众估算）
    ├── playout/
    │   └── scheduler.go        # 播出日志记录（PlayLog/RecordPlayLog）
    └── store/db.go             # PostgreSQL 连接
```

## 核心概念

### Screen（屏幕台账）

`internal/screen/registry.go:Screen` 是核心模型：
- `OperatingHours`：按星期存储营业时段（key: mon/tue/...），`IsOpen(t)` 判断是否营业
- `AudienceEstimateHourly`：每小时受众估算（map[hour]count，用于 CPM 计算）
- `VenueType`：场所类型（retail/transit/outdoor/office/billboard/...）

### OpenOOH 协议扩展

`internal/openooh/request.go:DOOHExt` 扩展了 OpenRTB 2.5：
- `dpid`：DOOH Place ID（全球统一屏幕标识）
- `audience_count`：实时受众数，影响 CPM 报价
- `screen_count`：屏幕数量（同一网络可多屏同时展示）

### 时段竞拍流程

```
SlotAuction.Run(ctx, AuctionRequest{ScreenID, TimeSlot, LoopPosition})
    → 查询屏幕信息，检查营业时间 IsOpen(TimeSlot)
    → 查询所有活跃活动（FindActive）
    → 过滤地理区域匹配的活动
    → 按 BidCPM 排序取最高出价
    → 返回胜出广告（creative_url/campaign_id/bid_cpm）
```

### 印象数倍增

一次 DOOH 展示可能覆盖多人，`ImpressionMultiplier` 根据 screen_count 和 audience_estimate 计算实际展示量（用于计费和报告）。

## 开发指南

### Go 版本

```bash
export PATH="$HOME/.goenv/versions/1.25.3/bin:$PATH"
```

### 本地运行

```bash
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/adortb_dooh?sslmode=disable"
export DOOH_PORT=8099
go run cmd/dooh/main.go

# 注册屏幕
curl -X POST http://localhost:8099/v1/screens \
  -H "Content-Type: application/json" \
  -d '{"id":"s-001","name":"Test Screen","venue_type":"retail","latitude":31.23,"longitude":121.47,"city":"Shanghai","loop_duration_seconds":60}'

# 地理搜索
curl "http://localhost:8099/v1/screens/search?lat=31.23&lon=121.47&radius_km=2"
```

### 测试

```bash
go test ./... -cover -race
go test ./internal/auction/... -v    # 竞拍单元测试
go test ./internal/geo/... -v        # 地理搜索测试
```

## 依赖关系

- **上游**：DOOH 广告屏设备（HTTP 请求），广告主管理后台
- **下游**：PostgreSQL（屏幕/活动/播出数据）
- **依赖的库**：`lib/pq`（PostgreSQL），`prometheus`

## 深入阅读

- 营业时间逻辑：`internal/screen/registry.go:OperatingHours.IsOpen`
- Haversine 距离计算：`internal/geo/radius.go`
- OpenOOH BidRequest 结构：`internal/openooh/request.go`
- 受众估算倍增：`internal/openooh/impression_multiplier.go`
