package models

import (
	"time"

	"go.laravel.com/model"
)

// AccessToken menyimpan hash SHA-256 dari token API, bukan token aslinya.
type AccessToken struct {
	model.Model

	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Name      string     `json:"name"`
	TokenHash string     `json:"-"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (AccessToken) TableName() string {
	return "personal_access_tokens"
}
