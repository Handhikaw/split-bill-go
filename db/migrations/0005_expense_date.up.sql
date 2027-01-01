-- Tanggal pengeluaran (date-only yyyy-mm-dd). Backfill dari created_at.
ALTER TABLE expense ADD COLUMN IF NOT EXISTS date date;
UPDATE expense SET date = created_at::date WHERE date IS NULL;
ALTER TABLE expense ALTER COLUMN date SET DEFAULT CURRENT_DATE;
ALTER TABLE expense ALTER COLUMN date SET NOT NULL;
CREATE INDEX IF NOT EXISTS idx_expense_date ON expense(date);
