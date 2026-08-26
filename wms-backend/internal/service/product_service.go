package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/domain/repository"
)

type ProductService struct {
	repo repository.ProductRepository
}

func NewProductService(r repository.ProductRepository) *ProductService {
	return &ProductService{repo: r}
}

type ProductInput struct {
	SKU         string  `json:"sku" binding:"required,min=1,max=64"`
	Name        string  `json:"name" binding:"required,min=1,max=255"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	UOM         string  `json:"uom"`
	Barcode     string  `json:"barcode"`
	MinStock    float64 `json:"min_stock"`
	IsActive    *bool   `json:"is_active"`
}

type ListResult struct {
	Items    []entity.Product `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"page_size"`
}

func (s *ProductService) Create(ctx context.Context, in ProductInput) (*entity.Product, error) {
	sku := strings.TrimSpace(in.SKU)
	if sku == "" {
		return nil, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "SKU is required")
	}
	if existing, _ := s.repo.FindBySKU(ctx, sku); existing != nil {
		return nil, apperr.New(apperr.ErrConflict.Status, "PRODUCT_EXISTS", "A product with that SKU already exists")
	}
	uom := in.UOM
	if uom == "" {
		uom = "pcs"
	}
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	p := &entity.Product{
		SKU:         sku,
		Name:        strings.TrimSpace(in.Name),
		Description: in.Description,
		Category:    in.Category,
		UOM:         uom,
		Barcode:     strings.TrimSpace(in.Barcode),
		MinStock:    in.MinStock,
		IsActive:    active,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Update(ctx context.Context, id uuid.UUID, in ProductInput) (*entity.Product, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.SKU != "" && in.SKU != p.SKU {
		if existing, _ := s.repo.FindBySKU(ctx, in.SKU); existing != nil && existing.ID != id {
			return nil, apperr.New(apperr.ErrConflict.Status, "PRODUCT_EXISTS", "A product with that SKU already exists")
		}
		p.SKU = strings.TrimSpace(in.SKU)
	}
	if in.Name != "" {
		p.Name = strings.TrimSpace(in.Name)
	}
	p.Description = in.Description
	p.Category = in.Category
	if in.UOM != "" {
		p.UOM = in.UOM
	}
	p.Barcode = strings.TrimSpace(in.Barcode)
	p.MinStock = in.MinStock
	if in.IsActive != nil {
		p.IsActive = *in.IsActive
	}
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *ProductService) Get(ctx context.Context, id uuid.UUID) (*entity.Product, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *ProductService) List(ctx context.Context, search string, page, pageSize int) (*ListResult, error) {
	items, total, err := s.repo.List(ctx, search, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &ListResult{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}
