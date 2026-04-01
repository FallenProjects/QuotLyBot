package utils

import (
	"sync"
)

const MaxMessagesPerChat = 200

type MessageCache struct {
	mu    sync.RWMutex
	chats map[int64][]int64
}

var Cache = &MessageCache{
	chats: make(map[int64][]int64),
}

// AddMessage appends a new message ID to the cache for its ChatID.
func (c *MessageCache) AddMessage(chatID int64, msgID int64) {
	if chatID == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	msgs := c.chats[chatID]
	msgs = append(msgs, msgID)

	if len(msgs) > MaxMessagesPerChat {
		msgs = msgs[1:]
	}

	c.chats[chatID] = msgs
}

// GetConsecutiveMessageIDs retrieves up to `count` message IDs starting from the given `fromMsgID`.
func (c *MessageCache) GetConsecutiveMessageIDs(chatID int64, fromMsgID int64, count int) []int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	msgs, exists := c.chats[chatID]
	if !exists {
		return []int64{fromMsgID}
	}

	var result []int64
	found := false

	for _, msgID := range msgs {
		if !found {
			if msgID == fromMsgID {
				found = true
				result = append(result, msgID)
			}
		} else {
			result = append(result, msgID)
			if len(result) >= count {
				break
			}
		}
	}

	if len(result) == 0 {
		result = []int64{fromMsgID}
	}

	return result
}
