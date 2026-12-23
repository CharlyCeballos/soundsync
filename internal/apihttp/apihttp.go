// Package apihttp sends the requests of the Spotify and YouTube clients: it
// tries again when a failure looks temporary and caps the size of an answer.
package apihttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/oauth2"
)

const (
	maxTries = 3
	// maxWait is the longest Retry-After worth sitting through. Spotify can
	// ask for hours: the user is better served by the error.
	maxWait = 30 * time.Second
	// maxBody is far above the largest page either API returns.
	maxBody = 10 << 20
)

// FirstWait is the pause before the second try; it doubles after that. A
// variable so tests need not wait.
var FirstWait = time.Second

var errTooLarge = fmt.Errorf("answer larger than %d MiB", maxBody>>20)

// Answer is a complete HTTP response.
type Answer struct {
	Status     int
	Body       []byte
	RetryAfter time.Duration // zero when the API did not say
}

// OK reports a 2xx status.
func (a Answer) OK() bool { return a.Status >= 200 && a.Status <= 299 }

// Do sends req and returns the last answer, whatever its status, and how
// many tries reached the API: a broken connection does not count, a stopped
// try does, since it was on its way. refused says whether an answer means
// the API turned the request away for now without acting on it: those are
// sent again. Server errors and broken connections are too, except for a
// POST, which may have worked and would then create something twice.
func Do(hc *http.Client, req *http.Request, refused func(Answer) bool) (a Answer, reached int, err error) {
	repeatable := req.Method != http.MethodPost
	for tries := 1; ; tries++ {
		if err := req.Context().Err(); err != nil {
			return a, reached, err
		}
		a, err = send(hc, req)
		if err == nil || req.Context().Err() != nil {
			reached++
		}
		var temporary bool
		if err != nil {
			temporary = repeatable && isConnectionError(req, err)
		} else {
			temporary = refused(a) || repeatable && a.Status >= http.StatusInternalServerError
		}
		wait := max(backoff(tries), a.RetryAfter)
		if !temporary || tries == maxTries || wait > maxWait {
			return a, reached, err
		}
		select {
		case <-req.Context().Done():
			return Answer{}, reached, req.Context().Err()
		case <-time.After(wait):
		}
	}
}

// send makes one try. Stopping cannot call back a write already sent: the
// API applies it, so its answer is waited for, up to the client's timeout.
func send(hc *http.Client, req *http.Request) (Answer, error) {
	ctx := req.Context()
	if req.Method != http.MethodGet {
		ctx = context.WithoutCancel(ctx)
	}
	req = req.Clone(ctx)
	if req.GetBody != nil {
		body, err := req.GetBody()
		if err != nil {
			return Answer{}, err
		}
		req.Body = body
	}
	resp, err := hc.Do(req)
	if err != nil {
		return Answer{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return Answer{}, err
	}
	if len(body) > maxBody {
		return Answer{}, errTooLarge
	}
	seconds, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
	return Answer{Status: resp.StatusCode, Body: body, RetryAfter: time.Duration(seconds) * time.Second}, nil
}

// isConnectionError leaves out the failures that trying again cannot fix:
// the user stopped, the login is no longer valid, the answer is too large.
func isConnectionError(req *http.Request, err error) bool {
	var login *oauth2.RetrieveError
	return req.Context().Err() == nil && !errors.As(err, &login) && !errors.Is(err, errTooLarge)
}

// backoff doubles with each try, plus up to half of it at random so that
// playlists copied in parallel do not all come back at once.
func backoff(tries int) time.Duration {
	wait := FirstWait << (tries - 1)
	return wait + rand.N(wait/2+1)
}
