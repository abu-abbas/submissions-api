# Submissions API

RESTful API **Sistem Manajemen Pengajuan Layanan** yang dibangun dengan [Laravel for Go](https://github.com/laravel/go-framework) (`go.laravel.com` v0.4.0) dan SQLite.

Fitur utama:

- Autentikasi token Bearer (login, logout, token kedaluwarsa, token disimpan sebagai hash).
- CRUD pengajuan dengan soft delete.
- Workflow status pengajuan: `draft → submitted → approved/rejected`, `rejected → draft`.
- Otorisasi berbasis policy: user hanya mengakses pengajuannya sendiri, admin mengakses semuanya.
- Pagination, filter, dan sorting.
- Format error JSON yang konsisten, global error handler, dan log terstruktur.
- Rate limiting, security header, dan kontrol OWASP lain (lihat [Keamanan (OWASP)](#keamanan-owasp)).
- Unit test, feature test, dan Postman collection.

## Daftar isi

- [Pemetaan kriteria penilaian](#pemetaan-kriteria-penilaian)
- [Cara menjalankan](#cara-menjalankan)
- [Struktur API](#struktur-api)
- [Workflow status](#workflow-status)
- [Format respons](#format-respons)
- [Arsitektur](#arsitektur)
- [Keputusan teknis](#keputusan-teknis)
- [Keamanan (OWASP)](#keamanan-owasp)
- [Logging](#logging)
- [Testing](#testing)
- [Postman](#postman)
- [Performa](#performa)

## Pemetaan kriteria penilaian

| Kriteria / tugas soal | Di mana |
| --- | --- |
| Arsitektur & desain (25%) | [Arsitektur](#arsitektur): route → middleware → controller tipis → requests / policies / actions / repositories / responses |
| Kualitas kode (25%) | `gofmt`, `go vet`, `staticcheck` bersih; CI di setiap push |
| Security (20%) | [Keamanan (OWASP)](#keamanan-owasp), `govulncheck` di CI |
| Error handling & logging (15%) | [Format respons](#format-respons), [Logging](#logging), `bootstrap/errors.go` |
| Testing & dokumentasi | [Testing](#testing) (58 test, cakupan ±85%), README ini, [Postman](#postman), `docs/hasil-uji/` |
| Tugas 1 Migration | `database/migrations/` (FK `user_id`, indeks komposit, enum + konstanta status) |
| Tugas 2 Endpoint + Policy | `routes/api.go`, `policies/submission.go` |
| Tugas 3 Validasi & error | `requests/`, `bootstrap/errors.go` |
| Tugas 4 Pagination, filter, sorting | `requests.SubmissionFilters`, `repositories.Submissions.Paginate` |
| Tugas 5 Logging terstruktur | `bootstrap/errors.go`, `handlers/apitokens.LogUser` |
| Tugas 6 Unit test | `tests/unit`, `tests/feature` |
| Siap production | Binary tunggal, [Docker](#docker), health check `/up`, graceful shutdown bawaan framework |

Beda dengan teks soal, karena permintaan proyek ini: Laravel for Go dipakai sebagai ganti Laravel PHP, sehingga Sanctum diganti token buatan sendiri dengan cara kerja yang sama, dan route berbahasa Inggris (`/api/submissions`, bukan `/api/pengajuan`).

## Cara menjalankan

Kebutuhan: Go 1.27 atau lebih baru. Driver SQLite ditulis murni dengan Go, jadi tidak perlu compiler C maupun server database.

```shell
cp .env.example .env
go run . key:generate          # mengisi APP_KEY di .env
go run . migrate --seed        # membuat storage/database.sqlite + data demo
go run .                       # server di http://127.0.0.1:8000
```

Akun demo dari seeder (password keduanya `password`):

| Email | Role |
| --- | --- |
| `admin@example.com` | admin |
| `user@example.com` | user |

Untuk production, build satu binary lalu jalankan:

```shell
go build -trimpath -ldflags="-s -w" -o app .
APP_ENV=production APP_DEBUG=false GOMEMLIMIT=64MiB ./app migrate --force
APP_ENV=production APP_DEBUG=false GOMEMLIMIT=64MiB ./app
```

### Docker

Image memakai binary statis di atas `distroless` (tanpa shell), berjalan sebagai user non-root, dan menyimpan database di volume `/srv/storage`:

```shell
docker build -t submissions-api .
KEY=base64:$(openssl rand -base64 32)
docker run --rm -v data:/srv/storage -e APP_KEY=$KEY submissions-api migrate --force
docker run -d -p 8000:8000 -v data:/srv/storage \
  -e APP_KEY=$KEY -e APP_URL=https://api.example.com submissions-api
```

Perintah lain:

| Perintah | Fungsi |
| --- | --- |
| `go run . migrate:fresh --seed` | Membuat ulang database beserta data demo |
| `go run . tokens:prune` | Menghapus token yang sudah kedaluwarsa (juga dijadwalkan harian lewat `schedule:work`) |
| `go run . route:list` | Menampilkan daftar route |
| `go test ./...` | Menjalankan semua test |

### Variabel lingkungan

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `DATABASE_URL` | `sqlite:storage/database.sqlite` | Lokasi file SQLite |
| `APP_URL` | `http://localhost:8000` | Di production, isi dengan domain API; request dengan header `Host` lain ditolak (400) |
| `APP_DEBUG` | `true` di `.env.example` | **Wajib `false` di production**, agar pesan error internal tidak bocor |
| `TOKEN_TTL_MINUTES` | `1440` | Masa berlaku token (menit) |
| `LOGIN_ATTEMPTS_PER_MINUTE` | `5` | Batas percobaan login per kombinasi email + IP |
| `API_RATE_LIMIT_PER_MINUTE` | `120` | Batas request per user per menit (`0` = tanpa batas) |
| `CACHE_STORE` | `memory` | Penyimpan hitungan rate limit; pakai `database` bila ada lebih dari satu proses |
| `LOG_FORMAT` | `text` | `json` untuk production agar mudah diindeks |

## Struktur API

Semua endpoint berada di bawah prefix `/api`, menerima dan mengembalikan JSON. Endpoint selain login wajib mengirim header `Authorization: Bearer <token>`.

| Method | Endpoint | Deskripsi | Akses |
| --- | --- | --- | --- |
| `POST` | `/api/login` | Login, menerbitkan token | Publik |
| `POST` | `/api/logout` | Mencabut token yang sedang dipakai | Token |
| `GET` | `/api/user` | Profil user yang login | Token |
| `GET` | `/api/submissions` | Daftar pengajuan (pagination, filter, sorting) | Token |
| `POST` | `/api/submissions` | Membuat pengajuan (status awal `draft`) | Token |
| `GET` | `/api/submissions/{id}` | Detail pengajuan | Pemilik atau admin |
| `PUT`/`PATCH` | `/api/submissions/{id}` | Mengubah judul/deskripsi dan/atau status | Pemilik atau admin |
| `DELETE` | `/api/submissions/{id}` | Soft delete | Pemilik (hanya draft) atau admin |
| `GET` | `/up` | Health check | Publik |

Nama route, method, dan function memakai bahasa Inggris. Endpoint `/api/pengajuan` di soal menjadi `/api/submissions`.

### Login

```http
POST /api/login
Content-Type: application/json

{"email": "user@example.com", "password": "password", "device_name": "postman"}
```

```json
{
  "data": {
    "access_token": "sapi_…",
    "token_type": "Bearer",
    "expires_at": "2026-12-22T11:17:43Z",
    "user": {"id": 2, "name": "Pengguna Demo", "email": "user@example.com", "role": "user"}
  }
}
```

### Membuat dan mengubah pengajuan

```json
POST /api/submissions
{"title": "Permohonan laptop baru", "description": "Laptop lama rusak."}

PUT /api/submissions/1
{"title": "Judul revisi"}          // hanya saat status draft
{"status": "submitted"}            // pindah status sesuai workflow
```

Validasi: `title` wajib, 3–255 karakter; `description` wajib, maksimal 5000 karakter; `status` salah satu dari `draft`, `submitted`, `approved`, `rejected` (nilai versi spesifikasi `diajukan`, `disetujui`, `ditolak` juga diterima). Field lain di body (misalnya `user_id` atau `status` saat create) diabaikan.

### Pagination, filter, sorting

```
GET /api/submissions?status=submitted&sort=created_at&order=desc&per_page=15&page=1
```

| Parameter | Nilai | Default |
| --- | --- | --- |
| `status` | `draft`, `submitted`, `approved`, `rejected` (atau `diajukan`, `disetujui`, `ditolak`) | semua |
| `sort` | `created_at`, `updated_at`, `title`, `status`, `id` | `created_at` |
| `order` | `asc`, `desc` | `desc` |
| `per_page` | 1–100 | 15 |
| `page` | ≥ 1 | 1 |

Nilai query yang tidak valid diabaikan dan diganti nilai default, sehingga kolom sort tidak pernah berasal langsung dari input client.

## Workflow status

```
draft ──(pemilik/admin)──▶ submitted ──(admin)──▶ approved
  ▲                           │
  └────(pemilik/admin)── rejected ◀──(admin)──┘
```

| Aturan | Respons bila dilanggar |
| --- | --- |
| Transisi hanya mengikuti panah di atas | `409 INVALID_STATUS_TRANSITION` |
| Hanya admin yang boleh `approved`/`rejected` | `403 FORBIDDEN` |
| Judul/deskripsi hanya bisa diubah saat `draft` | `409 SUBMISSION_LOCKED` |
| Pemilik hanya bisa menghapus saat `draft`; admin bebas | `409 SUBMISSION_LOCKED` |
| User lain tidak boleh melihat/mengubah/menghapus | `403 FORBIDDEN` |

Status disimpan di database sesuai spesifikasi (`draft`, `diajukan`, `disetujui`, `ditolak`) sebagai kolom enum dan konstanta Go (`models.StatusDraft`, dst.).

## Format respons

Sukses: satu resource dibungkus `data`; daftar berisi `data`, `meta`, dan `links`.

```json
{
  "data": [
    {"id": 3, "title": "…", "description": "…", "status": "draft", "owner_id": 2,
     "created_at": "2026-12-21T11:11:12Z", "updated_at": "2026-12-21T11:11:12Z"}
  ],
  "meta": {"current_page": 1, "per_page": 15, "total": 3, "last_page": 1},
  "links": {"next": null, "prev": null}
}
```

Semua error memakai bentuk yang sama, dibuat oleh global error handler di `bootstrap/errors.go`:

```json
{
  "message": "The title field is required. (and 1 more error)",
  "error_code": "VALIDATION_FAILED",
  "request_id": "c803abdbb72ff2c38dfed02c0135a707",
  "errors": {"title": ["The title field is required."], "description": ["The description field is required."]}
}
```

| HTTP | `error_code` |
| --- | --- |
| 400 | `BAD_REQUEST` (JSON rusak) |
| 401 | `UNAUTHENTICATED`, `INVALID_CREDENTIALS` |
| 403 | `FORBIDDEN` |
| 404 | `NOT_FOUND` |
| 409 | `INVALID_STATUS_TRANSITION`, `SUBMISSION_LOCKED` |
| 413 | `PAYLOAD_TOO_LARGE` |
| 422 | `VALIDATION_FAILED` |
| 429 | `TOO_MANY_REQUESTS` (dengan header `Retry-After`) |
| 500 | `SERVER_ERROR` (pesan diganti "Server Error" saat `APP_DEBUG=false`) |

`request_id` sama dengan header `X-Request-Id` dan muncul di setiap baris log request tersebut.

## Arsitektur

```
HTTP ─▶ routes/api.go ─▶ middleware (guard token, log user, throttle, security header)
          │
          ▼
   handlers/<resource>   controller tipis: baca input, panggil lapisan lain, kembalikan respons
     ├── requests/        validasi input (setara FormRequest) + transposisi field API → kolom DB
     ├── policies/        siapa yang boleh (Policy)
     ├── actions/         aturan workflow status (kapan aksi boleh)
     ├── repositories/    akses data (repository pattern, berupa interface)
     └── responses/       transposisi kolom DB → field API (setara API Resource)
```

| Direktori | Isi |
| --- | --- |
| `bootstrap/` | Konfigurasi aplikasi, tuning SQLite, middleware global, global error handler |
| `routes/api.go` | Definisi route |
| `handlers/` | Controller per resource: `sessions` (login/logout), `submissions`, `profile`, `apitokens` (guard) |
| `requests/` | Struct input + aturan validasi |
| `responses/` | Struct output + transposisi field dan status |
| `policies/` | Policy otorisasi pengajuan |
| `actions/` | Aturan workflow pengajuan |
| `repositories/` | Interface + implementasi database untuk pengajuan dan token |
| `models/` | Model `User`, `Submission` (tabel `pengajuans`), `AccessToken`, konstanta status |
| `support/apierror/` | Error domain dengan status HTTP dan `error_code` |
| `security/` | Middleware security header dan rate limit per user |
| `database/` | Migration, factory, seeder |
| `services/` | Wiring dependensi (repository) dan setting dari `.env` |
| `tests/unit`, `tests/feature` | Unit test dan feature test |
| `postman/` | Postman collection |
| `docs/hasil-uji/` | Hasil uji API (newman, curl, contoh log), dalam teks dan screenshot |
| `Dockerfile` | Image production (distroless, non-root) |

### Transposisi field

Tabel mengikuti spesifikasi (`pengajuans.judul`, `pengajuans.deskripsi`, status berbahasa Indonesia). Client hanya melihat nama berbahasa Inggris:

| Kolom database | Field API |
| --- | --- |
| `judul` | `title` |
| `deskripsi` | `description` |
| `user_id` | `owner_id` |
| `status = diajukan / disetujui / ditolak` | `status = submitted / approved / rejected` |
| `deleted_at`, `password`, `token_hash` | tidak pernah dikirim |

Arah masuk ada di `requests` (`StoreSubmission.Submission`, `UpdateSubmission.Changes`, `SubmissionFilters.Filter`), arah keluar ada di `responses` (`FromSubmission`, `Submissions`).

## Keputusan teknis

- **Laravel for Go, bukan Laravel PHP.** Mengikuti permintaan. Konsep Laravel tetap dipakai: route, middleware, policy, form request (struct `Rules()`), API resource (package `responses`), migration, factory, seeder.
- **Token ala Sanctum.** Laravel Go belum punya Sanctum, jadi token dibuat sendiri: 32 byte acak (`crypto/rand`) berawalan `sapi_`, yang disimpan hanya hash SHA-256-nya di `personal_access_tokens` (indeks unik). Token punya masa berlaku, dicabut saat logout, dan bisa dibersihkan dengan `tokens:prune`. Satu query (subquery lewat indeks hash) cukup untuk mengautentikasi request.
- **Repository pattern.** Handler dan action hanya mengenal interface `SubmissionRepository` dan `TokenRepository` yang dipasang di `services/services.go`. Unit test `tests/unit/actions_test.go` memakai repository palsu di memori untuk menguji aturan workflow.
- **Slim controller.** Setiap handler hanya: baca input lewat `requests`, otorisasi lewat `policies`, jalankan `actions`/`repositories`, kembalikan `responses`.
- **Policy vs workflow.** "Siapa" (403) ada di `policies`, "kapan" (409) ada di `actions`. Transisi tidak valid dicek lebih dulu sehingga `draft → approved` selalu 409, sedangkan `submitted → approved` oleh user biasa 403.
- **403 untuk data milik user lain.** Sesuai kriteria soal ("Authorization gagal"). Bila ingin menyembunyikan keberadaan data, policy cukup diganti `auth.DenyAsNotFound()`.
- **Soft delete** lewat kolom `deleted_at`. Semua query repository menyaring `deleted_at IS NULL`, sehingga data terhapus menjadi 404 tetapi tetap tersimpan untuk audit.
- **Database.** Foreign key `user_id` dengan indeks komposit `(user_id, deleted_at, status, created_at)` untuk daftar milik user dan `(deleted_at, status, created_at)` untuk daftar admin. Hapus user dengan pengajuan ditolak database (`RESTRICT`); token ikut terhapus (`CASCADE`).
- **Throughput tinggi, memori kecil.** SQLite memakai WAL (bawaan driver), `synchronous=NORMAL`, `temp_store=MEMORY`, cache 8 MB per koneksi. Ukuran halaman dibatasi 100, respons dibangun dari satu halaman saja, rate limit memakai cache memori (tanpa tulis ke disk per request), dan last-used token sengaja tidak dicatat agar request baca tidak menulis ke database. Set `GOMEMLIMIT` untuk membatasi heap di production.
- **PUT dan PATCH** sama-sama menerima sebagian field (`validation.Sometimes`), sehingga client bisa mengubah konten, status, atau keduanya dalam satu request.

## Keamanan (OWASP)

| Risiko (OWASP API Security Top 10 2023) | Kontrol |
| --- | --- |
| API1 Broken Object Level Authorization | Policy di setiap `show`/`update`/`delete`; daftar milik user selalu disaring `user_id` di query |
| API2 Broken Authentication | Password bcrypt, token acak 256-bit yang disimpan sebagai hash, masa berlaku token, logout mencabut token, throttle login per email + IP dan per IP, pesan login gagal tidak membedakan email salah atau password salah |
| API3 Broken Object Property Level Authorization | Input divalidasi ke struct khusus (bukan model), jadi `user_id`, `role`, atau `status` saat create tidak bisa disisipkan; respons memakai struct `responses` sehingga `password`, `token_hash`, `deleted_at` tidak pernah terkirim |
| API4 Unrestricted Resource Consumption | Rate limit per user (`API_RATE_LIMIT_PER_MINUTE`), `per_page` maksimal 100, batas panjang field, batas ukuran body 2 MiB dan timeout 30 detik bawaan framework |
| API5 Broken Function Level Authorization | Approve/reject hanya admin (policy `ChangeSubmissionStatus`) |
| API8 Security Misconfiguration | Error 5xx tidak membocorkan detail saat `APP_DEBUG=false`; header `Cache-Control: no-store`, `Content-Security-Policy`, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, HSTS di production; CORS dibatasi ke `/api/*` tanpa credential |
| Injection (OWASP Top 10 A03) | Semua query lewat query builder dengan binding; kolom sort lewat allow-list; route `{id}` hanya menerima angka |
| Logging & monitoring (A09) | Log terstruktur untuk setiap error dengan `request_id`, `user_id`, `endpoint`, `error_code`; password dan token tidak pernah ditulis ke log |

## Logging

Laravel menulis log lewat `log/slog`. Setiap request yang gagal dicatat oleh global error handler dengan field:

- `request_id` (ditambahkan otomatis, sama dengan header `X-Request-Id`)
- `user_id` (ditambahkan middleware `apitokens.LogUser` setelah token valid)
- `endpoint` (method + path)
- `error_code` dan `status`

Level: `ERROR` untuk 5xx, `WARN` untuk 401/403/409/413/429, `INFO` untuk 404/422. Error 5xx juga dicatat framework lengkap dengan lokasi file dan tipe error. Contoh (`docs/hasil-uji/log-contoh.txt`):

```text
level=WARN msg="Request failed." status=409 error_code=INVALID_STATUS_TRANSITION endpoint="PUT /api/submissions/1" request_id=57152bbb194bbcdcfd6e45a5ad3c287d user_id=2
```

Set `LOG_FORMAT=json` untuk log JSON per baris, dan `LOG_CHANNEL=stderr,daily` untuk menyimpan file harian di `storage/logs`.

## Testing

```shell
go test ./...            # semua test
go test ./tests/unit     # unit test
go test ./tests/feature  # feature test (HTTP)
go test -race ./...      # dengan race detector
```

Setiap test memakai database SQLite di memori yang dibuat dari migration, jadi tidak perlu setup apa pun.

- **Feature test** (`tests/feature`, 31 test): login, login gagal, validasi, throttle login, throttle API, token kedaluwarsa, logout, akses tanpa token, create/list/show/update/delete, filter-sort-pagination, sort tidak dikenal, authorization gagal (403), 404, workflow status lengkap, soft delete, header keamanan, format error, error 500 yang tidak membocorkan detail, dan isi log (`request_id`, `user_id`, `endpoint`, `error_code`).
- **Unit test** (`tests/unit`, 27 test): transisi workflow, transposisi request dan response, aturan validasi, policy, kode error, repository (filter, soft delete, update parsial, token hash/kedaluwarsa/cabut), dan action workflow dengan repository palsu.

Test minimal yang diminta soal: create pengajuan (`TestUsersCanCreateASubmission`), authorization gagal (`TestUsersCannotViewOtherUsersSubmissions` dan kawan-kawan), validasi error (`TestCreatingASubmissionValidatesItsInput`).

Cakupan test sekitar 85% dari seluruh statement aplikasi:

```shell
go test -coverpkg=./... -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1
```

CI GitHub Actions (`.github/workflows/ci.yml`) menjalankan `gofmt`, `go vet`, `staticcheck`, `govulncheck`, `go test -race` dengan cakupan, build binary, serta build dan smoke test image Docker.

## Postman

Import `postman/submissions-api.postman_collection.json`. Variabel koleksi `base_url` default `http://127.0.0.1:8000/api`. Jalankan folder secara berurutan (Collection Runner) setelah `go run . migrate:fresh --seed`; token login otomatis disimpan ke variabel `token` dan `admin_token`.

Hasil uji coba:

- Newman: 26 request, 37 assertion, 0 gagal.
- curl: login, daftar dengan filter/sort/paginasi, validasi gagal, akses data user lain (403), transisi tidak valid (409), dan akses tanpa token (401).
- Log server untuk request-request gagal di atas.

Screenshot dibuat dari output terminal asli saat uji di atas dijalankan (token disamarkan).

| Uji | Screenshot | Teks |
| --- | --- | --- |
| Newman | [newman.png](docs/hasil-uji/newman.png) | [newman.txt](docs/hasil-uji/newman.txt) |
| curl: login & daftar | [curl-login-dan-list.png](docs/hasil-uji/curl-login-dan-list.png) | [curl-login-dan-list.txt](docs/hasil-uji/curl-login-dan-list.txt) |
| curl: error | [curl-error.png](docs/hasil-uji/curl-error.png) | [curl-error.txt](docs/hasil-uji/curl-error.txt) |
| Log terstruktur | [log-contoh.png](docs/hasil-uji/log-contoh.png) | [log-contoh.txt](docs/hasil-uji/log-contoh.txt) |

![Hasil curl: error](docs/hasil-uji/curl-error.png)

Menjalankan collection dari terminal:

```shell
npx newman run postman/submissions-api.postman_collection.json
```

## Performa

Uji beban sederhana (64 koneksi bersamaan selama 10 detik, generator beban di mesin yang sama, 4 vCPU, `API_RATE_LIMIT_PER_MINUTE=0`):

| Endpoint | Throughput | Memori (RSS puncak) |
| --- | --- | --- |
| `GET /api/submissions?per_page=15` | ±5.400 req/s | ±49 MB |
| `GET /api/submissions/{id}` | ±7.600 req/s | ±49 MB |

Angka ini indikatif, bukan benchmark resmi; hasil di mesin lain akan berbeda.
