# 🎟 Event Booking System (Golang + React)

A full-stack event booking platform where users can register, login, view events, select seats, book tickets, and cancel bookings.

---

## 🚀 Features

* 🔐 User Authentication (JWT-based login/signup)
* 📝 Register & Login system
* 🎉 View all events
* 🪑 Seat selection system
* 🎟 Book tickets
* ❌ Cancel booking
* 🔒 Protected routes
* 🌙 Dark mode UI
* 🔔 Toast notifications
* 📱 Responsive design

---

## 🛠 Tech Stack

### 🔹 Backend

* Golang (Gin Framework)
* GORM (ORM)
* PostgreSQL (Database)

### 🔹 Frontend

* React (Vite)
* Tailwind CSS
* Axios
* React Router DOM
* Framer Motion

---

## 📂 Project Structure

```
event-booking/
│
├── cmd/                # Main entry point
├── internal/           # Core business logic
│   ├── handlers/       # API handlers
│   ├── models/         # Database models
│   ├── services/       # Business logic
│
├── pkg/                # Shared packages
│   ├── db/             # DB connection
│   ├── middleware/     # JWT middleware
│
├── frontend/           # React frontend
│
├── .env
└── go.mod
```

---

## ⚙️ Setup Instructions

### 🔹 Backend Setup

```bash
go mod tidy
go run ./cmd/main.go
```

### 🔹 Frontend Setup

```bash
cd frontend
npm install
npm run dev
```

---

## 🔐 API Endpoints

| Method | Endpoint          | Description         |
| ------ | ----------------- | ------------------- |
| POST   | /register         | Register user       |
| POST   | /login            | Login user          |
| GET    | /events           | Get all events      |
| GET    | /events/:id/seats | Get seats for event |
| POST   | /book             | Book a seat         |
| POST   | /cancel           | Cancel booking      |
| GET    | /my-bookings      | Get user bookings   |

---

## 🔥 Key Highlights

* ✅ Seat-based booking system
* ✅ Prevents double booking using DB-level locking
* ✅ JWT authentication for secure APIs
* ✅ Clean architecture (handlers → services → models)
* ✅ Real-world project structure

---

## 📸 Screenshots

(Add your UI screenshots here for better visibility)

---

## 👨‍💻 Author

**Soumya Ranjan Bej**

* 📍 Odisha, India
* 💼 Backend / Full Stack Developer
* 🎯 Currently learning Golang & Full Stack Development

---

## 📌 Future Improvements

* 💳 Payment integration (Razorpay / Stripe)
* 📧 Email notifications
* 📊 Admin dashboard
* ⚡ Redis caching
* 📱 Mobile app version

---

## ⭐ Support

If you like this project, give it a ⭐ on GitHub!

---
