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

type fakeRepo struct{ saved []domain.User }

func (f *fakeRepo) UpsertUser(_ context.Context, u domain.User, _ time.Time) error {
	f.saved = append(f.saved, u)
	return nil
}

func TestRegisterRejectsEmptyID(t *testing.T) {
	repo := &fakeRepo{}
	err := New(repo).Register(context.Background(), domain.User{})
	if !errors.Is(err, domain.ErrValidation) || len(repo.saved) != 0 {
		t.Fatalf("ожидалась ошибка валидации без сохранения, получено %v, %d", err, len(repo.saved))
	}
}

func TestRegisterTrimsAndClipsNames(t *testing.T) {
	repo := &fakeRepo{}
	long := strings.Repeat("ш", maxNameLen+10)
	if err := New(repo).Register(context.Background(), domain.User{ID: 1, Username: " kostya ", FirstName: long}); err != nil {
		t.Fatal(err)
	}
	got := repo.saved[0]
	if got.Username != "kostya" || utf8.RuneCountInString(got.FirstName) != maxNameLen || !utf8.ValidString(got.FirstName) {
		t.Fatalf("неожиданный пользователь %+v", got)
	}
}
