package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type InventoryService struct {
	inv    repository.InventoryRepository
	prod   repository.ProductRepository
	loc    repository.LocationRepository
	mov    repository.MovementRepository
	log    zerolog.Logger
}

func NewInventoryService(inv repository.InventoryRepository, p repository.ProductRepository, l repository.LocationRepository, m repository.MovementRepository, log zerolog.Logger) *InventoryService {
	return &InventoryService{inv: inv, prod: p, loc: l, mov: m, log: log}
}

type AdjustmentInput struct {
	ProductID   uuid.UUID `json:"product_id" binding:"required"`
	LocationID  uuid.UUID `json:"location_id" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required"`
	Direction   string    `json:"direction" binding:"required,oneof=IN OUT"`
	Reason      string    `json:"reason"`
}

type TransferInput struct {
	ProductID       uuid.UUID `json:"product_id" binding:"required"`
	FromLocationID  uuid.UUID `json:"from_location_id" binding:"required"`
	ToLocationID    uuid.UUID `json:"to_location_id" binding:"required"`
	Quantity        float64   `json:"quantity" binding:"required"`
	Reason          string    `json:"reason"`
}

func (s *InventoryService) Adjust(ctx context.Context, in AdjustmentInput, userID uuid.UUID) error {
	if in.Quantity <= 0 {
		return apperr.ErrInvalidQuantity
	}
	if _, err := s.prod.FindByID(ctx, in.ProductID); err != nil {
		return err
	}
	if _, err := s.loc.FindByID(ctx, in.LocationID); err != nil {
		return err
	}

	reference := fmt.Sprintf("ADJ-%s", uuid.NewString()[:8])

	return s.inv.WithTx(ctx, func(tx *gorm.DB) error {
		inv, err := s.inv.Get(ctx, tx, in.ProductID, in.LocationID)
		if err != nil && !isNotFound(err) {
			return err
		}
		var product *entity.Product
		product, _ = s.prod.FindByID(ctx, in.ProductID)

		uom := "pcs"
		if product != nil {
			uom = product.UOM
		}

		if inv == nil {
			if in.Direction == "OUT" {
				return apperr.ErrInsufficientStock
			}
			inv = &entity.Inventory{
				ProductID:      in.ProductID,
				LocationID:     in.LocationID,
				QuantityOnHand: 0,
				UOM:            uom,
			}
		}
		inv.UOM = uom
		if in.Direction == "IN" {
			inv.QuantityOnHand += in.Quantity
		} else {
			if inv.Available() < in.Quantity {
				return apperr.ErrInsufficientStock
			}
			inv.QuantityOnHand -= in.Quantity
		}
		if err := s.inv.Upsert(ctx, tx, inv); err != nil {
			return err
		}

		mov := &entity.StockMovement{
			ProductID:    in.ProductID,
			LocationID:   in.LocationID,
			MovementType: entity.MovementTypeAdjustment,
			Direction:    in.Direction,
			Quantity:     in.Quantity,
			UOM:          uom,
			Reference:    reference,
			Reason:       in.Reason,
			PerformedBy:  userID,
			PerformedAt:  time.Now().UTC(),
		}
		return s.mov.Create(ctx, tx, mov)
	})
}

func (s *InventoryService) Transfer(ctx context.Context, in TransferInput, userID uuid.UUID) error {
	if in.Quantity <= 0 {
		return apperr.ErrInvalidQuantity
	}
	if in.FromLocationID == in.ToLocationID {
		return apperr.New(apperr.ErrValidation.Status, "VALIDATION", "From and to locations must differ")
	}
	if _, err := s.prod.FindByID(ctx, in.ProductID); err != nil {
		return err
	}
	if _, err := s.loc.FindByID(ctx, in.FromLocationID); err != nil {
		return err
	}
	if _, err := s.loc.FindByID(ctx, in.ToLocationID); err != nil {
		return err
	}

	reference := fmt.Sprintf("TRF-%s", uuid.NewString()[:8])

	return s.inv.WithTx(ctx, func(tx *gorm.DB) error {
		fromInv, err := s.inv.Get(ctx, tx, in.ProductID, in.FromLocationID)
		if err != nil {
			if isNotFound(err) {
				return apperr.ErrInsufficientStock
			}
			return err
		}
		if fromInv.Available() < in.Quantity {
			return apperr.ErrInsufficientStock
		}

		product, _ := s.prod.FindByID(ctx, in.ProductID)
		uom := "pcs"
		if product != nil {
			uom = product.UOM
		}

		toInv, err := s.inv.Get(ctx, tx, in.ProductID, in.ToLocationID)
		if err != nil && !isNotFound(err) {
			return err
		}
		if toInv == nil {
			toInv = &entity.Inventory{
				ProductID:      in.ProductID,
				LocationID:     in.ToLocationID,
				QuantityOnHand: 0,
				UOM:            uom,
			}
		}
		toInv.UOM = uom

		fromInv.QuantityOnHand -= in.Quantity
		toInv.QuantityOnHand += in.Quantity

		if err := s.inv.Upsert(ctx, tx, fromInv); err != nil {
			return err
		}
		if err := s.inv.Upsert(ctx, tx, toInv); err != nil {
			return err
		}

		now := time.Now().UTC()
		if err := s.mov.Create(ctx, tx, &entity.StockMovement{
			ProductID: in.ProductID, LocationID: in.FromLocationID,
			MovementType: entity.MovementTypeTransfer, Direction: "OUT",
			Quantity: in.Quantity, UOM: uom, Reference: reference, Reason: in.Reason,
			PerformedBy: userID, PerformedAt: now,
		}); err != nil {
			return err
		}
		return s.mov.Create(ctx, tx, &entity.StockMovement{
			ProductID: in.ProductID, LocationID: in.ToLocationID,
			MovementType: entity.MovementTypeTransfer, Direction: "IN",
			Quantity: in.Quantity, UOM: uom, Reference: reference, Reason: in.Reason,
			PerformedBy: userID, PerformedAt: now,
		})
	})
}

func (s *InventoryService) List(ctx context.Context, productID, locationID *uuid.UUID, page, pageSize int) ([]repository.InventoryRow, int64, error) {
	return s.inv.List(ctx, productID, locationID, page, pageSize)
}

func (s *InventoryService) Movements(ctx context.Context, productID *uuid.UUID, page, pageSize int) ([]entity.StockMovement, int64, error) {
	return s.mov.List(ctx, productID, page, pageSize)
}

func (s *InventoryService) Summary(ctx context.Context) (repository.InventorySummary, error) {
	return s.inv.Summary(ctx)
}

func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	if e, ok := apperr.As(err); ok && e.Code == "INVENTORY_NOT_FOUND" {
		return true
	}
	return false
}
