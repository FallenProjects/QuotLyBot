package commands

import "github.com/AshokShau/gotdbot"

func startHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {

	text := `Welcome to <b>QuotLyBot</b>! 🚀

Transform messages into stunning quote stickers!

Join @FallenProjects for more cool bots and updates.`

	_, err := ctx.EffectiveMessage.ReplyText(c, text, &gotdbot.SendTextMessageOpts{
		ParseMode: "HTML",
	})
	if err != nil {
		return err
	}
	return gotdbot.EndGroups
}

func helpHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	return gotdbot.EndGroups
}
