//go:build integration

package test

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"math"
	"os"
	"reflect"
	"testing"
	"time"
)

func p04Text(t *testing.T, db *sql.DB, q string, args ...any) string {
	t.Helper()
	var v string
	if err := db.QueryRow(q, args...).Scan(&v); err != nil {
		t.Fatalf("query %s: %v", q, err)
	}
	return v
}
func p04Equal(t *testing.T, a, b any) {
	t.Helper()
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("got %#v want %#v", a, b)
	}
}
func p04AssertVersion(t *testing.T, db *sql.DB, want int64) {
	t.Helper()
	var got int64
	if err := db.QueryRow(`SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&got); err != nil || got != want {
		t.Fatalf("migration version=%d, want %d: %v", got, want, err)
	}
}

func assertA1SquashShape(t *testing.T, db *sql.DB) {
	t.Helper()
	wantAbsent := []string{
		"hexes", "pois", "hex_edges", "hex_entry_links", "hex_changes", "quest_hexes",
		"notification_events", "notification_channel_deliveries", "member_follows", "dm_requests",
		"request_decisions", "quest_reward_entitlements", "quest_reward_decisions", "character_ddb_attempts",
		"job_redrives", "operational_observations", "auth_override_audit",
	}
	for _, name := range wantAbsent {
		if p04Text(t, db, `SELECT to_regclass($1) IS NOT NULL`, name) == "true" {
			t.Fatalf("dropped table %s still exists", name)
		}
	}
	for _, name := range []string{"quest_pointcrawl_nodes", "pointcrawl_nodes", "unlockables", "game_time_map", "role_changes"} {
		if p04Text(t, db, `SELECT to_regclass($1) IS NOT NULL`, name) != "true" {
			t.Fatalf("missing required table %s", name)
		}
	}
	count := p04Text(t, db, `SELECT count(*)::text FROM pg_tables WHERE schemaname=current_schema() AND tablename <> 'goose_db_version'`)
	p04Equal(t, count, "42")
}

func TestA1SquashInitAcceptance(t *testing.T) {
	if os.Getenv("DATABASE_URL") != "" {
		t.Fatal("requires fresh disposable Postgres; omit DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	c, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase("a1"), postgres.WithUsername("a1"), postgres.WithPassword("synthetic-a1"), testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(90*time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = c.Terminate(context.Background())
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpContext(ctx, db, "../../db/migrations"); err != nil {
		t.Fatal(err)
	}
	migrations, err := goose.CollectMigrations("../../db/migrations", 0, math.MaxInt64)
	if err != nil {
		t.Fatal(err)
	}
	p04AssertVersion(t, db, migrations[len(migrations)-1].Version)
	assertA1SquashShape(t, db)
}
