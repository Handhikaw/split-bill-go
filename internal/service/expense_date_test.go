package service

import (
	"testing"
	"time"
)

func TestParseExpenseDate(t *testing.T) {
	parsed, err := parseExpenseDate("2026-12-31")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := formatExpenseDate(parsed); got != "2026-12-31" {
		t.Fatalf("expected 2026-12-31, got %s", got)
	}

	if _, err := parseExpenseDate("31-12-2026"); err == nil {
		t.Fatal("expected error for invalid date format")
	}
}

func TestResolvedExpenseDate(t *testing.T) {
	created := time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)
	explicit := time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC)

	if got := formatExpenseDate(resolvedExpenseDate(explicit, created)); got != "2026-03-04" {
		t.Fatalf("expected explicit date, got %s", got)
	}
	if got := formatExpenseDate(resolvedExpenseDate(time.Time{}, created)); got != "2026-01-02" {
		t.Fatalf("expected fallback to created_at, got %s", got)
	}
}
