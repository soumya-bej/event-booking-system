package handlers

import (
	"event-booking/internal/models"
	"event-booking/pkg/db"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateEvent(c *gin.Context) {
	var event models.Event
	c.BindJSON(&event)

	event.AvailableSeats = event.TotalSeats
	event.Status = "active"

	db.DB.Create(&event)

	for i := 1; i <= event.TotalSeats; i++ {
		db.DB.Create(&models.Seat{
			EventID: event.ID,
			Number:  i,
			Status:  "available",
		})
	}

	c.JSON(200, event)
}

func GetEvents(c *gin.Context) {
	var events []models.Event
	db.DB.Find(&events)
	c.JSON(200, events)
}

func GetSeats(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("event_id"))

	var seats []models.Seat
	db.DB.Preload("Event").
	Where("event_id = ?", id).
	Find(&seats)

	c.JSON(200, seats)
}