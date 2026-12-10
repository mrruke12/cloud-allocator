package outbox

import (
	"encoding/json"
	"time"
	"uuid"
)

type Event struct {
	ID            uuid.UUID
	AggregateID   uuid.UUID
	EventType     string
	Payload       json.RawMessage
	Attempts      int
	NextAttemptAt time.Time
	PublishedAt   *time.Time
	CreatedAt     time.Time
}
