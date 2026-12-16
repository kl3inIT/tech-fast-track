package main

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/perk"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform/platformtest"
)

// TestSeedPerksFeaturedRace verifies that seedPerks serializes with a
// concurrent transaction featuring a perk, leaving exactly one featured perk
// instead of hitting perk_perks_one_featured, and that it skips when the
// other transaction's perk is there once it gets the lock.
func TestSeedPerksFeaturedRace(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	pool := platformtest.StartPostgres(t)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if err := perk.UnfeatureOthers(ctx, tx, uuid.Nil); err != nil {
		t.Fatal(err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO perk_perks (name, featured) VALUES ('In-flight featured perk', true)`); err != nil {
		t.Fatal(err)
	}

	type seedResult struct {
		count int
		err   error
	}

	done := make(chan seedResult, 1)

	go func() {
		var count int

		err := pgx.BeginFunc(ctx, pool, func(seedTx pgx.Tx) error {
			var seedErr error

			count, seedErr = seedPerks(ctx, seedTx)

			return seedErr
		})
		done <- seedResult{count: count, err: err}
	}()

	waitForBlockedLock(t, pool)

	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	res := <-done
	if res.err != nil {
		t.Fatalf("seedPerks failed while another transaction featured a perk: %v", res.err)
	}

	if res.count != 0 {
		t.Errorf("seedPerks added %d perks, want 0: the table was not empty under the lock", res.count)
	}

	var featured int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM perk_perks WHERE featured`).Scan(&featured); err != nil {
		t.Fatal(err)
	}

	if featured != 1 {
		t.Errorf("%d featured perks, want 1", featured)
	}

	var name string
	if err := pool.QueryRow(ctx, `SELECT name FROM perk_perks WHERE featured`).Scan(&name); err != nil {
		t.Fatal(err)
	}

	if name != "In-flight featured perk" {
		t.Errorf("featured perk is %q, the seed unfeatured the admin's perk", name)
	}
}

func waitForBlockedLock(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx := t.Context()
	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		var blocked bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_locks WHERE NOT granted)`).Scan(&blocked); err != nil {
			t.Fatal(err)
		}

		if blocked {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("timed out waiting for seedPerks to block on the concurrent featuring transaction")
}
