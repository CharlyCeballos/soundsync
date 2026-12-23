package youtube

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/CharlyCeballos/soundsync/internal/apihttp"
	"github.com/CharlyCeballos/soundsync/internal/quota"
)

// DefaultBaseURL is the YouTube Data API v3 root.
const DefaultBaseURL = "https://www.googleapis.com/youtube/v3"

// Quota costs in units (Data API overview, updated 2026-10-15). Since then
// search.list costs 1 unit but also draws from its own bucket of
// SearchCallsPerDay calls; everything else shares UnitsPerDay.
const (
	costList           = 1 // channels.list, playlists.list, playlistItems.list (per page)
	costSearch         = 1 // search.list, plus one call from the search bucket
	costPlaylistInsert = WriteUnits
	costPlaylistUpdate = WriteUnits
	costItemInsert     = WriteUnits
	costItemDelete     = WriteUnits
)

// WriteUnits is the cost of every write Soundsync makes: playlists.insert
// and .update, playlistItems.insert and .delete.
const WriteUnits = 50

// MaxDescriptionLength is the longest playlist description YouTube takes,
// in characters (playlists resource, snippet.description).
const MaxDescriptionLength = 5000

// Default daily allocations of a Google Cloud project.
const (
	UnitsPerDay       = 10000
	SearchCallsPerDay = 100
)

// MaxPlaylistItems is the most videos a YouTube playlist holds.
const MaxPlaylistItems = 5000

// Client calls the YouTube Data API with an already-authorized HTTP client
// and counts the quota it spends.
type Client struct {
	http    *http.Client
	baseURL string
	quota   *quota.Meter
}

// UnitsUsed is the quota spent today. A call that failed counts at full
// cost: YouTube charges every request it gets. One whose connection broke
// does not: a count too low only means that YouTube refuses the last calls,
// one too high would hold back searches that are left.
func (c *Client) UnitsUsed() int64 {
	units, _ := c.quota.Today()
	return units
}

// SearchesUsed is the number of search.list calls made today, retries
// included, which draw from the separate daily search bucket.
func (c *Client) SearchesUsed() int64 {
	_, searches := c.quota.Today()
	return searches
}

// NewClient wraps hc, which must add the user's bearer token (see
// oauth.Flow.Client). It counts its own calls only; see WithQuota.
func NewClient(hc *http.Client) *Client {
	return &Client{http: hc, baseURL: DefaultBaseURL, quota: quota.NewMeter("")}
}

// WithQuota makes the client count on m, which other sessions may share.
func (c *Client) WithQuota(m *quota.Meter) *Client {
	c.quota = m
	return c
}

// WithBaseURL points the client at another server (tests).
func (c *Client) WithBaseURL(u string) *Client {
	c.baseURL = strings.TrimRight(u, "/")
	return c
}

// Channel is the YouTube channel that will own the playlists.
type Channel struct {
	ID    string
	Title string
}

// ErrNoChannel means the Google account has no YouTube channel yet.
var ErrNoChannel = errors.New("this Google account has no YouTube channel")

// APIError is a non-2xx response from the Data API.
type APIError struct {
	Status  int
	Reason  string // first errors[].reason, e.g. accessNotConfigured, quotaExceeded
	Message string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("youtube API %d", e.Status)
	if e.Reason != "" {
		msg += " " + e.Reason
	}
	if e.Message != "" {
		msg += ": " + e.Message
	}
	return msg
}

// IsQuota reports whether YouTube refused the call because the day's quota
// is gone.
func (e *APIError) IsQuota() bool {
	return e.Reason == "quotaExceeded" || e.Reason == "dailyLimitExceeded"
}

// MyChannel returns the authorized user's channel. Costs 1 quota unit.
func (c *Client) MyChannel(ctx context.Context) (Channel, error) {
	var body struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title string `json:"title"`
			} `json:"snippet"`
		} `json:"items"`
	}
	q := url.Values{"part": {"snippet"}, "mine": {"true"}, "maxResults": {"1"}}
	if err := c.get(ctx, "/channels", q, costList, &body); err != nil {
		return Channel{}, err
	}
	if len(body.Items) == 0 {
		return Channel{}, ErrNoChannel
	}
	it := body.Items[0]
	return Channel{ID: it.ID, Title: it.Snippet.Title}, nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values, cost int64, out any) error {
	return c.do(ctx, http.MethodGet, path, q, nil, cost, out)
}

func (c *Client) post(ctx context.Context, path string, q url.Values, body any, cost int64, out any) error {
	return c.do(ctx, http.MethodPost, path, q, body, cost, out)
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, body any, cost int64, out any) error {
	var reqBody io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path+"?"+q.Encode(), reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	answer, reached, err := apihttp.Do(c.http, req, refusedForNow)
	searches := 0
	if path == searchPath {
		searches = reached
	}
	c.quota.Add(cost*int64(reached), int64(searches))
	if err != nil {
		return fmt.Errorf("youtube %s %s: %w", method, path, err)
	}
	if !answer.OK() {
		apiErr := parseAPIError(answer)
		if apiErr.IsQuota() {
			c.countAsSpent(path)
		}
		return apiErr
	}
	if out == nil { // e.g. DELETE answers 204 with no body
		return nil
	}
	if err := json.Unmarshal(answer.Body, out); err != nil {
		return fmt.Errorf("decode youtube %s %s: %w", method, path, err)
	}
	return nil
}

// countAsSpent takes YouTube's word that nothing is left today, even if
// Soundsync counted less: other programs can use the same project.
func (c *Client) countAsSpent(path string) {
	if path == searchPath {
		c.quota.AtLeast(0, SearchCallsPerDay)
	} else {
		c.quota.AtLeast(UnitsPerDay, 0)
	}
}

// refusedForNow reports an answer that changed nothing and may work a moment
// later: a short limit on the pace of requests, or a conflict with the
// resource's state. The first video added to a playlist created a moment
// earlier got "409 alreadyExists" on real accounts, with the playlist left
// empty. The daily quota and "video already in the playlist" are final.
func refusedForNow(a apihttp.Answer) bool {
	switch parseAPIError(a).Reason {
	case "rateLimitExceeded", "userRateLimitExceeded":
		return true
	case "alreadyExists", "conflict":
		return a.Status == http.StatusConflict
	}
	return false
}

func parseAPIError(a apihttp.Answer) *APIError {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
			Errors  []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	apiErr := &APIError{Status: a.Status}
	if json.Unmarshal(a.Body, &envelope) == nil {
		apiErr.Message = envelope.Error.Message
		if len(envelope.Error.Errors) > 0 {
			apiErr.Reason = envelope.Error.Errors[0].Reason
		}
	}
	return apiErr
}
