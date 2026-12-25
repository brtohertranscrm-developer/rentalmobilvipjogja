package seed

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"rentalmobilvipjogja/backend/internal/auth"
	"rentalmobilvipjogja/backend/internal/config"
	"rentalmobilvipjogja/backend/internal/models"
	"rentalmobilvipjogja/backend/internal/repository"
)

func Run(ctx context.Context, db *sql.DB, repo *repository.Repo, cfg config.Config) error {
	if err := copySeedMedia(cfg.SeedMediaDir, cfg.UploadDir); err != nil {
		log.Printf("seed media warning: %v", err)
	}

	adminCount, err := repo.CountAdminUsers(ctx)
	if err != nil {
		return err
	}
	if adminCount == 0 {
		hash, err := auth.HashPassword(cfg.AdminPassword)
		if err != nil {
			return err
		}
		if err := repo.UpsertAdminUser(ctx, cfg.AdminEmail, cfg.AdminName, hash, "admin"); err != nil {
			return err
		}
		log.Printf("seeded default admin user: %s", cfg.AdminEmail)
	}

	var settingsCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM site_settings`).Scan(&settingsCount); err != nil {
		return err
	}
	if settingsCount == 0 {
		_, err := db.ExecContext(ctx, `
			INSERT INTO site_settings (
				id, brand_name, tagline, hero_title, hero_subtitle,
				intro_heading, intro_body, cta_heading, cta_button_label,
				founded_year, phone_primary, phone_secondary, whatsapp_number, email,
				address, maps_embed_url, maps_link_url, instagram_url, facebook_url,
				bank_name, bank_account_no, bank_account_holder,
				logo_url, hero_image_url,
				seasonal_banner_active, seasonal_banner_text, seasonal_pricing_active,
				about_intro, about_closing, about_guarantee
			) VALUES (
				1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
			)
		`,
			"Agni B Trans Jogja",
			"Rent Car & Rent Bus for VIP, Corporate & City Tour",
			"Rental Mobil VIP & Paket Wisata Jogja",
			"Spesialis Melayani Tamu VIP, Instansi, dan Paket Tours Sejak 2011",
			"Solusi Transportasi VIP Tepercaya sejak 2011",
			"Berdiri sejak tahun 2011, Agni B Trans Jogja adalah penyedia layanan transportasi premium dan paket wisata eksklusif di wilayah Yogyakarta. Sebagai spesialis penyedia armada VIP bagi tamu kenegaraan, korporasi, hingga instansi pemerintahan, kami berkomitmen menghadirkan standar pelayanan kelas atas yang mengutamakan keamanan dan kenyamanan.",
			"Kemanapun tujuannya di Yogyakarta, biarkan standar profesional kami yang mengantar Anda.",
			"Hubungi Sekarang Juga",
			"2011",
			"0813-2938-0064",
			"0878-3974-4450",
			"6281329380064",
			"",
			"Jl. Satria Kuton RT.05 RW.16 Tegaltirto, Berbah, Sleman, Yogyakarta 55573",
			"https://maps.google.com/maps?q=Jl.+Satriya,+Kuton,+Tegaltirto,+Kec.+Berbah,+Kabupaten+Sleman,+Daerah+Istimewa+Yogyakarta+55573&t=m&z=14&output=embed",
			"https://maps.google.com/?q=Jl.+Satriya,+Kuton,+Tegaltirto,+Berbah,+Sleman,+Yogyakarta+55573",
			"https://www.instagram.com/sijacksijack/",
			"https://www.facebook.com/sijack.sijack.10",
			"BCA",
			"1260632708",
			"",
			"/uploads/logo-agni.png",
			"/uploads/hero-vip-jogja.webp",
			0,
			"UPDATE HARGA SAMPAI H+7 LEBARAN 2026 (Khusus Dalam Kota)",
			0,
			"Berdiri sejak 2011, Agni B Trans Jogja spesialis dalam melayani kebutuhan transportasi tamu VIP dan korporasi. Apakah Anda sedang merencanakan liburan atau kunjungan dinas? Kami menyediakan berbagai pilihan unit kendaraan terbaru dengan kondisi \"fresh\" dan harga kompetitif. Percayakan kenyamanan perjalanan Anda di Jogja kepada ahlinya.",
			"Kami menyadari bahwa keunggulan layanan adalah proses belajar yang berkelanjutan. Oleh karena itu, Agni B Trans Jogja selalu terbuka terhadap kritik dan saran yang membangun demi kemajuan kami di masa depan.",
			"Fokus utama kami adalah kepuasan Anda. Selain armada yang bersih dan nyaman, kami menghadirkan pengemudi pilihan yang terlatih, ramah, dan profesional di bidangnya. Sebagai bentuk dedikasi kami, kami memberikan garansi bebas biaya (gratis) apabila pelayanan pengemudi kami tidak memuaskan atau tidak sesuai dengan standar profesionalisme yang kami janjikan.",
		)
		if err != nil {
			return fmt.Errorf("seed site_settings: %w", err)
		}
	}

	var fleetCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM fleet_items`).Scan(&fleetCount); err != nil {
		return err
	}
	if fleetCount == 0 {
		fleetSeed := []models.FleetItem{
			{Slug: "all-new-alphard", Name: "All New Alphard", Category: "VIP", Subtitle: "Flagship executive chauffeur MPV", Seats: 6, Transmission: "Automatic", YearLabel: "Unit Terbaru", Price12H: 4000000, SeasonalPrice12H: 4000000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-alphard.webp", IsFeatured: true, IsActive: true, SortOrder: 1},
			{Slug: "innova-zenix", Name: "Innova Zenix", Category: "VIP", Subtitle: "Hybrid executive comfort untuk bisnis & keluarga", Seats: 7, Transmission: "Automatic", YearLabel: "Unit Terbaru", Price12H: 1700000, SeasonalPrice12H: 1700000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-zenix.webp", IsFeatured: true, IsActive: true, SortOrder: 2},
			{Slug: "fortuner-vrz", Name: "Fortuner VRZ", Category: "SUV", Subtitle: "SUV gagah untuk tamu VIP & kunjungan instansi", Seats: 7, Transmission: "Automatic", YearLabel: "Unit Terbaru", Price12H: 1800000, SeasonalPrice12H: 1800000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-fortuner.webp", IsFeatured: true, IsActive: true, SortOrder: 3},
			{Slug: "innova-reborn", Name: "Innova Reborn", Category: "MPV", Subtitle: "MPV favorit wisata & dinas di Yogyakarta", Seats: 7, Transmission: "Matic / Manual", YearLabel: "Terawat Prima", Price12H: 800000, SeasonalPrice12H: 900000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-reborn.webp", IsFeatured: true, IsActive: true, SortOrder: 4},
			{Slug: "avanza-fwd", Name: "Avanza FWD", Category: "MPV", Subtitle: "Pilihan ekonomis & nyaman untuk keluarga", Seats: 7, Transmission: "Matic / Manual", YearLabel: "Unit Terbaru", Price12H: 700000, SeasonalPrice12H: 750000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-avanza-fwd.webp", IsFeatured: true, IsActive: true, SortOrder: 5},
			{Slug: "hiace-premio-luxury", Name: "Hi Ace Premio Luxury", Category: "Van", Subtitle: "Captain seat mewah untuk rombongan VIP", Seats: 10, Transmission: "Manual", YearLabel: "VIP Interior", Price12H: 2800000, SeasonalPrice12H: 2800000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-premio-luxury.webp", IsFeatured: true, IsActive: true, SortOrder: 6},
			{Slug: "hiace-premio", Name: "Hi Ace Premio", Category: "Van", Subtitle: "Kabin lega & modern untuk grup eksekutif", Seats: 14, Transmission: "Manual", YearLabel: "Unit Terbaru", Price12H: 1800000, SeasonalPrice12H: 1800000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-premio.webp", IsFeatured: true, IsActive: true, SortOrder: 7},
			{Slug: "hiace-15-seat", Name: "Hi Ace (15 Seat)", Category: "Van", Subtitle: "Solusi andal untuk rombongan wisata & kantor", Seats: 15, Transmission: "Manual", YearLabel: "Terawat Prima", Price12H: 1400000, SeasonalPrice12H: 1500000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-hiace.webp", IsFeatured: true, IsActive: true, SortOrder: 8},
			// Legacy fleet units seeded as inactive drafts for owner verification in /admin
			{Slug: "short-elf-11-seat", Name: "Short Elf (11 Seat)", Category: "Van", Subtitle: "Draft unit legacy — aktifkan di /admin jika masih tersedia", Seats: 11, Transmission: "Manual", YearLabel: "Legacy", Price12H: 1000000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-hiace.webp", IsFeatured: false, IsActive: false, SortOrder: 9},
			{Slug: "long-elf-16-seat", Name: "Long Elf (16 Seat)", Category: "Van", Subtitle: "Draft unit legacy — aktifkan di /admin jika masih tersedia", Seats: 16, Transmission: "Manual", YearLabel: "Legacy", Price12H: 1400000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-premio.webp", IsFeatured: false, IsActive: false, SortOrder: 10},
			{Slug: "medium-bus-31-seat", Name: "Medium Bus (31 Seat)", Category: "Bus", Subtitle: "Draft unit legacy — aktifkan di /admin jika masih tersedia", Seats: 31, Transmission: "Manual", YearLabel: "Legacy", Price12H: 2200000, PriceNote: "Khusus Dalam Kota", IncludesText: "Driver + BBM", ExcludesText: "Biaya Parkir", ImageURL: "/uploads/fleet-premio-luxury.webp", IsFeatured: false, IsActive: false, SortOrder: 11},
		}
		for _, f := range fleetSeed {
			if _, err := repo.CreateFleet(ctx, f); err != nil {
				return fmt.Errorf("seed fleet %s: %w", f.Slug, err)
			}
		}
	}

	var atCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM airport_transfers`).Scan(&atCount); err != nil {
		return err
	}
	if atCount == 0 {
		ats := []models.AirportTransfer{
			{Code: "JOG", RouteLabel: "Antar / Jemput Bandara Adisutjipto (JOG) — Dalam Kota", PriceOneWay: 200000, Notes: "Per sekali jalan (One Way) • Include Driver + BBM", IsActive: true, SortOrder: 1},
			{Code: "YIA", RouteLabel: "Antar / Jemput Bandara NYIA Kulon Progo (YIA) — Kota Jogja", PriceOneWay: 350000, Notes: "Per sekali jalan (One Way) • Include Driver + BBM", IsActive: true, SortOrder: 2},
		}
		for _, a := range ats {
			if err := repo.SaveAirportTransfer(ctx, a); err != nil {
				return err
			}
		}
	}

	var pkgCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tour_packages`).Scan(&pkgCount); err != nil {
		return err
	}
	if pkgCount == 0 {
		pkg3h2m := models.TourPackage{
			Slug:          "paket-wisata-jogja-3h2m",
			Title:         "Paket Wisata Jogja 3 Hari 2 Malam",
			DurationLabel: "3 Hari 2 Malam",
			Summary:       "Paket tour lengkap Yogyakarta mencakup Hutan Pinus, Puncak Becici, Lava Tour Merapi, Candi Prambanan, Keraton/Tamansari, dan wisata oleh-oleh.",
			Includes: []string{
				"Transportasi all in + Jeep Merapi",
				"Hotel + breakfast",
				"Makan sesuai program",
				"Tiket wisata",
				"Guide / Tour Leader",
				"Air mineral per hari",
				"P3K",
			},
			Excludes: []string{
				"Tiket PP dari kota asal",
				"Pengeluaran di luar program",
				"Tip Guide / TL (sukarela)",
			},
			ImageURL:  "/uploads/dest-prambanan.webp",
			IsActive:  true,
			SortOrder: 1,
			Itineraries: []models.PackageItinerary{
				{
					DayNumber: 1,
					DayTitle:  "Penjemputan & Wisata Alam Selatan",
					Items: []string{
						"Penjemputan (Hotel / Bandara / Stasiun di Jogja)",
						"Makan pagi",
						"Wisata Hutan Pinus",
						"Wisata Puncak Becici",
						"Check in hotel",
						"Makan malam",
						"Istirahat",
					},
				},
				{
					DayNumber: 2,
					DayTitle:  "Lava Tour Merapi & Candi Prambanan",
					Items: []string{
						"Penjemputan di hotel",
						"Perjalanan ke transit point untuk over Jeep",
						"Perjalanan ke Lava Tour Merapi (menikmati indahnya lereng Merapi)",
						"The Lost World Castle",
						"Track air Kali Kuning",
						"Kembali ke transit point Jeep Merapi",
						"Makan siang",
						"Perjalanan & wisata Candi Prambanan",
						"Makan malam",
						"Kembali ke hotel & istirahat",
					},
				},
				{
					DayNumber: 3,
					DayTitle:  "Heritage Jogja, Oleh-Oleh & Kepulangan",
					Items: []string{
						"Breakfast dan check out hotel",
						"Perjalanan dan wisata Keraton / Tamansari (opsional)",
						"Perjalanan dan berburu oleh-oleh khas Jogja",
						"Makan siang",
						"Perjalanan ke Bandara / Stasiun Jogja, drop off (selesai)",
					},
				},
			},
			PriceTiers: []models.PackagePriceTier{
				{PaxCount: 2, PricePerPax: 2800000, Label: "2 pax"},
				{PaxCount: 3, PricePerPax: 2400000, Label: "3 pax"},
				{PaxCount: 4, PricePerPax: 2200000, Label: "4 pax"},
				{PaxCount: 5, PricePerPax: 2100000, Label: "5 pax"},
				{PaxCount: 10, PricePerPax: 1950000, Label: "10 pax"},
				{PaxCount: 15, PricePerPax: 1800000, Label: "15 pax"},
				{PaxCount: 30, PricePerPax: 1700000, Label: "30 pax"},
			},
		}
		if _, err := repo.SavePackage(ctx, pkg3h2m); err != nil {
			return fmt.Errorf("seed package 3h2m: %w", err)
		}

		// Seed 2H1M as inactive draft because live site had duplicate 3 pax row & missing itinerary
		pkg2h1m := models.TourPackage{
			Slug:          "paket-wisata-jogja-2h1m",
			Title:         "Paket Wisata Jogja 2 Hari 1 Malam (Draft)",
			DurationLabel: "2 Hari 1 Malam",
			Summary:       "Draft paket 2H1M dari website lama. Silakan lengkapi itinerary & validasi harga 3 pax di panel /admin sebelum diaktifkan.",
			Includes: []string{
				"Transportasi all in + Driver + BBM",
				"Hotel 1 malam + breakfast",
				"Makan sesuai program",
				"Tiket wisata",
				"Air mineral per hari",
			},
			Excludes: []string{
				"Tiket PP dari kota asal",
				"Pengeluaran di luar program",
				"Tip Guide / TL (sukarela)",
			},
			ImageURL:  "/uploads/dest-borobudur.webp",
			IsActive:  false,
			SortOrder: 2,
			Itineraries: []models.PackageItinerary{
				{DayNumber: 1, DayTitle: "Hari 1 (Lengkapi di /admin)", Items: []string{"Penjemputan Bandara / Stasiun Jogja", "City Tour & Destinasi Pilihan", "Check in hotel"}},
				{DayNumber: 2, DayTitle: "Hari 2 (Lengkapi di /admin)", Items: []string{"Sarapan & check out hotel", "Wisata belanja oleh-oleh", "Drop off Bandara / Stasiun"}},
			},
			PriceTiers: []models.PackagePriceTier{
				{PaxCount: 2, PricePerPax: 2250000, Label: "2 pax"},
				{PaxCount: 3, PricePerPax: 1950000, Label: "3 pax (verifikasi)"},
				{PaxCount: 4, PricePerPax: 1700000, Label: "4+ pax (verifikasi)"},
			},
		}
		if _, err := repo.SavePackage(ctx, pkg2h1m); err != nil {
			return fmt.Errorf("seed package 2h1m: %w", err)
		}
	}

	var destCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM destinations`).Scan(&destCount); err != nil {
		return err
	}
	if destCount == 0 {
		dests := []models.Destination{
			{Name: "Candi Borobudur", Category: "Heritage", ImageURL: "/uploads/dest-borobudur.webp", IsFeatured: true, SortOrder: 1},
			{Name: "Candi Prambanan", Category: "Heritage", ImageURL: "/uploads/dest-prambanan.webp", IsFeatured: true, SortOrder: 2},
			{Name: "Taman Sari", Category: "Heritage", ImageURL: "/uploads/dest-tamansari.webp", IsFeatured: true, SortOrder: 3},
			{Name: "Malioboro", Category: "City Icon", ImageURL: "/uploads/dest-malioboro.webp", IsFeatured: true, SortOrder: 4},
			{Name: "Keraton Yogyakarta", Category: "Heritage", ImageURL: "/uploads/dest-kraton.webp", IsFeatured: true, SortOrder: 5},
			{Name: "Ratu Boko", Category: "Sunset View", ImageURL: "/uploads/dest-ratu-boko.webp", IsFeatured: true, SortOrder: 6},
			{Name: "Hutan Pinus", Category: "Alam", ImageURL: "/uploads/dest-pinus.webp", IsFeatured: true, SortOrder: 7},
			{Name: "HeHa Forest", Category: "Alam & Foto", ImageURL: "/uploads/dest-heha-forest.webp", IsFeatured: true, SortOrder: 8},
			{Name: "Pantai Gunungkidul", Category: "Pantai", ImageURL: "/uploads/dest-pantai.webp", IsFeatured: true, SortOrder: 9},
			{Name: "Kotagede", Category: "Heritage", ImageURL: "/uploads/dest-kotagede.webp", IsFeatured: true, SortOrder: 10},
			{Name: "Imogiri", Category: "Alam & Budaya", ImageURL: "/uploads/dest-imogiri.webp", IsFeatured: true, SortOrder: 11},
			{Name: "Pantai Glagah", Category: "Pantai", ImageURL: "/uploads/dest-glagah.webp", IsFeatured: true, SortOrder: 12},
			{Name: "Bukit Menoreh", Category: "Alam", ImageURL: "/uploads/dest-menoreh.webp", IsFeatured: true, SortOrder: 13},
		}
		for _, d := range dests {
			if err := repo.SaveDestination(ctx, d); err != nil {
				return err
			}
		}
	}

	var featCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM features`).Scan(&featCount); err != nil {
		return err
	}
	if featCount == 0 {
		features := []models.Feature{
			{Title: "Armada Prima & Terawat", Description: "Kami menghadirkan beragam pilihan kendaraan terbaru dengan standar kebersihan tinggi dan perawatan rutin demi kenyamanan maksimal Anda.", IconName: "car", ShowOnHome: true, SortOrder: 1},
			{Title: "Kemudahan Reservasi & Admin 24/7", Description: "Syarat penyewaan yang mudah dan sistem Booking Online 24 Jam memudahkan Anda mendapatkan kendaraan tanpa harus datang ke kantor.", IconName: "clock", ShowOnHome: true, SortOrder: 2},
			{Title: "Layanan Penjemputan Fleksibel", Description: "Kami siap melayani penjemputan di Bandara, Stasiun, Hotel, Terminal, Kampus, hingga ke rumah. Anda cukup duduk manis, kami yang datang kepada Anda.", IconName: "map-pin", ShowOnHome: true, SortOrder: 3},
			{Title: "Driver Profesional & Berpengalaman", Description: "Tersedia jasa pengemudi pilihan yang ramah, cekatan, dan sangat memahami rute serta destinasi wisata di Yogyakarta.", IconName: "user-check", ShowOnHome: true, SortOrder: 4},
			{Title: "Reputasi Terpercaya Sejak 2011", Description: "Berpengalaman sejak 2011 melayani berbagai kalangan, mulai dari wisatawan domestik hingga mancanegara, serta tamu VIP dan instansi.", IconName: "award", ShowOnHome: true, SortOrder: 5},
			{Title: "Tarif Kompetitif & Transparan", Description: "Nikmati layanan transportasi premium dengan harga sewa yang kompetitif, transparan, serta penawaran promo menarik setiap bulannya.", IconName: "tag", ShowOnHome: false, SortOrder: 6},
			{Title: "Lokasi Strategis Dekat Bandara", Description: "Kantor kami berada di lokasi yang jelas di Jl. Satria Kuton, Berbah, Sleman, dengan akses cepat menuju pusat kota dan bandara.", IconName: "compass", ShowOnHome: false, SortOrder: 7},
			{Title: "Durasi Sewa Fleksibel", Description: "Tersedia pilihan durasi sewa yang dapat disesuaikan dengan kebutuhan agenda Anda, baik 12 jam maupun 24 jam.", IconName: "calendar", ShowOnHome: false, SortOrder: 8},
			{Title: "Garansi Kepuasan Layanan Driver", Description: "Kami memberikan garansi bebas biaya (gratis) apabila pelayanan pengemudi kami tidak memuaskan atau tidak sesuai standar profesionalisme kami.", IconName: "shield", ShowOnHome: false, SortOrder: 9},
		}
		for _, f := range features {
			if err := repo.SaveFeature(ctx, f); err != nil {
				return err
			}
		}
	}

	var testCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM testimonials`).Scan(&testCount); err != nil {
		return err
	}
	if testCount == 0 {
		// Seed 3 sample placeholders clearly marked inactive? Better: leave 3 realistic drafts marked inactive until owner approves real customer quotes
		samples := []models.Testimonial{
			{CustomerName: "Hendra Wijaya", CustomerRole: "Kunjungan Korporasi • Jakarta", Rating: 5, Quote: "Contoh testimoni (edit/ganti dengan ulasan pelanggan asli di /admin): Unit Alphard sangat bersih, driver tepat waktu menjemput di YIA dan hafal rute instansi di Jogja.", IsActive: false, SortOrder: 1},
			{CustomerName: "Ratna Kusuma", CustomerRole: "Paket Keluarga 3H2M • Surabaya", Rating: 5, Quote: "Contoh testimoni (edit/ganti di /admin): Liburan keluarga jadi sangat nyaman, jadwal Lava Tour Merapi sampai Prambanan tertata rapi tanpa repot.", IsActive: false, SortOrder: 2},
			{CustomerName: "Budi Santoso", CustomerRole: "Rombongan Kantor • Bandung", Rating: 5, Quote: "Contoh testimoni (edit/ganti di /admin): Hi Ace Premio nyaman untuk 12 orang, admin responsif 24 jam saat kami mengubah jam penjemputan.", IsActive: false, SortOrder: 3},
		}
		for _, t := range samples {
			if err := repo.SaveTestimonial(ctx, t); err != nil {
				return err
			}
		}
	}

	return nil
}

func copySeedMedia(srcDir, dstDir string) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dstDir, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		src := filepath.Join(srcDir, e.Name())
		dst := filepath.Join(dstDir, e.Name())
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		out, err := os.Create(dst)
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}
