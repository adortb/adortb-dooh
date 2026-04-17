package screen

import (
	"testing"
	"time"
)

func TestPlaylistManager_SlotsForWindow(t *testing.T) {
	pm := NewPlaylistManager()
	s := &Screen{
		ID:                  "S1",
		LoopDurationSeconds: 60,
		OperatingHours: OperatingHours{
			"mon": {Start: "07:00", End: "22:00"},
		},
	}

	// Monday 10:00 ~ 10:05
	start := time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)

	slots := pm.SlotsForWindow(s, start, end, 30)
	if len(slots) == 0 {
		t.Fatal("expected at least one slot")
	}
	for _, slot := range slots {
		if slot.ScreenID != "S1" {
			t.Errorf("unexpected screen_id: %s", slot.ScreenID)
		}
		if slot.DurationSec != 30 {
			t.Errorf("unexpected duration: %d", slot.DurationSec)
		}
	}
}

func TestTimeSlot_SlotKey(t *testing.T) {
	ts := TimeSlot{
		ScreenID:     "S1",
		StartTime:    time.Unix(1000, 0),
		LoopPosition: 2,
	}
	key := ts.SlotKey()
	if key == "" {
		t.Error("expected non-empty slot key")
	}
}

func TestSlotsForWindow_OutsideOperatingHours(t *testing.T) {
	pm := NewPlaylistManager()
	s := &Screen{
		ID:                  "S2",
		LoopDurationSeconds: 60,
		OperatingHours: OperatingHours{
			"mon": {Start: "07:00", End: "09:00"},
		},
	}

	// Monday 23:00, outside operating hours
	start := time.Date(2026, 4, 20, 23, 0, 0, 0, time.UTC)
	end := start.Add(5 * time.Minute)

	slots := pm.SlotsForWindow(s, start, end, 60)
	if len(slots) != 0 {
		t.Errorf("expected 0 slots outside hours, got %d", len(slots))
	}
}
