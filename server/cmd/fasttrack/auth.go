package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
)

// issueCode prints a one-time sign-in code for -email, for an operator who
// lets someone in while no email provider is configured. The person types the
// address and the code on the sign-in page; only its HMAC is stored.
func issueCode(ctx context.Context, s *identity.Service, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("auth issue-code", flag.ContinueOnError)
	fs.SetOutput(stdout)

	email := fs.String("email", "", "the address the code signs in")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	if *email == "" {
		return errUsage
	}

	c, err := s.IssueCodeAsSystem(ctx, *email)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(stdout, "%s\n", c.Code)

	return err
}
