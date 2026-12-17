package submit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"pkgstats-cli/internal/build"
)

// Allow slow but successful server-side aggregation to complete before
// systemd treats the submission as failed and retries it.
const timeout = 60 * time.Second

const maxErrorBytes = 4 * 1024

type Client struct {
	Client  *http.Client
	BaseURL string
}

func NewClient(baseURL string) *Client {
	httpClient := &http.Client{
		Timeout: timeout,
	}

	return &Client{
		Client:  httpClient,
		BaseURL: baseURL,
	}
}

func (client *Client) SendRequest(request Request) error {
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}

	u, err := url.Parse(client.BaseURL)
	if err != nil {
		return err
	}
	u = u.JoinPath("/api/submit")

	req, err := http.NewRequest(http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", build.UserAgent)
	// #nosec G704 -- baseURL is provided by the user via CLI flags
	response, err := client.Client.Do(req)
	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		body, err := io.ReadAll(io.LimitReader(response.Body, maxErrorBytes+1))
		if err != nil {
			return err
		}
		if len(body) > maxErrorBytes {
			return fmt.Errorf("server error %d: %s... (truncated)", response.StatusCode, body[:maxErrorBytes])
		}
		return fmt.Errorf("server error %d: %s", response.StatusCode, body)
	}

	return nil
}
