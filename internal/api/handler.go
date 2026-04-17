package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/adortb/adortb-dooh/internal/auction"
	"github.com/adortb/adortb-dooh/internal/campaign"
	"github.com/adortb/adortb-dooh/internal/geo"
	"github.com/adortb/adortb-dooh/internal/playout"
	"github.com/adortb/adortb-dooh/internal/screen"
)

// ScreenRegistrar 屏幕注册接口
type ScreenRegistrar interface {
	Register(ctx context.Context, s *screen.Screen) error
	Get(ctx context.Context, id string) (*screen.Screen, error)
	FindByCity(ctx context.Context, city string) ([]*screen.Screen, error)
}

// CampaignRepo 活动数据接口
type CampaignRepo interface {
	Create(ctx context.Context, c *campaign.Campaign) (int64, error)
	Get(ctx context.Context, id int64) (*campaign.Campaign, error)
	GetPerformance(ctx context.Context, campaignID int64) (*campaign.Performance, error)
	FindActive(ctx context.Context, t time.Time) ([]*campaign.Campaign, error)
}

// Handler HTTP 请求处理器
type Handler struct {
	screenReg   ScreenRegistrar
	campaignRepo CampaignRepo
	searcher    *geo.RadiusSearcher
	auctionSvc  *auction.SlotAuction
	scheduler   *playout.Scheduler
}

// NewHandler 创建 HTTP 处理器
func NewHandler(
	screenReg ScreenRegistrar,
	campaignRepo CampaignRepo,
	auctionSvc *auction.SlotAuction,
	scheduler *playout.Scheduler,
) *Handler {
	return &Handler{
		screenReg:    screenReg,
		campaignRepo: campaignRepo,
		searcher:     geo.NewRadiusSearcher(screenReg),
		auctionSvc:   auctionSvc,
		scheduler:    scheduler,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/screens", h.createScreen)
	mux.HandleFunc("GET /v1/screens/search", h.searchScreens)
	mux.HandleFunc("POST /v1/campaigns/dooh", h.createCampaign)
	mux.HandleFunc("POST /v1/auction", h.runAuction)
	mux.HandleFunc("POST /v1/playout/log", h.recordPlayLog)
	mux.HandleFunc("GET /v1/campaigns/{id}/performance", h.getCampaignPerformance)
}

func (h *Handler) createScreen(w http.ResponseWriter, r *http.Request) {
	var s screen.Screen
	if !decodeJSON(w, r, &s) {
		return
	}
	if s.ID == "" || s.Name == "" {
		writeError(w, http.StatusBadRequest, "id and name are required")
		return
	}
	if s.Status == "" {
		s.Status = "active"
	}
	if s.LoopDurationSeconds <= 0 {
		s.LoopDurationSeconds = 60
	}

	if err := h.screenReg.Register(r.Context(), &s); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func (h *Handler) searchScreens(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, err1 := strconv.ParseFloat(q.Get("lat"), 64)
	lon, err2 := strconv.ParseFloat(q.Get("lon"), 64)
	radius, err3 := strconv.ParseFloat(q.Get("radius_km"), 64)
	city := q.Get("city")

	if err1 != nil || err2 != nil || err3 != nil {
		writeError(w, http.StatusBadRequest, "lat, lon, radius_km are required numeric params")
		return
	}

	results, err := h.searcher.Search(r.Context(), geo.Point{Lat: lat, Lon: lon}, radius, city)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (h *Handler) createCampaign(w http.ResponseWriter, r *http.Request) {
	var c campaign.Campaign
	if !decodeJSON(w, r, &c) {
		return
	}
	if c.AdvertiserID == 0 || c.Name == "" || c.BidCPM <= 0 {
		writeError(w, http.StatusBadRequest, "advertiser_id, name, bid_cpm are required")
		return
	}
	if c.Status == "" {
		c.Status = "active"
	}

	id, err := h.campaignRepo.Create(r.Context(), &c)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	c.ID = id
	writeJSON(w, http.StatusCreated, c)
}

type auctionReq struct {
	ScreenID     string `json:"screen_id"`
	TimeSlot     string `json:"time_slot"`
	LoopPosition int    `json:"loop_position"`
}

func (h *Handler) runAuction(w http.ResponseWriter, r *http.Request) {
	var req auctionReq
	if !decodeJSON(w, r, &req) {
		return
	}

	t, err := time.Parse(time.RFC3339, req.TimeSlot)
	if err != nil {
		writeError(w, http.StatusBadRequest, "time_slot must be RFC3339")
		return
	}

	bid, err := h.auctionSvc.Run(r.Context(), auction.AuctionRequest{
		ScreenID:     req.ScreenID,
		TimeSlot:     t,
		LoopPosition: req.LoopPosition,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if bid == nil {
		writeJSON(w, http.StatusOK, map[string]any{"no_bid": true})
		return
	}
	writeJSON(w, http.StatusOK, bid)
}

func (h *Handler) recordPlayLog(w http.ResponseWriter, r *http.Request) {
	var log playout.PlayLog
	if !decodeJSON(w, r, &log) {
		return
	}
	if log.ScreenID == "" || log.CampaignID == 0 {
		writeError(w, http.StatusBadRequest, "screen_id and campaign_id are required")
		return
	}
	if log.PlayedAt.IsZero() {
		log.PlayedAt = time.Now().UTC()
	}

	if err := h.scheduler.RecordPlayLog(r.Context(), &log); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
}

func (h *Handler) getCampaignPerformance(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid campaign id")
		return
	}

	perf, err := h.campaignRepo.GetPerformance(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, perf)
}

// --- helpers ---

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
