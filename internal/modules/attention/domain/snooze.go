package domain

import (
	"time"
	"unicode/utf8"

	"waylight/internal/shared/kernel"
)

// Limits of a snooze.
const (
	// MaxSnoozeDuration bounds how far ahead a snooze may end. The attention
	// line snoozes until the next local morning, which is never further away.
	MaxSnoozeDuration = 48 * time.Hour
	// MaxSnoozes bounds the snoozes one account keeps at the same time.
	MaxSnoozes = 100
	// MaxEntryIDLength bounds the key of a snoozed entry.
	MaxEntryIDLength = 200
	// MaxSnoozeCount bounds the number of failures a snooze remembers.
	MaxSnoozeCount = 10_000
)

// Level is how urgent a snoozed entry of the attention line was.
type Level string

// The levels of an entry of the attention line.
const (
	// LevelAttention asks for a look soon.
	LevelAttention Level = "attention"
	// LevelProblem means something is broken.
	LevelProblem Level = "problem"
)

// Snooze hides one entry of the attention line until Until. Level and Count
// say how bad the entry was when it was snoozed, so a client can show it
// again early when it gets worse (a higher level or more failures).
type Snooze struct {
	// EntryID is the key of the entry on the line, e.g. "compact:services".
	EntryID string
	Level   Level
	// Count is the number of failures behind the entry; 0 when it has none.
	Count int
	Until time.Time
}

// NewSnooze validates a snooze that starts at now.
func NewSnooze(entryID string, level Level, count int, until, now time.Time) (Snooze, error) {
	if entryID == "" || utf8.RuneCountInString(entryID) > MaxEntryIDLength {
		return Snooze{}, kernel.NewValidationError("entryId", "The entry must be between 1 and 200 characters long.")
	}
	if level != LevelAttention && level != LevelProblem {
		return Snooze{}, kernel.NewValidationError("level", "The level must be attention or problem.")
	}
	if count < 0 || count > MaxSnoozeCount {
		return Snooze{}, kernel.NewValidationError("count", "The count is out of range.")
	}
	if !until.After(now) || until.After(now.Add(MaxSnoozeDuration)) {
		return Snooze{}, kernel.NewValidationError("until", "The snooze must end within the next 48 hours.")
	}
	return Snooze{EntryID: entryID, Level: level, Count: count, Until: until.UTC()}, nil
}

// Active reports whether the snooze still hides its entry at now.
func (s Snooze) Active(now time.Time) bool { return now.Before(s.Until) }
