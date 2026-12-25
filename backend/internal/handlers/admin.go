package handlers

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"rentalmobilvipjogja/backend/internal/auth"
	"rentalmobilvipjogja/backend/internal/config"
	"rentalmobilvipjogja/backend/internal/media"
	"rentalmobilvipjogja/backend/internal/models"
	"rentalmobilvipjogja/backend/internal/repository"
	"rentalmobilvipjogja/backend/internal/templates"
)

type AdminHandler struct {
	repo *repository.Repo
	auth *auth.Manager
	api  *APIHandler
	cfg  config.Config
}

func NewAdminHandler(repo *repository.Repo, authMgr *auth.Manager, api *APIHandler, cfg config.Config) *AdminHandler {
	return &AdminHandler{repo: repo, auth: authMgr, api: api, cfg: cfg}
}

func flash(r *http.Request) (string, string) {
	if m := r.URL.Query().Get("ok"); m != "" {
		return m, "success"
	}
	if m := r.URL.Query().Get("err"); m != "" {
		return m, "error"
	}
	return "", ""
}

func redirOK(w http.ResponseWriter, r *http.Request, path, msg string) {
	http.Redirect(w, r, path+"?ok="+msg, http.StatusSeeOther)
}

func redirErr(w http.ResponseWriter, r *http.Request, path, msg string) {
	http.Redirect(w, r, path+"?err="+msg, http.StatusSeeOther)
}

func (h *AdminHandler) requireCSRF(w http.ResponseWriter, r *http.Request) (*models.Session, bool) {
	sess := auth.SessionFromContext(r.Context())
	if !auth.VerifyCSRF(r, sess) {
		http.Error(w, "Token keamanan (CSRF) tidak valid. Muat ulang halaman.", http.StatusForbidden)
		return nil, false
	}
	return sess, true
}

func parseInt(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func splitNonEmptyLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

// --- Auth ---

func (h *AdminHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" {
		if _, err := h.auth.GetSession(r.Context(), c.Value); err == nil {
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
	}
	_ = templates.LoginPage("").Render(r.Context(), w)
}

func (h *AdminHandler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	user, err := h.repo.GetAdminByEmail(r.Context(), email)
	if err != nil || !auth.CheckPassword(user.PasswordHash, password) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = templates.LoginPage("Email atau password salah.").Render(r.Context(), w)
		return
	}

	sess, err := h.auth.CreateSession(r.Context(), user.ID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = templates.LoginPage("Gagal membuat sesi login.").Render(r.Context(), w)
		return
	}
	h.auth.SetCookie(w, sess.ID)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil && c.Value != "" {
		_ = h.auth.DeleteSession(r.Context(), c.Value)
	}
	h.auth.ClearCookie(w)
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// --- Dashboard ---

func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	stats, _ := h.repo.GetDashboardStats(r.Context())
	site, _ := h.repo.GetSiteSettings(r.Context())
	leads, _ := h.repo.ListLeads(r.Context(), 8)
	fm, fk := flash(r)
	_ = templates.DashboardPage(stats, site, leads, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

// --- Settings ---

func (h *AdminHandler) SettingsPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	site, _ := h.repo.GetSiteSettings(r.Context())
	fm, fk := flash(r)
	_ = templates.SettingsPage(site, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) SettingsSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	s := models.SiteSettings{
		BrandName:             strings.TrimSpace(r.FormValue("brand_name")),
		Tagline:               strings.TrimSpace(r.FormValue("tagline")),
		HeroTitle:             strings.TrimSpace(r.FormValue("hero_title")),
		HeroSubtitle:          strings.TrimSpace(r.FormValue("hero_subtitle")),
		IntroHeading:          strings.TrimSpace(r.FormValue("intro_heading")),
		IntroBody:             strings.TrimSpace(r.FormValue("intro_body")),
		CTAHeading:            strings.TrimSpace(r.FormValue("cta_heading")),
		CTAButtonLabel:        strings.TrimSpace(r.FormValue("cta_button_label")),
		FoundedYear:           strings.TrimSpace(r.FormValue("founded_year")),
		PhonePrimary:          strings.TrimSpace(r.FormValue("phone_primary")),
		PhoneSecondary:        strings.TrimSpace(r.FormValue("phone_secondary")),
		WhatsAppNumber:        strings.TrimLeft(strings.TrimSpace(r.FormValue("whatsapp_number")), "+"),
		Email:                 strings.TrimSpace(r.FormValue("email")),
		Address:               strings.TrimSpace(r.FormValue("address")),
		MapsEmbedURL:          strings.TrimSpace(r.FormValue("maps_embed_url")),
		MapsLinkURL:           strings.TrimSpace(r.FormValue("maps_link_url")),
		InstagramURL:          strings.TrimSpace(r.FormValue("instagram_url")),
		FacebookURL:           strings.TrimSpace(r.FormValue("facebook_url")),
		BankName:              strings.TrimSpace(r.FormValue("bank_name")),
		BankAccountNo:         strings.TrimSpace(r.FormValue("bank_account_no")),
		BankAccountHolder:     strings.TrimSpace(r.FormValue("bank_account_holder")),
		LogoURL:               strings.TrimSpace(r.FormValue("logo_url")),
		HeroImageURL:          strings.TrimSpace(r.FormValue("hero_image_url")),
		SeasonalBannerActive:  r.FormValue("seasonal_banner_active") == "1",
		SeasonalBannerText:    strings.TrimSpace(r.FormValue("seasonal_banner_text")),
		SeasonalPricingActive: r.FormValue("seasonal_pricing_active") == "1",
		AboutIntro:            strings.TrimSpace(r.FormValue("about_intro")),
		AboutClosing:          strings.TrimSpace(r.FormValue("about_closing")),
		AboutGuarantee:        strings.TrimSpace(r.FormValue("about_guarantee")),
	}
	if !media.IsValidImageURL(s.LogoURL) || !media.IsValidImageURL(s.HeroImageURL) {
		redirErr(w, r, "/admin/settings", "URL gambar tidak valid")
		return
	}
	if err := h.repo.UpdateSiteSettings(r.Context(), s); err != nil {
		redirErr(w, r, "/admin/settings", "Gagal menyimpan pengaturan")
		return
	}
	h.api.BumpVersion()
	redirOK(w, r, "/admin/settings", "Pengaturan berhasil disimpan dan langsung aktif di website.")
}

// --- Fleet ---

func (h *AdminHandler) FleetPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	site, _ := h.repo.GetSiteSettings(r.Context())
	items, _ := h.repo.ListFleet(r.Context(), false, "", false, site.SeasonalPricingActive)
	transfers, _ := h.repo.ListAirportTransfers(r.Context(), false)

	var edit *models.FleetItem
	if eid := parseInt(r.URL.Query().Get("edit")); eid > 0 {
		if f, err := h.repo.GetFleet(r.Context(), eid); err == nil {
			edit = &f
		}
	}
	fm, fk := flash(r)
	_ = templates.FleetPage(items, transfers, edit, site.SeasonalPricingActive, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) FleetSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	f := models.FleetItem{
		ID:               parseInt(r.FormValue("id")),
		Slug:             strings.TrimSpace(r.FormValue("slug")),
		Name:             strings.TrimSpace(r.FormValue("name")),
		Category:         strings.TrimSpace(r.FormValue("category")),
		Subtitle:         strings.TrimSpace(r.FormValue("subtitle")),
		Seats:            parseInt(r.FormValue("seats")),
		Transmission:     strings.TrimSpace(r.FormValue("transmission")),
		YearLabel:        strings.TrimSpace(r.FormValue("year_label")),
		Price12H:         parseInt(r.FormValue("price_12h")),
		Price24H:         parseInt(r.FormValue("price_24h")),
		SeasonalPrice12H: parseInt(r.FormValue("seasonal_price_12h")),
		PriceNote:        strings.TrimSpace(r.FormValue("price_note")),
		IncludesText:     strings.TrimSpace(r.FormValue("includes_text")),
		ExcludesText:     strings.TrimSpace(r.FormValue("excludes_text")),
		ImageURL:         strings.TrimSpace(r.FormValue("image_url")),
		IsFeatured:       r.FormValue("is_featured") == "1",
		IsActive:         r.FormValue("is_active") == "1",
		SortOrder:        parseInt(r.FormValue("sort_order")),
	}
	if f.Name == "" {
		redirErr(w, r, "/admin/fleet", "Nama kendaraan wajib diisi")
		return
	}
	if !media.IsValidImageURL(f.ImageURL) {
		redirErr(w, r, "/admin/fleet", "URL foto tidak valid")
		return
	}
	var err error
	if f.ID > 0 {
		err = h.repo.UpdateFleet(r.Context(), f)
	} else {
		_, err = h.repo.CreateFleet(r.Context(), f)
	}
	if err != nil {
		redirErr(w, r, "/admin/fleet", "Gagal menyimpan unit: pastikan slug tidak duplikat")
		return
	}
	h.api.BumpVersion()
	redirOK(w, r, "/admin/fleet", "Unit armada berhasil disimpan.")
}

func (h *AdminHandler) FleetQuickPrice(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	id := parseInt(r.FormValue("id"))
	p12 := parseInt(r.FormValue("price_12h"))
	sp12 := parseInt(r.FormValue("seasonal_price_12h"))
	if id <= 0 {
		redirErr(w, r, "/admin/fleet", "ID armada tidak valid")
		return
	}
	if err := h.repo.UpdateFleetQuickPrice(r.Context(), id, p12, sp12); err != nil {
		redirErr(w, r, "/admin/fleet", "Gagal memperbarui harga")
		return
	}
	h.api.BumpVersion()
	redirOK(w, r, "/admin/fleet", "Harga unit diperbarui.")
}

func (h *AdminHandler) FleetDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteFleet(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/fleet", "Unit armada dihapus.")
}

func (h *AdminHandler) AirportSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	a := models.AirportTransfer{
		Code:        strings.ToUpper(strings.TrimSpace(r.FormValue("code"))),
		RouteLabel:  strings.TrimSpace(r.FormValue("route_label")),
		PriceOneWay: parseInt(r.FormValue("price_one_way")),
		Notes:       strings.TrimSpace(r.FormValue("notes")),
		IsActive:    r.FormValue("is_active") == "1",
		SortOrder:   10,
	}
	if a.Code == "" || a.RouteLabel == "" {
		redirErr(w, r, "/admin/fleet", "Kode & rute wajib diisi")
		return
	}
	_ = h.repo.SaveAirportTransfer(r.Context(), a)
	h.api.BumpVersion()
	redirOK(w, r, "/admin/fleet", "Tarif Airport Transfer ditambahkan.")
}

func (h *AdminHandler) AirportDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteAirportTransfer(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/fleet", "Tarif Airport Transfer dihapus.")
}

// --- Packages ---

func (h *AdminHandler) PackagesPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	pkgs, _ := h.repo.ListPackages(r.Context(), false)
	var edit *models.TourPackage
	if eid := parseInt(r.URL.Query().Get("edit")); eid > 0 {
		if p, err := h.repo.GetPackageByID(r.Context(), eid); err == nil {
			edit = &p
		}
	}
	fm, fk := flash(r)
	_ = templates.PackagesPage(pkgs, edit, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func parseTiersText(s string) []models.PackagePriceTier {
	var tiers []models.PackagePriceTier
	for _, line := range splitNonEmptyLines(s) {
		parts := strings.Split(line, "|")
		if len(parts) < 2 {
			continue
		}
		pax := parseInt(parts[0])
		price := parseInt(parts[1])
		label := fmt.Sprintf("%d pax", pax)
		if len(parts) >= 3 && strings.TrimSpace(parts[2]) != "" {
			label = strings.TrimSpace(parts[2])
		}
		if pax > 0 && price > 0 {
			tiers = append(tiers, models.PackagePriceTier{PaxCount: pax, PricePerPax: price, Label: label})
		}
	}
	return tiers
}

func parseItineraryText(s string) []models.PackageItinerary {
	var days []models.PackageItinerary
	var cur *models.PackageItinerary
	for _, line := range splitNonEmptyLines(s) {
		if strings.HasPrefix(line, "#") {
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			days = append(days, models.PackageItinerary{
				DayNumber: len(days) + 1,
				DayTitle:  title,
				Items:     []string{},
			})
			cur = &days[len(days)-1]
			continue
		}
		if cur == nil {
			days = append(days, models.PackageItinerary{DayNumber: 1, DayTitle: "Hari 1", Items: []string{}})
			cur = &days[len(days)-1]
		}
		cur.Items = append(cur.Items, line)
	}
	return days
}

func (h *AdminHandler) PackageSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	p := models.TourPackage{
		ID:            parseInt(r.FormValue("id")),
		Slug:          strings.TrimSpace(r.FormValue("slug")),
		Title:         strings.TrimSpace(r.FormValue("title")),
		DurationLabel: strings.TrimSpace(r.FormValue("duration_label")),
		Summary:       strings.TrimSpace(r.FormValue("summary")),
		Includes:      splitNonEmptyLines(r.FormValue("includes_lines")),
		Excludes:      splitNonEmptyLines(r.FormValue("excludes_lines")),
		ImageURL:      strings.TrimSpace(r.FormValue("image_url")),
		IsActive:      r.FormValue("is_active") == "1",
		SortOrder:     parseInt(r.FormValue("sort_order")),
		Itineraries:   parseItineraryText(r.FormValue("itinerary_text")),
		PriceTiers:    parseTiersText(r.FormValue("tiers_lines")),
	}
	if p.Title == "" || p.DurationLabel == "" {
		redirErr(w, r, "/admin/packages", "Judul & durasi paket wajib diisi")
		return
	}
	if _, err := h.repo.SavePackage(r.Context(), p); err != nil {
		redirErr(w, r, "/admin/packages", "Gagal menyimpan paket wisata")
		return
	}
	h.api.BumpVersion()
	redirOK(w, r, "/admin/packages", "Paket wisata berhasil disimpan.")
}

func (h *AdminHandler) PackageDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeletePackage(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/packages", "Paket wisata dihapus.")
}

// --- Destinations ---

func (h *AdminHandler) DestinationsPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	items, _ := h.repo.ListDestinations(r.Context())
	fm, fk := flash(r)
	_ = templates.DestinationsPage(items, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) DestinationSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	d := models.Destination{
		Name:       strings.TrimSpace(r.FormValue("name")),
		Category:   strings.TrimSpace(r.FormValue("category")),
		ImageURL:   strings.TrimSpace(r.FormValue("image_url")),
		IsFeatured: r.FormValue("is_featured") == "1",
		SortOrder:  parseInt(r.FormValue("sort_order")),
	}
	if d.Name == "" {
		redirErr(w, r, "/admin/destinations", "Nama destinasi wajib diisi")
		return
	}
	_ = h.repo.SaveDestination(r.Context(), d)
	h.api.BumpVersion()
	redirOK(w, r, "/admin/destinations", "Destinasi ditambahkan.")
}

func (h *AdminHandler) DestinationDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteDestination(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/destinations", "Destinasi dihapus.")
}

// --- Features ---

func (h *AdminHandler) FeaturesPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	items, _ := h.repo.ListFeatures(r.Context(), false)
	fm, fk := flash(r)
	_ = templates.FeaturesPage(items, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) FeatureSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	f := models.Feature{
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: strings.TrimSpace(r.FormValue("description")),
		IconName:    "shield",
		ShowOnHome:  r.FormValue("show_on_home") == "1",
		SortOrder:   parseInt(r.FormValue("sort_order")),
	}
	if f.Title == "" || f.Description == "" {
		redirErr(w, r, "/admin/features", "Judul & deskripsi wajib diisi")
		return
	}
	_ = h.repo.SaveFeature(r.Context(), f)
	h.api.BumpVersion()
	redirOK(w, r, "/admin/features", "Keunggulan ditambahkan.")
}

func (h *AdminHandler) FeatureDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteFeature(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/features", "Keunggulan dihapus.")
}

// --- Testimonials ---

func (h *AdminHandler) TestimonialsPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	items, _ := h.repo.ListTestimonials(r.Context(), false)
	fm, fk := flash(r)
	_ = templates.TestimonialsPage(items, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) TestimonialSave(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	t := models.Testimonial{
		CustomerName: strings.TrimSpace(r.FormValue("customer_name")),
		CustomerRole: strings.TrimSpace(r.FormValue("customer_role")),
		Rating:       parseInt(r.FormValue("rating")),
		Quote:        strings.TrimSpace(r.FormValue("quote")),
		IsActive:     r.FormValue("is_active") == "1",
		SortOrder:    10,
	}
	if t.CustomerName == "" || t.Quote == "" {
		redirErr(w, r, "/admin/testimonials", "Nama & ulasan wajib diisi")
		return
	}
	_ = h.repo.SaveTestimonial(r.Context(), t)
	h.api.BumpVersion()
	redirOK(w, r, "/admin/testimonials", "Testimoni ditambahkan.")
}

func (h *AdminHandler) TestimonialToggle(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	id := parseInt(r.FormValue("id"))
	items, _ := h.repo.ListTestimonials(r.Context(), false)
	for _, t := range items {
		if t.ID == id {
			t.IsActive = !t.IsActive
			_ = h.repo.SaveTestimonial(r.Context(), t)
			break
		}
	}
	h.api.BumpVersion()
	redirOK(w, r, "/admin/testimonials", "Status testimoni diperbarui.")
}

func (h *AdminHandler) TestimonialDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteTestimonial(r.Context(), parseInt(r.FormValue("id")))
	h.api.BumpVersion()
	redirOK(w, r, "/admin/testimonials", "Testimoni dihapus.")
}

// --- Leads ---

func (h *AdminHandler) LeadsPage(w http.ResponseWriter, r *http.Request) {
	sess := auth.SessionFromContext(r.Context())
	leads, _ := h.repo.ListLeads(r.Context(), 300)
	fm, fk := flash(r)
	_ = templates.LeadsPage(leads, sess.CSRFToken, sess.User.Name, fm, fk).Render(r.Context(), w)
}

func (h *AdminHandler) LeadStatusUpdate(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	id := parseInt(r.FormValue("id"))
	status := strings.TrimSpace(r.FormValue("status"))
	if err := h.repo.UpdateLeadStatus(r.Context(), id, status); err != nil {
		redirErr(w, r, "/admin/leads", "Status tidak valid")
		return
	}
	redirOK(w, r, "/admin/leads", "Status lead diperbarui.")
}

func (h *AdminHandler) LeadDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	_ = r.ParseForm()
	_ = h.repo.DeleteLead(r.Context(), parseInt(r.FormValue("id")))
	redirOK(w, r, "/admin/leads", "Lead dihapus.")
}

func (h *AdminHandler) LeadsExportCSV(w http.ResponseWriter, r *http.Request) {
	leads, err := h.repo.ListLeads(r.Context(), 5000)
	if err != nil {
		http.Error(w, "gagal export CSV", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="leads-agnibtrans.csv"`)
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"ID", "Waktu", "Sumber", "Item", "Nama", "WhatsApp", "Tanggal", "Durasi", "Jemput", "Catatan", "Status"})
	for _, l := range leads {
		_ = cw.Write([]string{
			strconv.Itoa(l.ID), l.CreatedAt, l.SourceType, l.ItemLabel,
			l.CustomerName, l.CustomerPhone, l.TravelDate, l.DurationLabel,
			l.PickupLocation, l.Notes, l.Status,
		})
	}
	cw.Flush()
}

// --- Upload ---

func (h *AdminHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireCSRF(w, r); !ok {
		return
	}
	if err := r.ParseMultipartForm(media.MaxUploadBytes + (1 << 20)); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "ukuran file terlalu besar (maks 5 MB)"})
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "file tidak ditemukan"})
		return
	}
	defer file.Close()

	urlPath, err := media.SaveUploadedImage(file, h.cfg.UploadDir)
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"url": urlPath})
}
