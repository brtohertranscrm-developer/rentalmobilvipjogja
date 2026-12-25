package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"rentalmobilvipjogja/backend/internal/auth"
	"rentalmobilvipjogja/backend/internal/config"
	"rentalmobilvipjogja/backend/internal/db"
	"rentalmobilvipjogja/backend/internal/handlers"
	"rentalmobilvipjogja/backend/internal/repository"
	"rentalmobilvipjogja/backend/internal/seed"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	repo := repository.New(conn)
	if cfg.AutoSeed {
		if err := seed.Run(context.Background(), conn, repo, cfg); err != nil {
			log.Fatalf("auto seed: %v", err)
		}
	}

	authMgr := auth.NewManager(conn, cfg.CookieSecure, cfg.SessionTTLHrs)
	authMgr.PurgeExpired(context.Background())

	api := handlers.NewAPIHandler(repo)
	admin := handlers.NewAdminHandler(repo, authMgr, api, cfg)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(securityHeaders)
	r.Use(corsMiddleware(cfg.AllowedOrigins))

	// Healthcheck
	r.Get("/healthz", api.Health)

	// Static uploads & admin CSS
	_ = os.MkdirAll(cfg.UploadDir, 0o755)
	uploadsFS := http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadDir)))
	r.Handle("/uploads/*", cacheStatic(uploadsFS, 86400*7))

	staticDir := filepath.Join(".", "static")
	r.Handle("/admin/static/*", http.StripPrefix("/admin/static/", http.FileServer(http.Dir(staticDir))))

	// Public REST API
	r.Route("/api/v1", func(ar chi.Router) {
		ar.Get("/bootstrap", api.Bootstrap)
		ar.Get("/site", api.Site)
		ar.Get("/fleet", api.Fleet)
		ar.Get("/packages", api.Packages)
		ar.Get("/packages/{slug}", api.PackageBySlug)
		ar.Get("/destinations", api.Destinations)
		ar.Get("/features", api.Features)
		ar.Get("/testimonials", api.Testimonials)
		ar.Post("/leads", api.CreateLead)
	})

	// Admin CMS
	r.Route("/admin", func(adm chi.Router) {
		adm.Get("/login", admin.LoginPage)
		adm.Post("/login", admin.LoginSubmit)
		adm.Post("/logout", admin.Logout)

		adm.Group(func(pr chi.Router) {
			pr.Use(authMgr.RequireAuth)
			pr.Get("/", admin.Dashboard)
			pr.Get("/settings", admin.SettingsPage)
			pr.Post("/settings", admin.SettingsSave)

			pr.Get("/fleet", admin.FleetPage)
			pr.Post("/fleet/save", admin.FleetSave)
			pr.Post("/fleet/quick-price", admin.FleetQuickPrice)
			pr.Post("/fleet/delete", admin.FleetDelete)
			pr.Post("/airport-transfers/save", admin.AirportSave)
			pr.Post("/airport-transfers/delete", admin.AirportDelete)

			pr.Get("/packages", admin.PackagesPage)
			pr.Post("/packages/save", admin.PackageSave)
			pr.Post("/packages/delete", admin.PackageDelete)

			pr.Get("/destinations", admin.DestinationsPage)
			pr.Post("/destinations/save", admin.DestinationSave)
			pr.Post("/destinations/delete", admin.DestinationDelete)

			pr.Get("/features", admin.FeaturesPage)
			pr.Post("/features/save", admin.FeatureSave)
			pr.Post("/features/delete", admin.FeatureDelete)

			pr.Get("/testimonials", admin.TestimonialsPage)
			pr.Post("/testimonials/save", admin.TestimonialSave)
			pr.Post("/testimonials/toggle", admin.TestimonialToggle)
			pr.Post("/testimonials/delete", admin.TestimonialDelete)

			pr.Get("/leads", admin.LeadsPage)
			pr.Post("/leads/status", admin.LeadStatusUpdate)
			pr.Post("/leads/delete", admin.LeadDelete)
			pr.Get("/leads/export.csv", admin.LeadsExportCSV)

			pr.Post("/upload", admin.UploadImage)
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Agni B Trans Go Backend & CMS listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func cacheStatic(next http.Handler, maxAgeSec int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age="+strconvItoa(maxAgeSec))
		next.ServeHTTP(w, r)
	})
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [16]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func corsMiddleware(allowed []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && (slices.Contains(allowed, "*") || slices.Contains(allowed, origin)) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
