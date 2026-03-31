package format

import (
	"html"
	"regexp"
	"strings"
)

// HTMLToText converts job description HTML into readable terminal text.
// It keeps basic structure by inserting newlines for block elements and
// turning list items into bullets, then collapses whitespace.
func HTMLToText(input string) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}

	text := input

	// Normalize common block-level breaks to newlines
	breakReplacements := []struct{ re, repl string }{
		{`(?i)<\s*br\s*/?>`, "\n"},
		{`(?i)</\s*p\s*>`, "\n\n"},
		{`(?i)<\s*p\b[^>]*>`, ""},
		{`(?i)</\s*div\s*>`, "\n"},
		{`(?i)<\s*div\b[^>]*>`, ""},
		{`(?i)</\s*h[1-6]\s*>`, "\n\n"},
		{`(?i)<\s*h[1-6]\b[^>]*>`, ""},
		{`(?i)</\s*li\s*>`, "\n"},
		{`(?i)<\s*li\b[^>]*>`, "- "},
		{`(?i)</\s*ul\s*>`, "\n"},
		{`(?i)</\s*ol\s*>`, "\n"},
	}
	for _, r := range breakReplacements {
		re := regexp.MustCompile(r.re)
		text = re.ReplaceAllString(text, r.repl)
	}

	// Strip all remaining tags
	text = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(text, " ")

	// Unescape entities
	text = html.UnescapeString(text)

	// Collapse excessive whitespace and newlines
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = regexp.MustCompile(`(?m)\s*\n\s*`).ReplaceAllString(text, "\n")
	text = strings.TrimSpace(text)

	// Improve paragraph separation: convert single blank lines
	text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")

	return text
}
