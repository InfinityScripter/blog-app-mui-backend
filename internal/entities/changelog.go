package entities

import (
	"time"
)

// ModelRelease is a release of a language model in the changelog. Unknown facts are nil, they are never guessed.
type ModelRelease struct {
	ID            string    `db:"id"`
	Slug          string    `db:"slug"`
	Vendor        string    `db:"vendor"`
	Model         string    `db:"model"`
	Version       string    `db:"version"`
	ReleasedAt    time.Time `db:"released_at"`
	ContextTokens *int      `db:"context_tokens"`
	// PriceIn and PriceOut are US dollars for a million tokens.
	PriceIn    *float64  `db:"price_in"`
	PriceOut   *float64  `db:"price_out"`
	Changes    []string  `db:"changes"`
	Verdict    *string   `db:"verdict"`
	SourceURL  string    `db:"source_url"`
	SourceName *string   `db:"source_name"`
	CreatedAt  time.Time `db:"created_at"`
	UpdatedAt  time.Time `db:"updated_at"`
}

// ModelReleaseFilter selects one page of the changelog. An empty vendor does not filter.
type ModelReleaseFilter struct {
	Vendor string
	Limit  int
	Offset int
}
