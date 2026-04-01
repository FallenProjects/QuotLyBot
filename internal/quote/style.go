package quote

import (
	"sync"
)

var (
	emojiStyles = make(map[int64]string)
	mu          sync.RWMutex
)

// SetEmojiStyle sets the preferred emoji style for a user.
func SetEmojiStyle(userId int64, style string) {
	mu.Lock()
	defer mu.Unlock()
	emojiStyles[userId] = style
}

// GetEmojiStyle returns the preferred emoji style for a user.
func GetEmojiStyle(userId int64) string {
	mu.RLock()
	defer mu.RUnlock()
	if style, ok := emojiStyles[userId]; ok {
		return style
	}
	return "apple" // Default style
}
