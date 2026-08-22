-- +goose Up

CREATE TABLE posts (id UUID PRIMARY KEY, created_at TIMESTAMP DEFAULT NOW() NOT NULL, updated_at TIMESTAMP DEFAULT NOW() NOT NULL, title TEXT, url TEXT UNIQUE, description TEXT, published_at TIMESTAMP, feed_id UUid,
CONSTRAINT fk_feed
FOREIGN KEY (feed_id) 
REFERENCES feed(id)
ON DELETE CASCADE
);

-- +goose Down

DROP TABLE posts;