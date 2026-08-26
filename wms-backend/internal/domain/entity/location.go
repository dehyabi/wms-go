package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	LocationTypeReceiving = "RECEIVING"
	LocationTypeStorage   = "STORAGE"
	LocationTypePicking   = "PICKING"
	LocationTypeShipping  = "SHIPPING"
)

type Location struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Code      string    `gorm:"size:64;uniqueIndex;not null"`
	Name      string    `gorm:"size:255;not null"`
	Zone      string    `gorm:"size:32"`
	Aisle     string    `gorm:"size:32"`
	Rack      string    `gorm:"size:32"`
	Shelf     string    `gorm:"size:32"`
	Type      string    `gorm:"size:32;not null;default:STORAGE"`
	IsActive  bool      `gorm:"not null;default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Location) TableName() string { return "locations" }
