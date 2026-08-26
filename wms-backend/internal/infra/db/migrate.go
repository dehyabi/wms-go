package db

import (
	"github.com/rs/zerolog"
	"gorm.io/gorm"

	"github.com/wms/wms-backend/internal/domain/entity"
)

// AutoMigrate runs GORM's auto-migration for all entities.
// For a startup MVP this is good enough; replace with versioned SQL
// migrations when the schema stabilizes.
func AutoMigrate(g *gorm.DB, log zerolog.Logger) error {
	log.Info().Msg("running auto-migration")
	return g.AutoMigrate(
		&entity.User{},
		&entity.Product{},
		&entity.Location{},
		&entity.Inventory{},
		&entity.StockMovement{},
	)
}
