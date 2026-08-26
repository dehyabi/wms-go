package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type InventoryRepository struct{ db *gorm.DB }

func NewInventoryRepository(db *gorm.DB) *InventoryRepository { return &InventoryRepository{db: db} }

func (r *InventoryRepository) WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}

func (r *InventoryRepository) Get(ctx context.Context, tx *gorm.DB, productID, locationID uuid.UUID) (*entity.Inventory, error) {
	q := r.db.WithContext(ctx)
	if tx != nil {
		q = tx
	}
	var inv entity.Inventory
	err := q.Where("product_id = ? AND location_id = ?", productID, locationID).
		First(&inv).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.Wrap(apperr.ErrNotFound.Status, "INVENTORY_NOT_FOUND", "No inventory for that product/location", err)
		}
		return nil, err
	}
	return &inv, nil
}

func (r *InventoryRepository) Upsert(ctx context.Context, tx *gorm.DB, inv *entity.Inventory) error {
	q := r.db.WithContext(ctx)
	if tx != nil {
		q = tx
	}
	// Try update first (optimistic version check), then insert if not present.
	if inv.ID == uuid.Nil {
		inv.ID = uuid.New()
	}
	res := q.Where("product_id = ? AND location_id = ?", inv.ProductID, inv.LocationID).
		Updates(map[string]any{
			"quantity_on_hand":    inv.QuantityOnHand,
			"quantity_allocated":  inv.QuantityAllocated,
			"uom":                 inv.UOM,
			"version":             gorm.Expr("version + 1"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		// Insert new row.
		inv.Version = 1
		if err := q.Create(inv).Error; err != nil {
			if IsUniqueViolation(err) {
				// Concurrent insert: retry update path.
				res2 := q.Where("product_id = ? AND location_id = ?", inv.ProductID, inv.LocationID).
					Updates(map[string]any{
						"quantity_on_hand":   inv.QuantityOnHand,
						"quantity_allocated": inv.QuantityAllocated,
						"uom":                inv.UOM,
						"version":            gorm.Expr("version + 1"),
					})
				return res2.Error
			}
			return err
		}
	}
	return nil
}

func (r *InventoryRepository) List(ctx context.Context, productID, locationID *uuid.UUID, page, pageSize int) ([]repository.InventoryRow, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	q := r.db.WithContext(ctx).Table("inventory inv").
		Select(`inv.*, p.sku AS product_sku, p.name AS product_name, l.code AS location_code`).
		Joins("JOIN products p ON p.id = inv.product_id").
		Joins("JOIN locations l ON l.id = inv.location_id")

	if productID != nil {
		q = q.Where("inv.product_id = ?", *productID)
	}
	if locationID != nil {
		q = q.Where("inv.location_id = ?", *locationID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []repository.InventoryRow
	if err := q.Order("inv.updated_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (r *InventoryRepository) Summary(ctx context.Context) (repository.InventorySummary, error) {
	type row struct {
		Count  int64
		OnHand float64
		Alloc  float64
	}
	var products row
	var locations row
	var stock row
	r.db.WithContext(ctx).Raw("SELECT COUNT(*) AS count, 0 AS on_hand, 0 AS alloc FROM products WHERE is_active = true").Scan(&products)
	r.db.WithContext(ctx).Raw("SELECT COUNT(*) AS count, 0 AS on_hand, 0 AS alloc FROM locations WHERE is_active = true").Scan(&locations)
	r.db.WithContext(ctx).Raw(`SELECT COUNT(*) AS count, COALESCE(SUM(quantity_on_hand),0) AS on_hand, COALESCE(SUM(quantity_allocated),0) AS alloc FROM inventory`).Scan(&stock)

	s := repository.InventorySummary{
		TotalSKUs:      products.Count,
		TotalLocations: locations.Count,
		TotalOnHand:    stock.OnHand,
		TotalAllocated: stock.Alloc,
	}
	s.TotalAvailable = s.TotalOnHand - s.TotalAllocated
	return s, nil
}

var _ repository.InventoryRepository = (*InventoryRepository)(nil)
