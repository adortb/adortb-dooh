package geo

import (
	"fmt"
	"time"

	"github.com/adortb/adortb-dooh/internal/screen"
)

// AudienceEstimate 某时刻的受众估算
type AudienceEstimate struct {
	ScreenID  string
	Hour      int
	Estimated int
}

// EstimateAudience 从屏幕数据估算指定时刻的受众人数
func EstimateAudience(s *screen.Screen, t time.Time) AudienceEstimate {
	hour := t.Hour()
	key := fmt.Sprintf("%02d", hour)

	count := s.AudienceEstimateHourly[key]
	if count == 0 {
		// 回退：取相邻时段平均
		prev := fmt.Sprintf("%02d", (hour+23)%24)
		next := fmt.Sprintf("%02d", (hour+1)%24)
		pv := s.AudienceEstimateHourly[prev]
		nv := s.AudienceEstimateHourly[next]
		if pv+nv > 0 {
			count = (pv + nv) / 2
		}
	}

	return AudienceEstimate{
		ScreenID:  s.ID,
		Hour:      hour,
		Estimated: count,
	}
}
