# adortb-dooh 内部架构

## 内部架构图

```
┌─────────────────────────────────────────────────────────┐
│                   adortb-dooh 内部架构                   │
│                                                         │
│  HTTP 请求（屏幕设备 / 管理后台）                         │
│      │                                                  │
│      ▼                                                  │
│  ┌──────────────────────────────────────────────────┐   │
│  │  internal/api/handler.go  Handler                │   │
│  │                                                  │   │
│  │  POST /v1/screens          createScreen          │   │
│  │  GET  /v1/screens/search   searchScreens         │   │
│  │  POST /v1/campaigns/dooh   createCampaign        │   │
│  │  POST /v1/auction          runAuction            │   │
│  │  POST /v1/playout/log      recordPlayLog         │   │
│  │  GET  /v1/campaigns/{id}/performance             │   │
│  └──────┬────────────┬───────────┬──────────────────┘   │
│         │            │           │                      │
│         ▼            ▼           ▼                      │
│  ┌────────────┐ ┌──────────┐ ┌──────────────────────┐  │
│  │  screen.   │ │ campaign │ │  auction.            │  │
│  │  Registry  │ │ .Repo    │ │  SlotAuction         │  │
│  │            │ │          │ │                      │  │
│  │  Register()│ │ Create() │ │  Run(AuctionRequest) │  │
│  │  Get()     │ │ Get()    │ │   → 屏幕营业时间      │  │
│  │  FindByCity│ │ FindActive│ │  → 活跃活动过滤      │  │
│  └──────┬─────┘ └────┬─────┘ │  → 最高 CPM 胜出    │  │
│         │            │       └──────────────────────┘  │
│         │            │                                  │
│  ┌──────▼─────────────▼──────────────────────────────┐  │
│  │  geo.RadiusSearcher                               │  │
│  │  Search(Point, radius_km, city) → []*Screen       │  │
│  │  Haversine 距离计算                                │  │
│  └──────────────────────────────────────────────────┘  │
│                                                         │
│  ┌──────────────────────────────────────────────────┐   │
│  │  playout.Scheduler                               │   │
│  │  RecordPlayLog(PlayLog)  播出日志写入              │   │
│  └──────────┬───────────────────────────────────────┘   │
│             │                                           │
│             ▼                                           │
│         PostgreSQL                                      │
│         screens / campaigns_dooh / playout_logs         │
└─────────────────────────────────────────────────────────┘
```

## 数据流

### 屏幕竞拍数据流

```
广告屏设备              Handler              SlotAuction         PostgreSQL
    │                     │                      │                   │
    │──POST /v1/auction──►│                      │                   │
    │  {screen_id,         │                      │                   │
    │   time_slot,         │                      │                   │
    │   loop_position}     │                      │                   │
    │                     │──Run(AuctionRequest)─►│                   │
    │                     │                      │──Get(screenID)───►│
    │                     │                      │◄─Screen────────────│
    │                     │                      │ IsOpen(timeSlot)?  │
    │                     │                      │──FindActive(t)────►│
    │                     │                      │◄─[]*Campaign───────│
    │                     │                      │ 过滤地理区域       │
    │                     │                      │ 按 BidCPM 排序     │
    │                     │                      │ 取最高出价         │
    │                     │◄─AuctionBid──────────│                   │
    │◄──200 JSON──────────│                      │                   │
```

### 地理搜索数据流

```
GET /v1/screens/search?lat=31.23&lon=121.47&radius_km=2
    │
    ▼
Handler.searchScreens()
    │ 解析 lat/lon/radius_km/city 参数
    ▼
geo.RadiusSearcher.Search(Point{31.23, 121.47}, 2.0, "Shanghai")
    │
    ▼
screenReg.FindByCity("Shanghai")  → []*Screen（DB 查询）
    │
    ▼
Haversine(point, screen.Lat, screen.Lon) <= radius_km？
    │
    ▼
返回匹配范围内的 []*Screen
```

## 时序图

```
AdvertisingScreen   Handler    SlotAuction  ScreenRegistry  CampaignRepo
       │               │            │              │               │
       │─注册屏幕───────►            │              │               │
       │               │──Register─►────────────────────────────►  │
       │◄──201─────────│            │              │               │
       │               │            │              │               │
广告主  │               │            │              │               │
       │─创建活动───────►            │              │               │
       │               │──Create────────────────────────────────── ►
       │◄──201─────────│            │              │               │
       │               │            │              │               │
屏幕设备│               │            │              │               │
       │─POST /auction─►            │              │               │
       │               │──Run()────►│              │               │
       │               │            │──Get()──────►│               │
       │               │            │◄─Screen──────│               │
       │               │            │──FindActive─────────────────►│
       │               │            │◄─[]*Campaign─────────────────│
       │               │◄─AuctionBid│              │               │
       │◄──200 bid─────│            │              │               │
       │               │            │              │               │
       │─播出日志───────►            │              │               │
       │               │──RecordPlayLog()           │               │
       │◄──201─────────│            │              │               │
```

## 状态机

### Screen 状态

```
注册/更新 → active ──────────────── inactive
                │                        │
                │ IsOpen(t) = true        │ (不参与竞拍)
                ▼                        │
           参与竞拍                       │
                │                        │
                └── 播出日志记录          │
                    ↓
               playout_logs
```

### Campaign 状态

```
创建 → active ──► paused ──► inactive
          │
          │ FindActive(time.Now()) 返回
          ▼
       参与竞拍（BidCPM 排序）
```

### AuctionResult

```
SlotAuction.Run()
    ├── 屏幕不存在                → error
    ├── 屏幕未营业（IsOpen=false）→ nil（no bid）
    ├── 无活跃活动               → nil（no bid）
    └── 有活跃活动               → *AuctionBid（最高 CPM）
```

## OpenOOH 扩展字段说明

```
BidRequest.Ext (DOOHExt)
├── venue_type:     场所类型 (retail/transit/outdoor/office/billboard)
├── audience_count: 受众人数估算（来自 AudienceEstimateHourly[当前小时]）
├── screen_count:   屏幕数量（同网络多屏同时展示）
└── dpid:           DOOH Place ID（全球标准屏幕唯一标识）
```
