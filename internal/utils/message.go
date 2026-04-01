package utils

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

// GetMessage retrieves a Telegram message by its URL using GetMessageLinkInfo.
func GetMessage(client *td.Client, url string) (*td.Message, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, errors.New("url must not be empty")
	}

	info, err := client.GetMessageLinkInfo(url)
	if err != nil {
		slog.Info("failed to get message link info", "url", url, "error", err)
		return nil, fmt.Errorf("get message link info: %w", err)
	}

	if info.Message != nil {
		return info.Message, nil
	}
	return nil, fmt.Errorf("failed to get message link info: message is nil")
}
