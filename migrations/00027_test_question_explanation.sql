-- +goose Up
-- +goose StatementBegin
-- Har savoldan keyin to'g'ri javob bilan ko'rsatiladigan izoh (TZ 2.1).
ALTER TABLE test_questions
  ADD COLUMN IF NOT EXISTS explanation TEXT DEFAULT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE test_questions DROP COLUMN IF EXISTS explanation;
-- +goose StatementEnd
