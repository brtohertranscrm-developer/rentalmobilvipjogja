# Agni B Trans Jogja — `rentalmobilvipjogja.com` (Hybrid Astro + Go CMS)

Revamp website resmi **Agni B Trans Jogja** dengan arsitektur Hybrid:
- **`frontend/`**: Astro SSR + Tailwind CSS v4 (SEO optimal, desain VIP Navy & Gold, modal booking WhatsApp, dynamic `sitemap.xml`).
- **`backend/`**: Go (`chi` + `templ` + SQLite WAL, siap migrasi PostgreSQL) menyediakan REST API `/api/v1/*`, panel CMS `/admin`, upload gambar (otomatis resize & konversi WebP via `cwebp` di Docker), toggle **Harga Musiman / Lebaran**, dan pencatatan **Leads Booking**.
- **`Caddyfile` + `docker-compose.yml`**: Reverse proxy HTTPS otomatis + redirect `301` dari URL WordPress lama (`/sewa-mobil/`, `/rental-mobil/`, `/d41d8-zelle-frontpage/`, `/pembuka/`).

## Menjalankan Lokal (Development)

### 1. Backend & Admin CMS (Go)
```bash
cd backend
# Generate template jika ada perubahan *.templ
templ generate
# Jalankan server (otomatis migrasi & seed media + data awal)
COOKIE_SECURE=false go run ./cmd/server
```
- API: `http://localhost:8080/api/v1/bootstrap`
- CMS: `http://localhost:8080/admin`
- Akun default lokal: `admin@rentalmobilvipjogja.com` / `AgniVIP2026!` *(ubah lewat env `ADMIN_EMAIL` & `ADMIN_PASSWORD`)*

### 2. Frontend (Astro SSR)
```bash
cd frontend
npm install
API_INTERNAL_URL=http://127.0.0.1:8080 npm run dev
```
- Web publik: `http://localhost:4321`

## Deploy Produksi (Docker Compose)
```bash
cp .env.example .env
# Edit .env, wajib ganti ADMIN_PASSWORD
docker compose up -d --build
```

## Checklist Data yang Perlu Dilengkapi Admin di `/admin`
1. **Pengaturan & Promo (`/admin/settings`)**:
   - Isi **Nama Pemilik Rekening BCA `1260632708`** (`a.n. ...`).
   - Pastikan nomor telepon (`0813-2938-0064`), email bisnis, dan pin **Google Maps** resmi Agni B Trans Jogja.
2. **Armada (`/admin/fleet`)**:
   - Verifikasi harga reguler vs harga musiman (`Innova Reborn`, `Avanza FWD`, `Hi Ace 15 Seat`).
   - Aktifkan unit legacy draft (`Short Elf`, `Long Elf`, `Medium Bus`) jika masih beroperasi.
3. **Paket Wisata (`/admin/packages`)**:
   - Lengkapi & aktifkan draft **Paket 2 Hari 1 Malam** setelah harga `3 pax` diverifikasi.
4. **Testimoni (`/admin/testimonials`)**:
   - Ganti 3 contoh draft dengan ulasan pelanggan asli lalu aktifkan.

## Pengujian
```bash
cd backend && go test -v ./...
cd frontend && npm run build
```
