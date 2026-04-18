package services

import (
	"errors"
	"event-booking/internal/models"
	"event-booking/pkg/db"

	"gorm.io/gorm/clause"
)

//////////////////////////////////////////////////////////

// ✅ Book Seat
func BookSeat(userID, eventID, seatID uint) error {

	tx := db.DB.Begin()

	var seat models.Seat

	// 🔥 Lock seat row
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&seat, seatID).Error; err != nil {
		tx.Rollback()
		return errors.New("seat not found")
	}

	// ❌ Seat belongs to different event (VERY IMPORTANT FIX 🔥)
	if seat.EventID != eventID {
		tx.Rollback()
		return errors.New("seat does not belong to this event")
	}

	// ❌ Already booked
	if seat.Status != "available" {
		tx.Rollback()
		return errors.New("seat already booked")
	}

	// 🔥 Get event
	var event models.Event
	if err := tx.First(&event, eventID).Error; err != nil {
		tx.Rollback()
		return errors.New("event not found")
	}

	// ❌ No seats left
	if event.AvailableSeats <= 0 {
		tx.Rollback()
		return errors.New("no seats available")
	}

	// ✅ Update seat
	seat.Status = "booked"
	if err := tx.Save(&seat).Error; err != nil {
		tx.Rollback()
		return err
	}

	// ✅ Update event
	event.AvailableSeats -= 1
	if err := tx.Save(&event).Error; err != nil {
		tx.Rollback()
		return err
	}

	// ✅ Create booking
	booking := models.Booking{
		UserID:  userID,
		EventID: eventID,
		SeatID:  seatID,
		Status:  "CONFIRMED",
	}

	if err := tx.Create(&booking).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}

//////////////////////////////////////////////////////////

// ✅ Get User Bookings (FIXED 🔥)
func GetUserBookings(userID uint) ([]models.Booking, error) {
	var bookings []models.Booking

	err := db.DB.
		Preload("User").
		Preload("Event").
		Preload("Seat").
		Where("user_id = ?", userID).
		Find(&bookings).Error

	return bookings, err
}

//////////////////////////////////////////////////////////

// ✅ Cancel Booking
func CancelBooking(userID, bookingID uint) error {

	tx := db.DB.Begin()

	var booking models.Booking

	if err := tx.First(&booking, bookingID).Error; err != nil {
		tx.Rollback()
		return errors.New("booking not found")
	}

	// 🔐 Security check
	if booking.UserID != userID {
		tx.Rollback()
		return errors.New("unauthorized")
	}

	var seat models.Seat
	if err := tx.First(&seat, booking.SeatID).Error; err != nil {
		tx.Rollback()
		return errors.New("seat not found")
	}

	var event models.Event
	if err := tx.First(&event, booking.EventID).Error; err != nil {
		tx.Rollback()
		return errors.New("event not found")
	}

	// ✅ Restore seat
	seat.Status = "available"
	if err := tx.Save(&seat).Error; err != nil {
		tx.Rollback()
		return err
	}

	// ✅ Restore event count
	event.AvailableSeats += 1
	if err := tx.Save(&event).Error; err != nil {
		tx.Rollback()
		return err
	}

	// ✅ Delete booking
	if err := tx.Delete(&booking).Error; err != nil {
		tx.Rollback()
		return err
	}

	tx.Commit()
	return nil
}