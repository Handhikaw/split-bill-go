package repository

import "github.com/harkandavez/split-bill-go/internal/model/entity"

type UserSettingsRepository interface {
	// FindByUserID mengembalikan (nil, nil) kalau user belum punya settings.
	FindByUserID(userID int64) (*entity.UserSettings, error)
	// Save melakukan upsert berdasarkan user_id.
	Save(settings *entity.UserSettings) error
}
