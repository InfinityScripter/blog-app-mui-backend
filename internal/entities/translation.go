package entities

import (
	"time"
)

// TranslationScope says how much of a post is translated.
type TranslationScope string

// Scopes from the post_translations table.
const (
	// TranslationSummary is the title and the description, enough for lists.
	TranslationSummary TranslationScope = "summary"
	// TranslationFull is the summary and the content.
	TranslationFull TranslationScope = "full"
)

// TranslationStatus is the result of the last attempt.
type TranslationStatus string

// Statuses from the post_translations table.
const (
	TranslationOK TranslationStatus = "ok"
	// TranslationFailed marks a refusal of the provider. The row holds the original texts.
	TranslationFailed TranslationStatus = "error"
)

// PostTexts are the texts of a post that have translations.
type PostTexts struct {
	ID          string `db:"id"`
	Title       string `db:"title"`
	Description string `db:"description"`
	Content     string `db:"content"`
}

// Translation is a cached translation of one post.
type Translation struct {
	PostID      string `db:"post_id"`
	Lang        Lang   `db:"lang"`
	Title       string `db:"title"`
	Description string `db:"description"`
	// Content is in the original language when the scope is a summary.
	Content string `db:"content"`
	// SourceHash tells whether the original has changed since the translation.
	SourceHash string            `db:"source_hash"`
	Status     TranslationStatus `db:"status"`
	Scope      TranslationScope  `db:"scope"`
	UpdatedAt  time.Time         `db:"updated_at"`
}
