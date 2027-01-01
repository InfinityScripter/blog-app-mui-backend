package entities

import (
	"time"
)

// TimelineModel is an entry of the timeline of language models. Unknown facts are nil.
type TimelineModel struct {
	ID     string `db:"id"`
	Slug   string `db:"slug"`
	Vendor string `db:"vendor"`
	Name   string `db:"name"`
	// ReleaseDate is YYYY-MM-DD: a day has no time zone.
	ReleaseDate   string    `db:"release_date"`
	ContextTokens *int      `db:"context_tokens"`
	Params        *string   `db:"params"`
	Highlight     string    `db:"highlight"`
	Description   string    `db:"description"`
	Capabilities  []string  `db:"capabilities"`
	SourceURL     string    `db:"source_url"`
	WikiURL       *string   `db:"wiki_url"`
	FunFact       *string   `db:"fun_fact"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}
