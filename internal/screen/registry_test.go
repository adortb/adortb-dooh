package screen

import (
	"testing"
	"time"
)

func TestOperatingHours_IsOpen(t *testing.T) {
	oh := OperatingHours{
		"mon": {Start: "07:00", End: "22:00"},
		"tue": {Start: "08:00", End: "20:00"},
	}

	tests := []struct {
		name string
		t    time.Time
		want bool
	}{
		{
			name: "monday within hours",
			t:    time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC), // Monday
			want: true,
		},
		{
			name: "monday before open",
			t:    time.Date(2026, 4, 20, 6, 59, 0, 0, time.UTC),
			want: false,
		},
		{
			name: "monday at close",
			t:    time.Date(2026, 4, 20, 22, 0, 0, 0, time.UTC),
			want: false,
		},
		{
			name: "tuesday within hours",
			t:    time.Date(2026, 4, 21, 9, 30, 0, 0, time.UTC), // Tuesday
			want: true,
		},
		{
			name: "wednesday not configured",
			t:    time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC), // Wednesday
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := oh.IsOpen(tc.t)
			if got != tc.want {
				t.Errorf("IsOpen(%v) = %v, want %v", tc.t, got, tc.want)
			}
		})
	}
}

func TestParseHHMM(t *testing.T) {
	h, m, err := parseHHMM("09:30")
	if err != nil || h != 9 || m != 30 {
		t.Errorf("parseHHMM(09:30) = %d:%d err=%v", h, m, err)
	}

	_, _, err = parseHHMM("invalid")
	if err == nil {
		t.Error("expected error for invalid input")
	}
}
