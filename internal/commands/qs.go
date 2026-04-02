package commands

import (
	"fmt"
	"math/rand"
	"strings"

	"quotLy/internal/utils"

	"github.com/AshokShau/gotdbot"
)

const (
	maxStickersPerPack = 120
	packPrefix         = "pack"
)

var defaultEmojis = []string{"👍", "❤️", "😂", "🔥", "💯", "🎉", "😎", "🤔", "🙌", "✨"}

func qsHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage

	if err := validateQsRequest(c, m); err != nil {
		_, _ = m.ReplyText(c, err.Error(), nil)
		return nil
	}

	repliedMsg, err := m.GetRepliedMessage(c)
	if err != nil || repliedMsg == nil {
		_, _ = m.ReplyText(c, "Could not get the replied message.", nil)
		return nil
	}

	sticker, ok := repliedMsg.Content.(*gotdbot.MessageSticker)
	if !ok {
		_, _ = m.ReplyText(c, "Please reply to a sticker.", nil)
		return nil
	}

	emoji := resolveEmoji(strings.Fields(m.Text()), sticker.Sticker.Emoji)
	botUsername, err := getBotUsername(c)
	if err != nil {
		_, _ = m.ReplyText(c, err.Error(), nil)
		return nil
	}

	inputSticker := gotdbot.InputSticker{
		Sticker: gotdbot.InputFileRemote{Id: sticker.Sticker.Sticker.Remote.Id},
		Emojis:  emoji,
		Format:  sticker.Sticker.Format,
	}

	return handleStickerPack(c, m, inputSticker, botUsername)
}

// validateQsRequest checks group membership, admin status, and reply presence.
func validateQsRequest(c *gotdbot.Client, m *gotdbot.Message) error {
	if m.IsPrivate() {
		return fmt.Errorf("this command can only be used in groups")
	}
	if !utils.Admins.IsAdmin(c, m.ChatID(), m.SenderID()) {
		return fmt.Errorf("only admins can use this command")
	}
	if m.ReplyToMessageID() == 0 {
		return fmt.Errorf("please reply to a sticker")
	}
	return nil
}

// resolveEmoji picks emoji from args, the sticker's own emoji, or a random default.
func resolveEmoji(args []string, stickerEmoji string) string {
	if len(args) > 1 {
		return args[1]
	}
	if stickerEmoji != "" {
		return stickerEmoji
	}
	return defaultEmojis[rand.Intn(len(defaultEmojis))]
}

// getBotUsername returns the bot's active username or an error.
func getBotUsername(c *gotdbot.Client) (string, error) {
	me := c.Me
	if me.Usernames != nil && len(me.Usernames.ActiveUsernames) > 0 {
		return me.Usernames.ActiveUsernames[0], nil
	}
	return "", fmt.Errorf("bot must have a username to create sticker packs")
}

// buildPackName constructs the sticker pack short name for a given index.
func buildPackName(cleanChatID, botUsername string, index int) string {
	if index == 1 {
		return fmt.Sprintf("%s_%s_by_%s", packPrefix, cleanChatID, botUsername)
	}
	return fmt.Sprintf("%s_%d_%s_by_%s", packPrefix, index, cleanChatID, botUsername)
}

// handleStickerPack finds an available pack slot and adds or creates a pack.
func handleStickerPack(c *gotdbot.Client, m *gotdbot.Message, sticker gotdbot.InputSticker, botUsername string) error {
	cleanChatID := strings.ReplaceAll(fmt.Sprintf("%d", m.ChatID()), "-", "")

	for index := 1; ; index++ {
		packName := buildPackName(cleanChatID, botUsername, index)

		stickerSet, err := c.SearchStickerSet(packName, &gotdbot.SearchStickerSetOpts{})
		if err != nil || stickerSet == nil {
			return createStickerPack(c, m, sticker, packName, botUsername, index)
		}

		if len(stickerSet.Stickers) < maxStickersPerPack {
			return addStickerToPack(c, m, sticker, packName, botUsername)
		}
	}
}

// createStickerPack creates a brand-new sticker set and notifies the user.
func createStickerPack(c *gotdbot.Client, m *gotdbot.Message, sticker gotdbot.InputSticker, packName, botUsername string, index int) error {
	chat, err := c.GetChat(m.ChatId)
	if err != nil {
		_, _ = m.ReplyText(c, err.Error(), nil)
		return err
	}

	title := fmt.Sprintf("%s Pack %d by @%s", chat.Title, index, botUsername)
	_, err = c.CreateNewStickerSet(
		packName,
		gotdbot.StickerTypeRegular{},
		[]gotdbot.InputSticker{sticker},
		title,
		m.SenderID(),
		&gotdbot.CreateNewStickerSetOpts{},
	)

	if err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("Failed to create sticker pack: %v", err), nil)
		return nil
	}

	_, _ = m.ReplyText(c, fmt.Sprintf(`Successfully created new <a href="https://t.me/addstickers/%s">Pack</a>`, packName), &gotdbot.SendTextMessageOpts{
		ParseMode:             gotdbot.ParseModeHTML,
		DisableWebPagePreview: true,
	})
	return nil
}

// addStickerToPack appends a sticker to an existing set and notifies the user.
func addStickerToPack(c *gotdbot.Client, m *gotdbot.Message, sticker gotdbot.InputSticker, packName, botUsername string) error {
	err := c.AddStickerToSet(packName, &sticker, c.Me.Id)
	if err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("Failed to add sticker to pack: %v", err), nil)
		return nil
	}

	_, _ = m.ReplyText(c,
		fmt.Sprintf(`Successfully added to your <a href="https://t.me/addstickers/%s">Pack</a>`, packName),
		&gotdbot.SendTextMessageOpts{
			ParseMode:             gotdbot.ParseModeHTML,
			DisableWebPagePreview: true,
		},
	)
	return nil
}
