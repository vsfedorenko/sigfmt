package render

import (
	"strings"
	"unicode/utf8"
)

// Width is the number of columns s takes on screen, with each tab taking
// tabWidth columns.
func Width(s string, tabWidth int) int {
	return utf8.RuneCountInString(s) + strings.Count(s, "\t")*(tabWidth-1)
}
