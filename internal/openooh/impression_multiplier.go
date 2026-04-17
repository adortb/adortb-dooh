package openooh

import (
	"time"

	"github.com/adortb/adortb-dooh/internal/geo"
	"github.com/adortb/adortb-dooh/internal/screen"
)

// ImpressionMultiplier 估算一次播放的展示人数
type ImpressionMultiplier struct{}

// NewImpressionMultiplier 创建展示人数估算器
func NewImpressionMultiplier() *ImpressionMultiplier {
	return &ImpressionMultiplier{}
}

// Estimate 估算在指定时刻，屏幕一次完整循环内的观看人数
// 基于 audience_estimate_hourly，乘以循环时长在该小时的占比
func (im *ImpressionMultiplier) Estimate(s *screen.Screen, t time.Time) int {
	ae := geo.EstimateAudience(s, t)
	if ae.Estimated <= 0 {
		return 0
	}

	// 循环占该小时的比例
	loopFraction := float64(s.LoopDurationSeconds) / 3600.0
	if loopFraction > 1 {
		loopFraction = 1
	}

	return int(float64(ae.Estimated) * loopFraction)
}
