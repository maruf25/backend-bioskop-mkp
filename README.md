# Bioskop Backend - MKP Backend Test

Backend untuk simulasi booking bioskop. Project ini dibuat untuk kebutuhan backend test PT Mitra Kasih Perkasa.

Dibuat oleh: **Ma'ruf Fiardy**

## Dipakai untuk apa

Project ini jadi backend API untuk flow dasar booking bioskop:

- Login user dengan JWT
- Preview jadwal tayang
- Create jadwal tayang
- Update jadwal tayang
- Delete jadwal tayang
- Cek conflict jadwal berdasarkan durasi film
- Simpan harga tiket per seat type

Stack:

- Go
- Gin
- GORM
- PostgreSQL
- JWT
- Repository pattern

## Struktur project

```text
backend-test/
├─ cmd/                 # command: server, migrate, fresh, seed
├─ config/              # database, JWT config
├─ handlers/            # request/response logic
├─ middleware/          # auth middleware
├─ models/              # table model
├─ repositories/        # query database
├─ routes/              # register route
├─ seeds/               # seed data awal
├─ main.go
└─ README.md
```

## Environment

Buat file `.env` di root project.

Contoh:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/bioskop_test?sslmode=disable
JWT_SECRET=ganti-rahasia-ini
PORT=8080
```

Catatan:

- `DATABASE_URL` wajib ada.
- `JWT_SECRET` boleh kosong, tapi lebih baik diisi.
- `PORT` kosong = default `8080`.

## Command utama

Jalankan dari folder `backend-test`.

### 1. Reset database + migrate ulang

```bash
go run main.go --fresh
```

Ini akan drop semua tabel lalu migrate ulang.

Isi tabel yang di-drop:

```text
users
branches
seat_types
seat_layouts
seat_layout_cells
studios
studio_seats
movies
schedules
schedule_prices
bookings
booking_seats
```

### 2. Seed data awal

```bash
go run main.go --seed
```

Seed ini hanya jalan kalau tabel masih kosong.

Data default:

```text
Admin:
email    = admin@bioskop.com
password = admin123

Customer:
email    = budi@email.com
password = customer123
```

Film:

```text
ID 1 = Avengers: Secret Wars, durasi 160 menit
ID 2 = Dilan 1991, durasi 120 menit
ID 3 = Toy Story 5, durasi 105 menit
```

Seat type:

```text
ID 1 = Regular
ID 2 = VIP
ID 3 = Couple
ID 4 = Family
ID 5 = Gang
ID 6 = Kosong
```

Studio:

```text
ID 1 = Studio 1
ID 2 = Studio 2
ID 3 = Studio 3
```

### 3. Jalankan server

```bash
go run main.go
```

Server jalan di:

```text
http://localhost:8080
```

## Flow biasa development

Kalau mau mulai dari database kosong:

```bash
go run main.go --fresh
go run main.go --seed
go run main.go
```

Kalau cuma mau migrate tanpa reset data:

```bash
go run main.go --migrate
```

Kalau database sudah clean dan cuma mau isi data awal:

```bash
go run main.go --seed
```

## Endpoint

### Health check

```http
GET /api/health
```

Response:

```json
{
  "status": "ok",
  "message": "Bioskop API berjalan"
}
```

### Login

```http
POST /api/login
```

Body:

```json
{
  "email": "admin@bioskop.com",
  "password": "admin123"
}
```

Response:

```json
{
  "token": "JWT_TOKEN",
  "user": {}
}
```

Token ini dipakai untuk endpoint protected.

Header:

```http
Authorization: Bearer JWT_TOKEN
```

## Schedule API

### Preview jadwal

```http
POST /api/schedules/preview
```

Body:

```json
{
  "movie_id": 1,
  "show_date_start": "2026-06-20",
  "show_date_end": "2026-06-22",
  "schedules": [
    {
      "studio_id": 1,
      "times": ["10:00", "13:30", "17:00"]
    }
  ]
}
```

Endpoint ini cuma preview. Tidak simpan ke database.

### Create jadwal

```http
POST /api/schedules
```

Body:

```json
{
  "schedules": [
    {
      "movie_id": 1,
      "studio_id": 1,
      "show_date": "2026-06-20",
      "show_time": "10:00",
      "prices": [
        {
          "seat_type_id": 1,
          "price": 50000
        },
        {
          "seat_type_id": 2,
          "price": 75000
        }
      ]
    }
  ]
}
```

Catatan:

- Create pakai validasi dulu semua schedule.
- Kalau ada conflict, response bisa partial.
- Waktu disimpan pakai timezone `Asia/Jakarta`.

### Update jadwal

```http
PUT /api/schedules/:id
```

Body:

```json
{
  "movie_id": 1,
  "studio_id": 1,
  "show_date": "2026-06-20",
  "show_time": "14:30",
  "prices": [
    {
      "seat_type_id": 1,
      "price": 55000
    },
    {
      "seat_type_id": 2,
      "price": 80000
    }
  ]
}
```

Rules:

- Tidak bisa update kalau sudah ada transaksi booking.
- Tidak boleh conflict dengan jadwal lain.
- Harga ticket diupdate ulang kalau `prices` dikirim.

### Delete jadwal

```http
DELETE /api/schedules/:id
```

Rules:

- Tidak bisa delete kalau sudah ada transaksi booking.
- Delete `schedule_prices` dulu.
- Baru delete `schedules`.

Ini sengaja dibuat transaction supaya tidak kena error foreign key.

## Conflict jadwal

Conflict dicek per studio dan tanggal.

Logika:

```text
jadwal lama = durasi film lama + cleanup time
jadwal baru = durasi film baru + cleanup time
```

Cleanup time sekarang:

```text
30 menit
```

Contoh conflict:

```text
Jadwal lama:
movie durasi 160 menit
start 10:00
occupied sampai 13:40

Jadwal baru:
start 13:30
```

Ada overlap:

```text
13:30 - 13:40
```

Jadi response:

```text
409 Conflict
```

## Catatan penting

- `--fresh` hanya drop + migrate, tidak seed.
- `--seed` tidak jalan kalau data sudah ada.
- Kalau mau ulang dari awal, pakai `--fresh` dulu, baru `--seed`.
- Token login default berlaku 24 jam.
