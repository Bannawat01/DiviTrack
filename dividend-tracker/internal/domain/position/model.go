package position

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Position struct {
	ID          uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	PortfolioID uuid.UUID       `gorm:"type:uuid;index;not null"`
	AssetID     uuid.UUID       `gorm:"type:uuid;index;not null"`
	Quantity    decimal.Decimal `gorm:"type:numeric(20,8);not null"`
	AvgCost     decimal.Decimal `gorm:"type:numeric(20,8);not null"`
	OpenedAt    *time.Time
	Note        string
}
