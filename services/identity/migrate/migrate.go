package migrate

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_users.sql
var usersSQL string

//go:embed 002_rbac.sql
var rbacSQL string

// Up applies identity service database migrations.
func Up(ctx context.Context, pool *pgxpool.Pool) error {
	for _, stmt := range []string{usersSQL, rbacSQL} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("apply migrations: %w", err)
		}
	}
	return nil
}
