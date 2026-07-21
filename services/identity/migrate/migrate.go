package migrate

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_users.sql
var usersSQL string

// Up applies identity service database migrations.
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, usersSQL); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
