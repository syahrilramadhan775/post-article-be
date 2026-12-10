# ArticleService — Go REST API

Implementasi backend untuk **Test Backend – Sharing Vision 2023 (Use Case: Post Article)**. Service menggunakan Go, Gin, GORM, dependency injection, layered architecture, serta adapter persistence untuk MySQL, MariaDB, dan PostgreSQL.

## Fitur

- Create, list (limit/offset), detail, full update (PUT), status-only update (PATCH), dan delete article.
- Validasi title (20–200 karakter), content (minimal 200 karakter), category (3–100 karakter), dan status (`publish`, `draft`, `thrash`).
- Migration melalui command yang memilih dialect berdasarkan `DB_DRIVER`.
- Seeder idempotent.
- Docker Compose untuk PostgreSQL, MySQL, dan MariaDB.
- Postman Collection tersedia di `postman/ArticleService.postman_collection.json`.

## Struktur proyek

```text
ArticleService/
├── cmd/
│   ├── api/Main.go
│   ├── migrate/Main.go
│   └── seeder/Main.go
├── internal/
│   ├── domain/                 # Entity, aturan bisnis, repository contract
│   ├── application/            # Use case / business workflow
│   ├── delivery/http/          # HTTP handler dan routing
│   ├── infrastructure/
│   │   ├── config/             # Konfigurasi environment
│   │   └── persistence/        # GORM model, adapter, koneksi database
│   └── bootstrap/              # Dependency injection composition root
├── postman/
├── docker-compose.yml
└── Makefile
```

## Persiapan lokal

Jalankan perintah dari root monorepo (`backend-platform/`), bukan dari folder service:

```bash
cp .env.example .env
make infra-up
make migrate
make seed
make run
```

Konfigurasi database berada di `.env` root. `DB_DRIVER` menentukan engine dan port default. Lihat README root untuk instruksi switch database.

## REST API

Base URL: `http://localhost:8080`

| Method | Endpoint | Kegunaan |
|---|---|---|
| POST | `/article` | Membuat artikel |
| GET | `/article?limit=10&offset=0` | Daftar artikel dengan pagination |
| GET | `/article/{id}` | Detail artikel |
| PUT | `/article/{id}` | Mengganti seluruh field artikel |
| PATCH | `/article/{id}` | Memperbarui status artikel saja |
| DELETE | `/article/{id}` | Menghapus artikel |

Contoh request create/update:

```json
{
  "title": "Building Maintainable Backend Services",
  "content": "A maintainable backend starts with clear boundaries between business rules, application workflows, delivery mechanisms, and infrastructure. This separation keeps the core rules independent from HTTP frameworks and database vendors, making the service easier to test and evolve.",
  "category": "Engineering",
  "status": "publish"
}
```

Response sukses dibungkus dengan `data`; list juga mengembalikan metadata `pagination`. Error memakai format `error.message` dan HTTP status yang sesuai.

## Batas tanggung jawab dan database portability

`domain` dan `application` hanya mengenal `ArticleRepository` interface. GORM dan detail vendor berada di `infrastructure/persistence`; handler HTTP berada di `delivery/http`. Dependency disusun di `bootstrap`, sehingga implementasi repository dapat diganti tanpa mengubah business rules.

Catatan: portabilitas database bukan berarti satu file migration SQL berlaku untuk semua engine. Karena sintaks identity/auto increment berbeda, migration dipisahkan per dialect. MariaDB menggunakan GORM MySQL dialector karena kompatibel dengan protokol dan driver MySQL.

## Catatan keputusan implementasi

- Istilah status `thrash` dipertahankan persis seperti PDF, bukan diubah menjadi `trash`.
- Tabel bernama `posts`, dengan kolom `created_date` dan `updated_date`, mengikuti soal.
- Delete dilakukan secara fisik (hard delete), sesuai instruksi menghapus data.
- `PATCH /article/{id}` menerima payload status saja, misalnya `{ "status": "draft" }`. Operasi ini hanya mengubah kolom `status` dan metadata `updated_date`; field artikel lainnya tidak disentuh.
- Docker Compose menjalankan tiga database sekaligus; aplikasi menggunakan satu database per proses berdasarkan `DB_DRIVER`.

### Menambahkan adapter MongoDB

MongoDB tidak dijalankan di Docker Compose ini karena kebutuhan infrastruktur yang diminta secara eksplisit adalah PostgreSQL, MySQL, dan MariaDB. Namun kontrak `domain.ArticleRepository` tidak bergantung pada SQL atau GORM. Untuk MongoDB, tambahkan implementasi baru (misalnya `MongoArticleRepository`) di `internal/infrastructure/persistence` menggunakan MongoDB Go Driver, lalu pilih implementasi tersebut di `bootstrap` berdasarkan konfigurasi. `application.ArticleService`, entity, validasi, dan HTTP handler tidak perlu diubah. Migration SQL yang tersedia tentu tidak berlaku untuk MongoDB; pembuatan index/collection perlu disediakan oleh adapter atau proses bootstrap MongoDB.
