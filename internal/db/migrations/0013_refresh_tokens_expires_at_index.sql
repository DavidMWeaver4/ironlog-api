-- +goose Up
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);

-- +goose Down
DROP INDEX idx_refresh_tokens_expires_at;
