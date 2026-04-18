package handlers

import (
	"event-booking/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

//////////////////////////////////////////////////////////

// ✅ Book Event (Uses Service Layer)
func BookEvent(c *gin.Context) {
	userID := c.GetUint("user_id")

	var body struct {
		EventID uint `json:"event_id"`
		SeatID  uint `json:"seat_id"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if body.EventID == 0 || body.SeatID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "EventID and SeatID required"})
		return
	}

	// 🔥 Call service
	err := services.BookSeat(userID, body.EventID, body.SeatID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking successful",
	})
}

//////////////////////////////////////////////////////////

// ✅ Cancel Booking (Still in handler for now)
func CancelBooking(c *gin.Context) {
	userID := c.GetUint("user_id")

	var body struct {
		BookingID uint `json:"booking_id"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if body.BookingID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "BookingID required"})
		return
	}

	err := services.CancelBooking(userID, body.BookingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking cancelled",
	})
}

//////////////////////////////////////////////////////////

// ✅ Get My Bookings
func GetMyBookings(c *gin.Context) {
	userID := c.GetUint("user_id")

	bookings, err := services.GetUserBookings(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch bookings"})
		return
	}

	c.JSON(http.StatusOK, bookings)
}