package zlib

import (
	"net/url"
	"regexp"
	"strings"
)

// A DOI may contain punctuation, including additional slashes and plus signs.
var doiSyntax = regexp.MustCompile(`^10\.[0-9]{4,9}/[^\p{Z}\p{Cc}]+$`)

// Only unwrap resolver links in an explicitly selected article search.
// Keep literal DOI punctuation intact and decode URL paths exactly once.
func articleQuery(query string) string {
	link, err := url.Parse(strings.TrimSpace(query))
	if err == nil && link.User == nil && (link.Scheme == "http" || link.Scheme == "https") {
		switch strings.ToLower(link.Host) {
		case "doi.org", "dx.doi.org":
			if id, ok := strings.CutPrefix(link.Path, "/"); ok && doiSyntax.MatchString(id) {
				return id
			}
		}
	}
	return query
}
