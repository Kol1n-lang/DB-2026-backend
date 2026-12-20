-- Включаем расширение для UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================
-- ПОЛЬЗОВАТЕЛИ
-- ============================================
CREATE TABLE IF NOT EXISTS users (
                                     id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    nickname VARCHAR(50) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
    );

-- ============================================
-- АРТИСТЫ
-- ============================================
CREATE TABLE IF NOT EXISTS artists (
                                       id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL UNIQUE,
    avatar_file_id TEXT,
    audio_file_id TEXT,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_artist_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE
    );

-- ============================================
-- ЖАНРЫ
-- ============================================
CREATE TABLE IF NOT EXISTS genres (
                                      id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL UNIQUE
    );

-- ============================================
-- СВЯЗЬ АРТИСТОВ И ЖАНРОВ
-- ============================================
CREATE TABLE IF NOT EXISTS artist_genres (
                                             artist_id UUID NOT NULL,
                                             genre_id UUID NOT NULL,

                                             PRIMARY KEY (artist_id, genre_id),

    CONSTRAINT fk_artist_genres_artist
    FOREIGN KEY (artist_id)
    REFERENCES artists(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_artist_genres_genre
    FOREIGN KEY (genre_id)
    REFERENCES genres(id)
    ON DELETE CASCADE
    );

-- ============================================
-- ВЗАИМОДЕЙСТВИЯ (ЛАЙКИ/СКИПЫ)
-- ============================================
CREATE TABLE IF NOT EXISTS artist_views (
                                            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    viewer_user_id UUID NOT NULL,
    viewed_artist_id UUID NOT NULL,
    action VARCHAR(10) NOT NULL CHECK (action IN ('LIKE', 'SKIP')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_viewer_user
    FOREIGN KEY (viewer_user_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_viewed_artist
    FOREIGN KEY (viewed_artist_id)
    REFERENCES artists(id)
    ON DELETE CASCADE,

    CONSTRAINT uq_user_artist_view
    UNIQUE (viewer_user_id, viewed_artist_id)
    );

-- ============================================
-- НОВОСТИ
-- ============================================
CREATE TABLE IF NOT EXISTS news (
                                    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    artist_id UUID NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    image_file_id TEXT,
    audio_file_id TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'DRAFT'
    CHECK (status IN ('DRAFT', 'PENDING_PAYMENT', 'PUBLISHED', 'EXPIRED')),
    published_at TIMESTAMP,
    expires_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_news_artist
    FOREIGN KEY (artist_id)
    REFERENCES artists(id)
    ON DELETE CASCADE
    );

-- ============================================
-- ТАРИФЫ ДЛЯ НОВОСТЕЙ
-- ============================================
CREATE TABLE IF NOT EXISTS news_plans (
                                          id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    duration_days INTEGER NOT NULL,
    price_cents INTEGER NOT NULL
    );

-- ============================================
-- ПЛАТЕЖИ
-- ============================================
CREATE TABLE IF NOT EXISTS payments (
                                        id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    news_id UUID NOT NULL,
    user_id UUID NOT NULL,
    plan_id UUID NOT NULL,
    amount INTEGER NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING'
    CHECK (status IN ('PENDING', 'PAID', 'FAILED', 'REFUNDED')),
    external_payment_id VARCHAR(255),
    payment_url TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_payment_news
    FOREIGN KEY (news_id)
    REFERENCES news(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_payment_user
    FOREIGN KEY (user_id)
    REFERENCES users(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_payment_plan
    FOREIGN KEY (plan_id)
    REFERENCES news_plans(id)
    );

CREATE TABLE IF NOT EXISTS news_promotions (
                                               id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    news_id UUID NOT NULL,
    plan_id UUID NOT NULL,
    payment_id UUID NOT NULL UNIQUE,
    starts_at TIMESTAMP,
    ends_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_promotion_news
    FOREIGN KEY (news_id)
    REFERENCES news(id)
    ON DELETE CASCADE,

    CONSTRAINT fk_promotion_plan
    FOREIGN KEY (plan_id)
    REFERENCES news_plans(id),

    CONSTRAINT fk_promotion_payment
    FOREIGN KEY (payment_id)
    REFERENCES payments(id)
    );

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_artists_user_id') THEN
CREATE INDEX idx_artists_user_id ON artists(user_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_news_artist_id') THEN
CREATE INDEX idx_news_artist_id ON news(artist_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_news_status') THEN
CREATE INDEX idx_news_status ON news(status);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_artist_views_viewer') THEN
CREATE INDEX idx_artist_views_viewer ON artist_views(viewer_user_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_artist_views_viewed') THEN
CREATE INDEX idx_artist_views_viewed ON artist_views(viewed_artist_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_artist_views_action') THEN
CREATE INDEX idx_artist_views_action ON artist_views(action);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_payments_news') THEN
CREATE INDEX idx_payments_news ON payments(news_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_payments_user') THEN
CREATE INDEX idx_payments_user ON payments(user_id);
END IF;

    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_payments_status') THEN
CREATE INDEX idx_payments_status ON payments(status);
END IF;
END $$;

INSERT INTO genres (id, name)
SELECT * FROM (VALUES
                   (uuid_generate_v4(), 'Rock'),
                   (uuid_generate_v4(), 'Pop'),
                   (uuid_generate_v4(), 'Hip Hop'),
                   (uuid_generate_v4(), 'Electronic'),
                   (uuid_generate_v4(), 'Jazz'),
                   (uuid_generate_v4(), 'Classical'),
                   (uuid_generate_v4(), 'Metal'),
                   (uuid_generate_v4(), 'Reggae'),
                   (uuid_generate_v4(), 'Blues'),
                   (uuid_generate_v4(), 'Country'),
                   (uuid_generate_v4(), 'Folk'),
                   (uuid_generate_v4(), 'Punk'),
                   (uuid_generate_v4(), 'R&B'),
                   (uuid_generate_v4(), 'Soul'),
                   (uuid_generate_v4(), 'Funk'),
                   (uuid_generate_v4(), 'Acoustic'),
                   (uuid_generate_v4(), 'Alternative'),
                   (uuid_generate_v4(), 'Techno'),
                   (uuid_generate_v4(), 'House'),
                   (uuid_generate_v4(), 'Drum and Bass')
              ) AS v(id, name)
WHERE NOT EXISTS (SELECT 1 FROM genres LIMIT 1);

INSERT INTO news_plans (id, name, duration_days, price_cents)
SELECT * FROM (VALUES
                   (uuid_generate_v4(), '1 день', 1, 4900),
                   (uuid_generate_v4(), '1 неделя', 7, 19900)
              ) AS v(id, name, duration_days, price_cents)
WHERE NOT EXISTS (SELECT 1 FROM news_plans LIMIT 1);