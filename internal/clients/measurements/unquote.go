package measurements

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Neighbouring \uXXXX go together: two of them may be one character.
var escapePattern = regexp.MustCompile(`(?s)(?:\\u[0-9a-fA-F]{4})+|\\u\{[0-9a-fA-F]+\}|\\x[0-9a-fA-F]{2}|\\[0-9]+|\\.`)

// unquote decodes a string or a template without expressions by the rules of JavaScript.
func unquote(literal []byte) (string, error) {
	var wrong error

	// JavaScript reads every line break of a template as \n.
	text := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(literal[1 : len(literal)-1]))
	text = escapePattern.ReplaceAllStringFunc(text, func(escape string) string {
		decoded, ok := unescape(escape)
		if !ok {
			wrong = fmt.Errorf("wrong escape %s", escape)
		}

		return decoded
	})

	return text, wrong
}

func unescape(escape string) (string, bool) {
	switch body := escape[1:]; body[0] {
	case 'b':
		return "\b", true
	case 'f':
		return "\f", true
	case 'n':
		return "\n", true
	case 'r':
		return "\r", true
	case 't':
		return "\t", true
	case 'v':
		return "\v", true
	case '\n':
		// The text goes on in the next line.
		return "", true
	case 'x', 'u':
		return unescapeCode(escape)
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		// A module may have \0, but no other numbers.
		return "\x00", body == "0"
	default:
		return body, true
	}
}

func unescapeCode(escape string) (string, bool) {
	if code, ok := strings.CutPrefix(escape, `\u{`); ok {
		value, err := strconv.ParseInt(strings.TrimSuffix(code, "}"), 16, 32)

		return string(rune(value)), err == nil && value <= utf8.MaxRune
	}

	var units []uint16

	for code := range strings.SplitSeq(escape[2:], `\u`) {
		value, err := strconv.ParseUint(code, 16, 16)
		if err != nil {
			return "", false
		}

		units = append(units, uint16(value))
	}

	return string(utf16.Decode(units)), true
}
