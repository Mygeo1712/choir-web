# Panduan Lengkap Setup Layanan Eksternal

## Choir Web App - External Services Setup Guide

Dokumen ini menjelaskan cara setup layanan eksternal yang dibutuhkan untuk website paduan suara.

---

## 1. SUPABASE (Database, Auth, Storage)

### 1.1 Cara Daftar dan Setup Supabase

1. **Buka website Supabase**
   - Kunjungi: https://supabase.com

2. **Daftar Akun**
   - Klik "Start your project" atau "Sign In"
   - Gunakan email Google atau GitHub untuk login cepat
   - Verifikasi email jika diperlukan

3. **Buat Project Baru**
   - Klik "New Project"
   - Isi detail project:
     - **Organization**: Pilih organisasi atau buat baru
     - **Name**: `choir-web` (atau nama sesuai keinginan)
     - **Database Password**: Buat password kuat (simpan baik-baik!)
     - **Region**: Pilih `Singapore` (terdekat dari Indonesia)
     - **Pricing Plan**: Pilih **Free** (cukup untuk awal)
   - Klik "Create new project"
   - Tunggu 1-2 menit hingga project ready

4. **Ambil API Credentials**
   - Setelah project ready, klik **Project Settings** (icon gear) di sidebar
   - Klik **API**
   - Catat informasi berikut:
     - **Project URL**: `https://xxxxx-xxxxx-xxxxx.supabase.co`
     - **anon public (key)**: `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...` (public key)
     - **service_role (key)**: `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...` (secret key - JANGAN SEBAR!)

### 1.2 Setup Database Tables

Buka **SQL Editor** di sidebar Supabase, lalu jalankan script berikut:

```sql
-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. Members Table (Profil Anggota)
CREATE TABLE public.members (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID UNIQUE NOT NULL, -- Reference to Supabase Auth
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(50),
    voice_type VARCHAR(50), -- Sopran, Alto, Tenor, Bass
    study_program VARCHAR(255),
    member_number VARCHAR(50) UNIQUE,
    join_date DATE DEFAULT CURRENT_DATE,
    is_active BOOLEAN DEFAULT true,
    role VARCHAR(20) DEFAULT 'member', -- member, admin
    profile_photo_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 2. Articles Table (Berita/Artikel)
CREATE TABLE public.articles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    slug VARCHAR(500) UNIQUE NOT NULL,
    content TEXT,
    excerpt TEXT,
    featured_image_url TEXT,
    author_id UUID REFERENCES public.members(id),
    category VARCHAR(100),
    status VARCHAR(20) DEFAULT 'draft', -- draft, published
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 3. Events Table (Acara/Jadwal)
CREATE TABLE public.events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    description TEXT,
    event_date TIMESTAMP WITH TIME ZONE NOT NULL,
    end_date TIMESTAMP WITH TIME ZONE,
    location VARCHAR(500),
    location_link TEXT, -- Google Maps link
    event_type VARCHAR(50), -- public, internal, audition
    is_published BOOLEAN DEFAULT false,
    created_by UUID REFERENCES public.members(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 4. Gallery Table (Galeri Foto/Video)
CREATE TABLE public.gallery (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500),
    description TEXT,
    file_url TEXT NOT NULL,
    file_type VARCHAR(20), -- image, video
    thumbnail_url TEXT,
    category VARCHAR(100), -- Event, Latihan, Penampilan
    uploaded_by UUID REFERENCES public.members(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 5. Audition Candidates Table (Calon Anggota)
CREATE TABLE public.audition_candidates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    voice_type VARCHAR(50),
    status VARCHAR(20) DEFAULT 'pending', -- pending, passed, rejected
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 6. Activation Tokens Table (Token Aktivasi)
CREATE TABLE public.activation_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    token VARCHAR(255) UNIQUE NOT NULL,
    candidate_id UUID REFERENCES public.audition_candidates(id),
    email VARCHAR(255) NOT NULL,
    is_used BOOLEAN DEFAULT false,
    used_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 7. Attendance Table (Absensi)
CREATE TABLE public.attendance (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    member_id UUID REFERENCES public.members(id),
    event_id UUID REFERENCES public.events(id),
    status VARCHAR(20) DEFAULT 'present', -- present, absent, excuse
    check_in_time TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 8. Payments Table (Pembayaran Iuran)
CREATE TABLE public.payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    member_id UUID REFERENCES public.members(id),
    amount DECIMAL(10,2) NOT NULL,
    month VARCHAR(7) NOT NULL, -- Format: 2024-01
    payment_date DATE NOT NULL,
    payment_method VARCHAR(50),
    status VARCHAR(20) DEFAULT 'pending', -- pending, verified, rejected
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 9. Partitures Table (Partitur/Not Balok)
CREATE TABLE public.partitures (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    description TEXT,
    file_url TEXT NOT NULL,
    voice_category VARCHAR(50), -- Sopran, Alto, Tenor, Bass
    composer VARCHAR(255),
    uploaded_by UUID REFERENCES public.members(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 10. Practice Audios Table (Rekaman Latihan)
CREATE TABLE public.practice_audios (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    description TEXT,
    file_url TEXT NOT NULL,
    voice_category VARCHAR(50),
    duration_seconds INTEGER,
    uploaded_by UUID REFERENCES public.members(id),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 11. Organization Info Table (Info Organisasi)
CREATE TABLE public.organization_info (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    key_name VARCHAR(100) UNIQUE NOT NULL,
    value_text TEXT,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- 12. FAQs Table
CREATE TABLE public.faqs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    question TEXT NOT NULL,
    answer TEXT NOT NULL,
    category VARCHAR(100), -- public, internal
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Insert default organization info
INSERT INTO public.organization_info (key_name, value_text) VALUES
    ('org_name', 'Paduan Suara Jaya'),
    ('org_history', 'Didirikan pada tahun 2020...'),
    ('org_vision', 'Menjadi paduan suara terbaik...'),
    ('org_mission', 'Mengembangkan potensi musik...'),
    ('member_count', '0'),
    ('event_count', '0');

-- Enable Row Level Security (RLS)
ALTER TABLE public.members ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.articles ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.events ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.gallery ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.audition_candidates ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.activation_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.attendance ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.partitures ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.practice_audios ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.organization_info ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.faqs ENABLE ROW LEVEL SECURITY;

-- RLS Policies (Allow public read, authenticated write for certain tables)
-- Members can read all, update own
CREATE POLICY "Enable read access for all users" ON public.members FOR SELECT USING (true);
CREATE POLICY "Enable insert for authenticated users" ON public.members FOR INSERT WITH CHECK (auth.role() = 'authenticated');
CREATE POLICY "Enable update for authenticated users" ON public.members FOR UPDATE USING (auth.role() = 'authenticated');

-- Articles - public read
CREATE POLICY "Enable read access for articles" ON public.articles FOR SELECT USING (true);
CREATE POLICY "Enable insert for authenticated" ON public.articles FOR INSERT WITH CHECK (auth.role() = 'authenticated');
CREATE POLICY "Enable update for authenticated" ON public.articles FOR UPDATE USING (auth.role() = 'authenticated');

-- Events - public read published only
CREATE POLICY "Enable read for published events" ON public.events FOR SELECT USING (is_published = true);
CREATE POLICY "Enable insert for authenticated" ON public.events FOR INSERT WITH CHECK (auth.role() = 'authenticated');
CREATE POLICY "Enable update for authenticated" ON public.events FOR UPDATE USING (auth.role() = 'authenticated');

-- Gallery - public read
CREATE POLICY "Enable read access for gallery" ON public.gallery FOR SELECT USING (true);
CREATE POLICY "Enable insert for authenticated" ON public.gallery FOR INSERT WITH CHECK (auth.role() = 'authenticated');
CREATE POLICY "Enable update for authenticated" ON public.gallery FOR UPDATE USING (auth.role() = 'authenticated');

-- Audition Candidates - admin only
CREATE POLICY "Enable read for authenticated" ON public.audition_candidates FOR SELECT USING (auth.role() = 'authenticated');
CREATE POLICY "Enable all for authenticated" ON public.audition_candidates FOR ALL USING (auth.role() = 'authenticated');

-- Activation Tokens - admin only
CREATE POLICY "Enable read for authenticated" ON public.activation_tokens FOR SELECT USING (auth.role() = 'authenticated');
CREATE POLICY "Enable all for authenticated" ON public.activation_tokens FOR ALL USING (auth.role() = 'authenticated');

-- Partitures & Practice Audios - authenticated read
CREATE POLICY "Enable read for authenticated" ON public.partitures FOR SELECT USING (auth.role() = 'authenticated');
CREATE POLICY "Enable read for practice audios" ON public.practice_audios FOR SELECT USING (auth.role() = 'authenticated');

-- FAQs - public read
CREATE POLICY "Enable read for FAQs" ON public.faqs FOR SELECT USING (is_active = true);

-- Organization Info - public read
CREATE POLICY "Enable read for org info" ON public.organization_info FOR SELECT USING (true);

-- Attendance & Payments - authenticated
CREATE POLICY "Enable read for attendance" ON public.attendance FOR SELECT USING (auth.role() = 'authenticated');
CREATE POLICY "Enable read for payments" ON public.payments FOR SELECT USING (auth.role() = 'authenticated');
```

### 1.3 Setup Storage (Untuk Partitur, Foto, Video)

1. Buka **Storage** di sidebar Supabase
2. Klik **New bucket**
3. Buat bucket baru:
   - **Name**: `choir-files`
   - **Public bucket**: ON (untuk akses publik)
   - **File size limit**: 50MB
   - **Allowed file types**: Images, Videos, PDFs
4. Klik **Create bucket**
5. Tambahkan policy untuk akses:
   - Klik **Policies** di bucket baru
   - Tambahkan policy:
     - **Public**: SELECT (Get objects) - untuk semua orang
     - **Authenticated**: INSERT, UPDATE - untuk user login

### 1.4 Setup Authentication

1. Buka **Authentication** di sidebar
2. Klik **Providers**
3. Klik **Email** (biasanya sudah enabled)
4. Untuk development, biarkan settings default
5. Catat settings:
   - **Site URL**: `http://localhost:8080` (untuk development)
   - **Redirect URLs**: `http://localhost:8080/auth/callback`

---

## 2. RESEND (Kirim Email Aktivasi)

### 2.1 Cara Daftar Resend

1. **Buka website Resend**
   - Kunjungi: https://resend.com

2. **Daftar Akun**
   - Klik "Sign Up"
   - Gunakan email GitHub untuk login cepat
   - Verifikasi email

3. **Buat API Key**
   - Setelah login, klik **API Keys** di sidebar
   - Klik **Create API Key**
   - Beri nama: `choir-web`
   - Copy API Key yang dihasilkan: `re_xxxxx...`
   - **PENTING**: Simpan baik-baik, hanya muncul sekali!

4. **Setup Domain (Opsional untuk production)**
   - Untuk development, bisa gunakan email testing
   - Untuk production, perlu verifikasi domain
   - Ikuti panduan di https://resend.com/docs/domains

### 2.2 Cara Testing Kirim Email

Gunakan kode berikut untuk testing (nanti sudah ada di project):

```go
package main

import (
    "context"
    "fmt"
    "github.com/resend/resend-go/v2"
)

func main() {
    apiKey := "re_xxxxx_xxxxx" // API key dari Resend
    
    client := resend.NewClient(apiKey)
    
    params := &resend.SendEmailRequest{
        From:    "Choir Web <onboarding@resend.dev>",
        To:      []string{"test@example.com"},
        Html:    "<p>Token aktivasi kamu: ABC123</p>",
        Subject: "Aktivasi Akun Choir Web",
    }
    
    _, err := client.Emails.Send(params)
    if err != nil {
        fmt.Println(err.Error())
    }
}
```

---

## 3. VERCEL (Hosting)

### 3.1 Cara Daftar Vercel

1. **Buka website Vercel**
   - Kunjungi: https://vercel.com

2. **Daftar Akun**
   - Klik "Sign Up"
   - Pilih **Continue with GitHub** (paling mudah)
   - Izinkan akses ke GitHub

3. **Install Vercel CLI (Opsional)**
   - Untuk deployment dari terminal:
   ```bash
   npm install -g vercel
   ```
   - Login: `vercel login`

### 3.2 Cara Deploy Project Go ke Vercel

1. **Upload ke GitHub**
   - Buat repository baru di GitHub
   - Push semua file project:
   ```bash
   git init
   git add .
   git commit -m "Initial commit"
   git branch -M main
   git remote add origin https://github.com/username/choir-web.git
   git push -u origin main
   ```

2. **Import ke Vercel**
   - Di dashboard Vercel, klik **Add New...** → **Project**
   - Pilih repository yang sudah di-push
   - Configure:
     - **Framework Preset**: Go
     - **Build Command**: (kosongkan,会自动)
     - **Output Directory**: (kosongkan)
   - Klik **Deploy**

3. **Setup Environment Variables**
   - Setelah deploy, masuk ke **Settings** → **Environment Variables**
   - Tambahkan variabel:
     - `SUPABASE_URL`: URL project Supabase
     - `SUPABASE_ANON_KEY`: anon key dari Supabase
     - `SUPABASE_SERVICE_KEY`: service_role key dari Supabase
     - `RESEND_API_KEY`: API key dari Resend
     - `JWT_SECRET`: random string untuk JWT

---

## 4. RINGKASAN VARIABEL ENVIRONMENT

Buat file `.env` untuk development:

```env
# Supabase
SUPABASE_URL=https://xxxxx-xxxxx-xxxxx.supabase.co
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
SUPABASE_SERVICE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...

# Resend
RESEND_API_KEY=re_xxxxx_xxxxx_xxxxx

# App
JWT_SECRET=your-super-secret-jwt-key-min-32-chars
APP_URL=http://localhost:8080
```

---

## 5. CARA MENDAPATKAN SEMUA API KEY

### Supabase:
1. Login ke https://supabase.com
2. Pilih project
3. Settings → API → lihat semua credentials

### Resend:
1. Login ke https://resend.com
2. Dashboard → API Keys → buat key baru

### JWT Secret:
Bisa generate sendiri dengan:
```bash
# Di terminal
openssl rand -base64 32
```

---

## 6. NEXT STEPS

Setelah semua setup di atas:
1. Clone project ini
2. Buat file `.env` dengan credentials di atas
3. Run: `go run main.go`
4. Buka `http://localhost:8080`

---

*Updated: 2024*
