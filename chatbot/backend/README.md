# WhatsApp Bot Backend

Backend Go untuk WhatsApp Bot menggunakan library `whatsmeow` dengan database MySQL.

## Fitur
- GET /qr - Generate QR code WhatsApp untuk login (base64 PNG)
- POST /send-message - Kirim pesan WhatsApp ke nomor tujuan
- GET /status - Cek status koneksi WhatsApp

## Prerequisites

1. **MySQL Server** (wajib)
2. **Go 1.20+**

## Setup Database

1. Install dan jalankan MySQL Server
2. Buat database dengan menjalankan:
```bash
mysql -u root -p < setup_db.sql
```

Atau manual di MySQL console:
```sql
CREATE DATABASE whatsapp_bot CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

## Environment Variables

- `PORT` - Port server (default: 8080)
- `MYSQL_DSN` - Connection string MySQL (default: `root:@tcp(localhost:3306)/whatsapp_bot?charset=utf8mb4&parseTime=true`)

## Cara Menjalankan

1. Setup database (lihat di atas)
2. Jalankan server:
```bash
go run .
```

## Cara Pakai

1. **Login WhatsApp**: GET `/qr` untuk mendapatkan QR code
2. **Scan QR** dengan WhatsApp di HP
3. **Kirim Pesan**: POST `/send-message` dengan JSON:
   ```json
   {
     "number": "6281234567890", 
     "message": "Halo dari bot!"
   }
   ```

## Troubleshooting

Jika error "failed to create MySQL database store":
1. Pastikan MySQL server berjalan
2. Pastikan database `whatsapp_bot` sudah dibuat
3. Cek connection string di MYSQL_DSN
4. Test koneksi: `mysql -u root -p whatsapp_bot`
