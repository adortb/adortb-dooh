package geo

import (
	"math"
	"testing"
)

func TestDistanceKm(t *testing.T) {
	tests := []struct {
		name    string
		a, b    Point
		wantKm  float64
		epsilon float64
	}{
		{
			name:    "same point",
			a:       Point{35.6762, 139.6503},
			b:       Point{35.6762, 139.6503},
			wantKm:  0,
			epsilon: 0.001,
		},
		{
			name:    "Tokyo to Osaka ~400km",
			a:       Point{35.6762, 139.6503},
			b:       Point{34.6937, 135.5023},
			wantKm:  397.0,
			epsilon: 5.0,
		},
		{
			name:    "short distance ~1km",
			a:       Point{35.6762, 139.6503},
			b:       Point{35.6852, 139.6503},
			wantKm:  1.0,
			epsilon: 0.5,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := DistanceKm(tc.a, tc.b)
			if math.Abs(got-tc.wantKm) > tc.epsilon {
				t.Errorf("DistanceKm = %.2f, want ~%.2f (±%.1f)", got, tc.wantKm, tc.epsilon)
			}
		})
	}
}
