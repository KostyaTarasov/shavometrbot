package telegrammedia

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const maxFileBytes int64 = 10 << 20

type Media struct {
	bot    *bot.Bot
	client *http.Client
}

func New(b *bot.Bot) *Media {
	return &Media{bot: b, client: &http.Client{Timeout: 10 * time.Second}}
}

func (m *Media) Upload(ctx context.Context, userID int64, filename string, data []byte) (string, error) {
	if userID <= 0 {
		return "", errors.New("некорректный пользователь")
	}
	if len(data) == 0 {
		return "", errors.New("пустое фото")
	}
	msg, err := m.bot.SendPhoto(ctx, &bot.SendPhotoParams{
		ChatID:              userID,
		Photo:               &models.InputFileUpload{Filename: filename, Data: bytes.NewReader(data)},
		DisableNotification: true,
	})
	if err != nil {
		return "", fmt.Errorf("отправка фото в Telegram: %w", err)
	}
	if len(msg.Photo) == 0 {
		return "", errors.New("telegram не вернул фото")
	}
	return msg.Photo[len(msg.Photo)-1].FileID, nil
}

func (m *Media) Bytes(ctx context.Context, fileID string) ([]byte, string, error) {
	if strings.TrimSpace(fileID) == "" {
		return nil, "", errors.New("пустой идентификатор файла")
	}
	file, err := m.bot.GetFile(ctx, &bot.GetFileParams{FileID: fileID})
	if err != nil {
		return nil, "", fmt.Errorf("получение файла из Telegram: %w", err)
	}
	if file == nil || file.FilePath == "" {
		return nil, "", errors.New("telegram не вернул путь к файлу")
	}
	if file.FileSize > maxFileBytes {
		return nil, "", errors.New("файл больше допустимого размера")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.bot.FileDownloadLink(file), nil)
	if err != nil {
		return nil, "", fmt.Errorf("создание запроса к файлу: %w", err)
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("скачивание файла из Telegram: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("скачивание файла из Telegram: статус %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFileBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("чтение файла из Telegram: %w", err)
	}
	if int64(len(data)) > maxFileBytes {
		return nil, "", errors.New("файл больше допустимого размера")
	}
	contentType := sniffImageType(data)
	if contentType == "" {
		return nil, "", errors.New("некорректный тип файла")
	}
	return data, contentType, nil
}

func sniffImageType(data []byte) string {
	switch {
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n":
		return "image/png"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	default:
		return ""
	}
}
