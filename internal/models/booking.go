package models

type Booking struct {
	ID      uint `gorm:"primaryKey"`
	UserID  uint
	EventID uint
	SeatID  uint
	Status  string

	User  User
	Event Event
	Seat  Seat
}