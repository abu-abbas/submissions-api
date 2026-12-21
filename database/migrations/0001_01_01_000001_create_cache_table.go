package migrations

import (
	"context"

	"go.laravel.com/cache"
)

// createCacheTable dipakai bila CACHE_STORE=database (penghitung rate limit
// yang dibagi antarproses).
func createCacheTable(ctx context.Context) error {
	return cache.CreateTables(ctx)
}
