package playout

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// PlayLog 播放回传日志
type PlayLog struct {
	ScreenID        string    `json:"screen_id"`
	CampaignID      int64     `json:"campaign_id"`
	PlayedAt        time.Time `json:"played_at"`
	DurationSec     int       `json:"duration_sec"`
	ImpressionCount int       `json:"impression_count"`
	Cost            float64   `json:"cost"`
}

// DB 数据库接口
type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Scheduler 素材下发 + 播放日志存储
type Scheduler struct {
	db DB
}

// NewScheduler 创建播放调度器
func NewScheduler(db DB) *Scheduler {
	return &Scheduler{db: db}
}

// RecordPlayLog 记录屏幕回传的播放事件
func (s *Scheduler) RecordPlayLog(ctx context.Context, log *PlayLog) error {
	const q = `
		INSERT INTO dooh_play_logs (screen_id, campaign_id, played_at, duration_sec, impression_count, cost)
		VALUES ($1,$2,$3,$4,$5,$6)`

	_, err := s.db.ExecContext(ctx, q,
		log.ScreenID, log.CampaignID, log.PlayedAt,
		log.DurationSec, log.ImpressionCount, log.Cost,
	)
	if err != nil {
		return fmt.Errorf("record play log: %w", err)
	}
	return nil
}
