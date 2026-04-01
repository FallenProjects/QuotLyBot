package commands

import (
	"fmt"
	"quotLy/internal/quote"
	"strings"

	"github.com/AshokShau/gotdbot"
)

func qbHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage
	if m == nil {
		return nil
	}

	text := m.Text()
	parts := strings.Fields(text)
	var args []string
	if len(parts) > 1 {
		args = parts[1:]
	}

	if len(args) == 0 {
		_, err := m.ReplyText(c, "Please specify an emoji style. Usage: /qb apple, google, twitter, joypixels, blob", nil)
		return err
	}

	style := strings.ToLower(args[0])
	validStyles := map[string]bool{
		"apple":     true,
		"google":    true,
		"twitter":   true,
		"joypixels": true,
		"blob":      true,
	}

	if !validStyles[style] {
		_, err := m.ReplyText(c, "Invalid style. Available styles: apple, google, twitter, joypixels, blob", nil)
		return err
	}

	quote.SetEmojiStyle(m.SenderID(), style)
	_, err := m.ReplyText(c, fmt.Sprintf("Emoji style set to <b>%s</b> for this session.", style), &gotdbot.SendTextMessageOpts{ParseMode: "HTML"})
	return err
}
