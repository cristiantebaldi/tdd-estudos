package persistence

import "time"

type UserEntity struct {
	ID   string `gorm:"primaryKey;type:uuid"`
	Name string `gorm:"not null"`
}

func (UserEntity) TableName() string {
	return "users"
}

type PropertyEntity struct {
	ID                string          `gorm:"primaryKey;type:uuid"`
	Name              string          `gorm:"not null"`
	Description       string          `gorm:"not null"`
	MaxGuests         int             `gorm:"not null"`
	BasePricePerNight float64         `gorm:"type:decimal(10,2);not null"`
	Bookings          []BookingEntity `gorm:"foreignKey:PropertyID"`
}

func (PropertyEntity) TableName() string {
	return "properties"
}

type BookingEntity struct {
	ID         string         `gorm:"primaryKey;type:uuid"`
	PropertyID string         `gorm:"type:uuid;not null"`
	Property   PropertyEntity `gorm:"foreignKey:PropertyID;constraint:OnDelete:CASCADE"`
	GuestID    string         `gorm:"type:uuid;not null"`
	Guest      UserEntity     `gorm:"foreignKey:GuestID;constraint:OnDelete:CASCADE"`
	StartDate  time.Time      `gorm:"not null"`
	EndDate    time.Time      `gorm:"not null"`
	GuestCount int            `gorm:"not null"`
	TotalPrice float64        `gorm:"type:decimal(10,2);not null"`
	Status     string         `gorm:"not null"`
}

func (BookingEntity) TableName() string {
	return "bookings"
}
