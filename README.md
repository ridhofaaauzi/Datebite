# DateBite

> **Less Thinking, More Eating.**  
> Aplikasi web responsif untuk membantu dua orang menentukan pilihan makanan dan menemukan restoran bersama berdasarkan preferensi, anggaran, dan lokasi.

## Fitur MVP yang Sudah Tersedia

1. **Authentication & Profile** — Registrasi, login, refresh token otomatis (`HttpOnly` cookie), logout, dan profil pengguna.
2. **Partner Connection** — Ruang makan bersama dengan kode undangan unik (`DATE-XXXX`), pembatasan transaksi maksimal 2 anggota, dan keluar ruang.
3. **Food Preferences** — Katalog kategori & makanan Indonesia, toggle Suka / Hindari (pantangan), dan slider toleransi pedas.
4. **Food Matching Engine** — Penggabungan preferensi dua anggota, *hard-exclude* makanan pantangan, batas pedas aman `MIN(userA, userB)`, dan fallback transparan.
5. **Terserah Mode** — Pilihan acak terfilter (budget & kategori) dengan 1 pilihan utama + alternatif dan fitur **Spin Ulang**.
6. **Restaurant Finder** — Pencarian restoran berdasarkan makanan, budget, dan lokasi (kalkulasi jarak Haversine), pratinjau peta OpenStreetMap, dan navigasi Google Maps.
7. **Wishlist Date & History** — Simpan restoran favorit (pribadi & bersama pasangan), catat riwayat kunjungan, riwayat sesi matching, dan statistik kategori favorit.

## Prasyarat

- **Go** >= 1.24
- **Node.js** >= 20 & **npm**
- **Docker** & **Docker Compose**

## Cara Menjalankan Lokal

### 1. Environment & PostgreSQL

```bash
cp .env.example .env
docker compose up -d --wait postgres
```

### 2. Migrasi & Seed Database

```bash
cd backend
# PowerShell:
$env:DATABASE_URL="postgres://datebite:datebite_secret@localhost:5432/datebite?sslmode=disable"
go run ./cmd/migrate -dir up
```

### 3. Jalankan Backend API

```bash
cd backend
$env:DATABASE_URL="postgres://datebite:datebite_secret@localhost:5432/datebite?sslmode=disable"
go run ./cmd/api
```

Server berjalan di `http://localhost:8080` (`GET /healthz`, `GET /readyz`).

### 4. Jalankan Frontend (React + Vite)

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:5173`.

## Menjalankan Pengujian (Termasuk E2E terhadap PostgreSQL)

```bash
cd backend
$env:DATABASE_URL="postgres://datebite:datebite_secret@localhost:5432/datebite?sslmode=disable"
go test -v ./...
```

## Dokumentasi

- [PRD v1.0](./DateBite_PRD_v1.0.md)
- [Analisis PRD](./docs/PRD_ANALYSIS.md)
- [OpenAPI Spec](./backend/api/openapi.yaml)
