// Package site keeps the site's own words, which admins edit in "Cài đặt
// trang": the product's name and the hero's eyebrow, title and subtitle. The
// company's own words are entered there, never written in the repository.
// One row of settings is kept as second-bite keeps who delivers email
// (server/internal/notification/settings.go).
package site

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
	"github.com/kl3inIT/tech-fast-track/server/internal/site/internal/db"
)

// ErrSettingsInvalid refuses words out of bounds.
var ErrSettingsInvalid = platform.NewFailure("SITE_SETTINGS_INVALID", platform.CategoryValidation, platform.Words{
	VI: "Tên sản phẩm và tiêu đề không được để trống. Tên tối đa 100 ký tự, tiêu đề 200, mô tả 500.",
	EN: "The product name and the title are required; at most 100, 200 and 500 characters.",
})

// Settings are the site's own words.
type Settings struct {
	ProductName  string
	HeroEyebrow  string
	HeroTitle    string
	HeroSubtitle string
	UpdatedAt    time.Time
}

// Service is the module's published API.
type Service struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	trail   *audit.Service
	logger  *slog.Logger
}

// NewService assembles the module.
func NewService(pool *pgxpool.Pool, trail *audit.Service, logger *slog.Logger) *Service {
	return &Service{pool: pool, queries: db.New(pool), trail: trail, logger: logger}
}

// Settings reads the site's words, for anyone.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	r, err := s.queries.GetSettings(ctx)
	if err != nil {
		return Settings{}, fmt.Errorf("reading the site settings: %w", err)
	}

	return Settings(r), nil
}

// Save replaces the site's words, for an admin, and records what changed.
func (s *Service) Save(ctx context.Context, in Settings) (Settings, error) {
	caller, err := platform.RequireAdmin(ctx)
	if err != nil {
		return Settings{}, err
	}

	in, err = in.normalize()
	if err != nil {
		return Settings{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Settings{}, fmt.Errorf("beginning: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	q := s.queries.WithTx(tx)

	before, err := q.LockSettings(ctx)
	if err != nil {
		return Settings{}, fmt.Errorf("reading the site settings: %w", err)
	}

	after, err := q.SaveSettings(ctx, db.SaveSettingsParams{
		ProductName: in.ProductName, HeroEyebrow: in.HeroEyebrow, HeroTitle: in.HeroTitle, HeroSubtitle: in.HeroSubtitle,
		UpdatedBy: uuid.NullUUID{UUID: caller.AccountID, Valid: true},
	})
	if err != nil {
		return Settings{}, fmt.Errorf("saving the site settings: %w", err)
	}

	var changes []audit.Change

	for _, f := range []struct{ name, from, to string }{
		{"productName", before.ProductName, after.ProductName},
		{"heroEyebrow", before.HeroEyebrow, after.HeroEyebrow},
		{"heroTitle", before.HeroTitle, after.HeroTitle},
		{"heroSubtitle", before.HeroSubtitle, after.HeroSubtitle},
	} {
		if f.from != f.to {
			changes = append(changes, audit.ChangedFromTo(f.name, f.from, f.to))
		}
	}

	if len(changes) > 0 {
		if err := s.trail.Record(ctx, tx, audit.Resource{Type: audit.ResourceSiteSettings, ID: audit.SingletonID},
			audit.SiteSettingsChanged{Changes: changes}); err != nil {
			return Settings{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return Settings{}, fmt.Errorf("committing: %w", err)
	}

	return Settings(after), nil
}

// normalize trims the words and checks their bounds.
func (in Settings) normalize() (Settings, error) {
	in = Settings{
		ProductName: strings.TrimSpace(in.ProductName), HeroEyebrow: strings.TrimSpace(in.HeroEyebrow),
		HeroTitle: strings.TrimSpace(in.HeroTitle), HeroSubtitle: strings.TrimSpace(in.HeroSubtitle),
	}

	if in.ProductName == "" || in.HeroTitle == "" || utf8.RuneCountInString(in.ProductName) > 100 ||
		utf8.RuneCountInString(in.HeroEyebrow) > 100 || utf8.RuneCountInString(in.HeroTitle) > 200 ||
		utf8.RuneCountInString(in.HeroSubtitle) > 500 {
		return Settings{}, ErrSettingsInvalid
	}

	return in, nil
}
