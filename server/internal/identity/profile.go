package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/kl3inIT/tech-fast-track/server/internal/identity/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// maxDisplayNameLength is the most characters a display name holds: enough
// for a full Vietnamese name, short enough for a header capsule. A team name
// has the same bound.
const (
	maxDisplayNameLength = 50
	maxTeamLength        = 50
)

// SetProfile gives the signed-in account the name and the team it chose: the
// name trimmed, 1 to 50 characters; the team trimmed, at most 50 and may be
// empty; neither holds a control character.
func (s *Service) SetProfile(ctx context.Context, name, team string) (Account, error) {
	caller, err := platform.RequireCaller(ctx)
	if err != nil {
		return Account{}, err
	}

	name, ok := normalizeText(name, maxDisplayNameLength)
	if !ok || name == "" {
		return Account{}, ErrDisplayNameInvalid
	}

	team, ok = normalizeText(team, maxTeamLength)
	if !ok {
		return Account{}, ErrTeamInvalid
	}

	row, err := s.queries.SetProfile(ctx, db.SetProfileParams{ID: caller.AccountID, DisplayName: name, Team: team})
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}

	if err != nil {
		return Account{}, fmt.Errorf("setting the profile: %w", err)
	}

	return accountOf(db.GetAccountRow(row)), nil
}

// DisplayNames returns every non-empty display name of signed-in accounts,
// so a guest cannot choose a name already held by a member.
func (s *Service) DisplayNames(ctx context.Context) ([]string, error) {
	names, err := s.queries.ListDisplayNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing display names: %w", err)
	}

	return names, nil
}

// normalizeText trims raw and reports whether it holds at most maxLength
// characters and no control character.
func normalizeText(raw string, maxLength int) (string, bool) {
	text := strings.TrimSpace(raw)
	if !utf8.ValidString(text) || utf8.RuneCountInString(text) > maxLength {
		return "", false
	}

	if strings.ContainsFunc(text, unicode.IsControl) {
		return "", false
	}

	return text, true
}
