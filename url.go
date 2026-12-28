package main

import (
	urlpkg "net/url"
	"regexp"
)

var rePasswordParam = regexp.MustCompile(`((?:^|&)(?:ssl)?password=)[^&]*`)

// redactURL is like [urlpkg.URL.Redacted],
// but also masks passwords in query parameters, which PostgreSQL URLs may have.
func redactURL(u *urlpkg.URL) string {
	redacted := *u
	redacted.RawQuery = rePasswordParam.ReplaceAllString(u.RawQuery, "${1}xxxxx")
	return redacted.Redacted()
}
