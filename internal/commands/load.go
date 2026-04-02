package commands

import (
	"quotLy/internal/config"
	"quotLy/internal/utils"
	"time"

	"github.com/AshokShau/gotdbot"
	"github.com/AshokShau/gotdbot/handlers"
)

var (
	startTime    = time.Now()
	globalConfig *config.Config
)

func LoadCmd(d *gotdbot.Dispatcher, cnf *config.Config) {
	globalConfig = cnf
	d.AddHandler(handlers.NewCommand("ping", pingHandler))
	d.AddHandler(handlers.NewCommand("start", startHandler))
	d.AddHandler(handlers.NewCommand("help", helpHandler))
	d.AddHandler(handlers.NewCommand("qb", qbHandler))
	d.AddHandler(handlers.NewCommand("q", qHandler))
	d.AddHandler(handlers.NewCommand("qs", qsHandler))
	d.AddHandler(handlers.NewCommand("qd", qdHandler))
	d.AddHandler(handlers.NewCommand("reload", reloadHandler))
	d.AddHandler(handlers.NewUpdateNewCallbackQuery(nil, voteHandler))

	pvtFilter := func(u *gotdbot.UpdateNewMessage) bool {
		if u.Message == nil {
			return false
		}

		if !u.Message.IsPrivate() {
			return false
		}

		utils.Cache.AddMessage(u.Message.ChatID(), u.Message.Id)

		return u.Message.ForwardInfo != nil
	}
	d.AddHandler(handlers.NewUpdateNewMessage(pvtFilter, pvtHandler))
}
