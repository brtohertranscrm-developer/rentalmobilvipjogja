#!/usr/bin/env bash
set -euo pipefail

COMPOSE_FILE="docker-compose.shared-vps.yml"

if [[ ! -f ".env" ]]; then
  echo "ERROR: File .env belum ditemukan."
  echo "Jalankan: cp .env.example .env && nano .env (wajib ganti ADMIN_PASSWORD)"
  exit 1
fi

set -a
# shellcheck disable=SC1091
source .env
set +a

BACKEND_PORT="${BACKEND_HOST_PORT:-18080}"
FRONTEND_PORT="${FRONTEND_HOST_PORT:-14321}"

if [[ "${ADMIN_PASSWORD:-}" == "" || "${ADMIN_PASSWORD}" == "GantiPasswordKuat123!" ]]; then
  echo "ERROR: ADMIN_PASSWORD masih default. Ganti di .env dengan password kuat!"
  exit 1
fi

# Safety check: ensure host loopback ports are not occupied by another unrelated service
check_port() {
  local port="$1"
  local label="$2"
  if ss -tlnH "sport = :${port}" 2>/dev/null | grep -q .; then
    # Allow if already bound by our own compose project containers
    if docker compose -f "${COMPOSE_FILE}" ps -q 2>/dev/null | grep -q .; then
      echo "INFO: Port ${port} (${label}) sedang digunakan oleh container stack ini (lanjut update)."
    else
      echo "ERROR: Port ${port} (${label}) sudah dipakai aplikasi lain di VPS!"
      echo "Ganti ${label} di .env (misal 18081 / 14322) lalu jalankan ulang script ini."
      exit 1
    fi
  fi
}

check_port "${BACKEND_PORT}" "BACKEND_HOST_PORT"
check_port "${FRONTEND_PORT}" "FRONTEND_HOST_PORT"

echo "=> Building & starting isolated stack (tidak menyentuh port 80/443 atau web lain)..."
docker compose -f "${COMPOSE_FILE}" up -d --build

echo "=> Menunggu backend sehat..."
for i in $(seq 1 20); do
  if curl -fsS "http://127.0.0.1:${BACKEND_PORT}/healthz" >/dev/null 2>&1; then
    echo "OK: Backend sehat di 127.0.0.1:${BACKEND_PORT}"
    break
  fi
  sleep 2
done

echo "=> Mengecek frontend di 127.0.0.1:${FRONTEND_PORT}..."
curl -fsS -o /dev/null -w "OK: Frontend HTTP %{http_code}\n" "http://127.0.0.1:${FRONTEND_PORT}/"

echo ""
echo "Selesai! Aplikasi terisolasi aktif di:"
echo "  - Frontend : http://127.0.0.1:${FRONTEND_PORT}"
echo "  - Backend  : http://127.0.0.1:${BACKEND_PORT}"
echo "Langkah terakhir: pasang deploy/nginx-rentalmobilvipjogja.conf atau deploy/caddy-snippet.Caddyfile ke reverse proxy VPS Anda."
