package repository

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/domain/entity"
)

type UserRepository interface {
	Create(ctx context.Context, u *entity.User) error
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
}

type ProductRepository interface {
	Create(ctx context.Context, p *entity.Product) error
	Update(ctx context.Context, p *entity.Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error)
	FindBySKU(ctx context.Context, sku string) (*entity.Product, error)
	List(ctx context.Context, search string, page, pageSize int) ([]entity.Product, int64, error)
}

type LocationRepository interface {
	Create(ctx context.Context, l *entity.Location) error
	Update(ctx context.Context, l *entity.Location) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Location, error)
	FindByCode(ctx context.Context, code string) (*entity.Location, error)
	List(ctx context.Context, search string, page, pageSize int) ([]entity.Location, int64, error)
}

type InventoryRepository interface {
	Get(ctx context.Context, tx *gorm.DB, productID, locationID uuid.UUID) (*entity.Inventory, error)
	Upsert(ctx context.Context, tx *gorm.DB, inv *entity.Inventory) error
	WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error
	List(ctx context.Context, productID, locationID *uuid.UUID, page, pageSize int) ([]InventoryRow, int64, error)
	Summary(ctx context.Context) (InventorySummary, error)
}

type MovementRepository interface {
	Create(ctx context.Context, tx *gorm.DB, m *entity.StockMovement) error
	List(ctx context.Context, productID *uuid.UUID, page, pageSize int) ([]entity.StockMovement, int64, error)
}

// InventoryRow is a denormalized view for list endpoints.
type InventoryRow struct {
	entity.Inventory
	ProductSKU  string `json:"product_sku"`
	ProductName string `json:"product_name"`
	LocationCode string `json:"location_code"`
}

type InventorySummary struct {
	TotalSKUs      int64   `json:"total_skus"`
	TotalLocations int64   `json:"total_locations"`
	TotalOnHand    float64 `json:"total_on_hand"`
	TotalAllocated float64 `json:"total_allocated"`
	TotalAvailable float64 `json:"total_available"`
}
