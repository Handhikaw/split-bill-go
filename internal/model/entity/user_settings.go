package entity

import "time"

// UserSettings menyimpan preferensi user sebagai JSONB agar mudah
// ditambah field baru tanpa migration per setting.
type UserSettings struct {
	UserID      int64     `gorm:"primaryKey;column:user_id"`
	Preferences string    `gorm:"column:preferences;type:jsonb;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (UserSettings) TableName() string {
	return "user_settings"
}
