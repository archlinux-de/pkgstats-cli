package cmd_test

import (
	"bytes"
	"net/http/httptest"
	"os"
	"testing"

	"pkgstats-cli/cmd"
	"pkgstats-cli/internal/api/submit"
)

type pkgstatsOptions struct {
	mirror          string
	submission      *submit.Request
	pkgBlocklist    []string
	mirrorBlocklist []string
}

type PkgstatsOption func(*pkgstatsOptions)

func WithMirror(mirror string) PkgstatsOption {
	return func(o *pkgstatsOptions) {
		o.mirror = mirror
	}
}

func CaptureSubmission(request *submit.Request) PkgstatsOption {
	return func(o *pkgstatsOptions) {
		o.submission = request
	}
}

func WithPkgBlocklist(list []string) PkgstatsOption {
	return func(o *pkgstatsOptions) {
		o.pkgBlocklist = list
	}
}

func WithMirrorBlocklist(list []string) PkgstatsOption {
	return func(o *pkgstatsOptions) {
		o.mirrorBlocklist = list
	}
}

func pkgstats(t *testing.T, args []string, opts ...PkgstatsOption) (string, error) {
	t.Helper()

	options := &pkgstatsOptions{}
	for _, opt := range opts {
		opt(options)
	}

	rootCmd := cmd.NewRootCmd()

	server := httptest.NewServer(options.newServer())
	defer server.Close()

	args = append(args, "--base-url", server.URL)

	if os.Getenv("INTEGRATION_TEST") == "1" {
		t.Log("Using actual pacman in integration test")
	} else {
		args = append(args, "--pacman-conf", createPacmanConf(t, options.mirror))
	}

	args = append(args, "--pkgstats-conf", createPkgstatsConf(t, options.pkgBlocklist, options.mirrorBlocklist))

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	if err := rootCmd.Execute(); err != nil {
		return "", err
	}
	return buf.String(), nil
}
