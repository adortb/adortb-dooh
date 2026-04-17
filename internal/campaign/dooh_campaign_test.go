package campaign

import (
	"testing"
	"time"
)

func TestCampaign_MatchesDayParting(t *testing.T) {
	c := &Campaign{
		DayParting: DayParting{
			"mon": {{Start: "07:00", End: "10:00"}, {Start: "18:00", End: "22:00"}},
		},
	}

	tests := []struct {
		name string
		t    time.Time
		want bool
	}{
		{
			name: "monday morning in range",
			t:    time.Date(2026, 4, 20, 8, 0, 0, 0, time.UTC), // Monday
			want: true,
		},
		{
			name: "monday evening in range",
			t:    time.Date(2026, 4, 20, 19, 0, 0, 0, time.UTC),
			want: true,
		},
		{
			name: "monday midday out of range",
			t:    time.Date(2026, 4, 20, 12, 0, 0, 0, time.UTC),
			want: false,
		},
		{
			name: "tuesday not configured",
			t:    time.Date(2026, 4, 21, 8, 0, 0, 0, time.UTC), // Tuesday
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := c.MatchesDayParting(tc.t)
			if got != tc.want {
				t.Errorf("MatchesDayParting(%v) = %v, want %v", tc.t, got, tc.want)
			}
		})
	}
}

func TestCampaign_MatchesDayParting_Empty(t *testing.T) {
	c := &Campaign{}
	// 空配置默认全时段匹配
	if !c.MatchesDayParting(time.Now()) {
		t.Error("empty day_parting should match all times")
	}
}

func TestCampaign_MatchesVenue(t *testing.T) {
	c := &Campaign{VenueTypes: []string{"airport", "mall"}}

	if !c.MatchesVenue("airport") {
		t.Error("should match airport")
	}
	if c.MatchesVenue("subway") {
		t.Error("should not match subway")
	}

	// 空 venue_types 匹配所有
	cAll := &Campaign{}
	if !cAll.MatchesVenue("anything") {
		t.Error("empty venue_types should match all")
	}
}

func TestCampaign_IsActive(t *testing.T) {
	c := &Campaign{
		Status:    "active",
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	if !c.IsActive(time.Date(2026, 4, 18, 12, 0, 0, 0, time.UTC)) {
		t.Error("should be active within date range")
	}
	if c.IsActive(time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)) {
		t.Error("should not be active before start")
	}
	if c.IsActive(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("should not be active after end")
	}

	cPaused := &Campaign{Status: "paused", StartDate: time.Now(), EndDate: time.Now().Add(365 * 24 * time.Hour)}
	if cPaused.IsActive(time.Now()) {
		t.Error("paused campaign should not be active")
	}
}
