package service

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/harkandavez/split-bill-go/internal/helper/money"
	"github.com/harkandavez/split-bill-go/internal/model"
	"github.com/harkandavez/split-bill-go/internal/model/dto"
	"github.com/harkandavez/split-bill-go/internal/model/entity"
	"github.com/harkandavez/split-bill-go/internal/repository"
	"gorm.io/gorm"
)

const (
	defaultCurrency       = "IDR"
	defaultBillType       = "split"
	defaultExportFormat   = "pdf"
	defaultReminderTone   = "friendly"
	maxFavoriteCurrencies = 4
	maxFavoriteCategories = 6
	maxCategoryLength     = 40
)

type settingsServiceImpl struct {
	repo repository.UserSettingsRepository
	db   *gorm.DB
}

func NewSettingsService(repo repository.UserSettingsRepository, db *gorm.DB) SettingsService {
	return &settingsServiceImpl{repo: repo, db: db}
}

// Get mengembalikan preferensi user. User non-premium selalu mendapat
// default untuk field premium (tema tetap disimpan karena milik semua user).
func (s *settingsServiceImpl) Get(userID int64) (dto.UserSettingsRs, error) {
	premium, err := IsPremiumUser(s.db, &userID)
	if err != nil {
		return dto.UserSettingsRs{}, err
	}

	res, err := s.load(userID)
	if err != nil {
		return dto.UserSettingsRs{}, err
	}

	if !premium {
		res.DefaultCurrency = defaultCurrency
		res.FavoriteCurrencies = []string{}
		res.DefaultBillType = defaultBillType
		res.DefaultTaxPercent = 0
		res.DefaultServicePercent = 0
		res.FavoriteCategories = []string{}
		res.ExportFormat = defaultExportFormat
		res.ReminderIncludeAmount = true
		res.ReminderTone = defaultReminderTone
	}

	return res, nil
}

// Update: field tema boleh untuk semua user, field lain premium-only.
func (s *settingsServiceImpl) Update(userID int64, req dto.UpdateUserSettingsRq) (dto.UserSettingsRs, error) {
	if req.Theme == nil &&
		req.DateFormat == nil &&
		req.DefaultCurrency == nil &&
		req.FavoriteCurrencies == nil &&
		req.DefaultBillType == nil &&
		req.DefaultTaxPercent == nil &&
		req.DefaultServicePercent == nil &&
		req.FavoriteCategories == nil &&
		req.ExportFormat == nil &&
		req.ReminderIncludeAmount == nil &&
		req.ReminderTone == nil {
		return dto.UserSettingsRs{}, model.NewBadRequest("tidak ada perubahan")
	}

	premium, err := IsPremiumUser(s.db, &userID)
	if err != nil {
		return dto.UserSettingsRs{}, err
	}

	hasPremiumField := req.DefaultCurrency != nil ||
		req.FavoriteCurrencies != nil ||
		req.DefaultBillType != nil ||
		req.DefaultTaxPercent != nil ||
		req.DefaultServicePercent != nil ||
		req.FavoriteCategories != nil ||
		req.ExportFormat != nil ||
		req.ReminderIncludeAmount != nil ||
		req.ReminderTone != nil
	if hasPremiumField && !premium {
		return dto.UserSettingsRs{}, model.NewForbidden("fitur ini khusus Premium")
	}

	// Pakai data mentah (bukan Get) supaya user free yang ganti tema
	// tidak menghapus setting premium yang tersimpan.
	current, err := s.load(userID)
	if err != nil {
		return dto.UserSettingsRs{}, err
	}

	if req.Theme != nil {
		theme, err := normalizeTheme(*req.Theme)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.Theme = theme
	}

	if req.DateFormat != nil {
		format, err := normalizeDateFormat(*req.DateFormat)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.DateFormat = format
	}

	if req.DefaultCurrency != nil {
		code := strings.ToUpper(strings.TrimSpace(*req.DefaultCurrency))
		if !money.IsSupportedCurrency(code) {
			return dto.UserSettingsRs{}, model.NewBadRequest("mata uang tidak didukung")
		}
		current.DefaultCurrency = code
	}

	if req.FavoriteCurrencies != nil {
		favs, err := normalizeFavorites(*req.FavoriteCurrencies)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.FavoriteCurrencies = favs
	}

	if req.DefaultBillType != nil {
		billType, err := normalizeBillType(*req.DefaultBillType)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.DefaultBillType = billType
	}

	if req.DefaultTaxPercent != nil {
		value, err := normalizePercent(*req.DefaultTaxPercent, "pajak")
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.DefaultTaxPercent = value
	}

	if req.DefaultServicePercent != nil {
		value, err := normalizePercent(*req.DefaultServicePercent, "service")
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.DefaultServicePercent = value
	}

	if req.FavoriteCategories != nil {
		categories, err := normalizeCategories(*req.FavoriteCategories)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.FavoriteCategories = categories
	}

	if req.ExportFormat != nil {
		format, err := normalizeExportFormat(*req.ExportFormat)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.ExportFormat = format
	}

	if req.ReminderIncludeAmount != nil {
		current.ReminderIncludeAmount = *req.ReminderIncludeAmount
	}

	if req.ReminderTone != nil {
		tone, err := normalizeReminderTone(*req.ReminderTone)
		if err != nil {
			return dto.UserSettingsRs{}, err
		}
		current.ReminderTone = tone
	}

	payload, err := json.Marshal(current)
	if err != nil {
		return dto.UserSettingsRs{}, model.NewInternalError("gagal menyimpan pengaturan")
	}

	row := &entity.UserSettings{UserID: userID, Preferences: string(payload)}
	if err := s.repo.Save(row); err != nil {
		return dto.UserSettingsRs{}, model.NewInternalError("Database error")
	}

	return current, nil
}

// load membaca row mentah + normalisasi, tanpa masking premium.
func (s *settingsServiceImpl) load(userID int64) (dto.UserSettingsRs, error) {
	res := defaultSettings()

	row, err := s.repo.FindByUserID(userID)
	if err != nil {
		return dto.UserSettingsRs{}, model.NewInternalError("Database error")
	}
	if row != nil && strings.TrimSpace(row.Preferences) != "" {
		if err := json.Unmarshal([]byte(row.Preferences), &res); err != nil {
			return dto.UserSettingsRs{}, model.NewInternalError("Data pengaturan rusak")
		}
	}

	return normalizeSettings(res), nil
}

func defaultSettings() dto.UserSettingsRs {
	return dto.UserSettingsRs{
		Theme:                 "",
		DateFormat:            "",
		DefaultCurrency:       defaultCurrency,
		FavoriteCurrencies:    []string{},
		DefaultBillType:       defaultBillType,
		DefaultTaxPercent:     0,
		DefaultServicePercent: 0,
		FavoriteCategories:    []string{},
		ExportFormat:          defaultExportFormat,
		ReminderIncludeAmount: true,
		ReminderTone:          defaultReminderTone,
	}
}

func normalizeSettings(res dto.UserSettingsRs) dto.UserSettingsRs {
	if theme, err := normalizeTheme(res.Theme); err == nil {
		res.Theme = theme
	} else {
		res.Theme = ""
	}

	if format, err := normalizeDateFormat(res.DateFormat); err == nil {
		res.DateFormat = format
	} else {
		res.DateFormat = ""
	}

	code := strings.ToUpper(strings.TrimSpace(res.DefaultCurrency))
	if !money.IsSupportedCurrency(code) {
		code = defaultCurrency
	}
	res.DefaultCurrency = code

	if favs, err := normalizeFavorites(res.FavoriteCurrencies); err == nil {
		res.FavoriteCurrencies = favs
	} else {
		res.FavoriteCurrencies = []string{}
	}

	if billType, err := normalizeBillType(res.DefaultBillType); err == nil {
		res.DefaultBillType = billType
	} else {
		res.DefaultBillType = defaultBillType
	}

	if res.DefaultTaxPercent < 0 || res.DefaultTaxPercent > 100 || math.IsNaN(res.DefaultTaxPercent) {
		res.DefaultTaxPercent = 0
	}
	if res.DefaultServicePercent < 0 || res.DefaultServicePercent > 100 || math.IsNaN(res.DefaultServicePercent) {
		res.DefaultServicePercent = 0
	}

	if categories, err := normalizeCategories(res.FavoriteCategories); err == nil {
		res.FavoriteCategories = categories
	} else {
		res.FavoriteCategories = []string{}
	}

	if format, err := normalizeExportFormat(res.ExportFormat); err == nil {
		res.ExportFormat = format
	} else {
		res.ExportFormat = defaultExportFormat
	}

	if tone, err := normalizeReminderTone(res.ReminderTone); err == nil {
		res.ReminderTone = tone
	} else {
		res.ReminderTone = defaultReminderTone
	}

	return res
}

func normalizeDateFormat(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	switch value {
	case "", "dmy", "mdy":
		return value, nil
	default:
		return "", model.NewBadRequest("format tanggal tidak valid")
	}
}

func normalizeExportFormat(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	switch value {
	case "csv", "pdf":
		return value, nil
	default:
		return "", model.NewBadRequest("format export tidak valid")
	}
}

func normalizeReminderTone(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	switch value {
	case "friendly", "formal":
		return value, nil
	default:
		return "", model.NewBadRequest("gaya pengingat tidak valid")
	}
}

func normalizeTheme(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	switch value {
	case "", "dark", "light", "system":
		return value, nil
	default:
		return "", model.NewBadRequest("tema tidak valid")
	}
}

func normalizeBillType(input string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(input))
	switch value {
	case "split", "group", "goal":
		return value, nil
	default:
		return "", model.NewBadRequest("tipe tagihan tidak valid")
	}
}

func normalizePercent(input float64, label string) (float64, error) {
	if math.IsNaN(input) || math.IsInf(input, 0) || input < 0 || input > 100 {
		return 0, model.NewBadRequest(label + " harus di antara 0 dan 100")
	}
	return input, nil
}

func normalizeFavorites(input []string) ([]string, error) {
	out := make([]string, 0, len(input))
	seen := make(map[string]struct{}, len(input))

	for _, raw := range input {
		code := strings.ToUpper(strings.TrimSpace(raw))
		if code == "" {
			continue
		}
		if !money.IsSupportedCurrency(code) {
			return nil, model.NewBadRequest("mata uang favorit tidak didukung: " + code)
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}

	if len(out) > maxFavoriteCurrencies {
		return nil, model.NewBadRequest("maksimal 4 mata uang favorit")
	}

	return out, nil
}

func normalizeCategories(input []string) ([]string, error) {
	out := make([]string, 0, len(input))
	seen := make(map[string]struct{}, len(input))

	for _, raw := range input {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if len([]rune(name)) > maxCategoryLength {
			return nil, model.NewBadRequest("nama kategori terlalu panjang")
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}

	if len(out) > maxFavoriteCategories {
		return nil, model.NewBadRequest("maksimal 6 kategori favorit")
	}

	return out, nil
}
