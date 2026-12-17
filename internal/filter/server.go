package filter

import (
	"net/url"
	"path"
	"strings"
)

func IsFilteredMirrorUrl(filter []string, mirror string) (bool, error) {
	if len(mirror) == 0 {
		return false, nil
	}

	mirrorURL, err := url.Parse(mirror)
	if err != nil {
		return false, err
	}
	hostname := normalizeHostname(mirrorURL.Hostname())

	for _, pattern := range filter {
		isMatch, err := matchMirror(pattern, hostname)
		if err != nil {
			return false, err
		}
		if isMatch {
			return true, nil
		}
	}
	return false, nil
}

func matchMirror(pattern, hostname string) (bool, error) {
	if len(pattern) == 0 {
		return false, nil
	}

	if strings.ContainsAny(pattern, "*?[]") {
		return path.Match(normalizeHostname(pattern), hostname)
	}

	if patternURL, err := url.Parse(pattern); err == nil && patternURL.Hostname() != "" {
		pattern = patternURL.Hostname()
	}

	return normalizeHostname(pattern) == hostname, nil
}

func normalizeHostname(host string) string {
	host = strings.ToLower(host)
	if name, ok := strings.CutSuffix(host, `\.`); ok {
		return name
	}
	return strings.TrimSuffix(host, ".")
}
