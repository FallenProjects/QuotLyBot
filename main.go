package main

//go:generate go run github.com/AshokShau/gotdbot/scripts/tools@latest

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"quotLy/internal/commands"
	"quotLy/internal/config"

	"github.com/AshokShau/gotdbot"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: true,
			ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					t := a.Value.Time()
					a.Value = slog.StringValue(t.Format("2006-01-02 15:04:05"))
				}
				if a.Key == slog.SourceKey {
					source := a.Value.Any().(*slog.Source)
					a.Value = slog.StringValue(fmt.Sprintf("%s:%d", filepath.Base(source.File), source.Line))
				}

				return a
			},
		}),
	)

	slog.SetDefault(logger)

	clientConfig := &gotdbot.ClientOpts{
		LibraryPath: "./libtdjson.so.1.8.62",
		Logger:      logger,
	}

	client, err := gotdbot.NewClient(cfg.ApiId, cfg.ApiHash, cfg.Token, clientConfig)
	if err != nil {
		slog.Error("gotdbot.NewClient error", "error", err)
		os.Exit(1)
	}

	if err = client.Start(); err != nil {
		slog.Error("gotdbot.Start() error", "error", err)
		os.Exit(1)
	}

	commands.LoadCmd(client.Dispatcher, cfg)

	me := client.Me
	username := ""
	if me.Usernames != nil && len(me.Usernames.ActiveUsernames) > 0 {
		username = me.Usernames.ActiveUsernames[0]
	}

	client.Logger.Info("Logged in", "username", username, "id", me.Id)
	client.Idle()
}
