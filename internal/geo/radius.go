package geo

import (
	"context"
	"math"

	"github.com/adortb/adortb-dooh/internal/screen"
)

const earthRadiusKm = 6371.0

// Point 地理坐标点
type Point struct {
	Lat float64
	Lon float64
}

// DistanceKm 使用 Haversine 公式计算两点间距离（单位：km）
func DistanceKm(a, b Point) float64 {
	dLat := toRad(b.Lat - a.Lat)
	dLon := toRad(b.Lon - a.Lon)
	lat1 := toRad(a.Lat)
	lat2 := toRad(b.Lat)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(h), math.Sqrt(1-h))
	return earthRadiusKm * c
}

func toRad(deg float64) float64 {
	return deg * math.Pi / 180
}

// ScreenFetcher 查询屏幕的接口（供测试 mock）
type ScreenFetcher interface {
	FindByCity(ctx context.Context, city string) ([]*screen.Screen, error)
}

// RadiusSearcher 地理半径搜索
type RadiusSearcher struct {
	fetcher ScreenFetcher
}

// NewRadiusSearcher 创建半径搜索器
func NewRadiusSearcher(fetcher ScreenFetcher) *RadiusSearcher {
	return &RadiusSearcher{fetcher: fetcher}
}

// SearchResult 半径搜索结果
type SearchResult struct {
	Screen     *screen.Screen
	DistanceKm float64
}

// Search 搜索中心点 radiusKm 内的所有活跃屏幕
// 先通过城市粗筛，再用 Haversine 精确过滤
func (rs *RadiusSearcher) Search(ctx context.Context, center Point, radiusKm float64, city string) ([]SearchResult, error) {
	screens, err := rs.fetcher.FindByCity(ctx, city)
	if err != nil {
		return nil, err
	}

	results := make([]SearchResult, 0, len(screens))
	for _, s := range screens {
		dist := DistanceKm(center, Point{Lat: s.Latitude, Lon: s.Longitude})
		if dist <= radiusKm {
			results = append(results, SearchResult{Screen: s, DistanceKm: dist})
		}
	}
	return results, nil
}
