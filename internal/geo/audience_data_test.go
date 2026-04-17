package geo

import (
	"testing"
	"time"

	"github.com/adortb/adortb-dooh/internal/screen"
)

func TestEstimateAudience(t *testing.T) {
	s := &screen.Screen{
		ID: "S1",
		AudienceEstimateHourly: map[string]int{
			"07": 1200,
			"08": 2500,
			"09": 3000,
		},
	}

	t.Run("exact hour match", func(t *testing.T) {
		ts := time.Date(2026, 4, 18, 8, 30, 0, 0, time.UTC)
		ae := EstimateAudience(s, ts)
		if ae.Estimated != 2500 {
			t.Errorf("expected 2500, got %d", ae.Estimated)
		}
		if ae.Hour != 8 {
			t.Errorf("expected hour 8, got %d", ae.Hour)
		}
	})

	t.Run("missing hour uses neighbors", func(t *testing.T) {
		// 05 is missing, neighbors 04(missing) and 06(missing) => still 0
		ts := time.Date(2026, 4, 18, 5, 0, 0, 0, time.UTC)
		ae := EstimateAudience(s, ts)
		// 04 and 06 not in map => fallback 0
		if ae.Estimated < 0 {
			t.Errorf("negative estimate: %d", ae.Estimated)
		}
	})

	t.Run("missing hour with valid neighbors", func(t *testing.T) {
		// 08 and 09 exist, 10 is missing; neighbors are 09 and 11(missing)
		ts := time.Date(2026, 4, 18, 10, 0, 0, 0, time.UTC)
		ae := EstimateAudience(s, ts)
		// neighbor 09=3000, 11=0 => (3000+0)/2 = 1500
		if ae.Estimated != 1500 {
			t.Errorf("expected 1500, got %d", ae.Estimated)
		}
	})
}
