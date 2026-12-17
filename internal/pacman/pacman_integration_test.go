package pacman_test

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"pkgstats-cli/internal/pacman"
)

func TestGetInstalledPackagesMatchesPacman(t *testing.T) {
	if _, err := exec.LookPath("pacman"); err != nil {
		const pacmanNotFoundMessage = "test requires pacman to be installed"
		if os.Getenv("INTEGRATION_TEST") == "1" {
			t.Fatal(pacmanNotFoundMessage)
		} else {
			t.Skip(pacmanNotFoundMessage)
		}
	}

	p, err := pacman.Parse("/etc/pacman.conf")
	if err != nil {
		t.Fatal(err)
	}
	parsedPackages, err := p.GetInstalledPackages()
	if err != nil {
		t.Fatal(err, parsedPackages)
	}

	cmd := exec.Command("pacman", "-Qq")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err, out)
	}
	pacmanPackages := strings.Split(strings.TrimSpace(string(out)), "\n")

	slices.Sort(parsedPackages)
	slices.Sort(pacmanPackages)

	if slices.Compare(parsedPackages, pacmanPackages) != 0 {
		t.Fatalf("pacman and pkgstats disagree")
	}
}

func TestGetServerMatchesPacmanConf(t *testing.T) {
	if _, err := exec.LookPath("pacman-conf"); err != nil {
		const pacmanNotFoundMessage = "test requires pacman-conf to be installed"
		if os.Getenv("INTEGRATION_TEST") == "1" {
			t.Fatal(pacmanNotFoundMessage)
		} else {
			t.Skip(pacmanNotFoundMessage)
		}
	}

	p, err := pacman.Parse("/etc/pacman.conf")
	if err != nil {
		t.Fatal(err)
	}
	parsedServer, err := p.GetServer()
	if err != nil {
		t.Fatal(err, parsedServer)
	}

	cmd := exec.Command("pacman-conf", "--repo=core", "Server")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err, out)
	}
	pacmanConfServer, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	want, err := pacman.NormalizeMirrorUrl(pacmanConfServer)
	if err != nil {
		t.Fatal(err)
	}

	if parsedServer != want {
		t.Fatal("pacman-conf and pkgstats disagree on the first core mirror")
	}
}
