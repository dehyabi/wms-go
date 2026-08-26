package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type MovementRepository struct{ db *gorm.DB }

func NewMovementRepository(db *gorm.DB) *MovementRepository { return &MovementRepository{db: db} }

func (r *MovementRepository) Create(ctx context.Context, tx *gorm.DB, m *entity.StockMovement) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	q := r.db.WithContext(ctx)
	if tx != nil {
		q = tx
	}
	return q.Create(m).Error
}

func (r *MovementRepository) List(ctx context.Context, productID *uuid.UUID, page, pageSize int) ([]entity.StockMovement, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	q := r.db.WithContext(ctx).Model(&entity.StockMovement{})
	if productID != nil {
		q = q.Where("product_id = ?", *productID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []entity.StockMovement
	if err := q.Order("performed_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

var _ repository.MovementRepository = (*MovementRepository)(nil)
