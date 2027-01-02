package entities

import (
	"encoding/json"
	"time"
)

// StatsSnapshot is the last bundle with statistics of language models. The API does not look inside the bundle.
type StatsSnapshot struct {
	Bundle   json.RawMessage `db:"bundle"`
	PushedAt time.Time       `db:"pushed_at"`
}
