package campaign

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// TimeRange 时段区间
type TimeRange struct {
	Start string `json:"start"` // HH:MM
	End   string `json:"end"`   // HH:MM
}

// DayParting 按周的时段配置
type DayParting map[string][]TimeRange

// GeoTargeting 地理定向（半径或城市列表二选一）
type GeoTargeting struct {
	Lat      *float64 `json:"lat,omitempty"`
	Lon      *float64 `json:"lon,omitempty"`
	RadiusKm *float64 `json:"radius_km,omitempty"`
	Cities   []string `json:"cities,omitempty"`
}

// Campaign DOOH 广告活动
type Campaign struct {
	ID           int64        `json:"id"`
	AdvertiserID int64        `json:"advertiser_id"`
	Name         string       `json:"name"`
	CreativeID   *int64       `json:"creative_id,omitempty"`
	DayParting   DayParting   `json:"day_parting"`
	GeoTargeting GeoTargeting `json:"geo_targeting"`
	VenueTypes   []string     `json:"venue_types"`
	TotalBudget  float64      `json:"total_budget"`
	DailyBudget  float64      `json:"daily_budget"`
	BidCPM       float64      `json:"bid_cpm"`
	StartDate    time.Time    `json:"start_date"`
	EndDate      time.Time    `json:"end_date"`
	Status       string       `json:"status"`
	CreatedAt    time.Time    `json:"created_at"`
}

// MatchesDayParting 判断 t 是否符合时段配置
func (c *Campaign) MatchesDayParting(t time.Time) bool {
	if len(c.DayParting) == 0 {
		return true
	}
	dayKey := weekdayKey(t.Weekday())
	ranges, ok := c.DayParting[dayKey]
	if !ok {
		return false
	}
	curMin := t.Hour()*60 + t.Minute()
	for _, r := range ranges {
		var sh, sm, eh, em int
		if _, err := fmt.Sscanf(r.Start, "%d:%d", &sh, &sm); err != nil {
			continue
		}
		if _, err := fmt.Sscanf(r.End, "%d:%d", &eh, &em); err != nil {
			continue
		}
		if curMin >= sh*60+sm && curMin < eh*60+em {
			return true
		}
	}
	return false
}

// MatchesVenue 判断 venue 类型是否匹配
func (c *Campaign) MatchesVenue(venueType string) bool {
	if len(c.VenueTypes) == 0 {
		return true
	}
	for _, v := range c.VenueTypes {
		if v == venueType {
			return true
		}
	}
	return false
}

// IsActive 判断在 t 时刻活动是否有效
func (c *Campaign) IsActive(t time.Time) bool {
	if c.Status != "active" {
		return false
	}
	date := t.Truncate(24 * time.Hour)
	return !date.Before(c.StartDate) && !date.After(c.EndDate)
}

func weekdayKey(wd time.Weekday) string {
	keys := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	return keys[wd]
}

// DB 数据库接口
type DB interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Repository DOOH 活动数据访问
type Repository struct {
	db DB
}

// NewRepository 创建活动仓库
func NewRepository(db DB) *Repository {
	return &Repository{db: db}
}

// Create 创建新活动
func (r *Repository) Create(ctx context.Context, c *Campaign) (int64, error) {
	dpJSON, err := json.Marshal(c.DayParting)
	if err != nil {
		return 0, fmt.Errorf("marshal day_parting: %w", err)
	}
	geoJSON, err := json.Marshal(c.GeoTargeting)
	if err != nil {
		return 0, fmt.Errorf("marshal geo_targeting: %w", err)
	}

	const q = `
		INSERT INTO dooh_campaigns (advertiser_id, name, creative_id, day_parting, geo_targeting,
			venue_types, total_budget, daily_budget, bid_cpm, start_date, end_date, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id`

	var id int64
	err = r.db.QueryRowContext(ctx, q,
		c.AdvertiserID, c.Name, c.CreativeID, dpJSON, geoJSON,
		c.VenueTypes, c.TotalBudget, c.DailyBudget, c.BidCPM,
		c.StartDate.Format("2006-01-02"), c.EndDate.Format("2006-01-02"), c.Status,
	).Scan(&id)
	return id, err
}

// Get 查询活动
func (r *Repository) Get(ctx context.Context, id int64) (*Campaign, error) {
	const q = `
		SELECT id, advertiser_id, name, creative_id, day_parting, geo_targeting,
			venue_types, total_budget, daily_budget, bid_cpm, start_date, end_date, status, created_at
		FROM dooh_campaigns WHERE id=$1`

	return scanCampaign(r.db.QueryRowContext(ctx, q, id))
}

// FindActive 查询当前活跃的所有活动
func (r *Repository) FindActive(ctx context.Context, t time.Time) ([]*Campaign, error) {
	const q = `
		SELECT id, advertiser_id, name, creative_id, day_parting, geo_targeting,
			venue_types, total_budget, daily_budget, bid_cpm, start_date, end_date, status, created_at
		FROM dooh_campaigns
		WHERE status='active' AND start_date <= $1 AND end_date >= $1`

	rows, err := r.db.QueryContext(ctx, q, t.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCampaigns(rows)
}

// Performance 投放报表数据
type Performance struct {
	CampaignID      int64   `json:"campaign_id"`
	TotalImpressions int64  `json:"total_impressions"`
	TotalCost       float64 `json:"total_cost"`
	PlayCount       int64   `json:"play_count"`
	AvgImpressions  float64 `json:"avg_impressions_per_play"`
}

// GetPerformance 获取活动投放报表
func (r *Repository) GetPerformance(ctx context.Context, campaignID int64) (*Performance, error) {
	const q = `
		SELECT campaign_id,
			COALESCE(SUM(impression_count),0) as total_impressions,
			COALESCE(SUM(cost),0) as total_cost,
			COUNT(*) as play_count
		FROM dooh_play_logs WHERE campaign_id=$1
		GROUP BY campaign_id`

	row := r.db.QueryRowContext(ctx, q, campaignID)
	var p Performance
	var totalImp sql.NullInt64
	var totalCost sql.NullFloat64
	if err := row.Scan(&p.CampaignID, &totalImp, &totalCost, &p.PlayCount); err != nil {
		return nil, err
	}
	p.TotalImpressions = totalImp.Int64
	p.TotalCost = totalCost.Float64
	if p.PlayCount > 0 {
		p.AvgImpressions = float64(p.TotalImpressions) / float64(p.PlayCount)
	}
	return &p, nil
}

func scanCampaign(row *sql.Row) (*Campaign, error) {
	var c Campaign
	var creativeID sql.NullInt64
	var dpRaw, geoRaw []byte
	var venueTypes []string
	var startDate, endDate time.Time

	err := row.Scan(
		&c.ID, &c.AdvertiserID, &c.Name, &creativeID,
		&dpRaw, &geoRaw, &venueTypes,
		&c.TotalBudget, &c.DailyBudget, &c.BidCPM,
		&startDate, &endDate, &c.Status, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if creativeID.Valid {
		c.CreativeID = &creativeID.Int64
	}
	c.StartDate = startDate
	c.EndDate = endDate
	c.VenueTypes = venueTypes

	if err = json.Unmarshal(dpRaw, &c.DayParting); err != nil {
		return nil, fmt.Errorf("unmarshal day_parting: %w", err)
	}
	if err = json.Unmarshal(geoRaw, &c.GeoTargeting); err != nil {
		return nil, fmt.Errorf("unmarshal geo_targeting: %w", err)
	}
	return &c, nil
}

func scanCampaigns(rows *sql.Rows) ([]*Campaign, error) {
	var result []*Campaign
	for rows.Next() {
		var c Campaign
		var creativeID sql.NullInt64
		var dpRaw, geoRaw []byte
		var venueTypes []string
		var startDate, endDate time.Time

		if err := rows.Scan(
			&c.ID, &c.AdvertiserID, &c.Name, &creativeID,
			&dpRaw, &geoRaw, &venueTypes,
			&c.TotalBudget, &c.DailyBudget, &c.BidCPM,
			&startDate, &endDate, &c.Status, &c.CreatedAt,
		); err != nil {
			return nil, err
		}
		if creativeID.Valid {
			c.CreativeID = &creativeID.Int64
		}
		c.StartDate = startDate
		c.EndDate = endDate
		c.VenueTypes = venueTypes
		if err := json.Unmarshal(dpRaw, &c.DayParting); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(geoRaw, &c.GeoTargeting); err != nil {
			return nil, err
		}
		result = append(result, &c)
	}
	return result, rows.Err()
}
