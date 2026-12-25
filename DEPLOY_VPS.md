# Panduan Deploy Aman ke Shared VPS (`43.157.210.39`)

Panduan ini dirancang khusus agar **`rentalmobilvipjogja.com`** berjalan **100% terisolasi** menggunakan Docker di port loopback (`127.0.0.1:18080` & `127.0.0.1:14321`) **tanpa menyentuh port `80`/`443` maupun website lain** yang sudah berjalan di VPS.

---

## 1. Cek Kondisi VPS Saat Ini (Tanpa Mengubah Apa Pun)

SSH ke VPS `43.157.210.39`, lalu jalankan:
```bash
# Cek web server / reverse proxy apa yang sedang memakai port 80 & 443
sudo ss -tulpn | grep -E ':80 |:443 |:18080 |:14321 '
# Cek Docker sudah terpasang atau belum
docker --version && docker compose version
```
- Jika port `80`/`443` dipakai **Nginx** → nanti pakai **`deploy/nginx-rentalmobilvipjogja.conf`**.
- Jika port `80`/`443` dipakai **Caddy** → nanti pakai **`deploy/caddy-snippet.Caddyfile`**.
- Jika `18080` atau `14321` sudah dipakai app lain → tinggal ubah `BACKEND_HOST_PORT` / `FRONTEND_HOST_PORT` di `.env` (dan sesuaikan angka port di file Nginx/Caddy).

---

## 2. Clone Repository di Folder Terpisah

```bash
sudo mkdir -p /opt/rentalmobilvipjogja
sudo chown "$USER":"$USER" /opt/rentalmobilvipjogja
git clone https://github.com/brtohertranscrm-developer/rentalmobilvipjogja.git /opt/rentalmobilvipjogja
cd /opt/rentalmobilvipjogja
```

---

## 3. Siapkan `.env`

```bash
cp .env.example .env
nano .env
```
Wajib periksa & ubah:
- `ADMIN_EMAIL` → email admin Anda
- `ADMIN_PASSWORD` → **ganti dengan password kuat**
- `COOKIE_SECURE=true` (karena produksi memakai HTTPS)
- `BACKEND_HOST_PORT=18080` & `FRONTEND_HOST_PORT=14321` (pastikan kosong di langkah 1)

---

## 4. Build & Jalankan Stack Terisolasi

```bash
chmod +x deploy/deploy-vps.sh
./deploy/deploy-vps.sh
```
Script akan:
- Memastikan `.env` & `ADMIN_PASSWORD` sudah diganti.
- Mengecek bentrok port `18080` & `14321`.
- Menjalankan `docker compose -f docker-compose.shared-vps.yml up -d --build` (hanya bind ke `127.0.0.1`, network & volume terpisah `rentalmobilvipjogja_*`).
- Memverifikasi `/healthz` dan halaman `/` tanpa mengganggu container/web lain.

---

## 5. Sambungkan Domain ke Reverse Proxy yang Sudah Ada

### Opsi A — Jika VPS Memakai Nginx (Paling Umum)
```bash
sudo cp deploy/nginx-rentalmobilvipjogja.conf /etc/nginx/sites-available/rentalmobilvipjogja.com
sudo ln -s /etc/nginx/sites-available/rentalmobilvipjogja.com /etc/nginx/sites-enabled/

# WAJIB uji konfigurasi dulu sebelum reload (zero downtime!)
sudo nginx -t
sudo systemctl reload nginx
```
Pasang SSL gratis Let's Encrypt **hanya untuk domain ini**:
```bash
sudo certbot --nginx -d rentalmobilvipjogja.com -d www.rentalmobilvipjogja.com
```

### Opsi B — Jika VPS Memakai Caddy
Salin isi **`deploy/caddy-snippet.Caddyfile`** ke bagian bawah `/etc/caddy/Caddyfile`, lalu:
```bash
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

---

## 6. Pastikan DNS Mengarah ke `43.157.210.39`

Di panel DNS domain `rentalmobilvipjogja.com`:
- `A` record `@` → `43.157.210.39`
- `A` record `www` → `43.157.210.39`

*(Catatan: Jika sedang migrasi dari WordPress lama, backup dulu database & `wp-content` situs lama sebelum mengalihkan DNS atau memasang server block Nginx!)*

---

## 7. Verifikasi Setelah Live
- Website publik: `https://rentalmobilvipjogja.com`
- Panel Admin CMS: `https://rentalmobilvipjogja.com/admin`
- Healthcheck API: `https://rentalmobilvipjogja.com/healthz`
- Redirect URL lama `301`: `curl -I https://rentalmobilvipjogja.com/sewa-mobil/` → `301 /sewa-kendaraan`
- **Pastikan web lain di VPS tetap normal** (buka salah satu domain lain yang ada di VPS).

## 8. Update & Rollback Cepat
- **Update kode baru:**
  ```bash
  cd /opt/rentalmobilvipjogja && git pull && ./deploy/deploy-vps.sh
  ```
- **Rollback / matikan hanya web ini (web lain tidak terpengaruh):**
  ```bash
  cd /opt/rentalmobilvipjogja && docker compose -f docker-compose.shared-vps.yml down
  ```
  *(Data SQLite & foto upload tetap aman di Docker volume `rentalmobilvipjogja_agni_data` & `rentalmobilvipjogja_agni_uploads`.)*
