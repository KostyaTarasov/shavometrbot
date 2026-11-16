package catalog

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/KostyaTarasov/shavometrbot/internal/domain"
)

var yandexReviewsPath = regexp.MustCompile(`^/maps/org/(?:[a-zA-Z0-9_-]|%[89A-Fa-f][0-9A-Fa-f]){1,300}/[1-9][0-9]{0,19}/reviews/?$`)

func (s *Service) SetYandexReviewsURL(ctx context.Context, userID, placeID int64, link string) error {
	if userID <= 0 || placeID <= 0 {
		return fmt.Errorf("%w: некорректное заведение", domain.ErrValidation)
	}
	link = strings.TrimSpace(link)
	if link == "-" {
		link = ""
	} else {
		parsed, err := url.Parse(link)
		if err != nil || parsed.Scheme != "https" || parsed.User != nil || !yandexReviewsPath.MatchString(parsed.EscapedPath()) {
			return domain.ValidationError(domain.ErrYandexReviewsURL)
		}
		host := strings.ToLower(parsed.Host)
		switch host {
		case "yandex.ru", "yandex.com", "yandex.com.ge", "yandex.kz", "yandex.by", "yandex.uz":
			link = "https://" + host + strings.TrimSuffix(parsed.EscapedPath(), "/") + "/"
		default:
			return domain.ValidationError(domain.ErrYandexReviewsURL)
		}
	}
	if err := s.repo.SetYandexReviewsURL(ctx, userID, placeID, link); err != nil {
		return fmt.Errorf("сохранение ссылки на отзывы Яндекс Карт: %w", err)
	}
	return nil
}
