package translator

import (
	"regexp"
	"unicode/utf8"
)

// blockEnd is a place where a text can be cut without breaking a tag.
var blockEnd = regexp.MustCompile(`(?i)</(?:p|div|section|article|li|ul|ol|h[1-6]|blockquote|pre|table)>|\n\n`)

// splitBlocks packs whole blocks into chunks of at most maxLength characters. One longer block stays whole.
func splitBlocks(text string, maxLength int) []string {
	var (
		chunks []string
		length int
	)

	start, end := 0, 0

	for _, block := range append(blockEnd.FindAllStringIndex(text, -1), []int{len(text), len(text)}) {
		blockLength := utf8.RuneCountInString(text[end:block[1]])

		if length > 0 && length+blockLength > maxLength {
			chunks = append(chunks, text[start:end])
			start, length = end, 0
		}

		end = block[1]
		length += blockLength
	}

	return append(chunks, text[start:])
}
