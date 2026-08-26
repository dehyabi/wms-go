package entity

import (
	"time"

	"github.com/google/uuid"
)

// Inventory holds on-hand + allocated stock for one product in one location.
type Inventory struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductID         uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_inv_product_location,priority:1"`
	LocationID        uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_inv_product_location,priority:2"`
	QuantityOnHand    float64   `gorm:"not null;default:0"`
	QuantityAllocated float64   `gorm:"not null;default:0"`
	UOM               string    `gorm:"size:16;not null;default:pcs"`
	Version           int64     `gorm:"not null;default:1"`
	UpdatedAt         time.Time
	CreatedAt         time.Time
}

func (Inventory) TableName() string { return "inventory" }

func (i *Inventory) Available() float64 {
	return i.QuantityOnHand - i.QuantityAllocated
}
