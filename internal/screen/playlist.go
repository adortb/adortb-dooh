package screen

import (
	"fmt"
	"time"
)

// TimeSlot 表示一个播放时间槽位
type TimeSlot struct {
	ScreenID     string
	StartTime    time.Time
	DurationSec  int
	LoopPosition int // 在该循环中的位置（0-based）
}

// PlaylistManager 时间槽位播放列表管理器
type PlaylistManager struct{}

// NewPlaylistManager 创建播放列表管理器
func NewPlaylistManager() *PlaylistManager {
	return &PlaylistManager{}
}

// SlotsForWindow 返回屏幕在时间窗口内的所有槽位
// 每个 loopDurationSeconds 产生一个槽位，基于 slotSec 切分
func (pm *PlaylistManager) SlotsForWindow(s *Screen, start, end time.Time, slotSec int) []TimeSlot {
	if slotSec <= 0 || slotSec > s.LoopDurationSeconds {
		slotSec = s.LoopDurationSeconds
	}

	slotsPerLoop := s.LoopDurationSeconds / slotSec
	if slotsPerLoop <= 0 {
		slotsPerLoop = 1
	}

	var slots []TimeSlot
	cur := start.Truncate(time.Duration(s.LoopDurationSeconds) * time.Second)
	for !cur.After(end) {
		if s.OperatingHours.IsOpen(cur) {
			for pos := 0; pos < slotsPerLoop; pos++ {
				slotStart := cur.Add(time.Duration(pos*slotSec) * time.Second)
				if !slotStart.Before(start) && !slotStart.After(end) {
					slots = append(slots, TimeSlot{
						ScreenID:     s.ID,
						StartTime:    slotStart,
						DurationSec:  slotSec,
						LoopPosition: pos,
					})
				}
			}
		}
		cur = cur.Add(time.Duration(s.LoopDurationSeconds) * time.Second)
	}
	return slots
}

// SlotKey 返回槽位的唯一键，用于去重和缓存
func (ts TimeSlot) SlotKey() string {
	return fmt.Sprintf("%s:%d:%d", ts.ScreenID, ts.StartTime.Unix(), ts.LoopPosition)
}
