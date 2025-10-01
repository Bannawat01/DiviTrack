package asset

import (
	"github.com/google/uuid"
)

type Asset struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Symbol    string    `gorm:"not null"`
	Name      string    `gorm:"not null"`
	Exchange  string
	AssetType string `gorm:"not null"`
	Currency  string `gorm:"not null;default:USD"`
	Sector    string
}
