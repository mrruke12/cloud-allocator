package idempotency

import (
	"encoding/json"
	"time"
	"uuid"
)

type Record struct {
	ID             uuid.UUID
	Operation      string
	Key            string
	RequestHash    string
	ResponseBody   json.RawMessage
	ResponseStatus int
	CreatedAt      time.Time
}
