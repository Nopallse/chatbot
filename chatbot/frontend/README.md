# WhatsApp Bot Frontend

React + Vite + Tailwind CSS frontend untuk WhatsApp Bot.

## Fitur
- Login WhatsApp via QR code
- Kirim pesan WhatsApp
- Interface responsive dengan Tailwind CSS

## Setup

1. Install dependencies:
```bash
npm install
```

2. Jalankan development server:
```bash
npm run dev
```

3. Build untuk production:
```bash
npm run build
```

## Environment
- Backend URL: `http://localhost:8080` (hardcoded dalam komponen)
- Frontend port: `5173` (default Vite)

## Struktur
- `src/App.jsx` - Komponen utama dengan state management
- `src/pages/LoginQR.jsx` - Halaman untuk menampilkan QR code login
- `src/pages/SendMessage.jsx` - Halaman untuk kirim pesan WhatsApp
- `src/components/Loader.jsx` - Komponen loading spinner

## API Endpoints
- GET `/qr` - Ambil QR code (base64)
- POST `/send-message` - Kirim pesan WhatsApp