package portfolio

import (
	"github.com/google/uuid"
)

type Portfolio struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index"`
	Name         string    `gorm:"not null"`
	BaseCurrency string    `gorm:"not null;default:USD"`
}
