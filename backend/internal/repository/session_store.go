package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// SessionStore is a Redis-backed domain.SessionStore. Refresh sessions are
// keyed by user + token id; revoked access tokens are tracked by their jti.
type SessionStore struct {
	rdb *redis.Client
}

func NewSessionStore(rdb *redis.Client) *SessionStore {
	return &SessionStore{rdb: rdb}
}

func sessionKey(userID uuid.UUID, jti string) string {
	return fmt.Sprintf("session:%s:%s", userID, jti)
}

func blacklistKey(jti string) string {
	return "blacklist:" + jti
}

func (s *SessionStore) SaveRefreshSession(ctx context.Context, userID uuid.UUID, jti string, ttl time.Duration) error {
	return s.rdb.Set(ctx, sessionKey(userID, jti), "1", ttl).Err()
}

func (s *SessionStore) RefreshSessionExists(ctx context.Context, userID uuid.UUID, jti string) (bool, error) {
	n, err := s.rdb.Exists(ctx, sessionKey(userID, jti)).Result()
	return n > 0, err
}

func (s *SessionStore) DeleteRefreshSession(ctx context.Context, userID uuid.UUID, jti string) error {
	return s.rdb.Del(ctx, sessionKey(userID, jti)).Err()
}

func (s *SessionStore) BlacklistAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	if ttl <= 0 {
		return nil // already expired; nothing to revoke
	}
	return s.rdb.Set(ctx, blacklistKey(jti), "1", ttl).Err()
}

func (s *SessionStore) IsAccessTokenBlacklisted(ctx context.Context, jti string) (bool, error) {
	n, err := s.rdb.Exists(ctx, blacklistKey(jti)).Result()
	return n > 0, err
}
