package repository

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"onlinesub/internal/model"
)

func TestPostgresRepositoryCRUDIntegration(t *testing.T) {
	databaseURL := os.Getenv("INTEGRATION_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set INTEGRATION_DATABASE_URL to run repository integration tests")
	}

	ctx := context.Background()
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatalf("open sql db: %v", err)
	}
	defer sqlDB.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	migrationsDir, err := filepath.Abs("../../migrations")
	if err != nil {
		t.Fatalf("resolve migrations dir: %v", err)
	}
	if err := goose.Up(sqlDB, migrationsDir); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	t.Cleanup(func() {
		_, _ = sqlDB.Exec(`TRUNCATE subscriptions`)
	})

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect pgx pool: %v", err)
	}
	defer pool.Close()

	repo := NewPostgres(pool)
	start, _ := model.ParseMonth("07-2025")
	sub := model.Subscription{
		ServiceName: "Yandex Plus",
		Price:       400,
		UserID:      mustUUID("60601fee-2bf1-4721-ae6f-7636e79a0cba"),
		StartDate:   start,
	}
	if err := repo.Create(ctx, &sub); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := repo.Get(ctx, sub.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ServiceName != sub.ServiceName || got.Price != sub.Price {
		t.Fatalf("unexpected subscription: %+v", got)
	}
}

func mustUUID(value string) uuid.UUID {
	parsed, err := uuid.Parse(value)
	if err != nil {
		panic(err)
	}
	return parsed
}
