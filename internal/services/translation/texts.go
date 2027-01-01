package translation

import (
	"crypto/sha256"
	"encoding/hex"
	"html"
	"regexp"
	"strings"
	"time"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// encodedCharacter needs the semicolon. Without it html.UnescapeString turns &region=eu in an address into ®ion=eu.
var encodedCharacter = regexp.MustCompile(`&(?:quot|apos|lt|gt|amp|#[0-9]+|#[xX][0-9a-fA-F]+);`)

func textsOf(post entities.Post) entities.PostTexts {
	return entities.PostTexts{ID: post.ID, Title: post.Title, Description: post.Description, Content: post.Content}
}

func withTexts(post entities.Post, translation entities.Translation) entities.Post {
	post = withSummary(post, translation)
	post.Content = translation.Content

	return post
}

// withSummary decodes HTML entities. The site shows a title and a description as plain text,
// but a provider that works with HTML writes quotes as &quot;.
func withSummary(post entities.Post, translation entities.Translation) entities.Post {
	post.Title, post.Description = decodeEntities(translation.Title), decodeEntities(translation.Description)

	return post
}

func decodeEntities(text string) string {
	return encodedCharacter.ReplaceAllStringFunc(strings.ReplaceAll(text, "&nbsp;", " "), html.UnescapeString)
}

// newTranslation still has the original texts.
func newTranslation(
	texts entities.PostTexts,
	lang entities.Lang,
	scope entities.TranslationScope,
	status entities.TranslationStatus,
) entities.Translation {
	return entities.Translation{
		PostID:      texts.ID,
		Lang:        lang,
		Title:       texts.Title,
		Description: texts.Description,
		Content:     texts.Content,
		SourceHash:  sourceHash(texts),
		Status:      status,
		Scope:       scope,
	}
}

// isReady tells whether the stored translation fits the current texts and has everything that the scope needs.
func isReady(stored entities.Translation, texts entities.PostTexts, scope entities.TranslationScope) bool {
	return stored.Status == entities.TranslationOK &&
		(stored.Scope == entities.TranslationFull || scope == entities.TranslationSummary) &&
		stored.SourceHash == sourceHash(texts)
}

// isCoolingDown tells whether the provider has refused the same texts a short time ago.
func isCoolingDown(stored entities.Translation, texts entities.PostTexts) bool {
	return stored.Status == entities.TranslationFailed &&
		time.Since(stored.UpdatedAt) < retryCooldown &&
		stored.SourceHash == sourceHash(texts)
}

// sourceHash must not change: another formula makes every stored translation outdated.
func sourceHash(texts entities.PostTexts) string {
	sum := sha256.Sum256([]byte(texts.Title + " " + texts.Description + " " + texts.Content))

	return hex.EncodeToString(sum[:])
}
