-- +goose Up
-- +goose StatementBegin
-- 2.1 TZ, 1-bosqich: "Keling, tanishamiz" ekrani ism va familiya so'raydi.
ALTER TABLE users ADD COLUMN IF NOT EXISTS surname VARCHAR(100) DEFAULT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN IF EXISTS surname;
-- +goose StatementEnd
