package service

import "github.com/harkandavez/split-bill-go/internal/model/dto"

type SettingsService interface {
	Get(userID int64) (dto.UserSettingsRs, error)
	Update(userID int64, req dto.UpdateUserSettingsRq) (dto.UserSettingsRs, error)
}
