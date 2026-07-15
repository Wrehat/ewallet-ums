# User Management Service (UMS) - E-Wallet

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square)
![Architecture](https://img.shields.io/badge/Architecture-Clean-orange?style=flat-square)
![gRPC](https://img.shields.io/badge/gRPC-Enabled-green?style=flat-square)

Backend service for E-Wallet User Management built in Go. This service handles user registration, authentication (JWT), token validation (via gRPC server), and user sessions.

## 🏗️ Service Role in System

In the E-Wallet ecosystem, the UMS acts as the auth gatekeeper. Other services (Wallet, Transaction) query the UMS via gRPC to validate JWT tokens.

```mermaid
flowchart TD
    Client([📱 Client]) -->|HTTP Register/Login| UMS[User Management Service]
    OtherService[Wallet/Tx Service] -->|Validate Token via gRPC| UMS
    UMS --> DB[(MySQL - UMS)]
```

## 🛠️ Tech Stack

- **Language:** Go 1.25+
- **HTTP Router:** [Gin](https://github.com/gin-gonic/gin)
- **gRPC Server:** For internal token validation
- **Database ORM:** [GORM](https://gorm.io/)
- **Database Engine:** MySQL
- **Configuration:** [Koanf](https://github.com/knadh/koanf)
- **Logging:** [Zap](https://github.com/uber-go/zap)

---

## 📈 UMS Progress Tracker

### ✅ Yang Sudah Dibuat (Done)

- [x] Inisialisasi Project dari `ewallet-framework`
- [x] Konfigurasi Workspace & Import Path Renaming
- [x] Health Check Endpoint (HTTP GET /health) dengan Ping DB MySQL
- [x] Migrasi Database (Tabel `users` & `user_sessions`)
- [x] API Register User (Bcrypt Password Hashing)
- [x] API Login User (Generate JWT Token & Session DB)
- [x] JWT Middleware & API Logout (Revoke Session DB)
- [x] API Refresh Token (Refresh & Sync expiry)
- [x] API Validasi Token Internal via gRPC Server

---

## 🚀 Port & Endpoint Reference

* **HTTP Server (Router: Gin):** `http://localhost:8080`
  * `POST /api/v1/user/register` - Registrasi User Baru
  * `POST /api/v1/user/login` - Login & Dapatkan Token
  * `DELETE /api/v1/user/logout` - Logout (Membutuhkan Bearer Auth)
  * `PUT /api/v1/user/refresh-token` - Refresh Access Token
  * `GET /health` - Liveness & Database Ping
* **gRPC Server:** `localhost:9090`
  * Service: `tokenValidation.TokenValidation`
  * Method: `ValidateToken`

---

## 💻 Cara Menjalankan Aplikasi Lokal

1. Pastikan Docker Desktop menyala di lokal kamu.
2. Jalankan database menggunakan Docker Compose di root folder:
   ```bash
   docker compose up -d
   ```
3. Copy file `.env.example` ke `.env` (isi dengan kredensial databasemu jika diubah).
4. Jalankan aplikasi menggunakan `air` (untuk hot-reload) atau:
   ```bash
   go run cmd/api/*.go
   ```
