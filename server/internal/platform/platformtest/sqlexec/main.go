// Command sqlexec runs one SQL statement, with its arguments, on the database
// FASTTRACK_DATABASE_URL names, for the browser tests that load what no API
// writes (a perk's questions, which the owner loads). The password is read
// from PGPASSWORD, as pgx reads it.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: sqlexec STATEMENT [ARG...]")
	}

	ctx := context.Background()

	conn, err := pgx.Connect(ctx, os.Getenv("FASTTRACK_DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("connecting: %w", err)
	}

	defer func() { _ = conn.Close(ctx) }()

	params := make([]any, 0, len(args)-1)
	for _, a := range args[1:] {
		params = append(params, a)
	}

	if _, err := conn.Exec(ctx, args[0], params...); err != nil {
		return fmt.Errorf("running the statement: %w", err)
	}

	return nil
}
