package repository

import (
	"errors"

	"github.com/harkandavez/split-bill-go/internal/model/entity"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type userSettingsRepositoryImpl struct {
	db *gorm.DB
}

func NewUserSettingsRepository(db *gorm.DB) UserSettingsRepository {
	return &userSettingsRepositoryImpl{db: db}
}

func (r *userSettingsRepositoryImpl) FindByUserID(userID int64) (*entity.UserSettings, error) {
	var row entity.UserSettings
	err := r.db.Where("user_id = ?", userID).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *userSettingsRepositoryImpl) Save(settings *entity.UserSettings) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"preferences": settings.Preferences,
			"updated_at":  gorm.Expr("now()"),
		}),
	}).Create(settings).Error
}
