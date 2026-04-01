package commands

import (
	"fmt"
	"os"
	"quotLy/internal/quote"
	"quotLy/internal/utils"
	"strconv"
	"strings"

	"github.com/AshokShau/gotdbot"
)

type quoteOptions struct {
	count        int
	asImg        bool
	bgColor      string
	includeMedia bool
	mediaCrop    bool
	showReplies  bool
	scale        float64
}

func qHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage
	if m.ReplyToMessageID() == 0 {
		_, _ = m.ReplyText(c, "Reply to a message to quote it!", nil)
		return nil
	}

	repliedMsg, err := m.GetRepliedMessage(c)
	if err != nil {
		_, _ = m.ReplyText(c, "Failed to get the replied message: "+err.Error(), nil)
		return gotdbot.EndGroups
	}

	opts := quoteOptions{
		count: 1,
		scale: 2.0,
	}

	parts := strings.Fields(m.Text())
	if len(parts) > 1 {
		for _, arg := range parts[1:] {
			switch {
			case arg == "img":
				opts.asImg = true
			case arg == "m":
				opts.includeMedia = true
			case arg == "c":
				opts.mediaCrop = true
			case arg == "r":
				opts.showReplies = true
			case strings.HasPrefix(arg, "s"):
				s, err := strconv.ParseFloat(arg[1:], 64)
				if err == nil {
					opts.scale = s
				}
			case strings.HasPrefix(arg, "#"), isNamedColor(arg), arg == "random", arg == "transparent":
				opts.bgColor = arg
				if arg == "transparent" {
					opts.bgColor = "rgba(0,0,0,0)"
				}
			default:
				n, err := strconv.Atoi(arg)
				if err == nil {
					opts.count = n
				}
			}
		}
	}

	if opts.count > 10 {
		opts.count = 10
	}

	var messagesToQuote []gotdbot.Message
	if opts.count > 1 {
		messagesToQuote = getMessagesToQuote(c, repliedMsg, opts.count)
	} else if opts.count == 1 {
		messagesToQuote = []gotdbot.Message{*repliedMsg}
	} else if opts.count < 0 {
		_, _ = m.ReplyText(c, "Negative count is not supported yet", nil)
		return gotdbot.EndGroups
	} else {
		messagesToQuote = []gotdbot.Message{*repliedMsg}
	}

	return processQuote(c, m, messagesToQuote, opts)
}

func getMessagesToQuote(c *gotdbot.Client, repliedMsg *gotdbot.Message, count int) []gotdbot.Message {
	messagesToQuote := []gotdbot.Message{*repliedMsg}

	// For private chats, GetLink doesn't work, so we rely on our cache and native GetMessages
	if repliedMsg.IsPrivate() {
		cachedIDs := utils.Cache.GetConsecutiveMessageIDs(repliedMsg.ChatID(), repliedMsg.Id, count)
		if len(cachedIDs) > 1 {
			msgs, err := c.GetMessages(repliedMsg.ChatID(), cachedIDs)
			if err == nil && msgs != nil {
				var fetchedMsgs []gotdbot.Message
				for _, msg := range msgs.Messages {
					if msg.Id != 0 {
						fetchedMsgs = append(fetchedMsgs, msg)
					}
				}
				if len(fetchedMsgs) > 1 {
					return fetchedMsgs
				}
			}
		}
		return messagesToQuote
	}

	// For supergroups/channels, try using TDLib GetMessageLinkInfo
	linkInfo, err := repliedMsg.GetLink(c)
	if err == nil && linkInfo != nil && linkInfo.Link != "" {
		url := linkInfo.Link
		parts := strings.Split(url, "/")
		if len(parts) > 0 {
			baseMsgIDStr := parts[len(parts)-1]
			baseMsgID, err := strconv.Atoi(baseMsgIDStr)
			if err == nil {
				baseURL := strings.Join(parts[:len(parts)-1], "/")

				fetchedViaLink := true
				var msgsViaLink []gotdbot.Message

				for i := 1; i < count; i++ {
					nextMsgID := baseMsgID + i
					nextUrl := fmt.Sprintf("%s/%d", baseURL, nextMsgID)

					nextMsg, err := utils.GetMessage(c, nextUrl)
					if err == nil && nextMsg != nil && nextMsg.Id != 0 {
						msgsViaLink = append(msgsViaLink, *nextMsg)
					}
				}

				messagesToQuote = append(messagesToQuote, msgsViaLink...)
				if len(messagesToQuote) > 1 || fetchedViaLink {
					return messagesToQuote
				}
			}
		}
	}

	return messagesToQuote
}

func pvtHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage
	if m == nil || m.ForwardInfo == nil || !m.IsPrivate() {
		return nil
	}

	opts := quoteOptions{
		count: 1,
		scale: 2.0,
	}

	return processQuote(c, m, []gotdbot.Message{*m}, opts)
}

func processQuote(c *gotdbot.Client, m *gotdbot.Message, messagesToQuote []gotdbot.Message, opts quoteOptions) error {
	emojiStyle := quote.GetEmojiStyle(m.SenderID())

	var apiMessages []quote.Message
	var lastSenderId int64

	botMe := c.Me
	var botUsername string
	if botMe.Usernames != nil && len(botMe.Usernames.ActiveUsernames) > 0 {
		botUsername = botMe.Usernames.ActiveUsernames[0]
	}

	for i, msg := range messagesToQuote {
		apiMsg, err := convertToAPIMessage(c, msg, opts.includeMedia, opts.mediaCrop, opts.showReplies)
		if err != nil {
			continue
		}

		var currentSenderId int64
		if msg.ForwardInfo != nil {
			origin := msg.ForwardInfo.Origin
			switch o := origin.(type) {
			case *gotdbot.MessageOriginUser:
				currentSenderId = o.SenderUserId
			case *gotdbot.MessageOriginChat:
				currentSenderId = o.SenderChatId
			case *gotdbot.MessageOriginChannel:
				currentSenderId = o.ChatId
			case *gotdbot.MessageOriginHiddenUser:
				h := 0
				for _, c := range o.SenderName {
					h = (h << 5) - h + int(c)
				}
				currentSenderId = int64(h)
			}
		} else {
			currentSenderId = msg.SenderID()
		}

		diffUser := true
		if lastSenderId != 0 && currentSenderId == lastSenderId {
			diffUser = false
		}

		avatarImage := true
		if !diffUser || (botUsername != "" && botUsername == apiMsg.From.Username && i > 0) {
			avatarImage = false
			apiMsg.From.Name = ""
			apiMsg.From.FirstName = ""
			apiMsg.From.LastName = ""
		}

		apiMsg.Avatar = avatarImage
		lastSenderId = currentSenderId

		apiMessages = append(apiMessages, apiMsg)
	}

	if len(apiMessages) == 0 {
		return gotdbot.EndGroups
	}

	req := &quote.Request{
		//BotToken:        globalConfig.Token,
		Messages:        apiMessages,
		BackgroundColor: opts.bgColor,
		Scale:           opts.scale,
		EmojiBrand:      emojiStyle,
	}

	if opts.asImg {
		req.Type = "image"
		req.Format = "png"
	} else {
		req.Format = "webp"
	}

	quoteResp, err := quote.GenerateQuote(req)
	if err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("Error generating quote: %v", err), nil)
		return gotdbot.EndGroups
	}

	imgData, err := quoteResp.DecodeImage()
	if err != nil {
		return gotdbot.EndGroups
	}

	tempFile := fmt.Sprintf("quote_%d_%d.%s", m.ChatID(), m.Id, quoteResp.Ext)
	err = os.WriteFile(tempFile, imgData, 0644)
	if err != nil {
		return err
	}
	defer os.Remove(tempFile)

	markup := &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{
				{
					Text: "👍 0",
					Type: &gotdbot.InlineKeyboardButtonTypeCallback{Data: []byte(fmt.Sprintf("v_u_%d", m.Id))},
				},
				{
					Text: "👎 0",
					Type: &gotdbot.InlineKeyboardButtonTypeCallback{Data: []byte(fmt.Sprintf("v_d_%d", m.Id))},
				},
			},
		},
	}

	if opts.asImg {
		_, err = m.ReplyPhoto(c, gotdbot.GetInputFile(tempFile), &gotdbot.SendPhotoOpts{ReplyMarkup: markup})
	} else {
		_, err = m.ReplySticker(c, gotdbot.GetInputFile(tempFile), &gotdbot.SendStickerOpts{ReplyMarkup: markup})
	}

	if err != nil {
		_, _ = m.ReplyText(c, fmt.Sprintf("failed to send quote: %v", err), nil)
		return err
	}
	return gotdbot.EndGroups
}

func isNamedColor(s string) bool {
	colors := map[string]bool{
		"red": true, "blue": true, "green": true, "yellow": true, "black": true, "white": true, "purple": true, "orange": true, "pink": true, "brown": true, "grey": true, "gray": true,
	}
	return colors[strings.ToLower(s)]
}

func getUserInfo(c *gotdbot.Client, senderId int64, name string) quote.User {
	var user quote.User
	if senderId != 0 {
		if senderId > 0 {
			u, err := c.GetUser(senderId)
			if err == nil {
				user = quote.User{
					Id:        u.Id,
					FirstName: u.FirstName,
					LastName:  u.LastName,
				}

				if u.Usernames != nil && len(u.Usernames.ActiveUsernames) > 0 {
					user.Username = u.Usernames.ActiveUsernames[0]
				}

				if user.Username != "" {
					user.Photo = &quote.Photo{URL: fmt.Sprintf("https://t.me/i/userpic/320/%s.jpg", user.Username)}
				} else if u.ProfilePhoto != nil {
					var fileId int32
					if u.ProfilePhoto.Small != nil {
						fileId = u.ProfilePhoto.Small.Id
					} else if u.ProfilePhoto.Big != nil {
						fileId = u.ProfilePhoto.Big.Id
					}

					if fileId != 0 {
						url, err := uploadAvatarToCatbox(c, fileId, fmt.Sprintf("avatar_%d.jpg", senderId))
						if err == nil && url != "" {
							user.Photo = &quote.Photo{URL: url}
						}
					}
				}
			} else {
				c.Logger.Warn("Failed to get user info", "id", senderId, "error", err)
				user = quote.User{Id: senderId, Name: "Unknown"}
			}
		} else {
			chat, err := c.GetChat(senderId)
			if err == nil {
				user = quote.User{
					Id:   chat.Id,
					Name: chat.Title,
				}
				/*
					var username string
					if chat.Type.GetType() == "chatTypeSupergroup" {
						sg, err := c.GetSupergroup(chat.Type.(*gotdbot.ChatTypeSupergroup).SupergroupId)
						if err == nil && sg.Usernames != nil && len(sg.Usernames.ActiveUsernames) > 0 {
							username = sg.Usernames.ActiveUsernames[0]
						}
					}

					if username != "" {
						user.Username = username
						user.Photo = &quote.Photo{URL: fmt.Sprintf("https://t.me/i/userpic/320/%s.jpg", username)}
					} else
				*/
				if chat.Photo != nil {
					var fileId int32
					if chat.Photo.Small != nil {
						fileId = chat.Photo.Small.Id
					} else if chat.Photo.Big != nil {
						fileId = chat.Photo.Big.Id
					}

					if fileId != 0 {
						url, err := uploadAvatarToCatbox(c, fileId, fmt.Sprintf("avatar_%d.jpg", senderId))
						if err == nil && url != "" {
							user.Photo = &quote.Photo{URL: url}
						}
					}
				}
			} else {
				c.Logger.Warn("Failed to get chat info", "id", senderId, "error", err)
				user = quote.User{Id: senderId, Name: "Unknown"}
			}
		}
	} else {
		user = quote.User{Name: name}
	}
	return user
}

func uploadAvatarToCatbox(c *gotdbot.Client, fileId int32, filename string) (string, error) {
	file, err := c.DownloadFile(fileId, 0, 0, 1, &gotdbot.DownloadFileOpts{Synchronous: true})
	if err != nil {
		return "", err
	}

	if file.Local == nil || file.Local.Path == "" {
		return "", fmt.Errorf("file path is empty")
	}

	data, err := os.ReadFile(file.Local.Path)
	if err != nil {
		return "", err
	}

	return utils.UploadToCatbox(filename, data)
}

func convertEntities(entities []gotdbot.TextEntity) []quote.Entity {
	apiEntities := make([]quote.Entity, 0, len(entities))
	for _, ent := range entities {
		apiEnt := quote.Entity{
			Offset: ent.Offset,
			Length: ent.Length,
		}
		switch t := ent.Type.(type) {
		case *gotdbot.TextEntityTypeBold:
			apiEnt.Type = "bold"
		case *gotdbot.TextEntityTypeItalic:
			apiEnt.Type = "italic"
		case *gotdbot.TextEntityTypeUnderline:
			apiEnt.Type = "underline"
		case *gotdbot.TextEntityTypeStrikethrough:
			apiEnt.Type = "strikethrough"
		case *gotdbot.TextEntityTypeCode:
			apiEnt.Type = "code"
		case *gotdbot.TextEntityTypePre:
			apiEnt.Type = "pre"
		case *gotdbot.TextEntityTypePreCode:
			apiEnt.Type = "pre_code"
		case *gotdbot.TextEntityTypeTextUrl:
			apiEnt.Type = "text_link"
			apiEnt.URL = t.Url
		case *gotdbot.TextEntityTypeMention:
			apiEnt.Type = "mention"
		case *gotdbot.TextEntityTypeHashtag:
			apiEnt.Type = "hashtag"
		case *gotdbot.TextEntityTypeBotCommand:
			apiEnt.Type = "bot_command"
		case *gotdbot.TextEntityTypeUrl:
			apiEnt.Type = "url"
		case *gotdbot.TextEntityTypeEmailAddress:
			apiEnt.Type = "email"
		case *gotdbot.TextEntityTypePhoneNumber:
			apiEnt.Type = "phone_number"
		case *gotdbot.TextEntityTypeCustomEmoji:
			apiEnt.Type = "custom_emoji"
			apiEnt.CustomEmojiId = strconv.FormatInt(t.CustomEmojiId, 10)
		case *gotdbot.TextEntityTypeSpoiler:
			apiEnt.Type = "spoiler"
		case *gotdbot.TextEntityTypeBlockQuote:
			apiEnt.Type = "blockquote"
		case *gotdbot.TextEntityTypeExpandableBlockQuote:
			apiEnt.Type = "expandable_blockquote"
		}
		if apiEnt.Type != "" {
			apiEntities = append(apiEntities, apiEnt)
		}
	}
	return apiEntities
}

func convertToAPIMessage(c *gotdbot.Client, msg gotdbot.Message, includeMedia, mediaCrop, showReplies bool) (quote.Message, error) {
	var (
		senderId int64
		name     string
	)

	if msg.ForwardInfo != nil {
		origin := msg.ForwardInfo.Origin
		switch o := origin.(type) {
		case *gotdbot.MessageOriginUser:
			senderId = o.SenderUserId
		case *gotdbot.MessageOriginChat:
			senderId = o.SenderChatId
		case *gotdbot.MessageOriginChannel:
			senderId = o.ChatId
		case *gotdbot.MessageOriginHiddenUser:
			name = o.SenderName
		}
	} else {
		senderId = msg.SenderID()
	}

	user := getUserInfo(c, senderId, name)

	apiMsg := quote.Message{
		From:   user,
		Avatar: true,
	}

	switch content := msg.Content.(type) {
	case *gotdbot.MessageText:
		apiMsg.Text = content.Text.Text
		apiMsg.Entities = convertEntities(content.Text.Entities)
	case *gotdbot.MessagePhoto:
		if content.Caption != nil {
			apiMsg.Text = content.Caption.Text
			apiMsg.Entities = convertEntities(content.Caption.Entities)
		}

		if apiMsg.Text == "" || includeMedia {
			photoFile := content.Photo.Sizes[len(content.Photo.Sizes)-1]
			apiMsg.Media = []quote.Media{{
				FileId: photoFile.Photo.Remote.Id,
				Width:  photoFile.Width,
				Height: photoFile.Height,
			}}
		}
	case *gotdbot.MessageVideo:
		if content.Caption != nil {
			apiMsg.Text = content.Caption.Text
			apiMsg.Entities = convertEntities(content.Caption.Entities)
		}
		if includeMedia || apiMsg.Text == "" {
			if content.Video != nil && content.Video.Thumbnail != nil {
				apiMsg.Media = []quote.Media{{
					FileId: content.Video.Thumbnail.File.Remote.Id,
					Width:  content.Video.Thumbnail.Width,
					Height: content.Video.Thumbnail.Height,
				}}
			} else {
				apiMsg.Media = []quote.Media{{
					FileId: content.Video.Video.Remote.Id,
					Width:  content.Video.Width,
					Height: content.Video.Height,
				}}
			}
		}
	case *gotdbot.MessageSticker:
		if content.Sticker != nil && content.Sticker.Thumbnail != nil {
			apiMsg.Media = []quote.Media{{
				FileId: content.Sticker.Thumbnail.File.Remote.Id,
				Width:  content.Sticker.Thumbnail.Width,
				Height: content.Sticker.Thumbnail.Height,
			}}
		} else {
			apiMsg.Media = []quote.Media{{
				FileId: content.Sticker.Sticker.Remote.Id,
				Width:  content.Sticker.Width,
				Height: content.Sticker.Height,
			}}
		}
		apiMsg.MediaType = "sticker"
	case *gotdbot.MessageAnimation:
		if content.Caption != nil {
			apiMsg.Text = content.Caption.Text
			apiMsg.Entities = convertEntities(content.Caption.Entities)
		}
		if includeMedia || apiMsg.Text == "" {
			if content.Animation != nil && content.Animation.Thumbnail != nil {
				apiMsg.Media = []quote.Media{{
					FileId: content.Animation.Thumbnail.File.Remote.Id,
					Width:  content.Animation.Thumbnail.Width,
					Height: content.Animation.Thumbnail.Height,
				}}
			} else {
				apiMsg.Media = []quote.Media{{
					FileId: content.Animation.Animation.Remote.Id,
					Width:  content.Animation.Width,
					Height: content.Animation.Height,
				}}
			}
		}
	default:
		c.Logger.Info("Unknown message type", "type", content.GetType())
	}

	if apiMsg.Text == "" && apiMsg.Media == nil {
		apiMsg.Text = "Unsupported message:"
		apiMsg.Entities = []quote.Entity{
			{
				Type:   "italic",
				Offset: 0,
				Length: int32(len(apiMsg.Text)),
			},
		}
	}

	if mediaCrop {
		apiMsg.MediaCrop = true
	}

	if showReplies && msg.ReplyToMessageID() != 0 {
		reply, err := msg.GetRepliedMessage(c)
		if err == nil {
			replySenderId := reply.SenderID()
			replyUser := getUserInfo(c, replySenderId, "")

			replyText := ""
			var replyEntities []quote.Entity
			switch rc := reply.Content.(type) {
			case *gotdbot.MessageText:
				replyText = rc.Text.Text
				replyEntities = convertEntities(rc.Text.Entities)
			case *gotdbot.MessagePhoto:
				if rc.Caption != nil {
					replyText = rc.Caption.Text
					replyEntities = convertEntities(rc.Caption.Entities)
				} else {
					replyText = "Photo"
				}
			case *gotdbot.MessageVideo:
				if rc.Caption != nil {
					replyText = rc.Caption.Text
					replyEntities = convertEntities(rc.Caption.Entities)
				} else {
					replyText = "Video"
				}
			case *gotdbot.MessageSticker:
				replyText = "Sticker"
			default:
				replyText = "Media"
			}

			displayName := replyUser.FirstName
			if displayName == "" {
				displayName = replyUser.Name
			}

			apiMsg.ReplyMessage = &quote.ReplyMessage{
				Name:     displayName,
				Text:     replyText,
				Entities: replyEntities,
				ChatId:   reply.ChatID(),
			}
		}
	}

	return apiMsg, nil
}
