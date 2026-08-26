package entity

import (
	"time"

	"github.com/google/uuid"
)

// MovementType is the kind of stock movement.
const (
	MovementTypeReceipt     = "RECEIPT"
	MovementTypePutaway     = "PUTAWAY"
	MovementTypePick        = "PICK"
	MovementTypeTransfer    = "TRANSFER"
	MovementTypeAdjustment  = "ADJUSTMENT"
	MovementTypeShipment    = "SHIPMENT"
)

// StockMovement is an immutable audit row for every quantity change.
// One business operation produces two rows (source minus, target plus)
// so summing by product+location reconciles to on-hand.
type StockMovement struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductID  uuid.UUID `gorm:"type:uuid;not null;index"`
	LocationID uuid.UUID `gorm:"type:uuid;not null;index"`
	MovementType string  `gorm:"size:32;not null;index"`
	Direction  string    `gorm:"size:8;not null"` // IN or OUT
	Quantity   float64   `gorm:"not null"`
	UOM        string    `gorm:"size:16;not null"`
	Reference  string    `gorm:"size:64"`      // e.g. ADJ-{id}
	Reason     string    `gorm:"size:255"`
	PerformedBy uuid.UUID `gorm:"type:uuid"`
	PerformedAt time.Time `gorm:"index"`
}

func (StockMovement) TableName() string { return "stock_movements" }
