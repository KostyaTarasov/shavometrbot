package user

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type fakeRepo struct {
	saved  []domain.User
	source string
}

func (f *fakeRepo) UpsertUser(_ context.Context, u domain.User, source string, _ time.Time) error {
	f.saved = append(f.saved, u)
	f.source = source
	return nil
}

func TestRegisterRejectsEmptyID(t *testing.T) {
	repo := &fakeRepo{}
	err := New(repo).Register(context.Background(), domain.User{}, "")
	if !errors.Is(err, domain.ErrValidation) || len(repo.saved) != 0 {
		t.Fatalf("ожидалась ошибка валидации без сохранения, получено %v, %d", err, len(repo.saved))
	}
}

func TestRegisterTrimsAndClipsNames(t *testing.T) {
	repo := &fakeRepo{}
	long := strings.Repeat("ш", maxNameLen+10)
	if err := New(repo).Register(context.Background(), domain.User{ID: 1, Username: " kostya ", FirstName: long}, ""); err != nil {
		t.Fatal(err)
	}
	got := repo.saved[0]
	if got.Username != "kostya" || utf8.RuneCountInString(got.FirstName) != maxNameLen || !utf8.ValidString(got.FirstName) {
		t.Fatalf("неожиданный пользователь %+v", got)
	}
}

func TestRegisterSource(t *testing.T) {
	for _, tc := range []struct{ payload, want string }{
		{"src_tbilisi-1", "tbilisi-1"},
		{"src_" + strings.Repeat("a", 32), strings.Repeat("a", 32)},
		{"src_" + strings.Repeat("a", 33), ""},
		{"src_", ""},
		{"src_test <b>", ""},
		{"other_campaign", ""},
		{"", ""},
	} {
		t.Run(tc.payload, func(t *testing.T) {
			repo := &fakeRepo{}
			if err := New(repo).Register(t.Context(), domain.User{ID: 1}, tc.payload); err != nil {
				t.Fatal(err)
			}
			if repo.source != tc.want {
				t.Errorf("источник: %q, ожидался %q", repo.source, tc.want)
			}
		})
	}
}
