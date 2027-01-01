package service

import (
	"strings"
	"time"

	"github.com/harkandavez/split-bill-go/internal/model"
)

const expenseDateLayout = "2006-01-02"

// parseExpenseDate menerima tanggal date-only yyyy-mm-dd (UTC midnight).
func parseExpenseDate(value string) (time.Time, error) {
	parsed, err := time.Parse(expenseDateLayout, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, model.NewBadRequest("invalid date format (yyyy-mm-dd)")
	}
	return parsed, nil
}

func todayExpenseDate() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func formatExpenseDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}
	return date.Format(expenseDateLayout)
}

// resolvedExpenseDate fallback ke created_at untuk data lama yang belum terisi.
func resolvedExpenseDate(date, createdAt time.Time) time.Time {
	if !date.IsZero() {
		return date
	}
	return createdAt
}
