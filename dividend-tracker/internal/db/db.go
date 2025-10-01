package db

import (
	"github.com/Bannawat101/dividend-tracker/internal/domain/asset"
	"github.com/Bannawat101/dividend-tracker/internal/domain/dividend"
	"github.com/Bannawat101/dividend-tracker/internal/domain/payout"
	"github.com/Bannawat101/dividend-tracker/internal/domain/portfolio"
	"github.com/Bannawat101/dividend-tracker/internal/domain/position"
	"github.com/Bannawat101/dividend-tracker/internal/domain/user"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&user.User{}, &asset.Asset{}, &portfolio.Portfolio{},
		&position.Position{}, &dividend.DividendEvent{}, &payout.Payout{},
	)
}
