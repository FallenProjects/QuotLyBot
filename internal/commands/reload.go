package commands

import (
	"fmt"
	"time"

	"github.com/AshokShau/gotdbot"
	"quotLy/internal/utils"
)

var reloadCooldown = 10 * time.Minute

func reloadHandler(c *gotdbot.Client, ctx *gotdbot.Context) error {
	m := ctx.EffectiveMessage
	if m == nil {
		return nil
	}

	if m.IsPrivate() {
		_, _ = m.ReplyText(c, "This command can only be used in groups.", nil)
		return nil
	}

	reloadKey := fmt.Sprintf("reload:%d", m.ChatID())
	remaining, isAllowed := utils.Admins.CheckReloadLimit(reloadKey, reloadCooldown)

	if !isAllowed {
		_, _ = m.ReplyText(c, fmt.Sprintf("⏳ Please wait %s before using this command again.", utils.SecToMin(int(remaining.Seconds()))), nil)
		return nil
	}

	utils.Admins.ReloadAdmins(c, m.ChatID())

	_, _ = m.ReplyText(c, "Admin cache reloaded successfully.", nil)
	return nil
}
