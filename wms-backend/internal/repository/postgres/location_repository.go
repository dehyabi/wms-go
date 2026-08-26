package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type LocationRepository struct{ db *gorm.DB }

func NewLocationRepository(db *gorm.DB) *LocationRepository { return &LocationRepository{db: db} }

func (r *LocationRepository) Create(ctx context.Context, l *entity.Location) error {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}
	if err := r.db.WithContext(ctx).Create(l).Error; err != nil {
		if IsUniqueViolation(err) {
			return apperr.Wrap(apperr.ErrConflict.Status, "LOCATION_EXISTS", "A location with that code already exists", err)
		}
		return fmt.Errorf("create location: %w", err)
	}
	return nil
}

func (r *LocationRepository) Update(ctx context.Context, l *entity.Location) error {
	res := r.db.WithContext(ctx).Save(l)
	if res.Error != nil {
		if IsUniqueViolation(res.Error) {
			return apperr.Wrap(apperr.ErrConflict.Status, "LOCATION_EXISTS", "A location with that code already exists", res.Error)
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (r *LocationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&entity.Location{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperr.ErrNotFound
	}
	return nil
}

func (r *LocationRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Location, error) {
	var l entity.Location
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&l).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.Wrap(apperr.ErrNotFound.Status, "LOCATION_NOT_FOUND", "Location not found", err)
		}
		return nil, err
	}
	return &l, nil
}

func (r *LocationRepository) FindByCode(ctx context.Context, code string) (*entity.Location, error) {
	var l entity.Location
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&l).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.Wrap(apperr.ErrNotFound.Status, "LOCATION_NOT_FOUND", "Location not found", err)
		}
		return nil, err
	}
	return &l, nil
}

func (r *LocationRepository) List(ctx context.Context, search string, page, pageSize int) ([]entity.Location, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	q := r.db.WithContext(ctx).Model(&entity.Location{})
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(code) LIKE ? OR LOWER(name) LIKE ? OR LOWER(zone) LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []entity.Location
	if err := q.Order("code ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

var _ repository.LocationRepository = (*LocationRepository)(nil)
