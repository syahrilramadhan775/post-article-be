# Post Article Service

REST API untuk mengelola artikel menggunakan Go, Gin, dan GORM. Service ini menerapkan pemisahan tanggung jawab berlapis: domain, application, HTTP delivery, dan infrastructure/persistence.

Dokumentasi ini menyediakan dua cara menjalankan service:

1. **Full Docker** — database, migration, seeder, dan API dijalankan melalui Docker Compose.
2. **Local tanpa container** — aplikasi Go, migration, dan seeder dijalankan langsung di mesin lokal. Database juga harus tersedia secara lokal.

## Fitur

- Membuat artikel.
- Menampilkan daftar artikel dengan pagination.
- Mengambil detail artikel berdasarkan ID.
- Mengganti seluruh data artikel melalui `PUT`.
- Mengubah status artikel saja melalui `PATCH`.
- Menghapus artikel.
- Validasi domain untuk title, content, category, dan status.
- Dukungan database MySQL, MariaDB, dan PostgreSQL melalui konfigurasi `DB_DRIVER`.
- Command terpisah untuk API, migration, dan seeder.

## Teknologi

- Go 1.25
- Gin
- GORM
- MySQL 8.4
- Docker Compose dan Docker Buildx (untuk mode Docker)

## Struktur direktori

```text
ArticleService/
├── cmd/
│   ├── api/             # HTTP API entry point
│   ├── migrate/         # Database migration entry point
│   └── seeder/          # Initial data entry point
├── internal/
│   ├── domain/          # Entity, aturan validasi, domain errors, repository contract
│   ├── application/     # Use case dan alur bisnis
│   ├── delivery/http/   # HTTP handlers, request DTO, dan router
│   ├── infrastructure/
│   │   ├── config/      # Pembacaan environment dan database DSN
│   │   └── persistence/ # GORM model, database connection, repository adapter
│   └── bootstrap/       # Dependency injection / composition root
├── migrations/
│   ├── mysql/
│   ├── mariadb/
│   └── postgres/
├── Dockerfile
├── .env.example
├── go.mod
└── README.md
```

---

# 1. Menjalankan Semuanya dengan Docker

setelah di clone dan sudah ke folder path root ![alt text](image.png) seperti tampilan ini.
bisa jalankan up melalui containerization.
Saya sudah sediakan docker compose yang bisa digunakan dalam menggunakan multi-containerization, secara orkestrasi dengan tahapan per tahapan
file berapa di infrastructure/docker-compose.yaml
Mode ini menjalankan database, migration, seeder, dan API di dalam container. Pengguna cukup menjalankan satu perintah 
`docker compose -f infrastructure/docker-compose.yaml -p post-articles up -d`.

## Prasyarat

- Docker Desktop (Windows/macOS) atau Docker Engine dan Docker Compose Plugin (Linux).
- Docker menggunakan **Linux Containers**.

## Konfigurasi Docker Compose

Gunakan Docker Compose yang mendefinisikan service berikut:

- `mysql`
- `article-migrate`
- `article-seeder`
- `article-api`

Pada konfigurasi default yang digunakan di dokumentasi ini, ArticleService tersambung ke **MySQL** menggunakan hostname internal `mysql` dan port `3306`. PostgreSQL dan MariaDB juga dapat dijalankan oleh Compose, tetapi tidak digunakan oleh API selama `DB_DRIVER` masih bernilai `mysql`.

Pastikan urutan dependency di Compose seperti berikut:

1. `article-migrate` menunggu MySQL berstatus `healthy`.
2. `article-seeder` menunggu `article-migrate` selesai dengan exit code `0`.
3. `article-api` menunggu `article-seeder` selesai dengan exit code `0`.

## Menjalankan seluruh stack

Dari direktori yang berisi `infrastructur/docker-compose.yml`:

```bash
docker compose -p post-article up -d
```

Urutan proses yang diharapkan:

```text
MySQL healthy
    ↓
article-migrate completed successfully
    ↓
article-seeder completed successfully
    ↓
article-api running
```

Seeder merupakan proses sekali jalan. Seeder tidak perlu terus berjalan setelah data awal berhasil dimasukkan.

## Platform yang didukung

Image multi-platform `linux/amd64` dan `linux/arm64` dapat digunakan pada:

| Sistem | Dukungan |
|---|---|
| Windows 10/11 dengan Docker Desktop dan Linux Containers | AMD64; ARM64 pada perangkat Windows ARM jika image ARM64 tersedia |
| macOS Intel | AMD64 |
| macOS Apple Silicon | ARM64 |
| Ubuntu / Linux Intel atau AMD | AMD64 |
| Ubuntu / Linux ARM | ARM64 |

Image ini adalah Linux container, bukan Windows Native Container. Pada Windows, gunakan Docker Desktop dengan mode Linux Containers/WSL2.

---

# 2. Menjalankan Secara Lokal (Tanpa Container)

Pada mode ini, API, migration, dan seeder dijalankan langsung menggunakan Go. Tidak ada container yang diperlukan. Database harus sudah terpasang dan berjalan di mesin lokal.

## Prasyarat

- Go 1.25 atau versi yang sesuai dengan direktif `go` pada `go.mod`.
- Salah satu database yang didukung dan sudah berjalan secara lokal:
  - MySQL
- Database, username, dan password sudah dibuat pada database server.

## Masuk ke direktori service

```bash
cd services/ArticleService
```

Sesuaikan path tersebut dengan lokasi repository di mesin masing-masing.

## Siapkan environment

Linux/macOS:

```bash
cp .env.example .env
```

Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Edit `.env` sesuai database lokal yang akan digunakan.

### Contoh konfigurasi MySQL

```dotenv
APP_ENV=development
HTTP_PORT=8080

DB_DRIVER=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=article
DB_USER=fullstack_test
DB_PASSWORD=P@ssw0rd
DB_SSLMODE=disable
```

Pastikan database dan user yang tercantum pada `.env` sudah dibuat dan memiliki izin terhadap database tersebut. Untuk PostgreSQL, `DB_SSLMODE` digunakan pada DSN PostgreSQL.

## Download dependency

```bash
go mod tidy
```

```bash
go mod download
```

## Jalankan migration

```bash
go run ./cmd/migrate
```

Command ini membuka koneksi menggunakan environment yang dipilih dan menjalankan GORM `AutoMigrate` untuk model artikel.

> Catatan: file SQL di direktori `migrations/mysql`, `migrations/mariadb`, dan `migrations/postgres` disediakan terpisah per dialect. Command `go run ./cmd/migrate` saat ini menjalankan GORM `AutoMigrate`; command tersebut tidak mengeksekusi file SQL dengan golang-migrate.

## Jalankan seeder

Setelah migration berhasil:

```bash
go run ./cmd/seeder
```

Seeder memasukkan data awal artikel dan memeriksa title yang sudah ada sebelum melakukan insert. Jalankan setelah migration selesai.

## Jalankan API

```bash
go run ./cmd/api
```

API berjalan pada port yang ditentukan oleh `HTTP_PORT`, secara default `8080`.

Untuk pengembangan, jalankan migration dan seeder masing-masing satu kali setelah database siap. API dapat dijalankan pada terminal terpisah.

---

# 3. Konfigurasi Environment

| Variable | Keterangan | Default aplikasi |
|---|---|---|
| `APP_ENV` | Environment aplikasi | `development` |
| `HTTP_PORT` | Port HTTP API | `8080` |
| `DB_DRIVER` | Database driver: `mysql` |
| `DB_HOST` | Host database | `127.0.0.1` |
| `DB_PORT` | Port database | Bergantung pada driver; MySQL `1501` |
| `DB_NAME` | Nama database | `article` |
| `DB_USER` | Username database | `fullstack_test` |
| `DB_PASSWORD` | Password database | `P@ssw0rd` |
| `DB_SSLMODE` | SSL mode untuk PostgreSQL | `disable` |

Default port aplikasi di atas mengikuti `Config.go`. Untuk local mode, isi `DB_PORT` dengan port database lokal. Untuk Docker Compose, gunakan port internal database pada network Compose (MySQL `3306`).

---

# 4. REST API

Health check berada di root dan tidak menggunakan prefix API. Endpoint artikel menggunakan prefix `/api`.

Base URL lokal: `http://localhost:8080`

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/article` | Membuat artikel |
| GET | `/api/article?limit=10&offset=0` | Daftar artikel dengan pagination |
| GET | `/api/article/{id}` | Detail artikel |
| PUT | `/api/article/{id}` | Mengganti seluruh data artikel |
| PATCH | `/api/article/{id}` | Mengubah status artikel saja |
| DELETE | `/api/article/{id}` | Menghapus artikel |

## Membuat artikel

`POST /api/article`

```json
{
  "title": "Building Maintainable Backend Services with Go",
  "content": "A maintainable backend starts with clear boundaries between business rules, application workflows, delivery mechanisms, and infrastructure. This separation keeps the core rules independent from HTTP frameworks and database vendors, making the service easier to test and evolve over time.",
  "category": "Engineering",
  "status": "publish"
}
```

Aturan validasi domain:

- `title`: 20–200 karakter.
- `content`: minimal 200 karakter.
- `category`: 3–100 karakter.
- `status`: `publish`, `draft`, atau `thrash`.

## Pagination

`GET /api/article?limit=10&offset=0`

- `limit` default `10`, nilai yang diterima `1` sampai `100`.
- `offset` default `0`, nilainya harus nol atau lebih.

## Mengubah status saja

`PATCH /api/article/{id}`

```json
{
  "status": "draft"
}
```

Endpoint ini menerima status saja; field artikel lainnya tidak perlu dikirim.

## Response

Response sukses create/detail menggunakan properti `data`. Response list menggunakan `data` dan `pagination`. Response error menggunakan bentuk:

```json
{
  "error": {
    "message": "error message"
  }
}
```

Status HTTP yang umum digunakan:

- `200 OK`: request berhasil.
- `201 Created`: artikel berhasil dibuat.
- `400 Bad Request`: request atau parameter tidak valid.
- `404 Not Found`: artikel tidak ditemukan.
- `422 Unprocessable Entity`: validasi domain gagal.
- `500 Internal Server Error`: kesalahan internal.

---

# 5. Database dan Migration

Aplikasi memilih database berdasarkan `DB_DRIVER`:

| `DB_DRIVER` | GORM dialector | Port umum lokal pada konfigurasi Compose infrastruktur |
|---|---|---:|
| `mysql` | MySQL | `1501` |

MariaDB menggunakan GORM MySQL dialector. Untuk local mode, sesuaikan host dan port dengan instalasi database pada mesin. Untuk Docker Compose, gunakan nama service sebagai host dan port internal container.

Folder `migrations/` memiliki file SQL yang dipisahkan berdasarkan dialect. Sementara itu, executable `cmd/migrate` pada implementasi saat ini menggunakan GORM `AutoMigrate` terhadap `ArticleModel`.

---

# 6. Postman

Postman collection tersedia di:

```text
Article Services.postman_collection.json
```

Import file tersebut ke Postman Collection.

---