package pacman_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pkgstats-cli/internal/pacman"
)

func FuzzParse(f *testing.F) {
	f.Add("[core]\nServer = " + MIRROR)
	f.Add("[options]\nInclude\n")
	f.Add("[]\n# comment\n[core]\nServer=invalid")
	f.Fuzz(func(t *testing.T, input string) {
		// Never open paths supplied by the fuzzer.
		for line := range strings.SplitSeq(input, "\n") {
			if strings.Contains(line, "Include") && strings.Contains(line, "=") {
				t.Skip()
			}
		}
		path := filepath.Join(t.TempDir(), "pacman.conf")
		if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
			t.Fatal(err)
		}
		if p, err := pacman.Parse(path); err == nil {
			_, _ = p.GetServer()
		}
	})
}

func FuzzNormalizeMirrorURL(f *testing.F) {
	f.Add(MIRROR)
	f.Add("https://user:pass@host:8080/arch/$repo/os/$arch?key=value#fragment")
	f.Add("file:///mnt/mirror/core/os/x86_64")
	f.Fuzz(func(t *testing.T, input string) {
		mirror, err := pacman.NormalizeMirrorUrl(input)
		if err != nil || mirror == "" {
			return
		}
		u, err := url.Parse(mirror)
		if err != nil {
			t.Fatal(err)
		}
		if u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
			t.Errorf("unexpected mirror components in %q", mirror)
		}
		if u.Scheme != "https" && u.Scheme != "http" && u.Scheme != "ftp" {
			t.Errorf("unexpected scheme in %q", mirror)
		}
	})
}
