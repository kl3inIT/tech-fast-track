// Package challenge keeps the challenges admins set, which ideas answer: who
// set each, until when, what it offers, and its cover image, kept in
// PostgreSQL as second-bite keeps photos (server/internal/file, file_blobs).
package challenge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/challenge/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// MaxCoverBytes bounds a cover image.
const MaxCoverBytes = 5 << 20

// The statuses of a challenge.
const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

// Challenge is one challenge as people read it.
type Challenge struct {
	ID          uuid.UUID
	Slug        string
	Title       string
	Description string
	SetBy       string
	Offered     string
	Deadline    *time.Time
	Status      string
	CreatedAt   time.Time
	// CoverUpdatedAt versions the cover's URL; nil without a cover.
	CoverUpdatedAt *time.Time
	IdeaCount      int
}

// Summary is what an idea shows of its challenge.
type Summary struct {
	ID    uuid.UUID
	Slug  string
	Title string
}

// Input is what an admin writes of a challenge.
type Input struct {
	Slug        string
	Title       string
	Description string
	SetBy       string
	Offered     string
	Deadline    *time.Time
	Status      string
}

// IdeaCounter counts the visible ideas of each challenge; the idea module
// gives it at assembly, so this module does not depend on that one.
type IdeaCounter func(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error)

// Service is the module's published API.
type Service struct {
	pool       *pgxpool.Pool
	queries    *db.Queries
	trail      *audit.Service
	logger     *slog.Logger
	countIdeas IdeaCounter
}

// NewService assembles the module.
func NewService(pool *pgxpool.Pool, trail *audit.Service, logger *slog.Logger) *Service {
	return &Service{
		pool: pool, queries: db.New(pool), trail: trail, logger: logger,
		countIdeas: func(context.Context, []uuid.UUID) (map[uuid.UUID]int, error) { return nil, nil },
	}
}

// CountIdeasWith sets how the module counts each challenge's ideas.
func (s *Service) CountIdeasWith(c IdeaCounter) { s.countIdeas = c }

// List returns every challenge, the open ones first.
func (s *Service) List(ctx context.Context) ([]Challenge, error) {
	rows, err := s.queries.ListChallenges(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the challenges: %w", err)
	}

	out := make([]Challenge, 0, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))

	for _, r := range rows {
		out = append(out, challengeOf(db.GetChallengeRow(r)))
		ids = append(ids, r.ID)
	}

	counts, err := s.countIdeas(ctx, ids)
	if err != nil {
		return nil, err
	}

	for i := range out {
		out[i].IdeaCount = counts[out[i].ID]
	}

	return out, nil
}

// BySlug returns the challenge of slug.
func (s *Service) BySlug(ctx context.Context, slug string) (Challenge, error) {
	row, err := s.queries.GetChallengeBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Challenge{}, ErrChallengeNotFound
	}

	if err != nil {
		return Challenge{}, fmt.Errorf("reading the challenge: %w", err)
	}

	return s.withCount(ctx, challengeOf(db.GetChallengeRow(row)))
}

// ByID returns the challenge id.
func (s *Service) ByID(ctx context.Context, id uuid.UUID) (Challenge, error) {
	row, err := s.queries.GetChallenge(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Challenge{}, ErrChallengeNotFound
	}

	if err != nil {
		return Challenge{}, fmt.Errorf("reading the challenge: %w", err)
	}

	return s.withCount(ctx, challengeOf(row))
}

func challengeOf(r db.GetChallengeRow) Challenge {
	return Challenge{
		ID: r.ID, Slug: r.Slug, Title: r.Title, Description: r.Description, SetBy: r.SetBy, Offered: r.Offered,
		Deadline: r.Deadline, Status: r.Status, CreatedAt: r.CreatedAt, CoverUpdatedAt: r.CoverUpdatedAt,
	}
}

func (s *Service) withCount(ctx context.Context, c Challenge) (Challenge, error) {
	counts, err := s.countIdeas(ctx, []uuid.UUID{c.ID})
	if err != nil {
		return Challenge{}, err
	}

	c.IdeaCount = counts[c.ID]

	return c, nil
}

// Summaries returns what ideas show of the challenges ids that exist.
func (s *Service) Summaries(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]Summary, error) {
	out := map[uuid.UUID]Summary{}
	if len(ids) == 0 {
		return out, nil
	}

	rows, err := s.queries.GetChallengesByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reading the challenges: %w", err)
	}

	for _, r := range rows {
		out[r.ID] = Summary{ID: r.ID, Slug: r.Slug, Title: r.Title}
	}

	return out, nil
}

// CheckOpen tells whether the challenge id takes ideas: it exists, is open
// and its deadline has not passed.
func (s *Service) CheckOpen(ctx context.Context, id uuid.UUID) error {
	rows, err := s.queries.GetChallengesByIDs(ctx, []uuid.UUID{id})
	if err != nil {
		return fmt.Errorf("reading the challenge: %w", err)
	}

	if len(rows) == 0 {
		return ErrChallengeNotFound
	}

	if rows[0].Status != StatusOpen || (rows[0].Deadline != nil && rows[0].Deadline.Before(time.Now())) {
		return ErrChallengeClosed
	}

	return nil
}

// Cover returns a challenge's cover image and its type.
func (s *Service) Cover(ctx context.Context, id uuid.UUID) (string, []byte, error) {
	row, err := s.queries.GetCover(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrChallengeNotFound
	}

	if err != nil {
		return "", nil, fmt.Errorf("reading the cover: %w", err)
	}

	return row.ContentType, row.Data, nil
}

// Create adds a challenge, for an admin.
func (s *Service) Create(ctx context.Context, in Input) (Challenge, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Challenge{}, err
	}

	p, err := in.normalize()
	if err != nil {
		return Challenge{}, err
	}

	var id uuid.UUID

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		id, err = q.InsertChallenge(ctx, p)
		if err != nil {
			return slugTaken(err)
		}

		return s.trail.Record(ctx, tx, resource(id, p.Title), audit.ChallengeCreated{Slug: p.Slug})
	})
	if err != nil {
		return Challenge{}, err
	}

	return s.ByID(ctx, id)
}

// Update changes a challenge, for an admin.
func (s *Service) Update(ctx context.Context, id uuid.UUID, in Input) (Challenge, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Challenge{}, err
	}

	p, err := in.normalize()
	if err != nil {
		return Challenge{}, err
	}

	err = s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		n, err := q.UpdateChallenge(ctx, db.UpdateChallengeParams{
			ID: id, Slug: p.Slug, Title: p.Title, Description: p.Description, SetBy: p.SetBy,
			Offered: p.Offered, Deadline: p.Deadline, Status: p.Status,
		})
		if err != nil {
			return slugTaken(err)
		}

		if n == 0 {
			return ErrChallengeNotFound
		}

		return s.trail.Record(ctx, tx, resource(id, p.Title), audit.ChallengeChanged{Slug: p.Slug, Status: p.Status})
	})
	if err != nil {
		return Challenge{}, err
	}

	return s.ByID(ctx, id)
}

// Delete removes a challenge no idea answers, for an admin.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return err
	}

	c, err := s.ByID(ctx, id)
	if err != nil {
		return err
	}

	if c.IdeaCount > 0 {
		return ErrHasIdeas
	}

	return s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		if _, err := q.DeleteChallenge(ctx, id); err != nil {
			return fmt.Errorf("deleting the challenge: %w", err)
		}

		return s.trail.Record(ctx, tx, resource(id, c.Title), audit.ChallengeDeleted{Slug: c.Slug})
	})
}

// SetCover replaces a challenge's cover image, for an admin.
func (s *Service) SetCover(ctx context.Context, id uuid.UUID, data []byte) (Challenge, error) {
	if _, err := platform.RequireAdmin(ctx); err != nil {
		return Challenge{}, err
	}

	if len(data) == 0 || len(data) > MaxCoverBytes {
		return Challenge{}, ErrCoverInvalid
	}

	// The type is sniffed from the bytes, never taken from the request.
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return Challenge{}, ErrCoverInvalid
	}

	err := s.inTx(ctx, func(q *db.Queries, tx pgx.Tx) error {
		n, err := q.UpsertCover(ctx, db.UpsertCoverParams{ChallengeID: id, ContentType: contentType, Data: data})
		if err != nil {
			return fmt.Errorf("keeping the cover: %w", err)
		}

		if n == 0 {
			return ErrChallengeNotFound
		}

		return s.trail.Record(ctx, tx, resource(id, ""), audit.ChallengeCoverChanged{ContentType: contentType, Bytes: len(data)})
	})
	if err != nil {
		return Challenge{}, err
	}

	return s.ByID(ctx, id)
}

func (s *Service) inTx(ctx context.Context, fn func(*db.Queries, pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(s.queries.WithTx(tx), tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing: %w", err)
	}

	return nil
}

func resource(id uuid.UUID, title string) audit.Resource {
	return audit.Resource{Type: audit.ResourceChallenge, ID: id.String(), Label: title}
}

func slugTaken(err error) error {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return ErrSlugTaken
	}

	return fmt.Errorf("writing the challenge: %w", err)
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (in Input) normalize() (db.InsertChallengeParams, error) {
	p := db.InsertChallengeParams{
		Slug: strings.TrimSpace(in.Slug), Title: strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description), SetBy: strings.TrimSpace(in.SetBy),
		Offered: strings.TrimSpace(in.Offered), Deadline: in.Deadline, Status: in.Status,
	}

	if p.Status == "" {
		p.Status = StatusOpen
	}

	if p.Slug == "" {
		p.Slug = Slugify(p.Title)
	}

	if p.Title == "" || len(p.Slug) > 80 || !slugPattern.MatchString(p.Slug) {
		return db.InsertChallengeParams{}, ErrInvalid
	}

	return p, nil
}

// Slugify writes title in lower-case letters without diacritics, digits and
// hyphens: "Dữ liệu mở" is "du-lieu-mo".
func Slugify(title string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

	plain, _, err := transform.String(t, strings.NewReplacer("đ", "d", "Đ", "D").Replace(title))
	if err != nil {
		return ""
	}

	var b strings.Builder

	hyphen := false

	for _, r := range strings.ToLower(plain) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)

			hyphen = false
		case !hyphen && b.Len() > 0:
			b.WriteByte('-')

			hyphen = true
		}
	}

	slug := strings.TrimSuffix(b.String(), "-")
	if len(slug) > 80 {
		slug = strings.TrimSuffix(slug[:80], "-")
	}

	return slug
}
