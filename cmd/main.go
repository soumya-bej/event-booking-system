package main

import (
	"event-booking/internal/handlers"
	"event-booking/internal/models"
	"event-booking/pkg/db"
	"event-booking/pkg/middleware"
	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {
	db.ConnectDB()

	db.DB.AutoMigrate(
		&models.User{},
		&models.Event{},
		&models.Booking{},
		&models.Seat{},
	)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
	AllowOrigins:     []string{"http://localhost:5173"},
	AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
	AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // 🔥 FIX
	AllowCredentials: true,
}))

	// Public routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/profile", func(c *gin.Context) {
		c.JSON(200, gin.H{"user_id": c.GetUint("user_id")})
	})

	// Event APIs
	protected.POST("/events", handlers.CreateEvent)
	protected.GET("/events", handlers.GetEvents)
	protected.GET("/events/:event_id/seats", handlers.GetSeats)

	// Booking APIs
	protected.POST("/book", handlers.BookEvent)
	protected.POST("/cancel", handlers.CancelBooking)
	protected.GET("/my-bookings", handlers.GetMyBookings)

	r.Run(":8080")
}