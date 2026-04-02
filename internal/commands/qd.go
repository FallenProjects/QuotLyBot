package commands

import (
	"fmt"

	"github.com/AshokShau/gotdbot"
	"quotLy/internal/utils"
)

func qdHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage
	if m == nil {
		return nil
	}

	if m.IsPrivate() {
		_, _ = m.ReplyText(c, "This command can only be used in groups.", nil)
		return nil
	}

	if !utils.Admins.IsAdmin(c, m.ChatID(), m.SenderID()) {
		_, _ = m.ReplyText(c, "Only admins can use this command.", nil)
		return nil
	}

	if m.ReplyToMessageID() == 0 {
		_, _ = m.ReplyText(c, "Please reply to a sticker.", nil)
		return nil
	}

	repliedMsg, err := m.GetRepliedMessage(c)
	if err != nil || repliedMsg == nil {
		_, _ = m.ReplyText(c, "Could not get the replied message.", nil)
		return nil
	}

	var inputSticker gotdbot.InputFile

	switch content := repliedMsg.Content.(type) {
	case *gotdbot.MessageSticker:
		inputSticker = gotdbot.InputFileRemote{Id: content.Sticker.Sticker.Remote.Id}
	default:
		_, _ = m.ReplyText(c, "Please reply to a sticker.", nil)
		return nil
	}

	err = c.RemoveStickerFromSet(inputSticker)
	if err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("Failed to remove sticker: %v", err), nil)
		return nil
	}

	_, _ = m.ReplyText(c, "Sticker removed from the pack.", nil)
	return nil
}
