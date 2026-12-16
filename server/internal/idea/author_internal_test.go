package idea

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/kl3inIT/tech-fast-track/server/internal/identity"
)

func TestAuthorOfNamedMember(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	accounts := map[uuid.UUID]identity.Account{
		id: {ID: id, Email: "lan.nguyen@mail.example.com"},
	}
	account := uuid.NullUUID{UUID: id, Valid: true}

	t.Run("empty display name shows the email local part", func(t *testing.T) {
		t.Parallel()

		got := authorOf(account, false, "", accounts)
		want := Author{Kind: authorKindMember, Name: "lan.nguyen"}

		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}

		if strings.Contains(got.Name, "@") {
			t.Fatalf("name %q holds an @", got.Name)
		}
	})

	t.Run("display name wins", func(t *testing.T) {
		t.Parallel()

		named := map[uuid.UUID]identity.Account{id: {ID: id, Email: "lan@example.com", DisplayName: "Lan", Team: "A"}}
		got := authorOf(account, false, "", named)
		want := Author{Kind: authorKindMember, Name: "Lan", Team: "A"}

		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("anonymous keeps its nickname", func(t *testing.T) {
		t.Parallel()

		got := authorOf(account, true, "Cú đêm", accounts)
		want := Author{Kind: authorKindNick, Name: "Cú đêm"}

		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("empty display name keeps the team", func(t *testing.T) {
		t.Parallel()

		teamed := map[uuid.UUID]identity.Account{id: {ID: id, Email: "lan.nguyen@mail.example.com", Team: "Nhóm Dữ liệu"}}
		got := authorOf(account, false, "", teamed)
		want := Author{Kind: authorKindMember, Name: "lan.nguyen", Team: "Nhóm Dữ liệu"}

		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("a guest shows its nickname as a guest", func(t *testing.T) {
		t.Parallel()

		got := authorOf(uuid.NullUUID{}, false, "Minh Anh", accounts)
		want := Author{Kind: authorKindNick, Name: "Minh Anh", Guest: true}

		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})
}
