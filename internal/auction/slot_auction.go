package auction

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/adortb/adortb-dooh/internal/campaign"
	"github.com/adortb/adortb-dooh/internal/geo"
	"github.com/adortb/adortb-dooh/internal/openooh"
	"github.com/adortb/adortb-dooh/internal/screen"
)

// AuctionRequest 槽位竞价请求
type AuctionRequest struct {
	ScreenID     string    `json:"screen_id"`
	TimeSlot     time.Time `json:"time_slot"`
	LoopPosition int       `json:"loop_position"`
}

// WinningBid 胜出竞价结果
type WinningBid struct {
	WinningCampaignID   int64   `json:"winning_campaign_id"`
	CreativeURL         string  `json:"creative_url"`
	ImpressionMultiplier int    `json:"impression_multiplier"`
	Cost                float64 `json:"cost"`
}

// ScreenGetter 屏幕查询接口
type ScreenGetter interface {
	Get(ctx context.Context, id string) (*screen.Screen, error)
}

// CampaignFinder 活动查询接口
type CampaignFinder interface {
	FindActive(ctx context.Context, t time.Time) ([]*campaign.Campaign, error)
}

// SlotAuction 时间槽位拍卖执行器
type SlotAuction struct {
	screens    ScreenGetter
	campaigns  CampaignFinder
	multiplier *openooh.ImpressionMultiplier
}

// NewSlotAuction 创建槽位拍卖器
func NewSlotAuction(screens ScreenGetter, campaigns CampaignFinder) *SlotAuction {
	return &SlotAuction{
		screens:    screens,
		campaigns:  campaigns,
		multiplier: openooh.NewImpressionMultiplier(),
	}
}

// Run 执行一次槽位竞价，返回胜出结果；无人竞价返回 nil
func (a *SlotAuction) Run(ctx context.Context, req AuctionRequest) (*WinningBid, error) {
	s, err := a.screens.Get(ctx, req.ScreenID)
	if err != nil {
		return nil, fmt.Errorf("get screen %s: %w", req.ScreenID, err)
	}

	// 1. 检查屏幕是否在营业时间
	if !s.OperatingHours.IsOpen(req.TimeSlot) {
		return nil, nil
	}

	// 2. 获取所有活跃活动
	activeCampaigns, err := a.campaigns.FindActive(ctx, req.TimeSlot)
	if err != nil {
		return nil, fmt.Errorf("find active campaigns: %w", err)
	}

	// 3. 过滤：day_parting + venue_type + geo
	eligible := a.filter(s, req.TimeSlot, activeCampaigns)
	if len(eligible) == 0 {
		return nil, nil
	}

	// 4. 按 bid_cpm 降序排序，二价竞价
	sort.Slice(eligible, func(i, j int) bool {
		return eligible[i].BidCPM > eligible[j].BidCPM
	})

	winner := eligible[0]
	clearPrice := winner.BidCPM
	if len(eligible) >= 2 {
		// 二价：第二高出价 + 0.01
		clearPrice = eligible[1].BidCPM + 0.01
	}

	// 5. 估算观看人数
	impressions := a.multiplier.Estimate(s, req.TimeSlot)

	// 6. 计算成本 = clearPrice × impression / 1000
	cost := clearPrice * float64(impressions) / 1000.0

	creativeURL := ""
	if winner.CreativeID != nil {
		creativeURL = fmt.Sprintf("https://cdn.adortb.com/creatives/%d", *winner.CreativeID)
	}

	return &WinningBid{
		WinningCampaignID:    winner.ID,
		CreativeURL:          creativeURL,
		ImpressionMultiplier: impressions,
		Cost:                 cost,
	}, nil
}

// filter 过滤符合条件的活动
func (a *SlotAuction) filter(s *screen.Screen, t time.Time, campaigns []*campaign.Campaign) []*campaign.Campaign {
	var result []*campaign.Campaign
	for _, c := range campaigns {
		if !c.MatchesDayParting(t) {
			continue
		}
		if !c.MatchesVenue(s.VenueType) {
			continue
		}
		if !matchesGeo(s, c.GeoTargeting) {
			continue
		}
		result = append(result, c)
	}
	return result
}

// matchesGeo 检查屏幕是否在活动的地理定向范围内
func matchesGeo(s *screen.Screen, g campaign.GeoTargeting) bool {
	// 半径定向
	if g.Lat != nil && g.Lon != nil && g.RadiusKm != nil {
		dist := geo.DistanceKm(
			geo.Point{Lat: s.Latitude, Lon: s.Longitude},
			geo.Point{Lat: *g.Lat, Lon: *g.Lon},
		)
		return dist <= *g.RadiusKm
	}

	// 城市定向
	if len(g.Cities) > 0 {
		for _, city := range g.Cities {
			if city == s.City {
				return true
			}
		}
		return false
	}

	// 无限制
	return true
}
