# Choir Web Application

Paduan Suara Jaya - Website Organisasi Paduan Suara

## Teknologi yang Digunakan

- **Backend**: Golang dengan Gin Framework
- **Database**: Supabase (PostgreSQL)
- **Authentication**: Supabase Auth
- **Storage**: Supabase Storage
- **Email**: Resend (untuk token aktivasi)
- **Hosting**: Vercel

## Struktur Project

```
choir-web/
├── main.go                 # Entry point aplikasi
├── api/
│   └── index.go           # API routes
├── internal/
│   ├── config/           # Konfigurasi aplikasi
│   ├── handlers/         # HTTP handlers
│   ├── middleware/       # Middleware (auth, dll)
│   ├── models/           # Data models
│   └── shared/          # Shared utilities (Supabase client)
├── templates/            # HTML templates
│   ├── admin/           # Halaman admin
│   ├── member/          # Halaman anggota
│   ├── public/          # Halaman publik
│   └── layouts/         # Layout template
├── static/               # Static files (CSS, JS)
└── docs/                # Dokumentasi
```

## Cara Menjalankan

### Prerequisites

1. Install Go 1.21+: https://golang.org/dl/
2. Akun Supabase: https://supabase.com
3. Akun Resend: https://resend.com (untuk email)
4. Akun Vercel: https://vercel.com (untuk hosting)

### Setup Lokal

1. **Clone project ini**

2. **Buat file `.env`**
   ```env
   # Supabase (dari Project Settings > API)
   SUPABASE_URL=https://xxxxx-xxxxx-xxxxx.supabase.co
   SUPABASE_SERVICE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
   
   # JWT Secret (bisa generate dengan: openssl rand -base64 32)
   JWT_SECRET=your-super-secret-jwt-key-min-32-characters
   
   # App Settings
   APP_URL=http://localhost:8080
   PORT=8080
   ```

3. **Setup Database Supabase**
   
   Buka SQL Editor di dashboard Supabase dan jalankan script di `docs/SETUP_SERVICES.md`

4. **Jalankan aplikasi**
   ```bash
   go run main.go
   ```

5. **Buka browser**
   ```
   http://localhost:8080
   ```

### Deploy ke Vercel

1. **Push ke GitHub**
   ```bash
   git init
   git add .
   git commit -m "Initial commit"
   git branch -M main
   git remote add origin https://github.com/username/choir-web.git
   git push -u origin main
   ```

2. **Import ke Vercel**
   - Buka https://vercel.com
   - Klik "Add New..." → "Project"
   - Pilih repository GitHub
   - Framework Preset: Go
   - Klik "Deploy"

3. **Setup Environment Variables di Vercel**
   - Settings → Environment Variables
   - Tambahkan semua variabel dari `.env`

## Cara Penggunaan

### 1. Membuat Akun Admin Pertama

Belum ada fitur registrasi umum. Ikut cara berikut:

1. **Tambah kandidat audisi** (via dashboard admin)
2. **Set status menjadi "passed"**
3. **Generate token aktivasi**
4. **Kandidat aktivasi akun di halaman `/activate`**

### 2. Halaman Publik

- `/` - Home dengan statistik organisasi
- `/media` - Daftar artikel/berita
- `/gallery` - Galeri foto/video
- `/schedule` - Jadwal latihan/event
- `/audition` - Informasi audisi
- `/about` - Profil organisasi
- `/faq` - Tanya jawab

### 3. Halaman Anggota (Setelah Login)

- `/member/` - Dashboard anggota
- `/member/schedule` - Jadwal latihan internal
- `/member/learning` - Partitur & audio latihan
- `/member/attendance` - Absensi
- `/member/kas` - Status iuran
- `/member/profile` - Profil anggota

### 4. Halaman Admin

- `/admin/` - Dashboard overview
- `/admin/members` - Kelola anggota
- `/admin/audition` - Kelola audisi & token
- `/admin/content` - Kelola artikel
- `/admin/events` - Kelola jadwal
- `/admin/learning` - Kelola partitur
- `/admin/finance` - Kelola keuangan

## API Endpoints

### Public
- `GET /api/health` - Health check
- `GET /api/articles` - Daftar artikel
- `GET /api/articles/:slug` - Detail artikel
- `GET /api/events` - Daftar event
- `GET /api/events/upcoming` - Event terdekat
- `GET /api/gallery` - Daftar galeri
- `GET /api/faqs` - Daftar FAQ
- `GET /api/org/info` - Info organisasi

### Auth
- `POST /api/auth/login` - Login
- `POST /api/auth/register` - Aktivasi akun
- `POST /api/auth/validate-token` - Validasi token aktivasi
- `GET /api/auth/me` - Get current user

### Member (Auth Required)
- `GET /api/members/profile` - Get profile
- `PUT /api/members/profile` - Update profile
- `GET /api/learning/partitures` - Daftar partitur
- `GET /api/learning/audios` - Daftar audio latihan

### Admin (Admin Only)
- `GET /api/admin/dashboard` - Dashboard stats
- `GET/POST /api/admin/articles` - CRUD artikel
- `GET/POST /api/admin/events` - CRUD event
- `GET/POST /api/admin/candidates` - Kelola kandidat
- `POST /api/admin/tokens/generate` - Generate token
- `GET/POST /api/admin/members` - Kelola anggota
- `GET/POST /api/admin/faqs` - Kelola FAQ
- `GET/POST /api/admin/payments` - Kelola pembayaran

## Struktur Database

Lihat `docs/SETUP_SERVICES.md` untuk detail struktur tabel.

## Lisensi

MIT License
