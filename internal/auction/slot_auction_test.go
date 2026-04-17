package auction

import (
	"context"
	"testing"
	"time"

	"github.com/adortb/adortb-dooh/internal/campaign"
	"github.com/adortb/adortb-dooh/internal/screen"
)

// mockScreenGetter 屏幕 mock
type mockScreenGetter struct {
	screens map[string]*screen.Screen
}

func (m *mockScreenGetter) Get(_ context.Context, id string) (*screen.Screen, error) {
	s, ok := m.screens[id]
	if !ok {
		return nil, nil
	}
	return s, nil
}

// mockCampaignFinder 活动 mock
type mockCampaignFinder struct {
	campaigns []*campaign.Campaign
}

func (m *mockCampaignFinder) FindActive(_ context.Context, _ time.Time) ([]*campaign.Campaign, error) {
	return m.campaigns, nil
}

func TestSlotAuction_Run_NoEligible(t *testing.T) {
	screens := &mockScreenGetter{
		screens: map[string]*screen.Screen{
			"S1": {
				ID:        "S1",
				VenueType: "mall",
				Latitude:  35.68,
				Longitude: 139.69,
				City:      "Tokyo",
				OperatingHours: screen.OperatingHours{
					"mon": {Start: "07:00", End: "22:00"},
				},
				LoopDurationSeconds: 60,
				AudienceEstimateHourly: map[string]int{
					"10": 1000,
				},
			},
		},
	}
	campaigns := &mockCampaignFinder{campaigns: []*campaign.Campaign{}}

	auction := NewSlotAuction(screens, campaigns)
	req := AuctionRequest{
		ScreenID: "S1",
		TimeSlot: time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC), // Monday
	}

	bid, err := auction.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bid != nil {
		t.Errorf("expected no bid, got %+v", bid)
	}
}

func TestSlotAuction_Run_SecondPriceAuction(t *testing.T) {
	tokyo := float64(35.68)
	tokyoLon := float64(139.69)
	radius := float64(10.0)

	lat1 := &tokyo
	lon1 := &tokyoLon
	r1 := &radius

	screens := &mockScreenGetter{
		screens: map[string]*screen.Screen{
			"S1": {
				ID:        "S1",
				VenueType: "mall",
				Latitude:  35.68,
				Longitude: 139.69,
				City:      "Tokyo",
				OperatingHours: screen.OperatingHours{
					"mon": {Start: "07:00", End: "22:00"},
				},
				LoopDurationSeconds: 60,
				AudienceEstimateHourly: map[string]int{
					"10": 3600, // 正好 1人/秒
				},
			},
		},
	}

	id1 := int64(1)
	id2 := int64(2)
	campaigns := &mockCampaignFinder{
		campaigns: []*campaign.Campaign{
			{
				ID:           1,
				CreativeID:   &id1,
				BidCPM:       5.0,
				Status:       "active",
				StartDate:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				VenueTypes:   []string{"mall"},
				GeoTargeting: campaign.GeoTargeting{Lat: lat1, Lon: lon1, RadiusKm: r1},
			},
			{
				ID:           2,
				CreativeID:   &id2,
				BidCPM:       3.0,
				Status:       "active",
				StartDate:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:      time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				VenueTypes:   []string{"mall"},
				GeoTargeting: campaign.GeoTargeting{Lat: lat1, Lon: lon1, RadiusKm: r1},
			},
		},
	}

	auc := NewSlotAuction(screens, campaigns)
	req := AuctionRequest{
		ScreenID: "S1",
		TimeSlot: time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC), // Monday
	}

	bid, err := auc.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bid == nil {
		t.Fatal("expected winning bid, got nil")
	}

	// winner = campaign 1 (bid 5.0)
	if bid.WinningCampaignID != 1 {
		t.Errorf("expected winner campaign 1, got %d", bid.WinningCampaignID)
	}

	// second price = 3.0 + 0.01 = 3.01
	// impressions = 3600 * (60/3600) = 60
	// cost = 3.01 * 60 / 1000 = 0.1806
	expectedCost := (3.0 + 0.01) * 60.0 / 1000.0
	if bid.Cost < expectedCost-0.001 || bid.Cost > expectedCost+0.001 {
		t.Errorf("expected cost ~%.4f, got %.4f", expectedCost, bid.Cost)
	}

	if bid.ImpressionMultiplier != 60 {
		t.Errorf("expected 60 impressions, got %d", bid.ImpressionMultiplier)
	}
}

func TestSlotAuction_Run_ClosedScreen(t *testing.T) {
	screens := &mockScreenGetter{
		screens: map[string]*screen.Screen{
			"S1": {
				ID: "S1",
				OperatingHours: screen.OperatingHours{
					"mon": {Start: "07:00", End: "09:00"},
				},
				LoopDurationSeconds: 60,
			},
		},
	}
	campaigns := &mockCampaignFinder{}

	auc := NewSlotAuction(screens, campaigns)
	req := AuctionRequest{
		ScreenID: "S1",
		TimeSlot: time.Date(2026, 4, 20, 23, 0, 0, 0, time.UTC), // 23:00, closed
	}

	bid, err := auc.Run(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bid != nil {
		t.Error("expected nil bid for closed screen")
	}
}
