package pdns

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTransportFailure(t *testing.T) {
	var calls atomic.Int32
	client, err := NewClient(WithBaseURL("https://example.test/api/v1/"), WithAPIKey("private-test-key"), WithRetries(0), WithHTTPClient(&http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		if r.URL.Path != "/api/v1/servers" {
			t.Error(r.URL.Path)
		}
		return nil, errors.New("private-test-key")
	})}))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = client.Server.List(t.Context())
	if !errors.Is(err, ErrTransport) || calls.Load() != 1 {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v %v", client, client, client, err), "private-test-key") {
		t.Fatal("exposed credential")
	}
}

func TestCancelRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls atomic.Int32
	c := fixture(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		time.AfterFunc(10*time.Millisecond, cancel)
	})
	_, _, e := c.Server.List(ctx)
	if !errors.Is(e, context.Canceled) || calls.Load() != 1 {
		t.Fatal(e)
	}
}

func TestDeniedRRSetChange(t *testing.T) {
	for _, code := range []int{403, 503} {
		var calls atomic.Int32
		c := fixture(t, func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(code) })
		r, e := c.RRSet.Delete(t.Context(), "example.", "example.", "TXT")
		if e == nil || r.StatusCode != code || calls.Load() != 1 || IsUnauthorized(e) != (code == 403) {
			t.Fatal(r, e)
		}
	}
}

func TestClientOptions(t *testing.T) {
	for _, opt := range []Option{WithServerID(".."), WithRetries(6), WithBaseURL("https://secret@example.test"), WithBaseURL("file:///data"), WithTimeout(-time.Second), WithAPIKey("bad\nvalue")} {
		if _, e := NewClient(WithBaseURL("https://example.test"), WithAPIKey("key"), opt); e == nil {
			t.Fatal("invalid option accepted")
		}
	}
}
