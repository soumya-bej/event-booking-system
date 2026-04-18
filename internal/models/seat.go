package models

type Seat struct {
	ID      uint   `gorm:"primaryKey"`
	EventID uint
	Number  int
	Status  string

	Event Event `gorm:"foreignKey:EventID"`
}