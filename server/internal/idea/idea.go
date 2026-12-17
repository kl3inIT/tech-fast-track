// Package idea keeps the ideas people post, their upvotes, comments with one
// level of replies, and the people who want to join them. An author is an
// account, shown by name and team or, when they ticked "Đăng ẩn danh", by
// the nickname of their browser's guest; a guest is always shown by nickname.
// Hidden ideas and comments are read by admins only.
package idea

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kl3inIT/tech-fast-track/server/internal/audit"
	"github.com/kl3inIT/tech-fast-track/server/internal/challenge"
	"github.com/kl3inIT/tech-fast-track/server/internal/guest"
	"github.com/kl3inIT/tech-fast-track/server/internal/idea/internal/db"
	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
	"github.com/kl3inIT/tech-fast-track/server/internal/platform"
)

// The statuses of an idea, in the order it moves through them; the colours
// the web shows are Quackback's defaults (packages/db/src/schema/statuses.ts).
const (
	StatusNew         = "new"
	StatusUnderReview = "under_review"
	StatusPlanned     = "planned"
	StatusInProgress  = "in_progress"
	StatusDone        = "done"
)

// The sorts of the feed.
const (
	SortTrending = "trending"
	SortTop      = "top"
	SortNew      = "new"
)

// The kinds of a need.
var needKinds = []string{"data", "api", "people", "budget", "tools", "other"}

const (
	maxNeeds         = 10
	maxNeedRunes     = 200
	defaultPageSize  = 20
	maxPageSize      = 50
	minSimilarRunes  = 5
	maxTitleRunes    = 200
	maxBodyRunes     = 5000
	maxCommentRunes  = 2000
	limitWindow      = time.Hour
	authorKindMember = "member"
	authorKindNick   = "nickname"
)

// Config is what the module needs from the environment.
type Config struct {
	Limits platform.Limits
	// PublicURL is the site's address a download links ideas under; when
	// empty, the request's own.
	PublicURL string
}

// Need is one thing an idea needs to be built.
type Need struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// Author is who wrote an idea or a comment as everyone but admins reads it.
type Author struct {
	// Kind is member, shown by name and team, or nickname.
	Kind  string
	Name  string
	Team  string
	Guest bool
}

// Idea is one idea as a viewer reads it.
type Idea struct {
	ID           uuid.UUID
	Title        string
	Description  string
	Challenge    *challenge.Summary
	Needs        []Need
	Status       string
	Author       Author
	Anonymous    bool
	VoteCount    int
	CommentCount int
	JoinCount    int
	Voted        bool
	Hidden       bool
	CreatedAt    time.Time
}

// Service is the module's published API.
type Service struct {
	pool       *pgxpool.Pool
	queries    *db.Queries
	guests     *guest.Service
	accounts   *identity.Service
	challenges *challenge.Service
	trail      *audit.Service
	logger     *slog.Logger
	publicURL  string

	ideasByNetwork    *platform.Limiter
	commentsByNetwork *platform.Limiter
	votesByNetwork    *platform.Limiter
}

// NewService assembles the module.
func NewService(
	pool *pgxpool.Pool, guests *guest.Service, accounts *identity.Service, challenges *challenge.Service,
	trail *audit.Service, cfg Config, logger *slog.Logger,
) *Service {
	return &Service{
		pool: pool, queries: db.New(pool), guests: guests, accounts: accounts, challenges: challenges,
		trail: trail, logger: logger, publicURL: cfg.PublicURL,
		ideasByNetwork:    platform.NewLimiter(cfg.Limits.IdeasPerHour, limitWindow),
		commentsByNetwork: platform.NewLimiter(cfg.Limits.CommentsPerHour, limitWindow),
		votesByNetwork:    platform.NewLimiter(cfg.Limits.VotesPerHour, limitWindow),
	}
}

// viewer is who reads: an account, a guest browser, both or neither.
type viewer struct {
	account *uuid.UUID
	guest   *uuid.UUID
	admin   bool
}

func (s *Service) viewerOf(ctx context.Context) (viewer, error) {
	var v viewer

	if c, ok := platform.CallerFrom(ctx); ok {
		v.account = &c.AccountID
		v.admin = c.Role == platform.RoleAdmin
	}

	g, ok, err := s.guests.Current(ctx)
	if err != nil {
		return viewer{}, err
	}

	if ok {
		v.guest = &g.ID
	}

	return v, nil
}

// Filter is what the feed is read by.
type Filter struct {
	Sort        string
	Query       string
	ChallengeID *uuid.UUID
	// FreeOnly keeps the ideas of no challenge, "Đề tự do".
	FreeOnly bool
	Status   string
	Cursor   string
	Limit    int
	// HiddenOnly keeps hidden ideas, for admins.
	HiddenOnly bool
}

// Facets holds the feed's matching total and per-status counts (ignoring the
// status filter, as Quackback's post.public.facets.ts:41-46 does).
type Facets struct {
	Total    int
	Statuses map[string]int
}

// Page is one page of the feed; NextCursor is empty on the last one.
type Page struct {
	Items      []Idea
	NextCursor string
	Facets     *Facets
}

// List answers one page of the ideas matching f. Admins read hidden ones too.
func (s *Service) List(ctx context.Context, f Filter) (Page, error) {
	v, err := s.viewerOf(ctx)
	if err != nil {
		return Page{}, err
	}

	offset, err := decodeCursor(f.Cursor)
	if err != nil {
		return Page{}, err
	}

	size := f.Limit
	if size <= 0 || size > maxPageSize {
		size = defaultPageSize
	}

	params := listParams(v, f, offset, size)

	rows, err := s.queries.ListIdeas(ctx, params)
	if err != nil {
		return Page{}, fmt.Errorf("listing the ideas: %w", err)
	}

	var page Page

	if len(rows) > size {
		rows = rows[:size]
		page.NextCursor = encodeCursor(offset + size)
	}

	page.Items, err = s.assemble(ctx, v, rowsOf(rows))
	if err != nil {
		return Page{}, err
	}

	if offset == 0 {
		page.Facets, err = s.listFacets(ctx, params, f.Status)
		if err != nil {
			return Page{}, err
		}
	}

	return page, nil
}

func listParams(v viewer, f Filter, offset, size int) db.ListIdeasParams {
	params := db.ListIdeasParams{
		IncludeHidden: v.admin, HiddenOnly: f.HiddenOnly && v.admin, FreeOnly: f.FreeOnly,
		Sort: f.Sort, SkipRows: int32(offset), PageSize: int32(size + 1), //nolint:gosec // both are bounded above
	}
	if params.Sort == "" {
		params.Sort = SortTrending
	}

	if f.ChallengeID != nil {
		params.ChallengeID = uuid.NullUUID{UUID: *f.ChallengeID, Valid: true}
	}

	if f.Status != "" {
		params.Status = pgtype.Text{String: f.Status, Valid: true}
	}

	if q := strings.TrimSpace(f.Query); q != "" {
		params.Query = pgtype.Text{String: q, Valid: true}
		params.LikePattern = pgtype.Text{String: likeEscaper.Replace(q), Valid: true}
	}

	return params
}

func (s *Service) listFacets(ctx context.Context, params db.ListIdeasParams, status string) (*Facets, error) {
	counts, err := s.queries.CountIdeasByStatus(ctx, db.CountIdeasByStatusParams{
		IncludeHidden: params.IncludeHidden,
		HiddenOnly:    params.HiddenOnly,
		ChallengeID:   params.ChallengeID,
		FreeOnly:      params.FreeOnly,
		Query:         params.Query,
		LikePattern:   params.LikePattern,
	})
	if err != nil {
		return nil, fmt.Errorf("counting ideas by status: %w", err)
	}

	statuses := make(map[string]int, len(counts))
	total := 0

	for _, c := range counts {
		statuses[c.Status] = int(c.Count)
		total += int(c.Count)
	}

	if status != "" {
		total = statuses[status]
	}

	return &Facets{Total: total, Statuses: statuses}, nil
}

// Get returns the idea id; a hidden one only to admins.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Idea, error) {
	v, err := s.viewerOf(ctx)
	if err != nil {
		return Idea{}, err
	}

	row, err := s.queries.GetIdea(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.HiddenAt != nil && !v.admin) {
		return Idea{}, ErrIdeaNotFound
	}

	if err != nil {
		return Idea{}, fmt.Errorf("reading the idea: %w", err)
	}

	ideas, err := s.assemble(ctx, v, []ideaRow{ideaRow(row)})
	if err != nil {
		return Idea{}, err
	}

	return ideas[0], nil
}

// ideaRow is a row of ListIdeas or GetIdea, which select the same columns.
type ideaRow db.ListIdeasRow

func rowsOf(rows []db.ListIdeasRow) []ideaRow {
	out := make([]ideaRow, len(rows))
	for i, r := range rows {
		out[i] = ideaRow(r)
	}

	return out
}

// assemble reads what rows show beside their own columns: the challenges,
// the authors' accounts and the viewer's upvotes.
func (s *Service) assemble(ctx context.Context, v viewer, rows []ideaRow) ([]Idea, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	challengeIDs := []uuid.UUID{}
	accountIDs := []uuid.UUID{}

	for _, r := range rows {
		ids = append(ids, r.ID)

		if r.ChallengeID.Valid {
			challengeIDs = append(challengeIDs, r.ChallengeID.UUID)
		}

		if r.AuthorAccountID.Valid && !r.Anonymous {
			accountIDs = append(accountIDs, r.AuthorAccountID.UUID)
		}
	}

	challenges, err := s.challenges.Summaries(ctx, challengeIDs)
	if err != nil {
		return nil, err
	}

	accounts, err := s.accounts.Accounts(ctx, accountIDs)
	if err != nil {
		return nil, err
	}

	voted, err := s.voted(ctx, v, ids)
	if err != nil {
		return nil, err
	}

	out := make([]Idea, 0, len(rows))

	for _, r := range rows {
		i := Idea{
			ID: r.ID, Title: r.Title, Description: r.Description, Status: r.Status,
			Author:    authorOf(r.AuthorAccountID, r.Anonymous, r.AuthorNickname, accounts),
			Anonymous: r.Anonymous, VoteCount: int(r.VoteCount), CommentCount: int(r.CommentCount),
			JoinCount: int(r.JoinCount), Voted: voted[r.ID], Hidden: r.HiddenAt != nil, CreatedAt: r.CreatedAt,
		}

		if c, ok := challenges[r.ChallengeID.UUID]; ok && r.ChallengeID.Valid {
			i.Challenge = &c
		}

		if err := json.Unmarshal(r.Needs, &i.Needs); err != nil {
			return nil, fmt.Errorf("reading the needs of idea %s: %w", r.ID, err)
		}

		out = append(out, i)
	}

	return out, nil
}

// authorOf is what everyone but admins reads of an author: an anonymous post
// shows its nickname only, whoever wrote it.
func authorOf(account uuid.NullUUID, anonymous bool, nickname string, accounts map[uuid.UUID]identity.Account) Author {
	nick := Author{Kind: authorKindNick, Name: nickname, Guest: !account.Valid}
	if !account.Valid || anonymous {
		return nick
	}

	a, ok := accounts[account.UUID]
	if !ok {
		return nick
	}

	if name := memberName(a); name != "" {
		return Author{Kind: authorKindMember, Name: name, Team: a.Team}
	}

	return nick
}

// memberName is the account's display name, or until it is set the same
// fallback as the header (web/src/features/auth/session.ts), but never the domain.
func memberName(a identity.Account) string {
	if a.DisplayName != "" {
		return a.DisplayName
	}

	if local, _, found := strings.Cut(a.Email, "@"); found {
		return local
	}

	return ""
}

func (s *Service) voted(ctx context.Context, v viewer, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := map[uuid.UUID]bool{}
	if len(ids) == 0 || (v.account == nil && v.guest == nil) {
		return out, nil
	}

	rows, err := s.queries.VotedIdeas(ctx, db.VotedIdeasParams{Ids: ids, AccountID: nullable(v.account), GuestID: nullable(v.guest)})
	if err != nil {
		return nil, fmt.Errorf("reading the upvotes: %w", err)
	}

	for _, id := range rows {
		out[id] = true
	}

	return out, nil
}

// Stats are the headline numbers.
type Stats struct {
	Ideas        int
	Upvotes      int
	Participants int
}

// Stats counts the visible ideas, their upvotes and the people who posted one.
func (s *Service) Stats(ctx context.Context) (Stats, error) {
	r, err := s.queries.Stats(ctx)
	if err != nil {
		return Stats{}, fmt.Errorf("counting: %w", err)
	}

	return Stats{Ideas: int(r.Ideas), Upvotes: int(r.Upvotes), Participants: int(r.Participants)}, nil
}

// Similar is a visible idea whose title is close to a draft's.
type Similar struct {
	ID        uuid.UUID
	Title     string
	Status    string
	VoteCount int
}

// Similar returns up to five visible ideas whose title is close to title; a
// title shorter than five characters finds none.
func (s *Service) Similar(ctx context.Context, title string) ([]Similar, error) {
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) < minSimilarRunes {
		return []Similar{}, nil
	}

	rows, err := s.queries.SimilarIdeas(ctx, title)
	if err != nil {
		return nil, fmt.Errorf("finding similar ideas: %w", err)
	}

	out := make([]Similar, 0, len(rows))
	for _, r := range rows {
		out = append(out, Similar{ID: r.ID, Title: r.Title, Status: r.Status, VoteCount: int(r.VoteCount)})
	}

	return out, nil
}

// TakeCommentLimit spends one call against the per-network comment write limit,
// shared by guest custom name saves.
func (s *Service) TakeCommentLimit(ctx context.Context) error {
	return s.commentsByNetwork.TakeFor(ctx)
}

// CountByChallenge counts the visible ideas of each challenge of ids.
func (s *Service) CountByChallenge(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if len(ids) == 0 {
		return out, nil
	}

	rows, err := s.queries.CountByChallenge(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("counting the ideas of challenges: %w", err)
	}

	for _, r := range rows {
		out[r.ChallengeID] = int(r.Ideas)
	}

	return out, nil
}

// Draft is what a person writes of an idea.
type Draft struct {
	Title       string
	Description string
	ChallengeID *uuid.UUID
	Needs       []Need
	// Anonymous shows the nickname instead of the account's name; a guest is
	// anonymous whatever it says.
	Anonymous bool
}

// writer is who writes: the browser's guest, made on its first write, and
// the account when signed in, with the nickname used when posting anonymously.
type writer struct {
	guest    guest.Guest
	account  *uuid.UUID
	nickname string
	cookies  []http.Cookie
}

func (s *Service) writerOf(ctx context.Context, anonymous bool) (writer, error) {
	g, cookies, err := s.guests.Ensure(ctx)
	if err != nil {
		return writer{}, err
	}

	w := writer{guest: g, nickname: g.Nickname, cookies: cookies}
	if c, ok := platform.CallerFrom(ctx); ok {
		w.account = &c.AccountID

		if anonymous {
			nick, _, err := s.guests.EnsureNickname(ctx)
			if err != nil {
				return writer{}, err
			}

			w.nickname = nick
		}
	}

	return w, nil
}

// Create posts an idea and returns it with the cookie of a guest made for it.
func (s *Service) Create(ctx context.Context, d Draft) (Idea, []http.Cookie, error) {
	d, err := d.normalize()
	if err != nil {
		return Idea{}, nil, err
	}

	if d.ChallengeID != nil {
		if err := s.challenges.CheckOpen(ctx, *d.ChallengeID); err != nil {
			return Idea{}, nil, err
		}
	}

	if err := s.ideasByNetwork.TakeFor(ctx); err != nil {
		return Idea{}, nil, err
	}

	w, err := s.writerOf(ctx, d.Anonymous)
	if err != nil {
		return Idea{}, nil, err
	}

	needsJSON, err := json.Marshal(d.Needs)
	if err != nil {
		return Idea{}, nil, fmt.Errorf("writing the needs: %w", err)
	}

	id, err := s.queries.InsertIdea(ctx, db.InsertIdeaParams{
		Title: d.Title, Description: d.Description, ChallengeID: nullable(d.ChallengeID), Needs: needsJSON,
		AuthorAccountID: nullable(w.account), AuthorGuestID: w.guest.ID,
		Anonymous: d.Anonymous || w.account == nil, AuthorNickname: w.nickname,
	})
	if err != nil {
		return Idea{}, nil, fmt.Errorf("posting the idea: %w", err)
	}

	s.logger.InfoContext(ctx, "idea posted",
		slog.String("event", "idea.idea.posted"),
		slog.String("idea_id", id.String()),
	)

	i, err := s.Get(ctx, id)

	return i, w.cookies, err
}

// normalize trims the draft and checks its bounds and its words.
func (d Draft) normalize() (Draft, error) {
	d.Title = strings.TrimSpace(d.Title)
	d.Description = strings.TrimSpace(d.Description)

	needs, err := normalizeNeeds(d.Needs)
	if err != nil {
		return Draft{}, err
	}

	d.Needs = needs

	if d.Title == "" || utf8.RuneCountInString(d.Title) > maxTitleRunes || utf8.RuneCountInString(d.Description) > maxBodyRunes {
		return Draft{}, ErrInvalid
	}

	texts := []string{d.Title, d.Description}
	for _, n := range needs {
		texts = append(texts, n.Text)
	}

	return d, checkContent(texts...)
}

// likeEscaper writes the search so ILIKE takes its % and _ as they are.
var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

func normalizeNeeds(in []Need) ([]Need, error) {
	if len(in) > maxNeeds {
		return nil, ErrInvalid
	}

	out := make([]Need, 0, len(in))

	for _, n := range in {
		n.Text = strings.TrimSpace(n.Text)
		if n.Text == "" || utf8.RuneCountInString(n.Text) > maxNeedRunes || !isNeedKind(n.Kind) {
			return nil, ErrInvalid
		}

		out = append(out, n)
	}

	return out, nil
}

func isNeedKind(k string) bool {
	return slices.Contains(needKinds, k)
}

func nullable(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}

	return uuid.NullUUID{UUID: *id, Valid: true}
}

// A cursor is the offset of the next page, opaque to the client; the feed is
// paged by offset as Quackback's (post.public.ts), since its trending order
// moves with time.
func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func decodeCursor(cursor string) (int, error) {
	if cursor == "" {
		return 0, nil
	}

	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, ErrCursorInvalid
	}

	n, err := strconv.Atoi(string(raw))
	if err != nil || n < 0 || n > 100_000 {
		return 0, ErrCursorInvalid
	}

	return n, nil
}
