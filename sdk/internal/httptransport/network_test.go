package httptransport

import (
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JN13012/argos/sdk/internal/sse"
)

func TestNetworkStreamingCancellation(t *testing.T) {
	serverDone := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(serverDone)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: fr")
		w.(http.Flusher).Flush()
		_, _ = io.WriteString(w, "agment\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	readStarted := make(chan struct{})
	canceled := make(chan struct{})
	go func() {
		defer close(canceled)
		select {
		case <-readStarted:
			cancel()
		case <-ctx.Done():
		}
	}()
	tr := newTransport(t, Config{})
	err := tr.Stream(ctx, Request{URL: server.URL}, func(info Response, r io.Reader) error {
		var firstDelivered bool
		d := sse.NewDecoder(readFunc(func(p []byte) (int, error) {
			if firstDelivered {
				close(readStarted)
			}
			return r.Read(p)
		}), sse.Limits{})
		first, err := d.Next()
		if err != nil || first.Data != "fragment" || info.Header.Get("Content-Type") != "text/event-stream" {
			t.Fatalf("first event %+v, error %v, headers %v", first, err, info.Header)
		}
		firstDelivered = true
		_, err = d.Next()
		return err
	})
	<-canceled
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("stream error %v", err)
	}
	select {
	case <-serverDone:
	case <-time.After(5 * time.Second):
		t.Fatal("server did not observe cancellation")
	}
}

func TestCancellationDuringSSEReadClosesBody(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	go func() {
		select {
		case <-started:
			cancel()
		case <-ctx.Done():
		}
	}()
	body := &testBody{}
	tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body.Reader = readFunc(func([]byte) (int, error) {
			close(started)
			<-r.Context().Done()
			return 0, errors.New("private I/O diagnostic")
		})
		return withResponse(200, -1, body)(r)
	})})
	err := tr.Stream(ctx, Request{URL: endpoint}, func(_ Response, r io.Reader) error {
		_, err := sse.NewDecoder(r, sse.Limits{}).Next()
		return err
	})
	if err != context.Canceled || body.reads != 1 || body.closes != 1 {
		t.Fatalf("cancellation error %v, reads %d, closes %d", err, body.reads, body.closes)
	}
}

func TestNetworkRedirectNeverFollows(t *testing.T) {
	for _, status := range []int{302, 307} {
		var originCalls, targetCalls atomic.Int32
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			targetCalls.Add(1)
			w.WriteHeader(http.StatusNoContent)
		}))
		t.Cleanup(target.Close)
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if originCalls.Add(1) > 1 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if r.Header.Get("Authorization") != "synthetic token" ||
				r.Header.Get("X-Private") != "synthetic secret" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			http.Redirect(w, r, target.URL, status)
		}))
		t.Cleanup(origin.Close)

		tr := newTransport(t, Config{})
		req := Request{
			Method: http.MethodPost, URL: origin.URL,
			Header: http.Header{"Authorization": {"synthetic token"}, "X-Private": {"synthetic secret"}},
			Body:   strings.NewReader("synthetic payload"),
		}
		_, _, err := tr.Read(t.Context(), req)
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.StatusCode != status ||
			originCalls.Load() != 1 || targetCalls.Load() != 0 {
			t.Fatalf("redirect returned %v, origin calls %d, target calls %d", err, originCalls.Load(), targetCalls.Load())
		}
	}
}

func TestNetworkTLSVerification(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	req := Request{URL: server.URL}
	tr := newTransport(t, Config{})
	if _, _, err := tr.Read(t.Context(), req); err != ErrTransport || requests.Load() != 0 {
		t.Fatalf("untrusted certificate: %v, requests %d", err, requests.Load())
	}
	tr = newTransport(t, Config{RoundTripper: server.Client().Transport})
	if info, _, err := tr.Read(t.Context(), req); err != nil || info.StatusCode != 204 || requests.Load() != 1 {
		t.Fatalf("trusted certificate: %+v, %v, requests %d", info, err, requests.Load())
	}
}

func TestNetworkTruncationAndDecompression(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/truncated":
			w.Header().Set("Content-Length", "100")
			_, _ = io.WriteString(w, "abc")
		case "/gzip":
			w.Header().Set("Content-Encoding", "gzip")
			zip := gzip.NewWriter(w)
			_, _ = io.WriteString(zip, strings.Repeat("x", 256))
			_ = zip.Close()
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	tr := newTransport(t, Config{MaxResponseBytes: 64})
	if _, _, err := tr.Read(t.Context(), Request{URL: server.URL + "/truncated"}); !errors.Is(err, ErrRead) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncation error %v", err)
	}
	if _, _, err := tr.Read(t.Context(), Request{URL: server.URL + "/gzip"}); err != ErrLimit {
		t.Fatalf("decompression limit error %v", err)
	}
}

func TestNetworkConnectionReuseAndConcurrentReads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	t.Cleanup(server.Close)
	tr := newTransport(t, Config{})
	req := Request{URL: server.URL}
	var connections, reused atomic.Int32
	ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			connections.Add(1)
			if info.Reused {
				reused.Add(1)
			}
		},
	})
	for range 2 {
		if _, body, err := tr.Read(ctx, req); err != nil || string(body) != "ok" {
			t.Fatalf("read returned %q, %v", body, err)
		}
	}
	if connections.Load() != 2 || reused.Load() != 1 {
		t.Fatal("second request did not reuse the connection")
	}
	for i := range 12 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			if _, body, err := tr.Read(t.Context(), req); err != nil || string(body) != "ok" {
				t.Errorf("concurrent read returned %q, %v", body, err)
			}
		})
	}
}
