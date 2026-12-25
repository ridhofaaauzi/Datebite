# Analisis PRD DateBite v1.0

Dokumen ini berisi hasil analisis mendalam terhadap [DateBite_PRD_v1.0.md](../DateBite_PRD_v1.0.md) sebagai dasar teknis sebelum memasuki fase implementasi MVP.

---

## 1. Ringkasan Produk & Nilai Utama

**DateBite** (*Less Thinking, More Eating*) adalah aplikasi web responsif (mobile-first) berbahasa Indonesia untuk membantu dua orang (pasangan/teman) menentukan pilihan makanan dan mencari restoran bersama dalam waktu <= 3 menit.

**Tiga pilar inti MVP:**
1. **Partner Connection** — Ruang makan bersama (maksimal 2 anggota) menggunakan kode undangan unik (`DATE-XXXX`).
2. **Food Matching & Terserah Mode** — Rule-based matching engine + mode acak terfilter yang menghormati *hard-exclude* makanan yang tidak disukai salah satu anggota.
3. **Restaurant Finder, Wishlist & History** — Pencarian restoran berdasarkan jenis makanan, lokasi, dan budget, dilengkapi wishlist bersama dan riwayat makan.

---

## 2. Evaluasi Kelengkapan & Temuan Penting (Gaps & Clarifications)

Secara umum PRD sudah sangat terstruktur (mencakup persona, MoSCoW priority, business rules, NFR, arsitektur folder, entitas DB, dan draft API). Namun ada beberapa detail teknis yang perlu diputuskan dan dijaga saat implementasi:

### A. Autentikasi & Keamanan (AUTH-01..05, NFR-03..08)
- **Session Strategy:** Struktur frontend (`api-client.ts` dengan *auto refresh token*) dan backend (`middleware/origin` CSRF + `identity`) mengindikasikan pola **JWT Access Token (short-lived)** + **Refresh Token (HttpOnly Cookie / rotasi token di DB)**. Perlu tabel `refresh_tokens` tambahan di luar 11 entitas inti PRD.
- **Password Hashing:** Gunakan `argon2id` atau `bcrypt` (cost >= 12) sesuai NFR-03.
- **Authorization Isolation (BR-09, NFR-05):** Setiap endpoint ruang bersama (`partner-rooms`, `matching`, `wishlists` bersama, `history`) wajib memvalidasi keanggotaan `user_id` pada `partner_members`.

### B. Partner Room Lifecycle (PART-01..05, BR-01, BR-10)
- **Batas Anggota & Concurrency:** Validasi maksimal 2 anggota (BR-01, BR-10) harus dilindungi transaksi DB (`SELECT ... FOR UPDATE` pada `partner_rooms` saat `join`) agar tidak terjadi *race condition* ketika 2 orang memasukkan kode undangan bersamaan.
- **Multi-Room vs Single Active Room:** PRD menyebut *"Satu ruang aktif maksimal memiliki dua anggota"*. Pada MVP disarankan seorang user bisa memiliki 1 ruang aktif pada satu waktu (atau beberapa ruang dengan `status = active/archived`), serta bisa keluar dari ruang (PART-05).
- **Invite Code:** Format `DATE-XXXX` (alphanumeric uppercase, hindari karakter ambigu `0/O`, `1/I`) dengan `UNIQUE` constraint dan opsional `expires_at`.

### C. Food Matching & Terserah Mode (FM-01..08, TRS-01..07, BR-02..07)
- **Hard Exclusion (BR-03):** Makanan yang ditandai `disliked` oleh salah satu anggota wajib **dikeluarkan total** dari kandidat, baik di Food Matching maupun Terserah Mode.
- **Toleransi Pedas (FM-03):** Gunakan skala numerik (mis. `0 = Tidak Pedas`, `1 = Sedikit Pedas`, `2 = Sedang`, `3 = Pedas`) dan ambil `MIN(userA.spice_level, userB.spice_level)` sebagai batas atas aman untuk keduanya.
- **Fallback Rule (BR-05):** Jika irisan `liked` kedua user kosong, sistem melakukan fallback ke makanan yang *tidak dilarang* oleh keduanya dalam kategori/budget yang dipilih, dengan pesan penjelasan yang transparan.
- **Budget Range:** Standarisasi tier budget (mis. `1 = < Rp50rb`, `2 = Rp50rb–Rp100rb`, `3 = Rp100rb–Rp200rb`, `4 = > Rp200rb` per orang atau per 2 orang — konsisten di seluruh modul).

### D. Integrasi Restaurant Finder (REST-01..08, NFR-07)
- **Adapter Pattern:** Buat interface `RestaurantProvider` di `internal/modules/restaurant/domain/` sehingga implementasi bisa dimulai dengan **Mock/Seed Provider + OpenStreetMap/Overpass** untuk development tanpa biaya, lalu mudah di-swap ke **Google Places API (New)** di production.
- **Caching & Resilience (NFR-07):** Simpan hasil pencarian restoran ke tabel `restaurants` (atau Redis) dengan TTL untuk menekan biaya API, serta sediakan *graceful fallback* jika API eksternal timeout/down.
- **Navigasi (REST-07):** Deep-link ke Google Maps (`https://www.google.com/maps/dir/?api=1&destination=lat,lng`) tidak memerlukan biaya API tambahan.

### E. Wishlist & History (WISH-01..04, HIST-01..04)
- **Shared vs Personal Wishlist:** Tabel `wishlists` sebaiknya memiliki `user_id` (wajib) dan `room_id` (opsional/nullable) sehingga mendukung wishlist pribadi sekaligus wishlist bersama pasangan (WISH-04).

---

## 3. Arsitektur Teknis yang Disetup

| Layer | Teknologi | Catatan |
|---|---|---|
| **Backend** | Go (`go 1.27`), `chi/v5`, `pgx/v5`, `slog` | Modular Monolith 4-layer (`domain`, `application`, `infrastructure`, `delivery/http`) |
| **Database** | PostgreSQL 16 (via Docker Compose) | Migrasi SQL terpisah (`.up.sql` & `.down.sql`), UUID primary keys |
| **Cache (Opsional)** | Redis 7 (via Docker Compose profile) | Siap dipakai untuk rate-limiting & caching hasil Places API |
| **Frontend** | React 19, TypeScript, Vite, Tailwind CSS v4, TanStack Query, React Router v7 | Feature-Based Architecture, tema *Warm Cream & Coral*, mobile-first |
| **CI/CD** | GitHub Actions | Go vet/test/build + Frontend typecheck/build |

---

## 4. Rekomendasi Urutan Implementasi MVP

Mengikuti Section 16 PRD:
1. **Fase 1 (Setup — Selesai di tahap ini):** Monorepo, struktur backend 4-layer, struktur frontend feature-based, Docker Compose, migrasi awal DB, OpenAPI starter, CI workflow.
2. **Fase 2 (Foundation):** Implementasi penuh modul `identity` (register, login, refresh, logout, profile) + middleware auth & CSRF.
3. **Fase 3 (Partner & Preferences):** Modul `partner` (create/join/leave room) + seed master `food_categories` & `foods` + modul `preference`.
4. **Fase 4 (Core Engine):** Modul `matching` (algoritma scoring + hard-exclude + fallback + Terserah Mode).
5. **Fase 5 (Restaurant Finder):** Modul `restaurant` dengan adapter provider + integrasi peta/navigasi.
6. **Fase 6 (Supporting & Polish):** Modul `wishlist` dan `history`, pengujian integrasi isolasi ruang (BR-09/NFR-05), dan optimasi responsivitas mobile.
