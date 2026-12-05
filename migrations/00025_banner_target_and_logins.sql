-- +goose Up
-- +goose StatementBegin
-- BANNER_API.md: banner matni rasm ichida emas, native chiziladi. Rasm endi ixtiyoriy,
-- bosilganda ilova ichida qayerga o'tishini target belgilaydi.
ALTER TABLE banners
  ALTER COLUMN image_url DROP NOT NULL,
  ADD COLUMN IF NOT EXISTS label JSONB DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS cta_text JSONB DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS background JSONB DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS artwork_url VARCHAR(500) DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS target JSONB NOT NULL DEFAULT '{"type":"none"}',
  ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE,
  ADD COLUMN IF NOT EXISTS starts_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,
  ADD COLUMN IF NOT EXISTS ends_at TIMESTAMP WITH TIME ZONE DEFAULT NULL;

-- Eski bannerlarning link_url i tashqi havola turidagi target ga ko'chiriladi.
UPDATE banners
SET target = jsonb_build_object('type', 'url', 'url', link_url)
WHERE link_url IS NOT NULL AND link_url <> '' AND target->>'type' = 'none';

-- PREMIUM_VISIBILITY_API.md: premium ko'rinishi oxirgi kirishlar davlatiga bog'liq.
-- Kirish = otp/confirm orqali yangi sessiya ochilishi (refresh hisoblanmaydi).
CREATE TABLE IF NOT EXISTS user_logins (
  id BIGSERIAL PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users (id),
  ip VARCHAR(64) NOT NULL DEFAULT '',
  country VARCHAR(8) NOT NULL DEFAULT '',
  created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_user_logins_user ON user_logins (user_id, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_logins;
ALTER TABLE banners
  DROP COLUMN IF EXISTS ends_at,
  DROP COLUMN IF EXISTS starts_at,
  DROP COLUMN IF EXISTS is_active,
  DROP COLUMN IF EXISTS target,
  DROP COLUMN IF EXISTS artwork_url,
  DROP COLUMN IF EXISTS background,
  DROP COLUMN IF EXISTS cta_text,
  DROP COLUMN IF EXISTS label;
-- +goose StatementEnd
