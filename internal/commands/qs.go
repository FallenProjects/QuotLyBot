package commands

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"regexp"
	"strings"

	"quotLy/internal/utils"

	"github.com/AshokShau/gotdbot"
	"github.com/disintegration/imaging"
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

	var inputFile gotdbot.InputFile
	var stickerFormat gotdbot.StickerFormat
	var stickerEmoji string

	switch content := repliedMsg.Content.(type) {
	case *gotdbot.MessageSticker:
		inputFile = gotdbot.InputFileRemote{Id: content.Sticker.Sticker.Remote.Id}
		stickerFormat = content.Sticker.Format
		stickerEmoji = content.Sticker.Emoji
	case *gotdbot.MessagePhoto:
		if len(content.Photo.Sizes) == 0 {
			_, _ = m.ReplyText(c, "Photo has no sizes.", nil)
			return nil
		}

		largestSize := content.Photo.Sizes[len(content.Photo.Sizes)-1]
		fileId := largestSize.Photo.Id
		file, err := c.DownloadFile(fileId, 0, 0, 1, &gotdbot.DownloadFileOpts{Synchronous: true})
		if err != nil {
			_, _ = m.ReplyText(c, fmt.Sprintf("Failed to download photo: %v", err), nil)
			return nil
		}

		if file.Local == nil || file.Local.Path == "" {
			_, _ = m.ReplyText(c, "Downloaded file path is empty", nil)
			return nil
		}

		pngPath, err := convertToPng(file.Local.Path)
		if err != nil {
			_, _ = m.ReplyText(c, fmt.Sprintf("Failed to convert photo to png: %v", err), nil)
			return nil
		}
		defer os.Remove(pngPath)

		inputFile = gotdbot.InputFileLocal{Path: pngPath}
		stickerFormat = gotdbot.StickerFormatWebp{}
	default:
		_, _ = m.ReplyText(c, "Please reply to a sticker or photo.", nil)
		return nil
	}

	emoji := resolveEmoji(m.Text(), stickerEmoji)
	botUsername, err := getBotUsername(c)
	if err != nil {
		_, _ = m.ReplyText(c, err.Error(), nil)
		return nil
	}

	inputSticker := gotdbot.InputSticker{
		Sticker: inputFile,
		Emojis:  emoji,
		Format:  stickerFormat,
	}

	return handleStickerPack(c, m, inputSticker, botUsername)
}

// convertToPng reads an image file, resizes it to fit within 512x512, converts it to PNG, and returns the new file path.
func convertToPng(inputPath string) (string, error) {
	inFile, err := os.Open(inputPath)
	if err != nil {
		return "", err
	}
	defer inFile.Close()

	img, _, err := image.Decode(inFile)
	if err != nil {
		return "", err
	}

	resizedImg := imaging.Fit(img, 512, 512, imaging.Lanczos)

	outputPath := inputPath + ".png"
	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if err := png.Encode(outFile, resizedImg); err != nil {
		return "", err
	}

	return outputPath, nil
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
		return fmt.Errorf("please reply to a sticker or photo")
	}
	return nil
}

// resolveEmoji picks emoji from the command text, the sticker's own emoji, or a random default.
func resolveEmoji(text, stickerEmoji string) string {
	reEmoji := regexp.MustCompile(`[\x{1F600}-\x{1F64F}]|[\x{2694}-\x{2697}]|[\x{2702}-\x{27B0}]|[\x{1F926}-\x{1F937}]|[\x{1F300}-\x{1F5FF}]|[\x{1F680}-\x{1F6FF}]|[\x{2600}-\x{26FF}]`)

	emojis := reEmoji.FindAllString(text, -1)
	if len(emojis) > 0 {
		if len(emojis) > 20 {
			emojis = emojis[:20]
		}
		return strings.Join(emojis, "")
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
