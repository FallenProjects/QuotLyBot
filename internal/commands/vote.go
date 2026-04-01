package commands

import (
	"fmt"
	"quotLy/internal/quote"
	"strconv"
	"strings"

	"github.com/AshokShau/gotdbot"
)

func voteHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	u := ctx.Update.UpdateNewCallbackQuery
	if u == nil {
		return nil
	}

	data := u.DataString()
	parts := strings.Split(data, "_")
	if len(parts) != 3 {
		return nil
	}

	isUp := parts[1] == "u"
	messageId, _ := strconv.ParseInt(parts[2], 10, 64)

	uniqueId := fmt.Sprintf("%d_%d", u.ChatId, messageId)
	ups, downs, changed := quote.RegisterVote(uniqueId, u.SenderUserId, isUp)

	if !changed {
		return u.Answer(c, 0, true, "You already voted!", "")
	}

	markup := &gotdbot.ReplyMarkupInlineKeyboard{
		Rows: [][]gotdbot.InlineKeyboardButton{
			{
				{
					Text: fmt.Sprintf("👍 %d", ups),
					Type: &gotdbot.InlineKeyboardButtonTypeCallback{Data: []byte(fmt.Sprintf("v_u_%d", messageId))},
				},
				{
					Text: fmt.Sprintf("👎 %d", downs),
					Type: &gotdbot.InlineKeyboardButtonTypeCallback{Data: []byte(fmt.Sprintf("v_d_%d", messageId))},
				},
			},
		},
	}

	_, err := u.EditMessageReplyMarkup(c, markup)
	if err != nil {
		return err
	}

	return u.Answer(c, 0, false, "Vote registered!", "")
}
