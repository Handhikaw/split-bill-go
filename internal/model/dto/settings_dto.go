package dto

// UserSettingsRs adalah preferensi yang dikirim ke frontend.
// Field premium akan berisi default kalau user bukan PREMIUM.
type UserSettingsRs struct {
	Theme                 string   `json:"theme"`       // "" | dark | light | system (free)
	DateFormat            string   `json:"date_format"` // "" | dmy | mdy (free)
	DefaultCurrency       string   `json:"default_currency"`
	FavoriteCurrencies    []string `json:"favorite_currencies"`
	DefaultBillType       string   `json:"default_bill_type"` // split | group | goal
	DefaultTaxPercent     float64  `json:"default_tax_percent"`
	DefaultServicePercent float64  `json:"default_service_percent"`
	FavoriteCategories    []string `json:"favorite_categories"`
	ExportFormat          string   `json:"export_format"`           // csv | pdf
	ReminderIncludeAmount bool     `json:"reminder_include_amount"` // tampilkan nominal di pesan
	ReminderTone          string   `json:"reminder_tone"`           // friendly | formal
}

// UpdateUserSettingsRq memakai pointer supaya bisa membedakan
// "tidak dikirim" vs "dikosongkan".
type UpdateUserSettingsRq struct {
	Theme                 *string   `json:"theme"`
	DateFormat            *string   `json:"date_format"`
	DefaultCurrency       *string   `json:"default_currency"`
	FavoriteCurrencies    *[]string `json:"favorite_currencies"`
	DefaultBillType       *string   `json:"default_bill_type"`
	DefaultTaxPercent     *float64  `json:"default_tax_percent"`
	DefaultServicePercent *float64  `json:"default_service_percent"`
	FavoriteCategories    *[]string `json:"favorite_categories"`
	ExportFormat          *string   `json:"export_format"`
	ReminderIncludeAmount *bool     `json:"reminder_include_amount"`
	ReminderTone          *string   `json:"reminder_tone"`
}
