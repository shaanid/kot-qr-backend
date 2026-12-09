# 🍽️ QR KOT

**QR-based Restaurant Ordering & Kitchen Management System**

A restaurant ordering system that allows customers to scan table QR codes, browse the menu, and place orders directly. Orders are automatically sent to the kitchen as Kitchen Order Tickets (KOT).

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Gin-008ECF?style=flat" />
  <img src="https://img.shields.io/badge/PostgreSQL-4169E1?style=flat&logo=postgresql&logoColor=white" />
  <img src="https://img.shields.io/badge/Status-In%20Development-orange?style=flat" />
</p>

## ✨ Features

- QR-based table ordering
- Digital restaurant menu
- Guest checkout with phone number
- Automatic table session management
- Kitchen Order Ticket generation
- KOT correction management
- Kitchen order tracking
- Role-based access for admin, kitchen, and staff

## 🛠️ Tech Stack

- **Backend:** Go, Gin
- **Database:** PostgreSQL
- **Database Driver:** pgx
- **Migrations:** golang-migrate

## 🚀 Getting Started

```bash
git clone YOUR_REPOSITORY_URL
cd kot-qr-backend
go mod tidy
```

Configure your `.env` file:

```env
DATABASE_URL=postgres://postgres:password@localhost:5432/kot_software?sslmode=disable
PORT=8080
```

Run migrations:

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

Start the application:

```bash
go run cmd/api/main.go
```

## 📌 Project Status

Currently under active development.

---

<p align="center">
  Built with ❤️ using Go
</p>
