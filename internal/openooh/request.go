package openooh

// DOOHExt OpenRTB 2.5 扩展字段，符合 OpenOOH 协议
type DOOHExt struct {
	VenueType     string `json:"venue_type"`
	AudienceCount int    `json:"audience_count"`
	ScreenCount   int    `json:"screen_count"`
	Dpid          string `json:"dpid"` // DOOH Place ID
}

// BidRequest OpenOOH BidRequest（基于 OpenRTB 2.5 扩展）
type BidRequest struct {
	ID       string  `json:"id"`
	ScreenID string  `json:"screen_id"`
	TimeSlot string  `json:"time_slot"`     // RFC3339
	FloorCPM float64 `json:"floor_cpm"`
	Ext      DOOHExt `json:"ext"`
}

// BidResponse OpenOOH BidResponse
type BidResponse struct {
	ID          string  `json:"id"`
	ScreenID    string  `json:"screen_id"`
	CampaignID  int64   `json:"campaign_id"`
	CreativeURL string  `json:"creative_url"`
	BidCPM      float64 `json:"bid_cpm"`
	NoBid       bool    `json:"no_bid,omitempty"`
}
