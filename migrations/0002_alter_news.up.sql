-- Добавляем колонки если нет
ALTER TABLE payments ADD COLUMN IF NOT EXISTS news_id UUID;
ALTER TABLE payments ADD COLUMN IF NOT EXISTS plan_id UUID;
ALTER TABLE payments ADD COLUMN IF NOT EXISTS payment_url TEXT;

-- Добавляем внешние ключи с проверкой на существование
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM information_schema.table_constraints
                   WHERE constraint_name = 'fk_payment_news'
                   AND table_name = 'payments') THEN
ALTER TABLE payments
    ADD CONSTRAINT fk_payment_news
        FOREIGN KEY (news_id)
            REFERENCES news(id)
            ON DELETE CASCADE;
END IF;

    IF NOT EXISTS (SELECT 1 FROM information_schema.table_constraints
                   WHERE constraint_name = 'fk_payment_plan'
                   AND table_name = 'payments') THEN
ALTER TABLE payments
    ADD CONSTRAINT fk_payment_plan
        FOREIGN KEY (plan_id)
            REFERENCES news_plans(id);
END IF;
END $$;