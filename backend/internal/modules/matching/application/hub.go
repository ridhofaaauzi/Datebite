package application

import (
	"sync"
	"time"
)

type RoomEvent struct {
	Type      string    `json:"type"`
	RoomID    string    `json:"roomId"`
	SessionID string    `json:"sessionId,omitempty"`
	FoodID    string    `json:"foodId,omitempty"`
	FoodName  string    `json:"foodName,omitempty"`
	ActorID   string    `json:"actorId,omitempty"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// RoomHub manages in-memory SSE subscribers per Partner Room and tracks collaborative session votes.
type RoomHub struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan RoomEvent]struct{}
	// sessionVotes[sessionID][foodID][userID] = true
	sessionVotes map[string]map[string]map[string]bool
}

func NewRoomHub() *RoomHub {
	return &RoomHub{
		subscribers:  make(map[string]map[chan RoomEvent]struct{}),
		sessionVotes: make(map[string]map[string]map[string]bool),
	}
}

func (h *RoomHub) Subscribe(roomID string) (<-chan RoomEvent, func()) {
	ch := make(chan RoomEvent, 16)
	h.mu.Lock()
	if h.subscribers[roomID] == nil {
		h.subscribers[roomID] = make(map[chan RoomEvent]struct{})
	}
	h.subscribers[roomID][ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		if subs, ok := h.subscribers[roomID]; ok {
			delete(subs, ch)
			if len(subs) == 0 {
				delete(h.subscribers, roomID)
			}
		}
		h.mu.Unlock()
		close(ch)
	}
	return ch, unsubscribe
}

func (h *RoomHub) Publish(event RoomEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	h.mu.RLock()
	subs := h.subscribers[event.RoomID]
	for ch := range subs {
		select {
		case ch <- event:
		default:
			// drop slow subscriber event to avoid blocking
		}
	}
	h.mu.RUnlock()
}

// RecordVote records a user's like vote for a food in a session and returns total unique voters for that food.
func (h *RoomHub) RecordVote(sessionID, foodID, userID string) int {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.sessionVotes[sessionID] == nil {
		h.sessionVotes[sessionID] = make(map[string]map[string]bool)
	}
	if h.sessionVotes[sessionID][foodID] == nil {
		h.sessionVotes[sessionID][foodID] = make(map[string]bool)
	}
	h.sessionVotes[sessionID][foodID][userID] = true
	return len(h.sessionVotes[sessionID][foodID])
}
