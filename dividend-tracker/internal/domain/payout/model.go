package payout

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Payout struct {
	ID              uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	PositionID      uuid.UUID       `gorm:"type:uuid;index;not null"`
	DividendEventID *uuid.UUID      `gorm:"type:uuid"`
	GrossAmount     decimal.Decimal `gorm:"type:numeric(20,8);not null"`
	TaxWithheld     decimal.Decimal `gorm:"type:numeric(20,8);not null;default:0"`
	Fee             decimal.Decimal `gorm:"type:numeric(20,8);not null;default:0"`
	NetAmount       decimal.Decimal `gorm:"type:numeric(20,8);not null"`
	PayDate         time.Time       `gorm:"type:date;not null"`
	CreatedAt       time.Time
}
