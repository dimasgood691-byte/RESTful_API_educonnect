# EduConnect Backend API

RESTful API untuk platform Learning Management System (LMS) **EduConnect**, dibangun menggunakan **Go (Echo)**, **GORM**, dan **PostgreSQL**. Mendukung autentikasi berbasis JWT, kontrol akses berbasis peran (*Role-Based Access Control*), pengelolaan materi, pengumpulan tugas, kuis interaktif dengan sistem gamifikasi XP & Level, jadwal pelajaran, nilai, forum diskusi, dan pengumuman.

---

## Tech Stack

- **Language:** Go 1.22+
- **Web Framework:** Echo v4
- **ORM:** GORM
- **Database:** PostgreSQL
- **Authentication:** JWT (`golang-jwt/jwt/v5`) & Bcrypt (`golang.org/x/crypto`)

---

## Struktur Proyek

```text
educonnect-api/
├── config/         # Konfigurasi environment & koneksi database PostgreSQL
├── database/       # Auto-migration skema GORM & seeding akun/data awal
├── handlers/       # HTTP handler untuk setiap modul endpoint
├── middleware/     # Middleware autentikasi JWT & validasi role
├── models/         # Definisi model database & relasi GORM
├── routes/         # Pendaftaran seluruh route /gateway/...
├── .env.example    # Contoh variabel environment
├── .gitignore      # Daftar file/folder yang diabaikan Git
├── go.mod
├── go.sum
├── main.go         # Entry point server
└── README.md       # Dokumentasi proyek
```

---

## Cara Menjalankan Proyek

### 1. Prasyarat
- **Go** terinstal di sistem
- **PostgreSQL** berjalan dan database sudah dibuat (misalnya `educonnect_db`)

### 2. Konfigurasi Environment
Salin file `.env.example` menjadi `.env`, lalu sesuaikan nilainya:

```bash
cp .env.example .env
```

Isi konfigurasi di file `.env`:

```env
APP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password
DB_NAME=educonnect_db
DB_SSLMODE=disable
JWT_SECRET=your_super_secret_jwt_key
```

### 3. Install Dependencies & Jalankan Server

```bash
go mod tidy
go run main.go
```

Server berjalan secara default di `http://localhost:8080`. Proses *auto-migration* tabel dan *seeding* akun awal otomatis dijalankan saat server menyala.

---

## Akun Bawaan (Seeded Accounts)

| Role | Email | Password |
| :--- | :--- | :--- |
| **Admin** | `admin@educonnect.sch.id` | `Password123!` |
| **Teacher** | `budi.guru@educonnect.sch.id` | `Password123!` |
| **Student** | `rina.siswa@educonnect.sch.id` | `Password123!` |

---

## Autentikasi & Format Respons

- **Base URL:** `http://localhost:8080/gateway`
- Untuk semua endpoint yang berstatus **Authenticated** atau berdasarkan **Role**, wajib menyertakan header berikut:

```http
Authorization: Bearer <token_jwt>
```

### Contoh Format Respons Umum

**Sukses (`200 OK` / `201 Created`):**
```json
{
  "message": "Operasi berhasil",
  "data": {}
}
```

**Error (`400` / `401` / `403` / `404` / `409` / `500`):**
```json
{
  "error": "Pesan deskripsi error"
}
```

---

## Dokumentasi Endpoint API

### 1. Health Check

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Mengecek status layanan server |

---

### 2. Authentication & Users

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/gateway/auth/register` | Public | Registrasi akun siswa baru |
| `POST` | `/gateway/auth/login` | Public | Login dan mendapatkan JWT token |
| `GET` | `/gateway/users/profile` | Authenticated | Mengambil data profil user yang sedang login |

#### Contoh Request `POST /gateway/auth/register`
```json
{
  "name": "Dimas Pratama",
  "email": "dimas.siswa@educonnect.sch.id",
  "password": "Password123!",
  "class": "XI IPA 2",
  "nisn": "0089876543"
}
```

#### Contoh Request `POST /gateway/auth/login`
```json
{
  "email": "rina.siswa@educonnect.sch.id",
  "password": "Password123!"
}
```

---

### 3. Materials

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/materials` | Authenticated | Daftar materi (mendukung query `?subject=`, mengembalikan `404` jika filter tidak ditemukan) |
| `GET` | `/gateway/materials/:id` | Authenticated | Detail materi berdasarkan ID |
| `POST` | `/gateway/materials` | Teacher, Admin | Menambahkan materi baru |
| `PUT` | `/gateway/materials/:id` | Teacher, Admin | Memperbarui data materi |
| `DELETE` | `/gateway/materials/:id` | Teacher, Admin | Menghapus materi |

#### Contoh Request `POST /gateway/materials`
```json
{
  "title": "Persamaan Trigonometri Dasar",
  "subject": "Matematika",
  "file_url": "[https://storage.example.com/materials/trigonometri.pdf](https://storage.example.com/materials/trigonometri.pdf)",
  "description": "Materi sudut istimewa dan identitas trigonometri."
}
```

---

### 4. Assignments

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/assignments` | Authenticated | Daftar tugas (mendukung query `?subject=`) |
| `GET` | `/gateway/assignments/:id` | Authenticated | Detail tugas berdasarkan ID |
| `GET` | `/gateway/assignments/submissions?limit=50` | Teacher, Admin | Pengumpulan terbaru beserta data siswa dan tugas (`limit` 1–100) |
| `GET` | `/gateway/assignments/my-submissions` | Student | Status dan nilai pengumpulan milik siswa yang login |
| `PUT` | `/gateway/assignments/submissions/:id/grade` | Teacher, Admin | Menyimpan nilai pengumpulan (0–100) dan memperbarui nilai siswa |
| `POST` | `/gateway/assignments` | Teacher, Admin | Membuat tugas baru |
| `PUT` | `/gateway/assignments/:id` | Teacher, Admin | Memperbarui data tugas |
| `DELETE` | `/gateway/assignments/:id` | Teacher, Admin | Menghapus tugas |
| `POST` | `/gateway/assignments/:id/submit` | Student | Mengumpulkan tugas (status otomatis `Sudah` atau `Terlambat`) |

#### Contoh Request `POST /gateway/assignments`
```json
{
  "title": "Tugas 2: Latihan Trigonometri",
  "subject": "Matematika",
  "due_date": "2026-12-20T23:59:00+07:00",
  "points": 100,
  "description": "Kerjakan latihan halaman 45 nomor 1-10."
}
```

#### Contoh Request `POST /gateway/assignments/:id/submit`
```json
{
  "file_url": "[https://storage.example.com/submissions/rina-trigonometri.pdf](https://storage.example.com/submissions/rina-trigonometri.pdf)"
}
```

---

### 5. Quizzes & Gamification XP

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/quizzes` | Authenticated | Daftar kuis (mendukung query `?subject=`) |
| `GET` | `/gateway/quizzes/:id` | Authenticated | Detail kuis & soal (kunci jawaban disembunyikan untuk `student`) |
| `POST` | `/gateway/quizzes` | Teacher, Admin | Membuat kuis beserta daftar pertanyaannya (`mcq` / `tf`) |
| `PUT` | `/gateway/quizzes/:id` | Teacher, Admin | Memperbarui informasi kuis |
| `DELETE` | `/gateway/quizzes/:id` | Teacher, Admin | Menghapus kuis |
| `POST` | `/gateway/quizzes/:id/submit` | Student | Mengirim jawaban kuis, menghitung skor, serta menambah XP & Level siswa |

#### Contoh Request `POST /gateway/quizzes`
```json
{
  "title": "Kuis Fungsi & Relasi",
  "subject": "Matematika",
  "duration_minutes": 15,
  "xp_reward": 100,
  "questions": [
    {
      "type": "mcq",
      "question": "Manakah yang termasuk fungsi dari himpunan A ke B?",
      "options": [
        "Setiap anggota A berpasangan tepat satu dengan B",
        "Anggota A boleh tidak punya pasangan",
        "Satu anggota A berpasangan dengan dua anggota B",
        "Semua anggota B harus berpasangan"
      ],
      "answer": "Setiap anggota A berpasangan tepat satu dengan B",
      "explanation": "Definisi fungsi mewajibkan setiap anggota domain dipasangkan tepat satu ke kodomain."
    }
  ]
}
```

#### Contoh Request `POST /gateway/quizzes/:id/submit`
```json
{
  "answers": [
    {
      "question_id": "uuid-soal-1",
      "answer": "Setiap anggota A berpasangan tepat satu dengan B"
    }
  ]
}
```

---

### 6. Schedules

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/schedules` | Authenticated | Daftar jadwal pelajaran (mendukung query `?class=` dan `?day=`) |
| `GET` | `/gateway/schedules/:id` | Authenticated | Detail jadwal berdasarkan ID |
| `POST` | `/gateway/schedules` | Teacher, Admin | Menambahkan jadwal pelajaran baru |
| `PUT` | `/gateway/schedules/:id` | Teacher, Admin | Memperbarui jadwal pelajaran |
| `DELETE` | `/gateway/schedules/:id` | Teacher, Admin | Menghapus jadwal pelajaran |

#### Contoh Request `POST /gateway/schedules`
```json
{
  "day": "Selasa",
  "time": "09:15 - 10:45",
  "subject": "Fisika",
  "teacher": "Budi Santoso, S.Pd.",
  "room": "Lab Fisika 1",
  "class": "XI IPA 1"
}
```

---

### 7. Grades

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/grades` | Authenticated | Daftar nilai (`student` hanya melihat nilainya sendiri; mendukung `?student_id=` & `?subject=`) |
| `GET` | `/gateway/grades/:id` | Authenticated | Detail nilai berdasarkan ID |
| `POST` | `/gateway/grades` | Teacher, Admin | Mencatat nilai siswa |
| `PUT` | `/gateway/grades/:id` | Teacher, Admin | Memperbarui nilai siswa |
| `DELETE` | `/gateway/grades/:id` | Teacher, Admin | Menghapus data nilai |

#### Contoh Request `POST /gateway/grades`
```json
{
  "student_id": "uuid-siswa",
  "subject": "Matematika",
  "category": "UTS",
  "score": 92,
  "max_score": 100
}
```

---

### 8. Forum

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/forum/threads` | Authenticated | Daftar thread beserta balasan dan penulisnya (mendukung query `?category=`) |
| `GET` | `/gateway/forum/threads/:id` | Authenticated | Detail thread beserta daftar balasannya |
| `POST` | `/gateway/forum/threads` | Authenticated | Membuat thread diskusi baru |
| `PUT` | `/gateway/forum/threads/:id` | Author, Admin | Memperbarui thread diskusi |
| `DELETE` | `/gateway/forum/threads/:id` | Author, Admin | Menghapus thread diskusi |
| `POST` | `/gateway/forum/threads/:id/replies` | Authenticated | Membalas thread diskusi & menambah `replies_count` |

#### Contoh Request `POST /gateway/forum/threads`
```json
{
  "title": "Diskusi Persiapan Ujian Akhir Semester",
  "category": "Umum",
  "content": "Kisi-kisi apa saja yang paling penting untuk diulang?"
}
```

#### Contoh Request `POST /gateway/forum/threads/:id/replies`
```json
{
  "content": "Fokus ke latihan soal fungsi, trigonometri, dan pembahasan kuis ya."
}
```

---

### 9. Announcements

| Method | Endpoint | Akses | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/gateway/announcements` | Authenticated | Daftar pengumuman sesuai `target_role` user (`all`, `student`, `teacher`) |
| `GET` | `/gateway/announcements/:id` | Authenticated | Detail pengumuman berdasarkan ID |
| `POST` | `/gateway/announcements` | Teacher, Admin | Membuat pengumuman baru |
| `PUT` | `/gateway/announcements/:id` | Teacher, Admin | Memperbarui pengumuman |
| `DELETE` | `/gateway/announcements/:id` | Teacher, Admin | Menghapus pengumuman |

#### Contoh Request `POST /gateway/announcements`
```json
{
  "title": "Jadwal Remedial Matematika",
  "content": "Remedial dilaksanakan hari Jumat pukul 13.00 WIB.",
  "target_role": "student"
}
```