package validate

import (
	"net/url"
	"strings"
)

func Clear(links []string) []string {
	badExtensions := []string{
		".css", ".jpg", ".jpeg", ".png", ".svg", ".img", ".gif", ".exe", ".mp4", ".flv", ".pdf", ".doc", ".ogv", ".webm", ".wmv",
		".webp", ".mov", ".mp3", ".m4a", ".m4p", ".ppt", ".pptx", ".scss", ".tif", ".tiff", ".ttf", ".otf", ".woff", ".woff2", ".bmp",
		".ico", ".eot", ".htc", ".swf", ".rtf", ".image", ".rf"}
	var result []string

	for _, link := range links {
		// Tolerate CRLF line endings and stray whitespace in URL lists.
		link = strings.TrimSpace(link)
		isGoodUrl := true
		u, err := url.Parse(link)
		if err != nil {
			continue
		}

		for _, ext := range badExtensions {
			if strings.HasSuffix(strings.ToLower(u.Path), ext) {
				isGoodUrl = false
			}
		}

		if !IsUrl(link) {
			isGoodUrl = false
		}

		if isGoodUrl {
			result = append(result, link)
		}
	}
	return result
}

// SplitHeader splits a "Name: Value" header at the first colon only, so that
// values containing colons (URLs, tokens) are kept whole. It reports false for
// headers the HTTP client would refuse to send.
func SplitHeader(header string) (name string, value string, ok bool) {
	name, value, ok = strings.Cut(header, ":")
	name, value = strings.TrimSpace(name), strings.TrimSpace(value)
	if !ok || !isHeaderName(name) || strings.ContainsAny(value, "\r\n\x00") {
		return "", "", false
	}
	return name, value, true
}

// isHeaderName reports whether name is a valid header field name (RFC 9110
// token).
func isHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlphaNum && !strings.ContainsRune("!#$%&'*+-.^_`|~", c) {
			return false
		}
	}
	return true
}

func IsUrl(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}
