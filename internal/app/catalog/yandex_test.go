package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

type fakeYandexRepo struct {
	Repository
	link string
}

func (f *fakeYandexRepo) SetYandexReviewsURL(_ context.Context, _, _ int64, link string) error {
	f.link = link
	return nil
}

func TestSetYandexReviewsURL(t *testing.T) {
	tests := []struct {
		name   string
		userID int64
		place  int64
		link   string
		want   string
		err    error
	}{
		{name: "вкладка отзывов", userID: 7, place: 1, link: "https://yandex.ru/maps/org/shawarma/123456789/reviews/", want: "https://yandex.ru/maps/org/shawarma/123456789/reviews/"},
		{name: "без слеша в конце", userID: 7, place: 1, link: "https://yandex.com.ge/maps/org/shawarma/123456789/reviews", want: "https://yandex.com.ge/maps/org/shawarma/123456789/reviews/"},
		{name: "удаление ссылки", userID: 7, place: 1, link: " - ", want: ""},
		{name: "отбрасывает query", userID: 7, place: 1, link: "https://yandex.ru/maps/org/shawarma/123456789/reviews/?utm_source=evil", want: "https://yandex.ru/maps/org/shawarma/123456789/reviews/"},
		{name: "отбрасывает fragment", userID: 7, place: 1, link: "https://yandex.ru/maps/org/shawarma/123456789/reviews/#frag", want: "https://yandex.ru/maps/org/shawarma/123456789/reviews/"},
		{name: "приводит хост к нижнему регистру", userID: 7, place: 1, link: "https://YANDEX.RU/maps/org/shawarma/123456789/reviews/", want: "https://yandex.ru/maps/org/shawarma/123456789/reviews/"},
		{name: "пустая строка не очищает", userID: 7, place: 1, link: "", err: domain.ErrYandexReviewsURL},
		{name: "порт в хосте", userID: 7, place: 1, link: "https://yandex.ru:443/maps/org/shawarma/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "нулевой id филиала", userID: 7, place: 1, link: "https://yandex.ru/maps/org/shawarma/0/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "кириллический слаг кодируется", userID: 7, place: 1, link: "https://yandex.ru/maps/org/шаурма/123456789/reviews/", want: "https://yandex.ru/maps/org/%D1%88%D0%B0%D1%83%D1%80%D0%BC%D0%B0/123456789/reviews/"},
		{name: "готовый percent-encoding сохраняется", userID: 7, place: 1, link: "https://yandex.ru/maps/org/%D1%88%D0%B0%D1%83%D1%80%D0%BC%D0%B0/123456789/reviews/", want: "https://yandex.ru/maps/org/%D1%88%D0%B0%D1%83%D1%80%D0%BC%D0%B0/123456789/reviews/"},
		{name: "закодированный слеш в слаге", userID: 7, place: 1, link: "https://yandex.ru/maps/org/a%2Fb/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "закодированный вопрос в слаге", userID: 7, place: 1, link: "https://yandex.ru/maps/org/a%3Fb/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "битый percent-encoding", userID: 7, place: 1, link: "https://yandex.ru/maps/org/a%ZZ/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "домен Казахстана", userID: 7, place: 1, link: "https://yandex.kz/maps/org/shawarma/123456789/reviews/", want: "https://yandex.kz/maps/org/shawarma/123456789/reviews/"},
		{name: "домен Беларуси", userID: 7, place: 1, link: "https://yandex.by/maps/org/shawarma/123456789/reviews/", want: "https://yandex.by/maps/org/shawarma/123456789/reviews/"},
		{name: "домен Узбекистана", userID: 7, place: 1, link: "https://yandex.uz/maps/org/shawarma/123456789/reviews/", want: "https://yandex.uz/maps/org/shawarma/123456789/reviews/"},
		{name: "поддомен карт отклоняется", userID: 7, place: 1, link: "https://maps.yandex.ru/maps/org/shawarma/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "карточка без отзывов", userID: 7, place: 1, link: "https://yandex.ru/maps/org/shawarma/123456789/", err: domain.ErrYandexReviewsURL},
		{name: "короткая ссылка", userID: 7, place: 1, link: "https://yandex.ru/maps/-/CDabcdef", err: domain.ErrYandexReviewsURL},
		{name: "чужой домен", userID: 7, place: 1, link: "https://evil.example/maps/org/shawarma/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "http вместо https", userID: 7, place: 1, link: "http://yandex.ru/maps/org/shawarma/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "логин в ссылке", userID: 7, place: 1, link: "https://user@yandex.ru/maps/org/shawarma/123456789/reviews/", err: domain.ErrYandexReviewsURL},
		{name: "нулевой автор", userID: 0, place: 1, link: "-", err: domain.ErrValidation},
		{name: "нулевое заведение", userID: 7, place: 0, link: "-", err: domain.ErrValidation},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeYandexRepo{link: "прежняя"}
			err := New(repo).SetYandexReviewsURL(context.Background(), tt.userID, tt.place, tt.link)
			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("ошибка %v, ожидалась %v", err, tt.err)
				}
				if repo.link != "прежняя" {
					t.Fatalf("ссылка изменена на %q", repo.link)
				}
				return
			}
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if repo.link != tt.want {
				t.Fatalf("сохранено %q, ожидалось %q", repo.link, tt.want)
			}
		})
	}
}
