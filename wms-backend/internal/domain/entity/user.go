package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleAdmin     = "ADMIN"
	RoleManager   = "MANAGER"
	RoleOperator  = "OPERATOR"
	RoleViewer    = "VIEWER"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email        string    `gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string    `gorm:"size:255;not null"`
	FullName     string    `gorm:"size:255;not null"`
	Role         string    `gorm:"size:32;not null;default:VIEWER"`
	IsActive     bool      `gorm:"not null;default:true"`
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (User) TableName() string { return "users" }
