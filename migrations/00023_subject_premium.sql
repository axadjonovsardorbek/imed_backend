-- +goose Up
-- +goose StatementBegin
-- Premium endi fanning o'zida: narxi 0 dan katta fan premium modul hisoblanadi (T-12).
-- Shu bilan modullar soni 3 ta bilan cheklanmaydi, admin yangi fan yaratib narx qo'yadi.
ALTER TABLE subjects
  ADD COLUMN IF NOT EXISTS premium_price INT NOT NULL DEFAULT 0 CHECK (premium_price >= 0),
  ADD COLUMN IF NOT EXISTS premium_duration_months INT NOT NULL DEFAULT 1 CHECK (premium_duration_months > 0);

-- subject_id NULL va package = 'all' bo'lgan eski obuna hamma premium fanni ochadi.
ALTER TABLE user_subscriptions
  ADD COLUMN IF NOT EXISTS subject_id UUID DEFAULT NULL REFERENCES subjects (id);

ALTER TABLE orders
  ADD COLUMN IF NOT EXISTS subject_id UUID DEFAULT NULL REFERENCES subjects (id);

CREATE INDEX IF NOT EXISTS idx_user_subscriptions_subject ON user_subscriptions (user_id, subject_id, ended_at);

-- 00022 dagi paket narxlari shu paketga biriktirilgan fanlarga ko'chiriladi.
UPDATE subjects sb
SET premium_price = COALESCE((s.value->>'price')::int, 0),
    premium_duration_months = GREATEST(COALESCE((s.value->>'duration_months')::int, 1), 1)
FROM settings s
WHERE sb.package IS NOT NULL AND s.key = 'premium:' || sb.package;

-- Paket bo'yicha olingan obuna va buyurtmalar shu paketdagi birinchi fanga bog'lanadi.
UPDATE user_subscriptions us
SET subject_id = (
  SELECT sb.id FROM subjects sb WHERE sb.package = us.package AND sb.deleted_at = 0 ORDER BY sb.order_num LIMIT 1
)
WHERE us.package <> 'all' AND us.subject_id IS NULL;

UPDATE orders o
SET subject_id = (
  SELECT sb.id FROM subjects sb WHERE sb.package = o.package AND sb.deleted_at = 0 ORDER BY sb.order_num LIMIT 1
)
WHERE o.package IS NOT NULL AND o.subject_id IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_user_subscriptions_subject;
ALTER TABLE orders DROP COLUMN IF EXISTS subject_id;
ALTER TABLE user_subscriptions DROP COLUMN IF EXISTS subject_id;
ALTER TABLE subjects
  DROP COLUMN IF EXISTS premium_duration_months,
  DROP COLUMN IF EXISTS premium_price;
-- +goose StatementEnd
