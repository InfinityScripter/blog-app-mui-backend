package middleware

import (
	"errors"
	"regexp"
)

var errPanic = errors.New("panic in a handler")

// localOrigin matches a site on the computer of a developer.
var localOrigin = regexp.MustCompile(`^https?://(localhost|127\.0\.0\.1)(:\d+)?$`)
