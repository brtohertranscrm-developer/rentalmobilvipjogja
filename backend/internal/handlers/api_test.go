package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"rentalmobilvipjogja/backend/internal/auth"
	"rentalmobilvipjogja/backend/internal/config"
	"rentalmobilvipjogja/backend/internal/db"
	"rentalmobilvipjogja/backend/internal/media"
	"rentalmobilvipjogja/backend/internal/models"
	"rentalmobilvipjogja/backend/internal/repository"
	"rentalmobilvipjogja/backend/internal/seed"
)

func setupTestEnv(t *testing.T) (*repository.Repo, *auth.Manager, *APIHandler, *AdminHandler, chi.Router) {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	cfg := config.Config{
		UploadDir:     t.TempDir(),
		SeedMediaDir:  t.TempDir(),
		AdminEmail:    "admin@test.local",
		AdminPassword: "secret-password",
		AdminName:     "Test Admin",
		SessionTTLHrs: 24,
	}
	repo := repository.New(conn)
	if err := seed.Run(context.Background(), conn, repo, cfg); err != nil {
		t.Fatalf("seed failed: %v", err)
	}
	// Verify seed idempotency
	if err := seed.Run(context.Background(), conn, repo, cfg); err != nil {
		t.Fatalf("second seed failed: %v", err)
	}

	authMgr := auth.NewManager(conn, false, 24)
	api := NewAPIHandler(repo)
	adm := NewAdminHandler(repo, authMgr, api, cfg)

	r := chi.NewRouter()
	r.Get("/healthz", api.Health)
	r.Get("/api/v1/bootstrap", api.Bootstrap)
	r.Get("/api/v1/fleet", api.Fleet)
	r.Post("/api/v1/leads", api.CreateLead)
	r.Get("/admin/login", adm.LoginPage)
	r.Post("/admin/login", adm.LoginSubmit)
	r.Group(func(pr chi.Router) {
		pr.Use(authMgr.RequireAuth)
		pr.Get("/admin", adm.Dashboard)
		pr.Post("/admin/settings", adm.SettingsSave)
	})
	return repo, authMgr, api, adm, r
}

func TestBootstrapAndSeasonalPricingToggle(t *testing.T) {
	repo, _, _, _, r := setupTestEnv(t)

	// Regular pricing
	req := httptest.NewRequest(http.MethodGet, "/api/v1/bootstrap", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var boot models.BootstrapResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &boot); err != nil {
		t.Fatalf("decode bootstrap: %v", err)
	}
	if len(boot.Fleet) != 8 {
		t.Fatalf("expected 8 featured active fleet items, got %d", len(boot.Fleet))
	}
	if len(boot.Features) != 5 {
		t.Fatalf("expected 5 home features, got %d", len(boot.Features))
	}
	if len(boot.Destinations) != 13 {
		t.Fatalf("expected 13 destinations, got %d", len(boot.Destinations))
	}

	var rebornBefore int
	for _, f := range boot.Fleet {
		if f.Slug == "innova-reborn" {
			rebornBefore = f.EffectivePrice12H
		}
	}
	if rebornBefore != 800000 {
		t.Fatalf("expected Innova Reborn regular price 800000, got %d", rebornBefore)
	}

	// Enable seasonal pricing
	site, _ := repo.GetSiteSettings(context.Background())
	site.SeasonalPricingActive = true
	if err := repo.UpdateSiteSettings(context.Background(), site); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/fleet", nil)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	var fleetResp struct {
		Seasonal bool               `json:"seasonal_pricing_active"`
		Items    []models.FleetItem `json:"items"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &fleetResp); err != nil {
		t.Fatalf("decode fleet: %v", err)
	}
	if !fleetResp.Seasonal {
		t.Fatal("expected seasonal_pricing_active=true")
	}
	for _, f := range fleetResp.Items {
		if f.Slug == "innova-reborn" && f.EffectivePrice12H != 900000 {
			t.Fatalf("expected seasonal Innova Reborn 900000, got %d", f.EffectivePrice12H)
		}
	}
}

func TestAdminAuthAndCSRF(t *testing.T) {
	_, _, _, _, r := setupTestEnv(t)

	// Unauthenticated access redirects to /admin/login
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/login" {
		t.Fatalf("expected 303 -> /admin/login, got %d -> %s", rec.Code, rec.Header().Get("Location"))
	}

	// Login success
	form := url.Values{"email": {"admin@test.local"}, "password": {"secret-password"}}
	loginReq := httptest.NewRequest(http.MethodPost, "/admin/login", strings.NewReader(form.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusSeeOther {
		t.Fatalf("expected 303 after login, got %d", loginRec.Code)
	}
	cookies := loginRec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected session cookie")
	}

	// Authenticated GET /admin works
	dashReq := httptest.NewRequest(http.MethodGet, "/admin", nil)
	dashReq.AddCookie(cookies[0])
	dashRec := httptest.NewRecorder()
	r.ServeHTTP(dashRec, dashReq)
	if dashRec.Code != http.StatusOK || !strings.Contains(dashRec.Body.String(), "Dashboard CMS") {
		t.Fatalf("expected 200 Dashboard CMS, got %d", dashRec.Code)
	}

	// POST /admin/settings without CSRF fails with 403
	saveReq := httptest.NewRequest(http.MethodPost, "/admin/settings", strings.NewReader("brand_name=Hack"))
	saveReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	saveReq.AddCookie(cookies[0])
	saveRec := httptest.NewRecorder()
	r.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on missing CSRF, got %d", saveRec.Code)
	}
}

func TestCreateLeadAndUploadValidation(t *testing.T) {
	_, _, _, _, r := setupTestEnv(t)

	body := `{"source_type":"fleet","item_label":"All New Alphard","customer_name":"Budi","customer_phone":"081234567890","travel_date":"2026-12-30","duration_label":"12 Jam","pickup_location":"YIA"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/leads", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	wa, _ := resp["whatsapp_url"].(string)
	if !strings.HasPrefix(wa, "https://wa.me/6281329380064?text=") {
		t.Fatalf("unexpected whatsapp_url: %s", wa)
	}

	// Upload rejects plain text
	if _, err := media.SaveUploadedImage(bytes.NewReader([]byte("not an image")), t.TempDir()); err == nil {
		t.Fatal("expected error when uploading non-image file")
	}
}
