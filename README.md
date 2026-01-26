<!-- Improved compatibility of back to top link: See: https://github.com/othneildrew/Best-README-Template/pull/73 -->

<a id="readme-top"></a>

[![Go][go-badge]][go-url] [![Gin][gin-badge]][gin-url]
[![PostgreSQL][postgres-badge]][postgres-url] [![Redis][redis-badge]][redis-url]
[![Docker][docker-badge]][docker-url] [![JWT][jwt-badge]][jwt-url]
[![Swagger][swagger-badge]][swagger-url]

## Flash Sale Reservation System API

API untuk reservasi stok terbatas dengan penanganan concurrency, rate limiting,
dan autentikasi JWT.

## Setup

### 1. Konfigurasi Environment Variables

`.envrc` dibutuhkan oleh konfigurasi Docker Compose.

Salin file contoh ke `.envrc`:

```bash
cp .envrc.example .envrc
```

Selanjutnya, export environment variables tersebut ke terminal.

**Opsi A: Menggunakan [direnv](https://direnv.net/)**

```bash
direnv allow .
```

**Opsi B: Manual**

```bash
source .envrc
```

### 2. Siapkan Infrastruktur (Database & Redis)

**Opsi A: Menggunakan Docker Compose (Otomatis)**

```bash
docker-compose up -d
```

Ini akan menjalankan PostgreSQL dan Redis siap pakai.

**Opsi B: Manual**

- Pastikan PostgreSQL berjalan.
- Pastikan Redis server berjalan.
- Sesuaikan `DB_ADDR` dan `REDIS_ADDR` di environment variables.

### 3. Migrasi & Seeding Data

Setelah database siap, jalankan perintah berikut untuk mengisi struktur tabel
dan data awal:

```bash
# Jalankan migrasi database
make migrate-up

# Isi data awal (50 item dummy)
make seed

# (Opsional) Buat user admin sekaligus
make admin email=admin@example.com password=rahasia123
```

### 4. Jalankan Aplikasi

Anda bisa menjalankan aplikasi menggunakan `go run` atau `air` (untuk hot-reload
saat development).

```bash
# Cara standar
go run ./cmd/server

# Atau menggunakan Air (jika terinstall)
air
```

Aplikasi akan berjalan di `http://localhost:8080`.

**Dokumentasi API (Swagger)** Akses dokumentasi lengkap endpoint di:
[http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## Environment Variables

Salin variabel berikut ke terminal Anda atau file `.envrc`. Nilai default sudah
tertanam di aplikasi jika dikosongkan.

```bash
# App
export PORT=

# Database
export DB_ADDR=
export DB_MAX_OPEN_CONNS=
export DB_MAX_IDLE_CONNS=
export DB_MAX_IDLE_TIME=

# Redis
export REDIS_ADDR=
export REDIS_PASSWORD=
export REDIS_DB=

# Auth
export AUTH_SECRET=
export AUTH_ISS=

# Rate Limiter
export RATE_LIMITER_ENABLED=
export RATELIMITER_REQUESTS_COUNT=
export RESERVE_RATE_LIMITER_ENABLED=
export RESERVE_RATELIMITER_REQUESTS_COUNT=

# Reservation Logic
export RESERVATION_EXPIRY_DURATION=
export RESERVATION_EXPIRY_INTERVAL=
```

## Arsitektur

### Diagram Struktur

```mermaid
graph TD
    User[Client / User] -->|HTTP Request| API[API Layer / Handler]
    API -->|Auth & Validation| Middleware
    Middleware --> API
    API -->|Business Logic| Service[Service Layer]
    Service -->|Data Access Atomic| Repo[Repository Layer]
    Repo -->|SQL Transaction| DB[(PostgreSQL)]
    Service -->|Expiry Management| Redis[(Redis)]

    subgraph "Internal App Components"
        API
        Middleware
        Service
        Repo
    end
```

- **API Layer**: Menangani HTTP request, validasi input, dan parsing response
  (`internal/api`).
- **Service Layer**: Mengandung logika bisnis, seperti kalkulasi expiry,
  koordinasi DB & Redis (`internal/service`).
- **Repository Layer**: Satu-satunya pintu akses ke database. Mengelola
  transaksi atomik (`internal/repository`).

## Strategi Concurrency

Sistem ini menggunakan **Optimistic Locking** dengan klausa `WHERE` pada level
SQL untuk mencegah overselling tanpa perlu locking meja (table lock) yang berat.

```mermaid
sequenceDiagram
    participant User1
    participant User2
    participant API
    participant DB

    Note over DB: Stock = 1

    User1->>API: Reserve Item 1
    User2->>API: Reserve Item 1 (Concurrent)

    par Parallel Execution
        API->>DB: UPDATE items SET stock = stock - 1 <br/>WHERE id = 1 AND stock >= 1
        API->>DB: UPDATE items SET stock = stock - 1 <br/>WHERE id = 1 AND stock >= 1
    end

    DB-->>API: User1: 1 row affected (Success)
    DB-->>API: User2: 0 row affected (Fail)

    API-->>User1: 200 OK (Reservation Created)
    API-->>User2: 409 Conflict (Out of Stock)

    Note over DB: Stock = 0
```

1.  **Atomic Decrement**: Stok dikurangi langsung di query `UPDATE`.
2.  **Safety Check**: Kondisi `AND stock >= quantity` menjamin stok tidak akan
    pernah minus.
3.  **Result Handling**: Repository mengecek `RowsAffected`. Jika 0, berarti
    gagal (overselling/race condition) dan transaksi rollback.

## Testing

### 1. Unit Test

Unit test digunakan untuk menguji logika bisnis pada service layer dan
memastikan mekanisme handling error serta kompensasi berjalan dengan benar
(menggunakan Mock).

```bash
go test -v ./internal/service/...
```

### 2. Stress Test (Concurrency)

Untuk memverifikasi bahwa sistem aman dari race condition (overselling) di
lingkungan nyata, Anda bisa menggunakan script pengujian beban yang tersedia.

1.  **Nonaktifkan Rate Limiter** Ubah konfigurasi di `.envrc` atau environment
    variables agar rate limiter tidak memblokir request pengujian kita:

    ```bash
    export RATELIMITER_ENABLED=false
    export RESERVE_RATELIMITER_ENABLED=false
    ```

    _Jangan lupa restart aplikasi jika sudah berjalan._

2.  **Jalankan Script Test** Script ini akan mensimulasikan 20 user melakukan
    pemesanan barang yang sama secara bersamaan.

    ```bash
    go run scripts/test_concurrency.go
    ```

    Perhatikan outputnya. Anda akan melihat beberapa request berhasil
    ([SUCCESS]) dan sisanya gagal ([FAILED]) dengan status conflict/habis, namun
    stok di database dipastikan tidak akan minus.

## Known Limitations

- Tidak ada pagination untuk list items/reservations.
- Scheduler berjalan in-process (belum dipisahkan ke worker/queue).
- Scheduler tidak berjalan secara real-time, dapat digantikan dengan message
  broker agar lebih tepat waktu.
- Unit test belum mencakup semua layer.

<!-- MARKDOWN LINKS & IMAGES -->

[go-badge]:
  https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white
[go-url]: https://go.dev/
[gin-badge]:
  https://img.shields.io/badge/Gin-008ECF?style=for-the-badge&logo=go&logoColor=white
[gin-url]: https://github.com/gin-gonic/gin
[postgres-badge]:
  https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white
[postgres-url]: https://www.postgresql.org/
[redis-badge]:
  https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white
[redis-url]: https://redis.io/
[docker-badge]:
  https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white
[docker-url]: https://www.docker.com/
[swagger-badge]:
  https://img.shields.io/badge/Swagger-85EA2D?style=for-the-badge&logo=swagger&logoColor=black
[swagger-url]: https://swagger.io/
[linkedin-badge]:
  https://img.shields.io/badge/LinkedIn-0077B5?style=for-the-badge&logo=linkedin&logoColor=white
[linkedin-url]: https://linkedin.com/in/ahmadreginald
[jwt-badge]:
  https://img.shields.io/badge/JWT-000000?style=for-the-badge&logo=JSON%20web%20tokens&logoColor=white
[jwt-url]: https://jwt.io/
[swagger-badge]:
  https://img.shields.io/badge/Swagger-85EA2D?style=for-the-badge&logo=swagger&logoColor=black
[swagger-url]: https://swagger.io/
