package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"rentalmobilvipjogja/backend/internal/models"
	"rentalmobilvipjogja/backend/internal/repository"
)

type APIHandler struct {
	repo    *repository.Repo
	version atomic.Int64

	// Simple in-memory IP rate limit for POST /api/v1/leads
	mu       sync.Mutex
	leadHits map[string][]time.Time
}

func NewAPIHandler(repo *repository.Repo) *APIHandler {
	h := &APIHandler{
		repo:     repo,
		leadHits: make(map[string][]time.Time),
	}
	h.version.Store(time.Now().Unix())
	return h
}

func (h *APIHandler) BumpVersion() {
	h.version.Add(1)
}

func (h *APIHandler) VersionString() string {
	return fmt.Sprintf("v%d", h.version.Load())
}

func writeJSON(w http.ResponseWriter, status int, v any, maxAgeSec int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if maxAgeSec > 0 {
		w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d, stale-while-revalidate=60", maxAgeSec))
	} else {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (h *APIHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": h.VersionString(),
	}, 0)
}

func (h *APIHandler) Bootstrap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	site, err := h.repo.GetSiteSettings(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat pengaturan"}, 0)
		return
	}
	fleet, err := h.repo.ListFleet(ctx, true, "", true, site.SeasonalPricingActive)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat armada"}, 0)
		return
	}
	pkgs, err := h.repo.ListPackages(ctx, true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat paket wisata"}, 0)
		return
	}
	dests, err := h.repo.ListDestinations(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat destinasi"}, 0)
		return
	}
	feats, err := h.repo.ListFeatures(ctx, true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat keunggulan"}, 0)
		return
	}
	tests, err := h.repo.ListTestimonials(ctx, true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat testimoni"}, 0)
		return
	}

	writeJSON(w, http.StatusOK, models.BootstrapResponse{
		Site:         site,
		Fleet:        fleet,
		Packages:     pkgs,
		Destinations: dests,
		Features:     feats,
		Testimonials: tests,
		DataVersion:  h.VersionString(),
	}, 30)
}

func (h *APIHandler) Site(w http.ResponseWriter, r *http.Request) {
	site, err := h.repo.GetSiteSettings(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat pengaturan"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, site, 30)
}

func (h *APIHandler) Fleet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	site, err := h.repo.GetSiteSettings(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat pengaturan"}, 0)
		return
	}
	category := r.URL.Query().Get("category")
	featuredOnly := r.URL.Query().Get("featured") == "true"

	fleet, err := h.repo.ListFleet(ctx, true, category, featuredOnly, site.SeasonalPricingActive)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat armada"}, 0)
		return
	}
	transfers, err := h.repo.ListAirportTransfers(ctx, true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat airport transfer"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seasonal_pricing_active": site.SeasonalPricingActive,
		"seasonal_banner_text":    site.SeasonalBannerText,
		"items":                   fleet,
		"airport_transfers":       transfers,
		"data_version":            h.VersionString(),
	}, 30)
}

func (h *APIHandler) Packages(w http.ResponseWriter, r *http.Request) {
	pkgs, err := h.repo.ListPackages(r.Context(), true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat paket wisata"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": pkgs, "data_version": h.VersionString()}, 30)
}

func (h *APIHandler) PackageBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	pkg, err := h.repo.GetPackageBySlug(r.Context(), slug)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "paket wisata tidak ditemukan"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, pkg, 30)
}

func (h *APIHandler) Destinations(w http.ResponseWriter, r *http.Request) {
	dests, err := h.repo.ListDestinations(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat destinasi"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": dests}, 30)
}

func (h *APIHandler) Features(w http.ResponseWriter, r *http.Request) {
	homeOnly := r.URL.Query().Get("home") == "true"
	feats, err := h.repo.ListFeatures(r.Context(), homeOnly)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat keunggulan"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": feats}, 30)
}

func (h *APIHandler) Testimonials(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListTestimonials(r.Context(), true)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal memuat testimoni"}, 0)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items}, 30)
}

type createLeadReq struct {
	SourceType     string `json:"source_type"`
	FleetID        *int   `json:"fleet_id"`
	PackageID      *int   `json:"package_id"`
	ItemLabel      string `json:"item_label"`
	CustomerName   string `json:"customer_name"`
	CustomerPhone  string `json:"customer_phone"`
	TravelDate     string `json:"travel_date"`
	DurationLabel  string `json:"duration_label"`
	PickupLocation string `json:"pickup_location"`
	Notes          string `json:"notes"`
}

func (h *APIHandler) allowLead(ip string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-1 * time.Minute)
	var recent []time.Time
	for _, t := range h.leadHits[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 10 {
		h.leadHits[ip] = recent
		return false
	}
	h.leadHits[ip] = append(recent, now)
	return true
}

func (h *APIHandler) CreateLead(w http.ResponseWriter, r *http.Request) {
	ip := r.Header.Get("X-Real-IP")
	if ip == "" {
		ip = r.RemoteAddr
	}
	if !h.allowLead(ip) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "terlalu banyak permintaan, silakan coba sebentar lagi"}, 0)
		return
	}

	var req createLeadReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format permintaan tidak valid"}, 0)
		return
	}

	req.CustomerName = strings.TrimSpace(req.CustomerName)
	req.CustomerPhone = strings.TrimSpace(req.CustomerPhone)
	req.ItemLabel = strings.TrimSpace(req.ItemLabel)
	if req.CustomerName == "" || req.CustomerPhone == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nama dan nomor WhatsApp wajib diisi"}, 0)
		return
	}
	if req.SourceType == "" {
		req.SourceType = "general"
	}

	lead := models.Lead{
		SourceType:     req.SourceType,
		FleetID:        req.FleetID,
		PackageID:      req.PackageID,
		ItemLabel:      req.ItemLabel,
		CustomerName:   req.CustomerName,
		CustomerPhone:  req.CustomerPhone,
		TravelDate:     strings.TrimSpace(req.TravelDate),
		DurationLabel:  strings.TrimSpace(req.DurationLabel),
		PickupLocation: strings.TrimSpace(req.PickupLocation),
		Notes:          strings.TrimSpace(req.Notes),
		Status:         "baru",
	}

	id, err := h.repo.CreateLead(r.Context(), lead)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal menyimpan permintaan booking"}, 0)
		return
	}

	site, err := h.repo.GetSiteSettings(r.Context())
	waNum := "6281329380064"
	if err == nil && site.WhatsAppNumber != "" {
		waNum = strings.TrimLeft(site.WhatsAppNumber, "+")
	}

	var msg strings.Builder
	msg.WriteString("Halo Agni B Trans Jogja, saya ingin booking:\n")
	if lead.ItemLabel != "" {
		fmt.Fprintf(&msg, "• Layanan/Unit: %s\n", lead.ItemLabel)
	}
	fmt.Fprintf(&msg, "• Nama: %s\n", lead.CustomerName)
	fmt.Fprintf(&msg, "• No. WA: %s\n", lead.CustomerPhone)
	if lead.TravelDate != "" {
		fmt.Fprintf(&msg, "• Tanggal: %s\n", lead.TravelDate)
	}
	if lead.DurationLabel != "" {
		fmt.Fprintf(&msg, "• Durasi/Pax: %s\n", lead.DurationLabel)
	}
	if lead.PickupLocation != "" {
		fmt.Fprintf(&msg, "• Lokasi Jemput: %s\n", lead.PickupLocation)
	}
	if lead.Notes != "" {
		fmt.Fprintf(&msg, "• Catatan: %s\n", lead.Notes)
	}
	fmt.Fprintf(&msg, "(Ref #%d)", id)

	waURL := fmt.Sprintf("https://wa.me/%s?text=%s", waNum, url.QueryEscape(msg.String()))
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":           id,
		"whatsapp_url": waURL,
	}, 0)
}
