-- +goose Up
-- +goose StatementBegin
-- Yangi ilova API manzilini app-route dan oladi; bo'sh bo'lsa o'zidagi default ishlatiladi.
ALTER TABLE app_routes ADD COLUMN IF NOT EXISTS base_url TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE app_routes DROP COLUMN IF EXISTS base_url;
-- +goose StatementEnd
