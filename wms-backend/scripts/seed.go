//go:build ignore

// seed.go is invoked via `go run ./scripts/seed.go` from the Makefile.
// It creates the default admin user and a handful of demo products/locations.
//
// Usage:
//   go run ./scripts/seed.go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/domain/entity"
	"github.com/wms/wms-backend/internal/infra/db"
	"github.com/wms/wms-backend/internal/infra/logger"
	"github.com/wms/wms-backend/internal/repository/postgres"
)

func main() {
	_ = godotenv.Load()
	log := logger.New(os.Getenv("LOG_LEVEL"))
	g, err := db.Open(os.Getenv("DATABASE_URL"), log)
	if err != nil {
		log.Fatal().Err(err).Msg("db open")
	}
	if err := db.AutoMigrate(g, log); err != nil {
		log.Fatal().Err(err).Msg("automigrate")
	}

	ctx := context.Background()
	users := postgres.NewUserRepository(g)
	products := postgres.NewProductRepository(g)
	locations := postgres.NewLocationRepository(g)

	if err := ensureAdmin(ctx, users); err != nil {
		log.Fatal().Err(err).Msg("seed admin")
	}
	if err := seedLocations(ctx, locations); err != nil {
		log.Fatal().Err(err).Msg("seed locations")
	}
	if err := seedProducts(ctx, products); err != nil {
		log.Fatal().Err(err).Msg("seed products")
	}

	fmt.Println("\nSeed complete:")
	fmt.Println("  admin@wms.local / admin123")
	fmt.Println("  5 locations (RECV-01, STG-A1-R1-S1, STG-A1-R1-S2, PCK-01, SHIP-01)")
	fmt.Println("  5 demo products")
}

func ensureAdmin(ctx context.Context, r *postgres.UserRepository) error {
	const email = "admin@wms.local"
	if u, _ := r.FindByEmail(ctx, email); u != nil {
		fmt.Println("- admin user already exists")
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := &entity.User{
		Email:        email,
		PasswordHash: string(hash),
		FullName:     "Default Admin",
		Role:         entity.RoleAdmin,
		IsActive:     true,
	}
	if err := r.Create(ctx, u); err != nil {
		return err
	}
	fmt.Println("- created admin user:", email)
	return nil
}

func seedLocations(ctx context.Context, r *postgres.LocationRepository) error {
	type seed struct {
		code, name, zone, aisle, rack, shelf, typ string
	}
	seeds := []seed{
		{"RECV-01", "Receiving Dock 1", "RECV", "", "", "", entity.LocationTypeReceiving},
		{"STG-A1-R1-S1", "Storage A1 R1 S1", "A", "1", "R1", "S1", entity.LocationTypeStorage},
		{"STG-A1-R1-S2", "Storage A1 R1 S2", "A", "1", "R1", "S2", entity.LocationTypeStorage},
		{"PCK-01", "Pick Zone 1", "PCK", "", "", "", entity.LocationTypePicking},
		{"SHIP-01", "Shipping Dock 1", "SHIP", "", "", "", entity.LocationTypeShipping},
	}
	for _, s := range seeds {
		if existing, _ := r.FindByCode(ctx, s.code); existing != nil {
			continue
		}
		l := &entity.Location{
			Code: s.code, Name: s.name, Zone: s.zone, Aisle: s.aisle, Rack: s.rack, Shelf: s.shelf,
			Type: s.typ, IsActive: true,
		}
		if err := r.Create(ctx, l); err != nil {
			if e, ok := apperr.As(err); ok && e.Code == "LOCATION_EXISTS" {
				continue
			}
			return err
		}
		fmt.Println("- created location:", s.code)
	}
	return nil
}

func seedProducts(ctx context.Context, r *postgres.ProductRepository) error {
	type seed struct {
		sku, name, category, uom string
	}
	seeds := []seed{
		{"WIDGET-001", "Standard Widget", "Widgets", "pcs"},
		{"WIDGET-002", "Premium Widget", "Widgets", "pcs"},
		{"BOLT-M8-25", "Bolt M8 x 25mm", "Fasteners", "pcs"},
		{"BOX-S", "Small Shipping Box", "Packaging", "pcs"},
		{"PALLET-EU", "Euro Pallet", "Packaging", "pcs"},
	}
	for _, s := range seeds {
		if existing, _ := r.FindBySKU(ctx, s.sku); existing != nil {
			continue
		}
		p := &entity.Product{
			SKU: s.sku, Name: s.name, Category: s.category, UOM: s.uom, IsActive: true,
		}
		if err := r.Create(ctx, p); err != nil {
			if e, ok := apperr.As(err); ok && e.Code == "PRODUCT_EXISTS" {
				continue
			}
			return err
		}
		fmt.Println("- created product:", s.sku)
	}
	return nil
}

// satisfy interface compile-time checks (not needed at runtime)
var _ = apperr.ErrNotFound
