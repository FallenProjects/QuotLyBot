package quote

import (
	"sync"
)

type Vote struct {
	Ups   int
	Downs int
	Users map[int64]int
}

var (
	votes = make(map[string]*Vote)
	vmu   sync.Mutex
)

// GetVotes MessageUniqueId should be a combination of ChatID and MessageID or some unique identifier from Telegram.
func GetVotes(id string) (int, int) {
	vmu.Lock()
	defer vmu.Unlock()
	v, ok := votes[id]
	if !ok {
		return 0, 0
	}
	return v.Ups, v.Downs
}

func RegisterVote(id string, userId int64, up bool) (int, int, bool) {
	vmu.Lock()
	defer vmu.Unlock()
	v, ok := votes[id]
	if !ok {
		v = &Vote{Users: make(map[int64]int)}
		votes[id] = v
	}

	current, hasVoted := v.Users[userId]
	voteType := 1
	if !up {
		voteType = -1
	}

	if hasVoted {
		if current == voteType {
			return v.Ups, v.Downs, false
		}
		if current == 1 {
			v.Ups--
		} else {
			v.Downs--
		}
	}

	if up {
		v.Ups++
	} else {
		v.Downs++
	}
	v.Users[userId] = voteType

	return v.Ups, v.Downs, true
}
