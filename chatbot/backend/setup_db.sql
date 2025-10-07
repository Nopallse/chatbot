-- Setup database untuk WhatsApp Bot
-- Jalankan ini di MySQL sebagai root atau user dengan privileges

-- Buat database jika belum ada
CREATE DATABASE IF NOT EXISTS whatsapp_bot CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Gunakan database
USE whatsapp_bot;

-- Buat user untuk aplikasi (opsional, bisa skip jika pakai root)
-- CREATE USER IF NOT EXISTS 'whatsapp_user'@'localhost' IDENTIFIED BY 'your_password';
-- GRANT ALL PRIVILEGES ON whatsapp_bot.* TO 'whatsapp_user'@'localhost';
-- FLUSH PRIVILEGES;

-- Table akan dibuat otomatis oleh whatsmeow saat pertama kali running
-- Tidak perlu membuat table manual

SELECT 'Database whatsapp_bot berhasil dibuat!' as status;