Persiapan dan Setup Proyek
Ikuti langkah-langkah berikut untuk mengunduh, menginstal dependensi, dan mengkonfigurasi database.

1. Kloning Repositori & Inisialisasi
Asumsikan kode proyek Anda sudah ada di direktori kerja:

Bash

cd /path/to/sharing-vision-test

go mod tidy


2. Konfigurasi Database
A. Setup Database MySQL
Pastikan server MySQL Anda berjalan (Anda dapat menggunakan MySQL Workbench, XAMPP, atau service manager lokal Anda).

Buat database baru secara manual dengan nama article. Anda dapat melakukannya di terminal atau MySQL Workbench:

SQL

CREATE DATABASE IF NOT EXISTS article;

B. Konfigurasi Koneksi
Buka file konfigurasi database: internal/config/article.go.

Ubah Data Source Name (DSN) dengan kredensial MySQL lokal Anda (username dan password):

Go

// File: internal/config/article.go
...
// GANTI USER DAN PASSWORD DENGAN KREDENSIAL MYSQL LOKAL ANDA
dsn := "user:password@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"
...
Contoh DSN (jika username root dan password kosong): "root:@tcp(127.0.0.1:3306)/article?charset=utf8mb4&parseTime=True&loc=Local"

Menjalankan Aplikasi Backend
Kompilasi dan Jalankan
Jalankan perintah berikut dari direktori utama proyek (sharing-vision-test/):

Bash

go run cmd/main.go

