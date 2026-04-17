package openooh

import (
	"testing"
	"time"

	"github.com/adortb/adortb-dooh/internal/screen"
)

func TestImpressionMultiplier_Estimate(t *testing.T) {
	im := NewImpressionMultiplier()

	s := &screen.Screen{
		ID:                  "S1",
		LoopDurationSeconds: 60, // 1分钟循环 = 3600内占1/60
		AudienceEstimateHourly: map[string]int{
			"10": 3600,
		},
	}

	ts := time.Date(2026, 4, 18, 10, 30, 0, 0, time.UTC)
	est := im.Estimate(s, ts)
	// 3600 * (60/3600) = 60
	if est != 60 {
		t.Errorf("expected 60, got %d", est)
	}
}

func TestImpressionMultiplier_Estimate_ZeroAudience(t *testing.T) {
	im := NewImpressionMultiplier()
	s := &screen.Screen{
		ID:                     "S1",
		LoopDurationSeconds:    60,
		AudienceEstimateHourly: map[string]int{},
	}

	ts := time.Date(2026, 4, 18, 3, 0, 0, 0, time.UTC)
	est := im.Estimate(s, ts)
	if est != 0 {
		t.Errorf("expected 0 for empty audience, got %d", est)
	}
}

func TestImpressionMultiplier_Estimate_LongLoop(t *testing.T) {
	im := NewImpressionMultiplier()
	s := &screen.Screen{
		ID:                  "S1",
		LoopDurationSeconds: 7200, // 2小时循环，capped at 1
		AudienceEstimateHourly: map[string]int{
			"10": 1000,
		},
	}

	ts := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
	est := im.Estimate(s, ts)
	// loopFraction capped at 1.0, so estimate = 1000
	if est != 1000 {
		t.Errorf("expected 1000, got %d", est)
	}
}
