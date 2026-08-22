-- +goose Up

CREATE TABLE feed_follows (id UUID PRIMARY KEY, created_at TIMESTAMP DEFAULT NOW() NOT NULL, updated_at TIMESTAMP DEFAULT NOW() NOT NULL, user_id UUID NOT NULL, feed_id UUID NOT NULL,
CONSTRAINT fk_users
FOREIGN KEY (user_id) 
REFERENCES users(id)
ON DELETE CASCADE,

CONSTRAINT fk_feed
FOREIGN KEY (feed_id) 
REFERENCES feed(id)
ON DELETE CASCADE,

CONSTRAINT uq_user_feed 
UNIQUE (user_id, feed_id)


);

-- +goose Down

DROP TABLE feed_follows;