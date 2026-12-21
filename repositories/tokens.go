package repositories

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// TokenPrefix menandai token API agar mudah dikenali secret scanner.
const TokenPrefix = "sapi_"

type TokenRepository interface {
	Issue(ctx context.Context, user *models.User, name string, ttl time.Duration) (plain string, token models.AccessToken, err error)
	FindUser(ctx context.Context, plain string) (*models.User, error)
	Revoke(ctx context.Context, plain string) error
	PruneExpired(ctx context.Context) (int64, error)
}

// Tokens is the database-backed [TokenRepository]. Only the SHA-256 hash of
// each token is stored, so a leaked database holds no working tokens.
type Tokens struct{}

var _ TokenRepository = Tokens{}

func (Tokens) Issue(ctx context.Context, user *models.User, name string, ttl time.Duration) (string, models.AccessToken, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", models.AccessToken{}, fmt.Errorf("generating token: %w", err)
	}
	plain := TokenPrefix + base64.RawURLEncoding.EncodeToString(secret)

	expiresAt := date.Now(ctx).Add(ttl)
	token := models.AccessToken{
		UserID:    user.ID,
		Name:      name,
		TokenHash: HashToken(plain),
		ExpiresAt: &expiresAt,
	}
	if err := model.Create(ctx, &token); err != nil {
		return "", models.AccessToken{}, fmt.Errorf("storing token for user %d: %w", user.ID, err)
	}

	return plain, token, nil
}

// FindUser returns the owner of an unexpired token, or nil when the token is
// unknown or expired. It runs a single query through the unique hash index.
func (Tokens) FindUser(ctx context.Context, plain string) (*models.User, error) {
	if !strings.HasPrefix(plain, TokenPrefix) {
		return nil, nil
	}

	owner := model.Query[models.AccessToken]().
		WhereEq("token_hash", HashToken(plain)).
		WhereGt("expires_at", date.Now(ctx)).
		Select("user_id")

	user, err := model.Query[models.User]().WhereIn("id", owner).First(ctx)

	return auth.Found(&user, err)
}

func (Tokens) Revoke(ctx context.Context, plain string) error {
	if _, err := model.Query[models.AccessToken]().WhereEq("token_hash", HashToken(plain)).Delete(ctx); err != nil {
		return fmt.Errorf("revoking token: %w", err)
	}

	return nil
}

func (Tokens) PruneExpired(ctx context.Context) (int64, error) {
	deleted, err := model.Query[models.AccessToken]().WhereLe("expires_at", date.Now(ctx)).Delete(ctx)
	if err != nil {
		return 0, fmt.Errorf("pruning expired tokens: %w", err)
	}

	return deleted, nil
}

// HashToken returns the hex SHA-256 digest stored for a plain token.
func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
