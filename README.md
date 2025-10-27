# 👤 User CRUD – Go Backend + HTML Frontend

Choose language: Bahasa Indonesia | English

- Scroll to: 🇮🇩 Bahasa Indonesia or 🇬🇧 English below

---

## 🇮🇩 Bahasa Indonesia

Aplikasi sederhana untuk mengelola data User (Create, Read, Update, Delete) dengan backend Golang (Gorilla Mux + GORM + MySQL) dan frontend HTML/JS ringan.

🎥 Link demo penjelasan: (tambahkan link di sini)

### 🗂️ Daftar Isi
- Penjelasan Singkat Aplikasi
- Fitur Utama Aplikasi
- Alat yang Digunakan
- Peringatan
- Cara Menjalankan Proyek
  - Clone Repository
  - Siapkan Database MySQL
  - Konfigurasi Environment
  - Jalankan Backend Go
  - Jalankan Frontend HTML
- API Endpoints
- Cara Membersihkan Proyek
- Lisensi

### 🧾 Penjelasan Singkat Aplikasi

Backend menggunakan Gorilla Mux sebagai router, GORM sebagai ORM, dan MySQL sebagai database. Frontend menggunakan Bootstrap dan Fetch API untuk berkomunikasi dengan backend.

Entity User berisi field:
- ID (otomatis dari gorm.Model)
- Name
- Email (unik)
- Password

### 🚀 Fitur Utama Aplikasi

- Tambah user baru
- Lihat daftar semua user
- Lihat detail user by ID
- Update data user
- Hapus user (soft delete via GORM)

### 🧰 Alat yang Digunakan

- Backend: Go (module di folder `backend/`)
  - github.com/gorilla/mux
  - gorm.io/gorm
  - gorm.io/driver/mysql
  - github.com/rs/cors
  - github.com/joho/godotenv
- Database: MySQL 8+
- Frontend: HTML, CSS, JavaScript (Bootstrap 5), folder `app/`
- Tools opsional: Postman/Insomnia untuk uji API

### ⚠️ Peringatan

- Password disimpan apa adanya (plaintext) untuk kemudahan demo. Untuk produksi, wajib hashing (mis. bcrypt) dan validasi input.
- CORS diset terbuka (`*`) agar mudah diuji dari frontend lokal. Batasi origin di produksi.
- File `.env` memuat kredensial database. Jangan commit ke repo publik.

### 🛠️ Cara Menjalankan Proyek

Semua perintah menggunakan Windows PowerShell.

1) Clone Repository

```powershell
git clone <url-repo-anda>
cd CRUD-Golang
```

2) Siapkan Database MySQL

Opsi A: gunakan file SQL yang sudah disiapkan (lihat `backend/golang_crud.txt`).

Opsi B: buat database cepat via CLI (sesuaikan user/password):

```powershell
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS golang_crud;"
```

3) Konfigurasi Environment (`backend/.env`)

```env
DB_USER=root
DB_PASSWORD=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=golang_crud
```

4) Jalankan Backend Go

```powershell
cd backend
go mod tidy
go run main.go
```

Jika sukses:

```
Connected Successfully to Database
Server is running on port 8080
```

5) Jalankan Frontend HTML

Opsi A: VS Code “Live Server” pada `app/index.html`.

Opsi B: Python simple server:

```powershell
cd ..\app
python -m http.server 3000
```

Frontend: http://localhost:3000

### API Endpoints

Base URL: `http://localhost:8080/api`

- GET `/users` – Ambil semua user
- GET `/users/{id}` – Ambil user by ID
- POST `/users` – Buat user baru
  - Body JSON: `{ "name": "John", "email": "john@example.com", "password": "secret" }`
- PUT `/users/{id}` – Update user
- DELETE `/users/{id}` – Hapus user

Contoh cURL:

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret"}'
```

### 🧹 Cara Membersihkan Proyek

- Hentikan backend dan server frontend.
- Hapus database (opsional):

```powershell
mysql -u root -p -e "DROP DATABASE IF EXISTS golang_crud;"
```

- Bersihkan cache modul Go (opsional):

```powershell
go clean -modcache
```

### 📄 Lisensi

Proyek ini open-source untuk tujuan edukasi. Lihat `LICENSE`.

---

## 🇬🇧 English

A simple application to manage Users (Create, Read, Update, Delete) with a Golang backend (Gorilla Mux + GORM + MySQL) and a lightweight HTML/JS frontend.

🎥 Demo video link: (add your link here)

### Table of Contents
- App Overview
- Key Features
- Tech Stack
- Warnings
- How to Run
  - Clone Repository
  - Prepare MySQL Database
  - Environment Configuration
  - Run Go Backend
  - Run HTML Frontend
- API Endpoints
- Project Cleanup
- License

### App Overview

Backend: Gorilla Mux (router), GORM (ORM), MySQL (DB). Frontend: Bootstrap + Fetch API.

User entity fields:
- ID (from gorm.Model)
- Name
- Email (unique)
- Password

### Key Features

- Create a new user
- List all users
- Get user detail by ID
- Update user data
- Delete user (soft delete via GORM)

### Tech Stack

- Backend (in `backend/`): mux, gorm, mysql driver, rs/cors, joho/godotenv
- Database: MySQL 8+
- Frontend: HTML/CSS/JS (Bootstrap 5) in `app/`

### Warnings

- Passwords are plaintext for demo simplicity (hash in production).
- CORS allows any origin for local testing.
- `.env` contains DB credentials – don’t commit publicly.

### How to Run (Windows PowerShell)

```powershell
git clone <your-repo-url>
cd CRUD-Golang

# DB (or use backend/golang_crud.txt)
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS golang_crud;"

# Configure backend/.env accordingly

# Run backend
cd backend
go mod tidy
go run main.go

# Frontend in another terminal
cd ..\app
python -m http.server 3000
```

Base URL: `http://localhost:8080/api`

Sample cURL:

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret"}'
```

### License

Open-source for educational purposes. See `LICENSE`.
# 👤 User CRUD – Go Backend + HTML Frontend

Aplikasi sederhana untuk mengelola data User (Create, Read, Update, Delete) dengan backend Golang (Gorilla Mux + GORM + MySQL) dan frontend HTML/JS ringan.

🎥 Link demo penjelasan: (tambahkan link di sini)

---

# 🗂️ Daftar Isi
- [Penjelasan Singkat Aplikasi](#penjelasan-singkat-aplikasi)
- [Fitur Utama Aplikasi](#fitur-utama-aplikasi)
- [Alat yang Digunakan](#alat-yang-digunakan)
- [Peringatan](#peringatan)
- [Cara Menjalankan Proyek](#cara-menjalankan-proyek)
  - [Clone Repository](#1️⃣-clone-repository)
  - [Siapkan Database MySQL](#2️⃣-siapkan-database-mysql)
  - [Konfigurasi Environment](#3️⃣-konfigurasi-environment)
  - [Jalankan Backend Go](#4️⃣-jalankan-backend-go)
  - [Jalankan Frontend HTML](#5️⃣-jalankan-frontend-html)
- [API Endpoints](#api-endpoints)
- [Cara Membersihkan Proyek](#cara-membersihkan-proyek)
- [Lisensi](#lisensi)

---

<a name="penjelasan-singkat-aplikasi"></a>
## 🧾 Penjelasan Singkat Aplikasi

Aplikasi ini menyediakan REST API untuk manajemen User beserta frontend HTML sederhana untuk mencoba operasi CRUD. Backend menggunakan Golang dengan Gorilla Mux sebagai router, GORM sebagai ORM, dan MySQL sebagai database. Frontend menggunakan Bootstrap dan fetch API untuk berkomunikasi dengan backend.

Entity User berisi field:
- ID (otomatis dari gorm.Model)
- Name
- Email (unik)
- Password

---

<a name="fitur-utama-aplikasi"></a>
## 🚀 Fitur Utama Aplikasi

- Tambah user baru
- Lihat daftar semua user
- Lihat detail user by ID
- Update data user
- Hapus user (soft delete via GORM)

---

<a name="alat-yang-digunakan"></a>
## 🧰 Alat yang Digunakan

- Backend: Go (module di folder `backend/`)
  - github.com/gorilla/mux
  - gorm.io/gorm
  - gorm.io/driver/mysql
  - github.com/rs/cors
  - github.com/joho/godotenv
- Database: MySQL 8+
- Frontend: HTML, CSS, JavaScript (Bootstrap 5), folder `app/`
- Tools opsional: Postman/Insomnia untuk uji API

---

<a name="peringatan"></a>
## ⚠️ Peringatan

- Password disimpan apa adanya (plaintext) untuk kemudahan demo. Untuk produksi, wajib hashing (mis. bcrypt) dan validasi input.
- CORS saat ini diset terbuka (`*`) agar mudah diuji dari frontend lokal. Batasi origin di lingkungan produksi.
- File `.env` memuat kredensial database. Jangan commit ke repo publik.

---

<a name="cara-menjalankan-proyek"></a>
## 🛠️ Cara Menjalankan Proyek

<a name="1️⃣-clone-repository"></a>
### 1️⃣ Clone Repository

```powershell
git clone <url-repo-anda>
cd CRUD-Golang
```

<a name="2️⃣-siapkan-database-mysql"></a>
### 2️⃣ Siapkan Database MySQL

Opsi A: gunakan file SQL yang sudah disiapkan.

```sql
-- Lihat file: backend/golang_crud.txt
```

Opsi B: buat database secara cepat via CLI (sesuaikan user/password):

```powershell
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS golang_crud;"
```

<a name="3️⃣-konfigurasi-environment"></a>
### 3️⃣ Konfigurasi Environment

Edit file `backend/.env` sesuai kredensial MySQL Anda:

```env
DB_USER=root
DB_PASSWORD=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=golang_crud
```

<a name="4️⃣-jalankan-backend-go"></a>
### 4️⃣ Jalankan Backend Go

```powershell
cd backend
go mod tidy
go run main.go
```

Jika sukses, server akan berjalan di `http://localhost:8080` dan menampilkan:

```
Connected Successfully to Database
Server is running on port 8080
```

<a name="5️⃣-jalankan-frontend-html"></a>
### 5️⃣ Jalankan Frontend HTML

Opsi A: gunakan ekstensi VS Code “Live Server” lalu buka `app/index.html`.

Opsi B: gunakan server sederhana via Python:

```powershell
cd ..\app
python -m http.server 3000
```

Frontend dapat diakses di `http://localhost:3000` dan akan memanggil API backend di `http://localhost:8080`.

---

## API Endpoints

Base URL: `http://localhost:8080/api`

- GET `/users` – Ambil semua user
- GET `/users/{id}` – Ambil user by ID
- POST `/users` – Buat user baru
  - Body JSON: `{ "name": "John", "email": "john@example.com", "password": "secret" }`
- PUT `/users/{id}` – Update user
  - Body JSON: field sama seperti POST
- DELETE `/users/{id}` – Hapus user

Contoh cURL (opsional):

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"secret"}'
```

---

## Cara Membersihkan Proyek

- Hentikan backend (Ctrl+C) dan server frontend.
- Hapus database jika diperlukan:

```powershell
mysql -u root -p -e "DROP DATABASE IF EXISTS golang_crud;"
```

- Bersihkan cache modul Go (opsional):

```powershell
go clean -modcache
```

---

## 📄 Lisensi

Proyek ini bersifat open-source dan dapat digunakan untuk kepentingan edukasi. Lihat berkas `LICENSE` untuk detail lisensi.
# CRUD-Golang
App Backend sederhana, CRUD Golang dengan database
