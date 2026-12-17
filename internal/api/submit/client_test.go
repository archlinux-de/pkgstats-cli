package submit_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"pkgstats-cli/internal/api/submit"
	"pkgstats-cli/internal/build"
	"pkgstats-cli/internal/system"
)

const mirror = "https://geo.mirror.pkgbuild.com/"

func TestSendRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.String() != "/api/submit" {
			t.Error("/api/submit was not called")
		}

		validateRequest(t, req)

		rw.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := submit.Client{Client: server.Client(), BaseURL: server.URL}
	request := &submit.Request{
		Version: submit.Version,
		System:  submit.System{Architecture: system.X86_64},
		OS:      submit.OS{Architecture: system.I686, Id: runtime.GOOS},
		Pacman:  submit.Pacman{Packages: []string{"pacman", "linux"}, Mirror: mirror},
	}
	err := client.SendRequest(*request)
	if err != nil {
		t.Error(err)
	}
}

func validateRequest(t *testing.T, req *http.Request) {
	if req.Method != http.MethodPost {
		t.Error("Invalid Method", req.Method)
	}
	if req.Header.Get("Accept") != "application/json" {
		t.Error("Invalid Accept Header", req.Header.Get("Accept"))
	}
	if req.UserAgent() != build.UserAgent {
		t.Error("Invalid User-Agent", req.UserAgent())
	}

	request := submit.Request{}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Errorf("Could not read request body %s", err)
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		t.Errorf("Could not decode JSON: %s", err)
	}

	if request.Version != submit.Version {
		t.Error("Invalid version value")
	}
	if strings.Join(request.Pacman.Packages, ",") != "pacman,linux" {
		t.Error("Invalid packages value")
	}
	if request.System.Architecture != system.X86_64 {
		t.Error("Invalid cpuarch value")
	}
	if request.OS.Architecture != system.I686 {
		t.Error("Invalid arch value")
	}
	if request.OS.Id != runtime.GOOS {
		t.Error("Invalid id value")
	}
	if request.Pacman.Mirror != mirror {
		t.Error("Invalid mirror value")
	}
}

func TestSendRequestFollowsRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.Query().Get("redirect") == "" {
			rw.Header().Add("Location", "/api/submit?redirect=1")
			rw.WriteHeader(http.StatusPermanentRedirect)

			return
		}
		if req.URL.String() != "/api/submit?redirect=1" {
			t.Error("/api/submit?redirect=1 was not called")
		}

		validateRequest(t, req)

		rw.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := submit.Client{Client: server.Client(), BaseURL: server.URL}
	request := &submit.Request{
		Version: submit.Version,
		System:  submit.System{Architecture: system.X86_64},
		OS:      submit.OS{Architecture: system.I686, Id: runtime.GOOS},
		Pacman:  submit.Pacman{Packages: []string{"pacman", "linux"}, Mirror: mirror},
	}
	err := client.SendRequest(*request)
	if err != nil {
		t.Error(err)
	}
}

func TestReturnServerErrorOnFailure(t *testing.T) {
	const errorMessage = "Expected server failure"
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.String() != "/api/submit" {
			t.Error("/api/submit was not called")
		}

		validateRequest(t, req)

		rw.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(rw, errorMessage)
	}))
	defer server.Close()

	client := submit.Client{Client: server.Client(), BaseURL: server.URL}
	request := &submit.Request{
		Version: submit.Version,
		System:  submit.System{Architecture: system.X86_64},
		OS:      submit.OS{Architecture: system.I686, Id: runtime.GOOS},
		Pacman:  submit.Pacman{Packages: []string{"pacman", "linux"}, Mirror: mirror},
	}
	err := client.SendRequest(*request)
	if err == nil || !strings.Contains(err.Error(), errorMessage) {
		t.Errorf("Expected failed request, got %v", err)
	}
}

func TestTruncateServerError(t *testing.T) {
	const errorSize = 8 * 1024
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "failure "+strings.Repeat("x", errorSize), http.StatusInternalServerError)
	}))
	defer server.Close()

	err := submit.NewClient(server.URL).SendRequest(submit.Request{})
	if err == nil || !strings.HasPrefix(err.Error(), "server error 500: failure ") ||
		!strings.HasSuffix(err.Error(), "(truncated)") || len(err.Error()) >= errorSize {
		t.Errorf("expected a truncated server error, got %v", err)
	}
}
