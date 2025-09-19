CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
username        TEXT UNIQUE NOT NULL,
created_at      TIMESTAMPTZ NOT NULL Default now()
);

CREATE TABLE IF NOT EXISTS posts (
id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
title TEXT NOT NULL,
body TEXT NOT NULL,
allow_comments BOOLEAN NOT NULL DEFAULT TRUE,
comments_count INTEGER NOT NULL DEFAULT 0,
created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы для постов (ускорение выборки по авторам и пагинации)
CREATE INDEX idx_posts_author_id ON posts(author_id);
CREATE INDEX idx_posts_created_at_id ON posts(created_at, id);


CREATE TABLE IF NOT EXISTS comments(
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
 author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 parent_id UUID REFERENCES comments(id) ON DELETE CASCADE,
 body TEXT NOT NULL CHECK (char_length(body) <= 2000),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Индексы для комментариев (ускорение пагинации и выборки дочерних узлов)
CREATE INDEX idx_comments_post_id_created_at_id ON comments(post_id, created_at, id);
CREATE INDEX idx_comments_parent_id ON comments(parent_id);

INSERT INTO users (username) VALUES ('admin'), ('valeriy'), ('ozon');