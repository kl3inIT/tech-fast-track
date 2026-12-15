package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sampleChallenge is a neutral challenge for development and screenshots.
type sampleChallenge struct {
	slug, title, description, setBy, offered string
	days                                     int
	status                                   string
}

var sampleChallenges = []sampleChallenge{
	{
		"bao-cao-tu-dong", "Tự động hoá báo cáo tuần",
		"Mỗi tuần nhiều nhóm vẫn gom số liệu bằng tay vào bảng tính. Tìm cách để báo cáo tự ra, đúng giờ.",
		"Nhóm Vận hành", "Dữ liệu thử, 2 tuần làm thử và một buổi góp ý với nhóm dùng thật", 21, "open",
	},
	{
		"tra-cuu-tai-lieu", "Tra cứu tài liệu nội bộ nhanh hơn",
		"Quy trình, biểu mẫu và câu hỏi thường gặp nằm rải rác nhiều nơi. Làm sao để ai cũng tìm được trong một phút.",
		"Nhóm Nhân sự", "Quyền đọc kho tài liệu mẫu và giờ tư vấn với người viết quy trình", 9, "open",
	},
	{
		"giam-giay-to", "Bớt giấy tờ khi nhận người mới",
		"Người mới điền cùng một thông tin vào nhiều mẫu. Gom lại thành một luồng gọn.",
		"Nhóm Hành chính", "Ngân sách làm thử nhỏ và người dùng thử", -3, "closed",
	},
}

// sampleIdea is a neutral idea; challenge is the slug of its challenge, or
// empty for "Đề tự do".
type sampleIdea struct {
	title, description, challenge, needs, nickname, status string
	votes, ageHours                                        int
}

var sampleIdeas = []sampleIdea{
	{
		"Bot gom số liệu bán hàng mỗi sáng thứ Hai", "Đọc từ các bảng tính của từng nhóm, ghép lại và gửi một bản tóm tắt. Đo bằng số giờ tiết kiệm mỗi tuần.",
		"bao-cao-tu-dong", `[{"kind":"data","text":"Bảng tính mẫu của 3 nhóm"},{"kind":"api","text":"Quyền đọc kho bảng tính"}]`,
		"🦊 Cáo Xám", "under_review", 14, 30,
	},
	{
		"Hỏi đáp quy trình bằng tiếng Việt", "Một ô hỏi đáp trả lời từ đúng tài liệu quy trình, kèm đường dẫn tới đoạn gốc.",
		"tra-cuu-tai-lieu", `[{"kind":"data","text":"Bộ tài liệu quy trình đã được duyệt"},{"kind":"people","text":"Một người viết quy trình góp ý"}]`,
		"🐼 Gấu Trúc Lam", "planned", 22, 70,
	},
	{
		"Một biểu mẫu cho người mới, điền một lần", "Thông tin người mới điền một lần rồi tự điền sang các mẫu còn lại.",
		"giam-giay-to", `[{"kind":"tools","text":"Công cụ làm biểu mẫu"},{"kind":"budget","text":"Chi phí công cụ 3 tháng"}]`,
		"🐢 Rùa Ngọc", "in_progress", 9, 200,
	},
	{
		"Nhắc lịch họp kèm tài liệu cần đọc trước", "Trước mỗi cuộc họp 30 phút, gửi nhắc kèm tài liệu liên quan.",
		"", `[{"kind":"api","text":"Quyền đọc lịch"}]`,
		"🦉 Cú Tím", "new", 5, 6,
	},
	{
		"Bảng theo dõi thiết bị cho mượn", "Ai đang mượn gì, trả khi nào, nhắc khi quá hạn.",
		"", `[{"kind":"tools","text":"Máy quét mã vạch"},{"kind":"people","text":"Một bạn làm giao diện"}]`,
		"🐝 Ong Vàng", "done", 17, 400,
	},
	{
		"Tóm tắt góp ý của khách hàng theo chủ đề", "Gom góp ý từ nhiều kênh, chia theo chủ đề và đếm số lần nhắc tới.",
		"bao-cao-tu-dong", `[{"kind":"data","text":"Góp ý đã ẩn danh của 3 tháng"}]`,
		"🐬 Cá Heo Bạc", "new", 3, 2,
	},
}

// seed adds the neutral sample challenges and ideas, for local development
// and screenshots; deploy never runs it. It does nothing when they are
// there already.
func seed(ctx context.Context, pool *pgxpool.Pool, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	sample := fs.Bool("sample", false, "add the neutral sample challenges and ideas")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if !*sample || fs.NArg() != 0 {
		return errUsage
	}

	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM challenge_challenges WHERE slug = $1)`,
			sampleChallenges[0].slug).Scan(&exists); err != nil {
			return err
		}

		if exists {
			return errAlreadySeeded
		}

		for _, c := range sampleChallenges {
			if _, err := tx.Exec(ctx, `INSERT INTO challenge_challenges (slug, title, description, set_by, offered, deadline, status)
				VALUES ($1, $2, $3, $4, $5, now() + make_interval(days => $6), $7)`,
				c.slug, c.title, c.description, c.setBy, c.offered, c.days, c.status); err != nil {
				return fmt.Errorf("adding challenge %s: %w", c.slug, err)
			}
		}

		for _, i := range sampleIdeas {
			if err := seedIdea(ctx, tx, i); err != nil {
				return err
			}
		}

		return nil
	})

	switch {
	case errors.Is(err, errAlreadySeeded):
		_, err = fmt.Fprintln(stdout, "the sample data is there already")

		return err
	case err != nil:
		return err
	}

	_, err = fmt.Fprintf(stdout, "added %d challenges and %d ideas\n", len(sampleChallenges), len(sampleIdeas))

	return err
}

var errAlreadySeeded = errors.New("already seeded")

func seedIdea(ctx context.Context, tx pgx.Tx, i sampleIdea) error {
	var guestID, ideaID string

	if err := tx.QueryRow(ctx, `INSERT INTO guest_guests (nickname) VALUES ($1) RETURNING id`, i.nickname).Scan(&guestID); err != nil {
		return fmt.Errorf("adding a guest: %w", err)
	}

	created := time.Now().Add(-time.Duration(i.ageHours) * time.Hour)

	if err := tx.QueryRow(ctx, `INSERT INTO idea_ideas
		(title, description, challenge_id, needs, status, author_guest_id, anonymous, author_nickname, vote_count, created_at)
		VALUES ($1, $2, (SELECT id FROM challenge_challenges WHERE slug = NULLIF($3, '')), $4, $5, $6, true, $7, $8, $9)
		RETURNING id`,
		i.title, i.description, i.challenge, i.needs, i.status, guestID, i.nickname, i.votes, created).Scan(&ideaID); err != nil {
		return fmt.Errorf("adding idea %q: %w", i.title, err)
	}

	// Each upvote is a guest's, so the count matches the votes kept.
	if _, err := tx.Exec(ctx, `WITH voters AS (
			INSERT INTO guest_guests (nickname) SELECT '🐰 Thỏ Trắng' FROM generate_series(1, $2) RETURNING id
		)
		INSERT INTO idea_votes (idea_id, guest_id) SELECT $1, id FROM voters`, ideaID, i.votes); err != nil {
		return fmt.Errorf("adding upvotes: %w", err)
	}

	if _, err := tx.Exec(ctx, `INSERT INTO idea_comments (idea_id, body, author_guest_id, anonymous, author_nickname, created_at)
		VALUES ($1, 'Ý này hay. Bạn đã thử với một nhóm nhỏ chưa?', $2, true, '🦁 Sư Tử Cam', $3)`,
		ideaID, guestID, created.Add(time.Hour)); err != nil {
		return fmt.Errorf("adding a comment: %w", err)
	}

	return nil
}
