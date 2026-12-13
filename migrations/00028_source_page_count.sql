-- +goose Up
-- +goose StatementBegin
-- Konspekt (document) sahifalari soni: ilovada "Konspektni ochish · 12 sahifa" ko'rinishida chiqadi (TZ 2.1).
ALTER TABLE sources
  ADD COLUMN IF NOT EXISTS page_count INT DEFAULT NULL CHECK (page_count IS NULL OR page_count >= 0);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sources DROP COLUMN IF EXISTS page_count;
-- +goose StatementEnd
