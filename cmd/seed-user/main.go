package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/services/identity/authn"
	"github.com/sudocod/open-insurance-api/services/identity/migrate"
	"github.com/sudocod/open-insurance-api/services/identity/permissions"
)

func main() {
	_ = godotenv.Load()

	email := flag.String("email", "user@example.com", "user email")
	password := flag.String("password", "secret123", "user password")
	role := flag.String("role", permissions.RoleSuperAdmin, "role to assign")
	flag.Parse()

	pgCfg := config.LoadPostgres()
	pool, err := pgxpool.New(context.Background(), pgCfg.DSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "connect postgres: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := migrate.Up(context.Background(), pool); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}

	hash, err := authn.HashPassword(*password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hash password: %v\n", err)
		os.Exit(1)
	}

	authRepo := authn.NewPostgresRepository(pool)
	permRepo := permissions.NewRepository(pool)

	user, err := authRepo.CreateUser(context.Background(), *email, hash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			user, err = authRepo.FindByEmail(context.Background(), *email)
			if err != nil || user == nil {
				fmt.Fprintf(os.Stderr, "lookup existing user: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("user %s already exists, ensuring role %q\n", user.Email, *role)
		} else {
			fmt.Fprintf(os.Stderr, "create user: %v\n", err)
			os.Exit(1)
		}
	} else {
		fmt.Printf("created user %s (%s)\n", user.Email, user.ID)
	}

	if err := permRepo.AssignRoleByName(context.Background(), user.ID, *role); err != nil {
		fmt.Fprintf(os.Stderr, "assign role: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("assigned role %q to %s\n", *role, user.Email)
}
