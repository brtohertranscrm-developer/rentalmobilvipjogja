package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"rentalmobilvipjogja/backend/internal/models"
)

type Repo struct {
	db *sql.DB
}

func New(db *sql.DB) *Repo {
	return &Repo{db: db}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// --- Admin Users ---

func (r *Repo) GetAdminByEmail(ctx context.Context, email string) (*models.AdminUser, error) {
	var u models.AdminUser
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, name, password_hash, role, created_at FROM admin_users WHERE lower(email) = lower(?)`,
		strings.TrimSpace(email),
	).Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) CountAdminUsers(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_users`).Scan(&n)
	return n, err
}

func (r *Repo) UpsertAdminUser(ctx context.Context, email, name, hash, role string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO admin_users (email, name, password_hash, role)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(email) DO NOTHING
	`, strings.TrimSpace(strings.ToLower(email)), name, hash, role)
	return err
}

// --- Dashboard Stats ---

func (r *Repo) GetDashboardStats(ctx context.Context) (models.DashboardStats, error) {
	var st models.DashboardStats
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(is_active),0) FROM fleet_items`).Scan(&st.TotalFleet, &st.ActiveFleet)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(is_active),0) FROM tour_packages`).Scan(&st.TotalPackages, &st.ActivePackages)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM leads`).Scan(&st.TotalLeads)
	since := time.Now().UTC().AddDate(0, 0, -7).Format(time.RFC3339)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM leads WHERE created_at >= ?`, since).Scan(&st.LeadsLast7Days)
	var sp int
	_ = r.db.QueryRowContext(ctx, `SELECT seasonal_pricing_active FROM site_settings WHERE id = 1`).Scan(&sp)
	st.SeasonalActive = sp == 1
	return st, nil
}

// --- Site Settings ---

func (r *Repo) GetSiteSettings(ctx context.Context) (models.SiteSettings, error) {
	var s models.SiteSettings
	var bannerActive, seasonalActive int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, brand_name, tagline, hero_title, hero_subtitle, intro_heading, intro_body,
		       cta_heading, cta_button_label, founded_year, phone_primary, phone_secondary,
		       whatsapp_number, email, address, maps_embed_url, maps_link_url,
		       instagram_url, facebook_url, bank_name, bank_account_no, bank_account_holder,
		       logo_url, hero_image_url, seasonal_banner_active, seasonal_banner_text,
		       seasonal_pricing_active, about_intro, about_closing, about_guarantee, updated_at
		FROM site_settings WHERE id = 1
	`).Scan(
		&s.ID, &s.BrandName, &s.Tagline, &s.HeroTitle, &s.HeroSubtitle, &s.IntroHeading, &s.IntroBody,
		&s.CTAHeading, &s.CTAButtonLabel, &s.FoundedYear, &s.PhonePrimary, &s.PhoneSecondary,
		&s.WhatsAppNumber, &s.Email, &s.Address, &s.MapsEmbedURL, &s.MapsLinkURL,
		&s.InstagramURL, &s.FacebookURL, &s.BankName, &s.BankAccountNo, &s.BankAccountHolder,
		&s.LogoURL, &s.HeroImageURL, &bannerActive, &s.SeasonalBannerText,
		&seasonalActive, &s.AboutIntro, &s.AboutClosing, &s.AboutGuarantee, &s.UpdatedAt,
	)
	s.SeasonalBannerActive = bannerActive == 1
	s.SeasonalPricingActive = seasonalActive == 1
	return s, err
}

func (r *Repo) UpdateSiteSettings(ctx context.Context, s models.SiteSettings) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE site_settings SET
			brand_name = ?, tagline = ?, hero_title = ?, hero_subtitle = ?,
			intro_heading = ?, intro_body = ?, cta_heading = ?, cta_button_label = ?,
			founded_year = ?, phone_primary = ?, phone_secondary = ?, whatsapp_number = ?,
			email = ?, address = ?, maps_embed_url = ?, maps_link_url = ?,
			instagram_url = ?, facebook_url = ?, bank_name = ?, bank_account_no = ?,
			bank_account_holder = ?, logo_url = ?, hero_image_url = ?,
			seasonal_banner_active = ?, seasonal_banner_text = ?, seasonal_pricing_active = ?,
			about_intro = ?, about_closing = ?, about_guarantee = ?, updated_at = ?
		WHERE id = 1
	`,
		s.BrandName, s.Tagline, s.HeroTitle, s.HeroSubtitle,
		s.IntroHeading, s.IntroBody, s.CTAHeading, s.CTAButtonLabel,
		s.FoundedYear, s.PhonePrimary, s.PhoneSecondary, s.WhatsAppNumber,
		s.Email, s.Address, s.MapsEmbedURL, s.MapsLinkURL,
		s.InstagramURL, s.FacebookURL, s.BankName, s.BankAccountNo,
		s.BankAccountHolder, s.LogoURL, s.HeroImageURL,
		b2i(s.SeasonalBannerActive), s.SeasonalBannerText, b2i(s.SeasonalPricingActive),
		s.AboutIntro, s.AboutClosing, s.AboutGuarantee, nowISO(),
	)
	return err
}

// --- Fleet Items ---

func (r *Repo) ListFleet(ctx context.Context, activeOnly bool, category string, featuredOnly bool, seasonalPricingActive bool) ([]models.FleetItem, error) {
	query := `
		SELECT id, slug, name, category, subtitle, seats, transmission, year_label,
		       price_12h, price_24h, seasonal_price_12h, price_note, includes_text, excludes_text,
		       image_url, is_featured, is_active, sort_order, updated_at
		FROM fleet_items WHERE 1=1
	`
	var args []any
	if activeOnly {
		query += ` AND is_active = 1`
	}
	if strings.TrimSpace(category) != "" && category != "all" {
		query += ` AND lower(category) = lower(?)`
		args = append(args, category)
	}
	if featuredOnly {
		query += ` AND is_featured = 1`
	}
	query += ` ORDER BY sort_order ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.FleetItem
	for rows.Next() {
		var f models.FleetItem
		var feat, act int
		if err := rows.Scan(
			&f.ID, &f.Slug, &f.Name, &f.Category, &f.Subtitle, &f.Seats, &f.Transmission, &f.YearLabel,
			&f.Price12H, &f.Price24H, &f.SeasonalPrice12H, &f.PriceNote, &f.IncludesText, &f.ExcludesText,
			&f.ImageURL, &feat, &act, &f.SortOrder, &f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		f.IsFeatured = feat == 1
		f.IsActive = act == 1
		if seasonalPricingActive && f.SeasonalPrice12H > 0 {
			f.EffectivePrice12H = f.SeasonalPrice12H
			f.IsSeasonalPrice = true
		} else {
			f.EffectivePrice12H = f.Price12H
			f.IsSeasonalPrice = false
		}
		items = append(items, f)
	}
	if items == nil {
		items = []models.FleetItem{}
	}
	return items, rows.Err()
}

func (r *Repo) GetFleet(ctx context.Context, id int) (models.FleetItem, error) {
	var f models.FleetItem
	var feat, act int
	err := r.db.QueryRowContext(ctx, `
		SELECT id, slug, name, category, subtitle, seats, transmission, year_label,
		       price_12h, price_24h, seasonal_price_12h, price_note, includes_text, excludes_text,
		       image_url, is_featured, is_active, sort_order, updated_at
		FROM fleet_items WHERE id = ?
	`, id).Scan(
		&f.ID, &f.Slug, &f.Name, &f.Category, &f.Subtitle, &f.Seats, &f.Transmission, &f.YearLabel,
		&f.Price12H, &f.Price24H, &f.SeasonalPrice12H, &f.PriceNote, &f.IncludesText, &f.ExcludesText,
		&f.ImageURL, &feat, &act, &f.SortOrder, &f.UpdatedAt,
	)
	f.IsFeatured = feat == 1
	f.IsActive = act == 1
	f.EffectivePrice12H = f.Price12H
	return f, err
}

func (r *Repo) CreateFleet(ctx context.Context, f models.FleetItem) (int, error) {
	if f.Slug == "" {
		f.Slug = Slugify(f.Name)
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO fleet_items (slug, name, category, subtitle, seats, transmission, year_label,
			price_12h, price_24h, seasonal_price_12h, price_note, includes_text, excludes_text,
			image_url, is_featured, is_active, sort_order, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		f.Slug, f.Name, f.Category, f.Subtitle, f.Seats, f.Transmission, f.YearLabel,
		f.Price12H, f.Price24H, f.SeasonalPrice12H, f.PriceNote, f.IncludesText, f.ExcludesText,
		f.ImageURL, b2i(f.IsFeatured), b2i(f.IsActive), f.SortOrder, nowISO(),
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func (r *Repo) UpdateFleet(ctx context.Context, f models.FleetItem) error {
	if f.Slug == "" {
		f.Slug = Slugify(f.Name)
	}
	_, err := r.db.ExecContext(ctx, `
		UPDATE fleet_items SET
			slug = ?, name = ?, category = ?, subtitle = ?, seats = ?, transmission = ?,
			year_label = ?, price_12h = ?, price_24h = ?, seasonal_price_12h = ?,
			price_note = ?, includes_text = ?, excludes_text = ?, image_url = ?,
			is_featured = ?, is_active = ?, sort_order = ?, updated_at = ?
		WHERE id = ?
	`,
		f.Slug, f.Name, f.Category, f.Subtitle, f.Seats, f.Transmission,
		f.YearLabel, f.Price12H, f.Price24H, f.SeasonalPrice12H,
		f.PriceNote, f.IncludesText, f.ExcludesText, f.ImageURL,
		b2i(f.IsFeatured), b2i(f.IsActive), f.SortOrder, nowISO(), f.ID,
	)
	return err
}

func (r *Repo) UpdateFleetQuickPrice(ctx context.Context, id, price12h, seasonalPrice12h int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE fleet_items SET price_12h = ?, seasonal_price_12h = ?, updated_at = ? WHERE id = ?`,
		price12h, seasonalPrice12h, nowISO(), id,
	)
	return err
}

func (r *Repo) DeleteFleet(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM fleet_items WHERE id = ?`, id)
	return err
}

// --- Airport Transfers ---

func (r *Repo) ListAirportTransfers(ctx context.Context, activeOnly bool) ([]models.AirportTransfer, error) {
	q := `SELECT id, code, route_label, price_one_way, notes, is_active, sort_order FROM airport_transfers`
	if activeOnly {
		q += ` WHERE is_active = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.AirportTransfer
	for rows.Next() {
		var a models.AirportTransfer
		var act int
		if err := rows.Scan(&a.ID, &a.Code, &a.RouteLabel, &a.PriceOneWay, &a.Notes, &act, &a.SortOrder); err != nil {
			return nil, err
		}
		a.IsActive = act == 1
		list = append(list, a)
	}
	if list == nil {
		list = []models.AirportTransfer{}
	}
	return list, rows.Err()
}

func (r *Repo) SaveAirportTransfer(ctx context.Context, a models.AirportTransfer) error {
	if a.ID > 0 {
		_, err := r.db.ExecContext(ctx,
			`UPDATE airport_transfers SET code=?, route_label=?, price_one_way=?, notes=?, is_active=?, sort_order=? WHERE id=?`,
			a.Code, a.RouteLabel, a.PriceOneWay, a.Notes, b2i(a.IsActive), a.SortOrder, a.ID,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO airport_transfers (code, route_label, price_one_way, notes, is_active, sort_order) VALUES (?,?,?,?,?,?)`,
		a.Code, a.RouteLabel, a.PriceOneWay, a.Notes, b2i(a.IsActive), a.SortOrder,
	)
	return err
}

func (r *Repo) DeleteAirportTransfer(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM airport_transfers WHERE id = ?`, id)
	return err
}

// --- Tour Packages ---

func (r *Repo) ListPackages(ctx context.Context, activeOnly bool) ([]models.TourPackage, error) {
	q := `SELECT id, slug, title, duration_label, summary, includes_json, excludes_json, image_url, is_active, sort_order, updated_at FROM tour_packages`
	if activeOnly {
		q += ` WHERE is_active = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pkgs []models.TourPackage
	for rows.Next() {
		var p models.TourPackage
		var incJSON, excJSON string
		var act int
		if err := rows.Scan(&p.ID, &p.Slug, &p.Title, &p.DurationLabel, &p.Summary, &incJSON, &excJSON, &p.ImageURL, &act, &p.SortOrder, &p.UpdatedAt); err != nil {
			return nil, err
		}
		p.IsActive = act == 1
		_ = json.Unmarshal([]byte(incJSON), &p.Includes)
		_ = json.Unmarshal([]byte(excJSON), &p.Excludes)
		if p.Includes == nil {
			p.Includes = []string{}
		}
		if p.Excludes == nil {
			p.Excludes = []string{}
		}
		pkgs = append(pkgs, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	for i := range pkgs {
		if err := r.loadPackageChildren(ctx, &pkgs[i]); err != nil {
			return nil, err
		}
	}
	if pkgs == nil {
		pkgs = []models.TourPackage{}
	}
	return pkgs, nil
}

func (r *Repo) GetPackageByID(ctx context.Context, id int) (models.TourPackage, error) {
	var p models.TourPackage
	var incJSON, excJSON string
	var act int
	err := r.db.QueryRowContext(ctx,
		`SELECT id, slug, title, duration_label, summary, includes_json, excludes_json, image_url, is_active, sort_order, updated_at FROM tour_packages WHERE id = ?`,
		id,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.DurationLabel, &p.Summary, &incJSON, &excJSON, &p.ImageURL, &act, &p.SortOrder, &p.UpdatedAt)
	if err != nil {
		return p, err
	}
	p.IsActive = act == 1
	_ = json.Unmarshal([]byte(incJSON), &p.Includes)
	_ = json.Unmarshal([]byte(excJSON), &p.Excludes)
	err = r.loadPackageChildren(ctx, &p)
	return p, err
}

func (r *Repo) GetPackageBySlug(ctx context.Context, slug string) (models.TourPackage, error) {
	var p models.TourPackage
	var incJSON, excJSON string
	var act int
	err := r.db.QueryRowContext(ctx,
		`SELECT id, slug, title, duration_label, summary, includes_json, excludes_json, image_url, is_active, sort_order, updated_at FROM tour_packages WHERE slug = ? AND is_active = 1`,
		slug,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.DurationLabel, &p.Summary, &incJSON, &excJSON, &p.ImageURL, &act, &p.SortOrder, &p.UpdatedAt)
	if err != nil {
		return p, err
	}
	p.IsActive = act == 1
	_ = json.Unmarshal([]byte(incJSON), &p.Includes)
	_ = json.Unmarshal([]byte(excJSON), &p.Excludes)
	err = r.loadPackageChildren(ctx, &p)
	return p, err
}

func (r *Repo) loadPackageChildren(ctx context.Context, p *models.TourPackage) error {
	itRows, err := r.db.QueryContext(ctx,
		`SELECT id, package_id, day_number, day_title, items_json, sort_order FROM package_itineraries WHERE package_id = ? ORDER BY sort_order ASC, day_number ASC`,
		p.ID,
	)
	if err != nil {
		return err
	}
	defer itRows.Close()
	p.Itineraries = []models.PackageItinerary{}
	for itRows.Next() {
		var it models.PackageItinerary
		var itemsJSON string
		if err := itRows.Scan(&it.ID, &it.PackageID, &it.DayNumber, &it.DayTitle, &itemsJSON, &it.SortOrder); err != nil {
			return err
		}
		_ = json.Unmarshal([]byte(itemsJSON), &it.Items)
		if it.Items == nil {
			it.Items = []string{}
		}
		p.Itineraries = append(p.Itineraries, it)
	}
	itRows.Close()

	ptRows, err := r.db.QueryContext(ctx,
		`SELECT id, package_id, pax_count, price_per_pax, label, sort_order FROM package_price_tiers WHERE package_id = ? ORDER BY sort_order ASC, pax_count ASC`,
		p.ID,
	)
	if err != nil {
		return err
	}
	defer ptRows.Close()
	p.PriceTiers = []models.PackagePriceTier{}
	for ptRows.Next() {
		var t models.PackagePriceTier
		if err := ptRows.Scan(&t.ID, &t.PackageID, &t.PaxCount, &t.PricePerPax, &t.Label, &t.SortOrder); err != nil {
			return err
		}
		p.PriceTiers = append(p.PriceTiers, t)
	}
	return ptRows.Err()
}

func (r *Repo) SavePackage(ctx context.Context, p models.TourPackage) (int, error) {
	if p.Slug == "" {
		p.Slug = Slugify(p.Title)
	}
	incBytes, _ := json.Marshal(p.Includes)
	excBytes, _ := json.Marshal(p.Excludes)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	pkgID := p.ID
	if pkgID > 0 {
		_, err = tx.ExecContext(ctx, `
			UPDATE tour_packages SET slug=?, title=?, duration_label=?, summary=?, includes_json=?, excludes_json=?, image_url=?, is_active=?, sort_order=?, updated_at=?
			WHERE id=?
		`, p.Slug, p.Title, p.DurationLabel, p.Summary, string(incBytes), string(excBytes), p.ImageURL, b2i(p.IsActive), p.SortOrder, nowISO(), pkgID)
		if err != nil {
			return 0, err
		}
		_, _ = tx.ExecContext(ctx, `DELETE FROM package_itineraries WHERE package_id = ?`, pkgID)
		_, _ = tx.ExecContext(ctx, `DELETE FROM package_price_tiers WHERE package_id = ?`, pkgID)
	} else {
		res, err := tx.ExecContext(ctx, `
			INSERT INTO tour_packages (slug, title, duration_label, summary, includes_json, excludes_json, image_url, is_active, sort_order, updated_at)
			VALUES (?,?,?,?,?,?,?,?,?,?)
		`, p.Slug, p.Title, p.DurationLabel, p.Summary, string(incBytes), string(excBytes), p.ImageURL, b2i(p.IsActive), p.SortOrder, nowISO())
		if err != nil {
			return 0, err
		}
		id64, _ := res.LastInsertId()
		pkgID = int(id64)
	}

	for i, it := range p.Itineraries {
		itemsBytes, _ := json.Marshal(it.Items)
		dayNum := it.DayNumber
		if dayNum <= 0 {
			dayNum = i + 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO package_itineraries (package_id, day_number, day_title, items_json, sort_order) VALUES (?,?,?,?,?)`,
			pkgID, dayNum, it.DayTitle, string(itemsBytes), i+1,
		); err != nil {
			return 0, err
		}
	}

	for i, t := range p.PriceTiers {
		lbl := t.Label
		if lbl == "" {
			lbl = fmt.Sprintf("%d pax", t.PaxCount)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO package_price_tiers (package_id, pax_count, price_per_pax, label, sort_order) VALUES (?,?,?,?,?)`,
			pkgID, t.PaxCount, t.PricePerPax, lbl, i+1,
		); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return pkgID, nil
}

func (r *Repo) DeletePackage(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM tour_packages WHERE id = ?`, id)
	return err
}

// --- Destinations ---

func (r *Repo) ListDestinations(ctx context.Context) ([]models.Destination, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, category, image_url, is_featured, sort_order FROM destinations ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Destination
	for rows.Next() {
		var d models.Destination
		var feat int
		if err := rows.Scan(&d.ID, &d.Name, &d.Category, &d.ImageURL, &feat, &d.SortOrder); err != nil {
			return nil, err
		}
		d.IsFeatured = feat == 1
		list = append(list, d)
	}
	if list == nil {
		list = []models.Destination{}
	}
	return list, rows.Err()
}

func (r *Repo) SaveDestination(ctx context.Context, d models.Destination) error {
	if d.ID > 0 {
		_, err := r.db.ExecContext(ctx,
			`UPDATE destinations SET name=?, category=?, image_url=?, is_featured=?, sort_order=? WHERE id=?`,
			d.Name, d.Category, d.ImageURL, b2i(d.IsFeatured), d.SortOrder, d.ID,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO destinations (name, category, image_url, is_featured, sort_order) VALUES (?,?,?,?,?)`,
		d.Name, d.Category, d.ImageURL, b2i(d.IsFeatured), d.SortOrder,
	)
	return err
}

func (r *Repo) DeleteDestination(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM destinations WHERE id = ?`, id)
	return err
}

// --- Features ---

func (r *Repo) ListFeatures(ctx context.Context, homeOnly bool) ([]models.Feature, error) {
	q := `SELECT id, title, description, icon_name, show_on_home, sort_order FROM features`
	if homeOnly {
		q += ` WHERE show_on_home = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Feature
	for rows.Next() {
		var f models.Feature
		var show int
		if err := rows.Scan(&f.ID, &f.Title, &f.Description, &f.IconName, &show, &f.SortOrder); err != nil {
			return nil, err
		}
		f.ShowOnHome = show == 1
		list = append(list, f)
	}
	if list == nil {
		list = []models.Feature{}
	}
	return list, rows.Err()
}

func (r *Repo) SaveFeature(ctx context.Context, f models.Feature) error {
	if f.ID > 0 {
		_, err := r.db.ExecContext(ctx,
			`UPDATE features SET title=?, description=?, icon_name=?, show_on_home=?, sort_order=? WHERE id=?`,
			f.Title, f.Description, f.IconName, b2i(f.ShowOnHome), f.SortOrder, f.ID,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO features (title, description, icon_name, show_on_home, sort_order) VALUES (?,?,?,?,?)`,
		f.Title, f.Description, f.IconName, b2i(f.ShowOnHome), f.SortOrder,
	)
	return err
}

func (r *Repo) DeleteFeature(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM features WHERE id = ?`, id)
	return err
}

// --- Testimonials ---

func (r *Repo) ListTestimonials(ctx context.Context, activeOnly bool) ([]models.Testimonial, error) {
	q := `SELECT id, customer_name, customer_role, rating, quote, is_active, sort_order FROM testimonials`
	if activeOnly {
		q += ` WHERE is_active = 1`
	}
	q += ` ORDER BY sort_order ASC, id ASC`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Testimonial
	for rows.Next() {
		var t models.Testimonial
		var act int
		if err := rows.Scan(&t.ID, &t.CustomerName, &t.CustomerRole, &t.Rating, &t.Quote, &act, &t.SortOrder); err != nil {
			return nil, err
		}
		t.IsActive = act == 1
		list = append(list, t)
	}
	if list == nil {
		list = []models.Testimonial{}
	}
	return list, rows.Err()
}

func (r *Repo) SaveTestimonial(ctx context.Context, t models.Testimonial) error {
	if t.Rating < 1 || t.Rating > 5 {
		t.Rating = 5
	}
	if t.ID > 0 {
		_, err := r.db.ExecContext(ctx,
			`UPDATE testimonials SET customer_name=?, customer_role=?, rating=?, quote=?, is_active=?, sort_order=? WHERE id=?`,
			t.CustomerName, t.CustomerRole, t.Rating, t.Quote, b2i(t.IsActive), t.SortOrder, t.ID,
		)
		return err
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO testimonials (customer_name, customer_role, rating, quote, is_active, sort_order) VALUES (?,?,?,?,?,?)`,
		t.CustomerName, t.CustomerRole, t.Rating, t.Quote, b2i(t.IsActive), t.SortOrder,
	)
	return err
}

func (r *Repo) DeleteTestimonial(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM testimonials WHERE id = ?`, id)
	return err
}

// --- Leads ---

func (r *Repo) CreateLead(ctx context.Context, l models.Lead) (int, error) {
	if l.Status == "" {
		l.Status = "baru"
	}
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO leads (source_type, fleet_id, package_id, item_label, customer_name, customer_phone, travel_date, duration_label, pickup_location, notes, status, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)
	`, l.SourceType, l.FleetID, l.PackageID, l.ItemLabel, l.CustomerName, l.CustomerPhone, l.TravelDate, l.DurationLabel, l.PickupLocation, l.Notes, l.Status, nowISO())
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func (r *Repo) ListLeads(ctx context.Context, limit int) ([]models.Lead, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, source_type, fleet_id, package_id, item_label, customer_name, customer_phone,
		       travel_date, duration_label, pickup_location, notes, status, created_at
		FROM leads ORDER BY created_at DESC, id DESC LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Lead
	for rows.Next() {
		var l models.Lead
		if err := rows.Scan(&l.ID, &l.SourceType, &l.FleetID, &l.PackageID, &l.ItemLabel, &l.CustomerName, &l.CustomerPhone,
			&l.TravelDate, &l.DurationLabel, &l.PickupLocation, &l.Notes, &l.Status, &l.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, l)
	}
	if list == nil {
		list = []models.Lead{}
	}
	return list, rows.Err()
}

func (r *Repo) UpdateLeadStatus(ctx context.Context, id int, status string) error {
	allowed := map[string]bool{"baru": true, "dihubungi": true, "booking": true, "selesai": true, "batal": true}
	if !allowed[status] {
		return fmt.Errorf("status tidak valid: %s", status)
	}
	_, err := r.db.ExecContext(ctx, `UPDATE leads SET status = ? WHERE id = ?`, status, id)
	return err
}

func (r *Repo) DeleteLead(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM leads WHERE id = ?`, id)
	return err
}
