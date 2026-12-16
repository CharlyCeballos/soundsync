package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/CharlyCeballos/soundsync/internal/apihttp"
)

// DefaultBaseURL is the Spotify Web API root.
const DefaultBaseURL = "https://api.spotify.com/v1"

// Client calls the Spotify Web API with an already-authorized HTTP client.
type Client struct {
	http    *http.Client
	baseURL string
}

// NewClient wraps hc, which must add the user's bearer token (see oauth.Flow.Client).
func NewClient(hc *http.Client) *Client {
	return &Client{http: hc, baseURL: DefaultBaseURL}
}

// WithBaseURL points the client at another server (tests).
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = strings.TrimRight(u, "/")
	return c
}

// User is the subset of the current user's profile Soundsync needs.
type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// APIError is a non-2xx response from the Web API.
type APIError struct {
	Status     int
	Reason     string // only some errors carry one, e.g. QUOTA_EXCEEDED
	Message    string
	RetryAfter time.Duration // when to try again, if Spotify said
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("spotify API %d", e.Status)
	if e.Reason != "" {
		msg += " " + e.Reason
	}
	if e.Message != "" {
		msg += ": " + e.Message
	}
	if e.RetryAfter > 0 {
		msg += fmt.Sprintf(" (try again in %s)", e.RetryAfter)
	}
	return msg
}

// Me returns the profile of the logged-in user.
func (c *Client) Me(ctx context.Context) (User, error) {
	var u User
	err := c.get(ctx, "/me", &u)
	return u, err
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	return c.getURL(ctx, c.baseURL+path, out)
}

// getURL fetches an absolute URL; callers must keep it on c.baseURL.
func (c *Client) getURL(ctx context.Context, rawURL string, out any) error {
	path := strings.TrimPrefix(rawURL, c.baseURL)
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	answer, _, err := apihttp.Do(c.http, req, rateLimited)
	if err != nil {
		return fmt.Errorf("spotify GET %s: %w", path, err)
	}
	if !answer.OK() {
		return parseAPIError(answer)
	}
	if err := json.Unmarshal(answer.Body, out); err != nil {
		return fmt.Errorf("decode spotify %s: %w", path, err)
	}
	return nil
}

// rateLimited tells a short rate limit from the quota: Spotify answers 429
// to both, but asks not to retry when the reason is QUOTA_EXCEEDED.
func rateLimited(a apihttp.Answer) bool {
	return a.Status == http.StatusTooManyRequests && parseAPIError(a).Reason != "QUOTA_EXCEEDED"
}

func parseAPIError(a apihttp.Answer) *APIError {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
			Reason  string `json:"reason"`
		} `json:"error"`
	}
	_ = json.Unmarshal(a.Body, &envelope) // not JSON: the status alone says it
	return &APIError{Status: a.Status, Reason: envelope.Error.Reason, Message: envelope.Error.Message, RetryAfter: a.RetryAfter}
}
