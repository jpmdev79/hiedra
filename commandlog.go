package main

import (
	"sync"

	"kraken/internal/git"
)

// maxLoggedCommands bounds the history kept for the console.
const maxLoggedCommands = 1000

// commandLog keeps the latest git invocations so the console can show what
// ran before the frontend subscribed to live events.
type commandLog struct {
	mu     sync.Mutex
	events []git.Event
}

// record stores ev, replacing the "running" entry with the same ID if any.
func (l *commandLog) record(ev git.Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.events) - 1; i >= 0 && i >= len(l.events)-50; i-- {
		if l.events[i].ID == ev.ID {
			l.events[i] = ev
			return
		}
	}
	l.events = append(l.events, ev)
	if over := len(l.events) - maxLoggedCommands; over > 0 {
		l.events = append(l.events[:0:0], l.events[over:]...)
	}
}

func (l *commandLog) snapshot() []git.Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]git.Event(nil), l.events...)
}
