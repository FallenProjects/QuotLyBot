package utils

import (
	"sync"
	"time"

	"github.com/AshokShau/gotdbot"
)

type AdminCache struct {
	mu           sync.RWMutex
	admins       map[int64]map[int64]bool
	reloadLimits map[string]time.Time
}

var Admins = &AdminCache{
	admins:       make(map[int64]map[int64]bool),
	reloadLimits: make(map[string]time.Time),
}

// IsAdmin checks if a user is an admin in a specific chat.
// It uses cached data if available.
func (c *AdminCache) IsAdmin(client *gotdbot.Client, chatID int64, userID int64) bool {
	c.mu.RLock()
	chatAdmins, exists := c.admins[chatID]
	c.mu.RUnlock()

	if exists {
		return chatAdmins[userID]
	}

	// Fetch if not cached
	c.ReloadAdmins(client, chatID)

	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.admins[chatID][userID]
}

// ReloadAdmins updates the admin list for a given chat
func (c *AdminCache) ReloadAdmins(client *gotdbot.Client, chatID int64) {
	res, err := client.SearchChatMembers(
		chatID,
		0,
		"",
		&gotdbot.SearchChatMembersOpts{
			Filter: gotdbot.ChatMembersFilterAdministrators{},
		},
	)

	if err != nil || res == nil {
		return
	}

	newAdmins := make(map[int64]bool)
	for _, member := range res.Members {
		var memberUserID int64
		switch sender := member.MemberId.(type) {
		case *gotdbot.MessageSenderUser:
			memberUserID = sender.UserId
		}
		if memberUserID != 0 {
			newAdmins[memberUserID] = true
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.admins[chatID] = newAdmins
}

// CheckReloadLimit checks if the reload command is on cooldown
func (c *AdminCache) CheckReloadLimit(key string, cooldown time.Duration) (time.Duration, bool) {
	c.mu.RLock()
	lastUsed, ok := c.reloadLimits[key]
	c.mu.RUnlock()

	if ok {
		timePassed := time.Since(lastUsed)
		if timePassed < cooldown {
			return cooldown - timePassed, false
		}
	}

	c.mu.Lock()
	c.reloadLimits[key] = time.Now()
	c.mu.Unlock()

	return 0, true
}
