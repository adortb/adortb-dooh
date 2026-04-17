package screen

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Screen 表示一块 DOOH 广告屏
type Screen struct {
	ID                     string            `json:"id"`
	NetworkID              string            `json:"network_id"`
	Name                   string            `json:"name"`
	VenueType              string            `json:"venue_type"`
	Latitude               float64           `json:"latitude"`
	Longitude              float64           `json:"longitude"`
	Country                string            `json:"country"`
	City                   string            `json:"city"`
	Resolution             string            `json:"resolution"`
	Orientation            string            `json:"orientation"`
	LoopDurationSeconds    int               `json:"loop_duration_seconds"`
	OperatingHours         OperatingHours    `json:"operating_hours"`
	AudienceEstimateHourly map[string]int    `json:"audience_estimate_hourly"`
	Operator               string            `json:"operator"`
	Status                 string            `json:"status"`
	CreatedAt              time.Time         `json:"created_at"`
}

// DaySchedule 单天的营业时间
type DaySchedule struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// OperatingHours 按周存储营业时间（key: mon/tue/wed/thu/fri/sat/sun）
type OperatingHours map[string]DaySchedule

// IsOpen 判断某个 UTC 时刻屏幕是否营业
func (oh OperatingHours) IsOpen(t time.Time) bool {
	dayKey := weekdayKey(t.Weekday())
	schedule, ok := oh[dayKey]
	if !ok {
		return false
	}

	startH, startM, err1 := parseHHMM(schedule.Start)
	endH, endM, err2 := parseHHMM(schedule.End)
	if err1 != nil || err2 != nil {
		return true // 解析失败时默认开放
	}

	cur := t.Hour()*60 + t.Minute()
	start := startH*60 + startM
	end := endH*60 + endM
	return cur >= start && cur < end
}

func weekdayKey(wd time.Weekday) string {
	keys := []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}
	return keys[wd]
}

func parseHHMM(s string) (int, int, error) {
	var h, m int
	_, err := fmt.Sscanf(s, "%d:%d", &h, &m)
	return h, m, err
}

// DB 定义数据库操作接口，方便测试替换
type DB interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Registry 屏幕台账管理
type Registry struct {
	db DB
}

// NewRegistry 创建屏幕台账
func NewRegistry(db DB) *Registry {
	return &Registry{db: db}
}

// Register 注册新屏幕
func (r *Registry) Register(ctx context.Context, s *Screen) error {
	ohJSON, err := json.Marshal(s.OperatingHours)
	if err != nil {
		return fmt.Errorf("marshal operating_hours: %w", err)
	}
	aeJSON, err := json.Marshal(s.AudienceEstimateHourly)
	if err != nil {
		return fmt.Errorf("marshal audience_estimate: %w", err)
	}

	const q = `
		INSERT INTO screens (id, network_id, name, venue_type, latitude, longitude,
			country, city, resolution, orientation, loop_duration_seconds,
			operating_hours, audience_estimate_hourly, operator, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		ON CONFLICT (id) DO UPDATE SET
			name=EXCLUDED.name, venue_type=EXCLUDED.venue_type,
			latitude=EXCLUDED.latitude, longitude=EXCLUDED.longitude,
			country=EXCLUDED.country, city=EXCLUDED.city,
			resolution=EXCLUDED.resolution, orientation=EXCLUDED.orientation,
			loop_duration_seconds=EXCLUDED.loop_duration_seconds,
			operating_hours=EXCLUDED.operating_hours,
			audience_estimate_hourly=EXCLUDED.audience_estimate_hourly,
			operator=EXCLUDED.operator, status=EXCLUDED.status`

	_, err = r.db.ExecContext(ctx, q,
		s.ID, s.NetworkID, s.Name, s.VenueType,
		s.Latitude, s.Longitude, s.Country, s.City,
		s.Resolution, s.Orientation, s.LoopDurationSeconds,
		ohJSON, aeJSON, s.Operator, s.Status,
	)
	return err
}

// Get 根据 ID 查询屏幕
func (r *Registry) Get(ctx context.Context, id string) (*Screen, error) {
	const q = `
		SELECT id, network_id, name, venue_type, latitude, longitude,
			country, city, resolution, orientation, loop_duration_seconds,
			operating_hours, audience_estimate_hourly, operator, status, created_at
		FROM screens WHERE id=$1`

	row := r.db.QueryRowContext(ctx, q, id)
	return scanScreen(row)
}

// FindByCity 按城市查询活跃屏幕
func (r *Registry) FindByCity(ctx context.Context, city string) ([]*Screen, error) {
	const q = `
		SELECT id, network_id, name, venue_type, latitude, longitude,
			country, city, resolution, orientation, loop_duration_seconds,
			operating_hours, audience_estimate_hourly, operator, status, created_at
		FROM screens WHERE city=$1 AND status='active'`

	rows, err := r.db.QueryContext(ctx, q, city)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanScreens(rows)
}

func scanScreen(row *sql.Row) (*Screen, error) {
	var s Screen
	var ohRaw, aeRaw []byte
	err := row.Scan(
		&s.ID, &s.NetworkID, &s.Name, &s.VenueType,
		&s.Latitude, &s.Longitude, &s.Country, &s.City,
		&s.Resolution, &s.Orientation, &s.LoopDurationSeconds,
		&ohRaw, &aeRaw, &s.Operator, &s.Status, &s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(ohRaw, &s.OperatingHours); err != nil {
		return nil, fmt.Errorf("unmarshal operating_hours: %w", err)
	}
	if err = json.Unmarshal(aeRaw, &s.AudienceEstimateHourly); err != nil {
		return nil, fmt.Errorf("unmarshal audience_estimate: %w", err)
	}
	return &s, nil
}

func scanScreens(rows *sql.Rows) ([]*Screen, error) {
	var result []*Screen
	for rows.Next() {
		var s Screen
		var ohRaw, aeRaw []byte
		if err := rows.Scan(
			&s.ID, &s.NetworkID, &s.Name, &s.VenueType,
			&s.Latitude, &s.Longitude, &s.Country, &s.City,
			&s.Resolution, &s.Orientation, &s.LoopDurationSeconds,
			&ohRaw, &aeRaw, &s.Operator, &s.Status, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(ohRaw, &s.OperatingHours); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(aeRaw, &s.AudienceEstimateHourly); err != nil {
			return nil, err
		}
		result = append(result, &s)
	}
	return result, rows.Err()
}
