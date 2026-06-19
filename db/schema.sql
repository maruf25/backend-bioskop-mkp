-- ============================================================
-- Database: Platform Tiket Bioskop Online
-- PostgreSQL Script
-- MITRA KASIH PERKASA - Backend Test 2025
-- ============================================================

-- Hapus tabel jika sudah ada (reverse order karena FK)
DROP TABLE IF EXISTS booking_seats CASCADE;
DROP TABLE IF EXISTS schedule_prices CASCADE;
DROP SEQUENCE IF EXISTS seat_types_id_seq CASCADE;
DROP TABLE IF EXISTS seat_types CASCADE;
DROP TABLE IF EXISTS bookings CASCADE;
DROP TABLE IF EXISTS schedules CASCADE;
DROP TABLE IF EXISTS movies CASCADE;
DROP TABLE IF EXISTS studio_seats CASCADE;
DROP TABLE IF EXISTS studios CASCADE;
DROP TABLE IF EXISTS seat_layout_cells CASCADE;
DROP TABLE IF EXISTS seat_layouts CASCADE;
DROP TABLE IF EXISTS branches CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- ============================================================
-- 1. USERS - Akun Customer & Admin
-- ============================================================
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    phone VARCHAR(20),
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'customer',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 2. BRANCHES - Cabang Bioskop
-- ============================================================
CREATE TABLE branches (
    id BIGSERIAL PRIMARY KEY,
    city VARCHAR(100) NOT NULL,
    name VARCHAR(100) NOT NULL,
    address TEXT,
    phone VARCHAR(20),
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 3. SEAT_LAYOUTS - Master Layout Template
-- ============================================================
CREATE TABLE seat_layouts (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    total_rows INT NOT NULL,
    total_cols INT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 5. SEAT_TYPES - Master Tipe Kursi + Harga Default
-- ============================================================
CREATE TABLE seat_types (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(20) UNIQUE NOT NULL,
    name VARCHAR(50) NOT NULL,
    default_price DECIMAL(12,2) NOT NULL,
    seat_count INT DEFAULT 1,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW()
);

INSERT INTO seat_types (code, name, default_price, seat_count) VALUES
('regular', 'Regular', 50000, 1),
('vip', 'VIP', 75000, 1),
('couple', 'Couple', 100000, 2),
('family', 'Family', 180000, 4),
('aisle', 'Gang', 0, 0),
('empty', 'Kosong', 0, 0);

-- ============================================================
-- 4. SEAT_LAYOUT_CELLS - Isi Grid per Layout
-- ============================================================
CREATE TABLE seat_layout_cells (
    id BIGSERIAL PRIMARY KEY,
    layout_id BIGINT NOT NULL REFERENCES seat_layouts(id),
    row_pos INT NOT NULL,
    col_pos INT NOT NULL,
    seat_type_id BIGINT NOT NULL REFERENCES seat_types(id),
    UNIQUE(layout_id, row_pos, col_pos)
);

-- ============================================================
-- 6. STUDIOS - Studio/Ruangan
-- ============================================================
CREATE TABLE studios (
    id BIGSERIAL PRIMARY KEY,
    branch_id BIGINT NOT NULL REFERENCES branches(id),
    layout_id BIGINT NOT NULL REFERENCES seat_layouts(id),
    name VARCHAR(50) NOT NULL,
    seat_capacity INT NOT NULL,
    class VARCHAR(20) DEFAULT 'regular',
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 7. STUDIO_SEATS - Kursi per Studio (generate dari layout)
-- ============================================================
CREATE TABLE studio_seats (
    id BIGSERIAL PRIMARY KEY,
    studio_id BIGINT NOT NULL REFERENCES studios(id),
    seat_type_id BIGINT NOT NULL REFERENCES seat_types(id),
    row_label VARCHAR(5) NOT NULL,
    seat_number INT NOT NULL,
    is_active BOOLEAN DEFAULT true,
    group_id VARCHAR(50),
    col_span INT DEFAULT 1,
    UNIQUE(studio_id, row_label, seat_number)
);

-- ============================================================
-- 8. MOVIES - Film
-- ============================================================
CREATE TABLE movies (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    synopsis TEXT,
    duration_minutes INT NOT NULL,
    genre VARCHAR(100),
    poster_url VARCHAR(500),
    rating VARCHAR(10),
    release_date DATE,
    status VARCHAR(20) DEFAULT 'now_showing',
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 9. SCHEDULES - Jadwal Tayang
-- ============================================================
CREATE TABLE schedules (
    id BIGSERIAL PRIMARY KEY,
    movie_id BIGINT NOT NULL REFERENCES movies(id),
    studio_id BIGINT NOT NULL REFERENCES studios(id),
    show_time TIMESTAMP NOT NULL,
    end_show TIMESTAMP NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 10. SCHEDULE_PRICES - Harga per Tipe Kursi
-- ============================================================
CREATE TABLE schedule_prices (
    id BIGSERIAL PRIMARY KEY,
    schedule_id BIGINT NOT NULL REFERENCES schedules(id),
    seat_type_id BIGINT NOT NULL REFERENCES seat_types(id),
    price DECIMAL(12,2) NOT NULL,
    UNIQUE(schedule_id, seat_type_id)
);

-- ============================================================
-- 11. BOOKINGS - Reservasi/Transaksi
-- ============================================================
CREATE TABLE bookings (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    schedule_id BIGINT NOT NULL REFERENCES schedules(id),
    booking_code VARCHAR(20) UNIQUE NOT NULL,
    total_amount DECIMAL(12,2) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    payment_method VARCHAR(30),
    refund_reason TEXT,
    expires_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- ============================================================
-- 12. BOOKING_SEATS - Kursi yang Dibooking
-- ============================================================
CREATE TABLE booking_seats (
    id BIGSERIAL PRIMARY KEY,
    booking_id BIGINT NOT NULL REFERENCES bookings(id),
    studio_seat_id BIGINT NOT NULL REFERENCES studio_seats(id),
    schedule_id BIGINT NOT NULL REFERENCES schedules(id),
    price_at_booking DECIMAL(12,2) NOT NULL,
    is_locked BOOLEAN DEFAULT true
);

-- Partial Unique Index: Anti race condition
CREATE UNIQUE INDEX idx_locked_seat_schedule 
ON booking_seats(studio_seat_id, schedule_id) 
WHERE is_locked = true;

-- ============================================================
-- SELESAI
-- ============================================================
