package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/services/identity/authn"
	"github.com/sudocod/open-insurance-api/services/identity/migrate"
)

func main() {
	_ = godotenv.Load()

	email := flag.String("email", "user@example.com", "user email")
	password := flag.String("password", "secret123", "user password")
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

	repo := authn.NewPostgresRepository(pool)
	user, err := repo.CreateUser(context.Background(), *email, hash)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create user: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("created user %s (%s)\n", user.Email, user.ID)
}
