package pacman

import (
	"fmt"
	"net/url"
)

func (p *Pacman) GetServer() (string, error) {
	return NormalizeMirrorUrl(p.config.server)
}

func NormalizeMirrorUrl(mirror string) (string, error) {
	mirrorUrl, err := url.Parse(mirror)
	if err != nil {
		return "", err
	}

	if !mirrorUrl.IsAbs() {
		return "", fmt.Errorf("URL '%s' is not absolute", mirrorUrl.Redacted())
	}

	if mirrorUrl.Scheme != "https" && mirrorUrl.Scheme != "http" && mirrorUrl.Scheme != "ftp" {
		return "", nil
	}
	if mirrorUrl.Hostname() == "" {
		return "", nil
	}

	base := url.URL{
		Scheme:  mirrorUrl.Scheme,
		Host:    mirrorUrl.Host,
		Path:    mirrorUrl.Path,
		RawPath: mirrorUrl.RawPath,
	}

	// strip the core/os/x86_64 path
	return base.JoinPath("../../../").String(), nil
}
