-- +goose Up
-- +goose StatementBegin
-- Mavzu o'tilgan deb belgilanganda beriladigan ball (TZ 2.1: +10 ball). Avval tugatilgan mavzular ham 10 balldan hisoblanadi.
ALTER TABLE user_lessons
  ADD COLUMN IF NOT EXISTS points INT NOT NULL DEFAULT 10;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE user_lessons DROP COLUMN IF EXISTS points;
-- +goose StatementEnd
