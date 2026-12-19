package httptransport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/JN13012/argos/sdk/internal/sse"
)

const endpoint = "https://example.invalid/path"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type testBody struct {
	io.Reader
	reads, closes int
	closeErr      error
}

func (b *testBody) Read(p []byte) (int, error) {
	b.reads++
	return b.Reader.Read(p)
}

func (b *testBody) Close() error {
	b.closes++
	return b.closeErr
}

func newTransport(t *testing.T, cfg Config) *Transport {
	t.Helper()
	tr, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tr.CloseIdleConnections)
	return tr
}

func withResponse(status int, contentLength int64, body io.ReadCloser) roundTripFunc {
	return func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status, Body: body, ContentLength: contentLength,
			Header: http.Header{"Content-Type": {"text/plain"}},
		}, nil
	}
}

func TestConfig(t *testing.T) {
	for _, cfg := range []Config{
		{MaxResponseBytes: -1}, {MaxResponseBytes: math.MaxInt64},
		{BufferedTimeout: -1}, {DialTimeout: -1}, {TLSHandshakeTimeout: -1},
		{ResponseHeaderTimeout: -1},
		{RoundTripper: withResponse(200, 0, http.NoBody), ProxyFromEnvironment: true},
		{RoundTripper: withResponse(200, 0, http.NoBody), DialTimeout: time.Second},
	} {
		if _, err := New(cfg); !errors.Is(err, ErrConfig) {
			t.Fatalf("configuration yielded %v", err)
		}
	}
	tr := newTransport(t, Config{})
	network := tr.roundTripper.(*http.Transport)
	if network.Proxy != nil || network.TLSClientConfig != nil && network.TLSClientConfig.InsecureSkipVerify ||
		network.TLSHandshakeTimeout != 10*time.Second || network.ResponseHeaderTimeout != time.Minute ||
		network.MaxResponseHeaderBytes != 1<<20 || tr.maxResponseBytes != 8<<20 || tr.bufferedTimeout != 2*time.Minute {
		t.Fatal("unexpected defaults")
	}
	tr = newTransport(t, Config{
		ProxyFromEnvironment: true, DialTimeout: time.Second, TLSHandshakeTimeout: 2 * time.Second,
		ResponseHeaderTimeout: 3 * time.Second, BufferedTimeout: 4 * time.Second, MaxResponseBytes: 123,
	})
	network = tr.roundTripper.(*http.Transport)
	if network.Proxy == nil || network.TLSHandshakeTimeout != 2*time.Second ||
		network.ResponseHeaderTimeout != 3*time.Second || tr.bufferedTimeout != 4*time.Second ||
		tr.maxResponseBytes != 123 {
		t.Fatal("configuration not applied")
	}
}

func TestRequest(t *testing.T) {
	requestBody := &testBody{Reader: strings.NewReader("payload")}
	ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(time.Hour))
	defer cancel()
	req := Request{
		Method: http.MethodPost, URL: endpoint + "?x=1", Body: requestBody,
		Header: http.Header{"X-Test": {"one", "two"}},
	}
	tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(got *http.Request) (*http.Response, error) {
		if got.Method != req.Method || got.URL.String() != req.URL ||
			strings.Join(got.Header.Values("X-Test"), ",") != "one,two" {
			t.Fatalf("outgoing request mismatch: %v %v %v", got.Method, got.URL, got.Header)
		}
		got.Header.Set("X-Test", "changed")
		gotDeadline, _ := got.Context().Deadline()
		if deadline, _ := ctx.Deadline(); !gotDeadline.Equal(deadline) {
			t.Fatalf("stream deadline %v, want %v", gotDeadline, deadline)
		}
		payload, err := io.ReadAll(got.Body)
		if string(payload) != "payload" || err != nil {
			t.Fatalf("request body %q, %v", payload, err)
		}
		if err := got.Body.Close(); err != nil {
			t.Fatal(err)
		}
		return withResponse(201, 0, http.NoBody)(got)
	})})
	called := false
	if err := tr.Stream(ctx, req, func(info Response, r io.Reader) error {
		called = true
		if info.StatusCode != 201 || info.Header.Get("Content-Type") != "text/plain" {
			t.Fatalf("response metadata %+v", info)
		}
		return nil
	}); err != nil || !called || req.Header.Get("X-Test") != "one" || requestBody.closes != 1 {
		t.Fatalf("result %v, called %t, headers %v, closes %d", err, called, req.Header, requestBody.closes)
	}
}

func TestPreflight(t *testing.T) {
	tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected request")
		return nil, nil
	})})
	body := &testBody{Reader: strings.NewReader("secret")}
	for _, req := range []Request{
		{URL: "https://user:secret@example.invalid"}, {URL: "https:///secret"},
		{URL: "file:///secret"}, {URL: endpoint + "#secret"}, {URL: "https://[%secret"},
		{URL: endpoint, Method: "invalid secret"}, {URL: "/secret"}, {URL: "http:secret"},
	} {
		req.Body = body
		if _, _, err := tr.Read(t.Context(), req); err != ErrRequest || body.closes != 0 {
			t.Fatalf("preflight error %v, closes %d", err, body.closes)
		}
	}
	if _, _, err := tr.Read(nil, Request{URL: endpoint}); err != ErrRequest {
		t.Fatal(err)
	}
	if err := tr.Stream(t.Context(), Request{URL: endpoint}, nil); err != ErrRequest {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := tr.Read(ctx, Request{URL: endpoint}); err != context.Canceled {
		t.Fatal(err)
	}
	ctx, cancel = context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()
	if _, _, err := tr.Read(ctx, Request{URL: endpoint}); err != context.DeadlineExceeded {
		t.Fatal(err)
	}
}

func TestBufferedBody(t *testing.T) {
	for _, tc := range []struct {
		name, method, data string
		length             int64
		wantErr, cause     error
	}{
		{name: "empty", length: 0},
		{name: "HEAD metadata", method: http.MethodHead, length: 100},
		{name: "exact unknown", data: "1234", length: -1},
		{name: "exact declared", data: "1234", length: 4},
		{name: "over limit", data: "123456", length: -1, wantErr: ErrLimit},
		{name: "short declared", data: "12", length: 3, wantErr: ErrRead, cause: io.ErrUnexpectedEOF},
		{name: "over declared", data: "123", length: 2, wantErr: ErrRead},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &testBody{Reader: iotest.OneByteReader(strings.NewReader(tc.data))}
			tr := newTransport(t, Config{MaxResponseBytes: 4, RoundTripper: withResponse(200, tc.length, body)})
			info, data, err := tr.Read(t.Context(), Request{Method: tc.method, URL: endpoint})
			if !errors.Is(err, tc.wantErr) || tc.cause != nil && !errors.Is(err, tc.cause) || body.closes != 1 {
				t.Fatalf("read returned %v, closes %d", err, body.closes)
			}
			if err == nil && (info.StatusCode != 200 || string(data) != tc.data) {
				t.Fatalf("successful response %+v %q", info, data)
			}
			if err != nil && (info.StatusCode != 0 || data != nil) {
				t.Fatalf("partial response leaked: %+v %q", info, data)
			}
			if tc.wantErr == ErrLimit && body.reads != 5 {
				t.Fatalf("limit probe read %d bytes, want 5", body.reads)
			}
		})
	}
}

func TestStatusNeverReadsBody(t *testing.T) {
	for _, status := range []int{101, 301, 302, 307, 308, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			body := &testBody{Reader: iotest.ErrReader(errors.New("secret")), closeErr: errors.New("secret")}
			tr := newTransport(t, Config{RoundTripper: withResponse(status, -1, body)})
			err := tr.Stream(t.Context(), Request{URL: endpoint}, func(Response, io.Reader) error {
				t.Fatal("consumer called for rejected status")
				return nil
			})
			var rejected *StatusError
			if !errors.As(err, &rejected) || rejected.StatusCode != status ||
				body.reads != 0 || body.closes != 1 || strings.Contains(fmt.Sprint(err), "secret") {
				t.Fatalf("status error %v, reads %d, closes %d", err, body.reads, body.closes)
			}
		})
	}
}

type timeoutError struct{ error }

func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return false }

func TestPrivateErrors(t *testing.T) {
	secret := errors.New("private body, API key and URL")
	for _, tc := range []struct {
		name                  string
		roundErr, readErr     error
		closeErr, kind, cause error
	}{
		{name: "transport", roundErr: secret, kind: ErrTransport},
		{name: "network timeout", roundErr: timeoutError{secret}, kind: ErrTransport, cause: context.DeadlineExceeded},
		{name: "transport cancellation", roundErr: fmt.Errorf("%w: %w", secret, context.Canceled), kind: ErrTransport, cause: context.Canceled},
		{name: "read", readErr: secret, closeErr: secret, kind: ErrRead},
		{name: "unexpected EOF", readErr: fmt.Errorf("%w: %w", io.ErrUnexpectedEOF, secret), kind: ErrRead, cause: io.ErrUnexpectedEOF},
		{name: "close", closeErr: secret, kind: ErrClose},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &testBody{Reader: strings.NewReader(""), closeErr: tc.closeErr}
			if tc.readErr != nil {
				body.Reader = iotest.ErrReader(tc.readErr)
			}
			tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: 200, ContentLength: -1, Body: body}, tc.roundErr
			})})
			_, _, err := tr.Read(t.Context(), Request{URL: endpoint, Header: http.Header{"Authorization": {"private token"}}})
			var privateTimeout timeoutError
			if !errors.Is(err, tc.kind) || tc.cause != nil && !errors.Is(err, tc.cause) ||
				errors.Is(err, secret) || errors.As(err, &privateTimeout) ||
				strings.Contains(fmt.Sprintf("%+v", err), "private") || body.closes != 1 {
				t.Fatalf("unexpected error %v or closes %d", err, body.closes)
			}
		})
	}
	tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, nil
	})})
	if _, _, err := tr.Read(t.Context(), Request{URL: endpoint}); err != ErrTransport {
		t.Fatal(err)
	}
}

func TestBufferedDeadlineCoversBody(t *testing.T) {
	tr := newTransport(t, Config{
		BufferedTimeout: 50 * time.Millisecond,
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if _, ok := req.Context().Deadline(); !ok {
				t.Fatal("buffered request missing deadline")
			}
			return &http.Response{
				StatusCode: 200, ContentLength: -1,
				Body: io.NopCloser(readFunc(func([]byte) (int, error) {
					<-req.Context().Done()
					return 0, req.Context().Err()
				})),
			}, nil
		}),
	})
	if _, _, err := tr.Read(t.Context(), Request{URL: endpoint}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestCancellationBeforeBodyRead(t *testing.T) {
	for _, cancelDuringExchange := range []bool{false, true} {
		ctx, cancel := context.WithCancel(t.Context())
		body := &testBody{Reader: strings.NewReader("unread")}
		tr := newTransport(t, Config{RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if cancelDuringExchange {
				cancel()
			}
			return withResponse(200, -1, body)(r)
		})})
		err := tr.Stream(ctx, Request{URL: endpoint}, func(_ Response, r io.Reader) error {
			if cancelDuringExchange {
				t.Error("consumer called after cancellation during exchange")
			}
			cancel()
			if n, err := r.Read(make([]byte, 1)); n != 0 || err != context.Canceled {
				t.Errorf("canceled read returned %d bytes, %v", n, err)
			}
			return nil
		})
		cancel()
		if err != context.Canceled || body.reads != 0 || body.closes != 1 {
			t.Fatalf("canceled exchange returned %v, reads %d, closes %d", err, body.reads, body.closes)
		}
	}
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestSSELifecycle(t *testing.T) {
	for _, tc := range []struct {
		name, tail string
		limits     sse.Limits
		stop       bool
		want       error
	}{
		{name: "EOF", tail: "data: bye\n\n"},
		{name: "consumer stopped", stop: true},
		{name: "decode error", tail: "data: line over the configured limit\n\n", limits: sse.Limits{LineBytes: 12}, want: sse.ErrLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &testBody{Reader: iotest.OneByteReader(strings.NewReader("data: hi\r\n\r\n" + tc.tail))}
			tr := newTransport(t, Config{MaxResponseBytes: 1, RoundTripper: withResponse(200, -1, body)})
			err := tr.Stream(t.Context(), Request{URL: endpoint}, func(_ Response, r io.Reader) error {
				d := sse.NewDecoder(r, tc.limits)
				first, err := d.Next()
				if err != nil || first.Data != "hi" || body.closes != 0 {
					t.Fatalf("first event %+v, %v, closes %d", first, err, body.closes)
				}
				if tc.stop {
					if body.reads > len("data: hi\r\n\r\n") {
						t.Fatalf("transport read ahead: %d reads", body.reads)
					}
					return nil
				}
				last, err := d.Next()
				if tc.want != nil {
					return err
				}
				if err != nil || last.Data != "bye" {
					t.Fatalf("last event %+v, %v", last, err)
				}
				if _, err = d.Next(); err != io.EOF {
					t.Fatalf("stream end: %v", err)
				}
				return nil
			})
			if !errors.Is(err, tc.want) || body.closes != 1 {
				t.Fatalf("stream error %v and closes %d, want %v and 1", err, body.closes, tc.want)
			}
		})
	}
}

func TestStreamClosesOnPanic(t *testing.T) {
	body := &testBody{Reader: strings.NewReader("unused")}
	tr := newTransport(t, Config{RoundTripper: withResponse(200, -1, body)})
	defer func() {
		if recovered := recover(); recovered != "consumer panic" || body.closes != 1 {
			t.Errorf("recovered %v and closes %d", recovered, body.closes)
		}
	}()
	_ = tr.Stream(t.Context(), Request{URL: endpoint}, func(Response, io.Reader) error {
		panic("consumer panic")
	})
}
