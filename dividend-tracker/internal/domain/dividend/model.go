package dividend

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type DividendEvent struct {
	ID             uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	AssetID        uuid.UUID `gorm:"type:uuid;index;not null"`
	ExDate         time.Time `gorm:"type:date;not null"`
	RecordDate     *time.Time
	PayDate        *time.Time
	AmountPerShare decimal.Decimal `gorm:"type:numeric(20,8);not null"`
	DeclaredAt     *time.Time
	Note           string
}
