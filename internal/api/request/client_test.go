package request_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"pkgstats-cli/internal/api/request"
)

func TestGetPackages(t *testing.T) {
	want := []request.PackagePopularity{
		{Name: "linux", Popularity: 90},
		{Name: "bar", Popularity: 10},
		{Name: "foo", Popularity: 10},
	}
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		for _, pkg := range want {
			if req.URL.Path == "/api/packages/"+pkg.Name {
				fmt.Fprintf(rw, `{"name":%q,"popularity":%g}`, pkg.Name, pkg.Popularity)
				return
			}
		}
		http.NotFound(rw, req)
	}))
	defer server.Close()

	client := request.Client{Client: server.Client(), BaseURL: server.URL}
	got, err := client.GetPackages("foo", "bar", "linux")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.PackagePopularities, want) {
		t.Errorf("got %v, want %v", got.PackagePopularities, want)
	}
}

func TestGetPackagesWorkersExitOnError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client := request.NewClient("https://example.com")
		if _, err := client.GetPackages(".", ".."); err == nil {
			t.Fatal("expected invalid package names to fail")
		}
	})
}

func TestGetPackage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if got, want := req.URL.String(), "/prefix/api/packages/foo+bar"; got != want {
			t.Errorf("request URL = %q, want %q", got, want)
		}
		fmt.Fprint(rw, "{}")
	}))
	defer server.Close()

	client := request.Client{Client: server.Client(), BaseURL: server.URL + "/prefix"}
	_, err := client.GetPackage("foo+bar")
	if err != nil {
		t.Error(err)
	}
}

func TestGetPackageRejectsInvalidName(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("invalid package name triggered an HTTP request")
	}))
	defer server.Close()

	client := request.NewClient(server.URL)
	for _, name := range []string{"", ".", "..", "foo/bar"} {
		if _, err := client.GetPackage(name); err == nil {
			t.Errorf("GetPackage(%q) succeeded", name)
		}
	}
}

func TestSearchPackages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.String() != "/api/packages?limit=1&query=foo" {
			t.Error("/api/packages?limit=1&query=foo was not called")
		}
		fmt.Fprint(rw, "{}")
	}))
	defer server.Close()

	client := request.Client{Client: server.Client(), BaseURL: server.URL}
	_, err := client.SearchPackages("foo", 1)
	if err != nil {
		t.Error(err)
	}
}

func TestPackageResponseLimits(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		size := 64 * 1024
		if r.URL.Query().Get("query") == "large" {
			size = 4 * 1024 * 1024
		}
		// A valid JSON prefix must not hide an oversized response.
		fmt.Fprint(w, "{}", strings.Repeat(" ", size))
	}))
	defer server.Close()

	client := request.NewClient(server.URL)
	if _, err := client.GetPackage("foo"); err == nil || err.Error() != "package API response too large" {
		t.Errorf("expected package size error, got %v", err)
	}
	if _, err := client.SearchPackages("foo", 10000); err != nil {
		t.Errorf("search should allow larger responses: %v", err)
	}
	if _, err := client.SearchPackages("large", 10000); err == nil || err.Error() != "package API response too large" {
		t.Errorf("expected search size error, got %v", err)
	}
}

type stubTransport struct {
	body io.ReadCloser
}

func (s stubTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusBadRequest, Body: s.body}, nil
}

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error {
	b.closed = true
	return nil
}

func TestHandleServerError(t *testing.T) {
	body := &trackedBody{Reader: strings.NewReader("Ignored server message")}
	client := request.NewClient("https://example.com")
	client.Client.Transport = stubTransport{body: body}
	_, err := client.GetPackage("foo")
	if err == nil || err.Error() != "Bad Request" {
		t.Errorf("Expected Bad Request, got %v", err)
	}
	if !body.closed {
		t.Error("response body was left open")
	}
}
