package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/services"
)

// PruneTokens deletes expired API tokens so the tokens table stays small.
type PruneTokens struct{}

func (*PruneTokens) Name() string        { return "tokens:prune" }
func (*PruneTokens) Description() string { return "Delete expired API tokens" }

func (*PruneTokens) Run(ctx context.Context, c *console.Console) error {
	deleted, err := services.From(ctx).Tokens.PruneExpired(ctx)
	if err != nil {
		return err
	}

	c.Line(fmt.Sprintf("Deleted %d expired tokens.", deleted))

	return nil
}
