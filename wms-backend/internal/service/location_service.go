package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type LocationService struct {
	repo repository.LocationRepository
}

func NewLocationService(r repository.LocationRepository) *LocationService {
	return &LocationService{repo: r}
}

type LocationInput struct {
	Code     string `json:"code" binding:"required,min=1,max=64"`
	Name     string `json:"name" binding:"required,min=1,max=255"`
	Zone     string `json:"zone"`
	Aisle    string `json:"aisle"`
	Rack     string `json:"rack"`
	Shelf    string `json:"shelf"`
	Type     string `json:"type"`
	IsActive *bool  `json:"is_active"`
}

func (s *LocationService) Create(ctx context.Context, in LocationInput) (*entity.Location, error) {
	code := strings.TrimSpace(in.Code)
	if code == "" {
		return nil, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Code is required")
	}
	if existing, _ := s.repo.FindByCode(ctx, code); existing != nil {
		return nil, apperr.New(apperr.ErrConflict.Status, "LOCATION_EXISTS", "A location with that code already exists")
	}
	locType := in.Type
	if locType == "" {
		locType = entity.LocationTypeStorage
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	l := &entity.Location{
		Code:     code,
		Name:     strings.TrimSpace(in.Name),
		Zone:     in.Zone,
		Aisle:    in.Aisle,
		Rack:     in.Rack,
		Shelf:    in.Shelf,
		Type:     locType,
		IsActive: active,
	}
	if err := s.repo.Create(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *LocationService) Update(ctx context.Context, id uuid.UUID, in LocationInput) (*entity.Location, error) {
	l, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Code != "" && in.Code != l.Code {
		if existing, _ := s.repo.FindByCode(ctx, in.Code); existing != nil && existing.ID != id {
			return nil, apperr.New(apperr.ErrConflict.Status, "LOCATION_EXISTS", "A location with that code already exists")
		}
		l.Code = strings.TrimSpace(in.Code)
	}
	if in.Name != "" {
		l.Name = strings.TrimSpace(in.Name)
	}
	l.Zone = in.Zone
	l.Aisle = in.Aisle
	l.Rack = in.Rack
	l.Shelf = in.Shelf
	if in.Type != "" {
		l.Type = in.Type
	}
	if in.IsActive != nil {
		l.IsActive = *in.IsActive
	}
	if err := s.repo.Update(ctx, l); err != nil {
		return nil, err
	}
	return l, nil
}

func (s *LocationService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *LocationService) Get(ctx context.Context, id uuid.UUID) (*entity.Location, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *LocationService) List(ctx context.Context, search string, page, pageSize int) (*ListResult, error) {
	items, total, err := s.repo.List(ctx, search, page, pageSize)
	if err != nil {
		return nil, err
	}
	out := make([]entity.Location, len(items))
	for i := range items {
		out[i] = items[i]
	}
	return &ListResult{Items: out, Total: total, Page: page, PageSize: pageSize}, nil
}
