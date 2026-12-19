package httptransport

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/JN13012/argos/sdk/internal/sse"
)

func TestRetryConfig(t *testing.T) {
	tr := newTransport(t, Config{Retry: &RetryPolicy{}})
	want := RetryPolicy{2, 500 * time.Millisecond, 8 * time.Second, 2 * time.Minute}
	if tr.retry != want {
		t.Fatalf("policy = %+v, want %+v", tr.retry, want)
	}
	for _, cfg := range []RetryPolicy{
		{MaxAttempts: -1}, {InitialDelay: -1}, {MaxBackoff: -1}, {Budget: -1},
		{InitialDelay: time.Second, MaxBackoff: time.Millisecond},
	} {
		if _, err := New(Config{Retry: &cfg}); !errors.Is(err, ErrConfig) {
			t.Fatalf("policy %+v returned %v", cfg, err)
		}
	}
	tr = newTransport(t, Config{})
	if tr.retry.MaxAttempts != 1 {
		t.Fatal("retry enabled without opt-in")
	}
}

func TestRetryEstablishment(t *testing.T) {
	for _, tc := range []struct {
		name      string
		firstCode int
		firstErr  error
		wantCalls int
	}{
		{name: "immediate success", firstCode: 201, wantCalls: 1},
		{name: "HTTP request timeout", firstCode: 408, wantCalls: 2},
		{name: "rate limited", firstCode: 429, wantCalls: 2},
		{name: "bad gateway", firstCode: 502, wantCalls: 2},
		{name: "unavailable", firstCode: 503, wantCalls: 2},
		{name: "gateway timeout", firstCode: 504, wantCalls: 2},
		{name: "redirect", firstCode: 307, wantCalls: 1},
		{name: "permission", firstCode: 403, wantCalls: 1},
		{name: "internal server error", firstCode: 500, wantCalls: 1},
		{name: "connection reset", firstErr: &net.OpError{Op: "read", Err: syscall.ECONNRESET}, wantCalls: 2},
		{name: "connection refused", firstErr: syscall.ECONNREFUSED, wantCalls: 2},
		{name: "connection aborted", firstErr: syscall.ECONNABORTED, wantCalls: 2},
		{name: "broken pipe", firstErr: syscall.EPIPE, wantCalls: 2},
		{name: "premature EOF", firstErr: io.ErrUnexpectedEOF, wantCalls: 2},
		{name: "EOF", firstErr: io.EOF, wantCalls: 2},
		{name: "network timeout", firstErr: timeoutError{errors.New("private")}, wantCalls: 2},
		{name: "temporary DNS", firstErr: &net.DNSError{IsTemporary: true}, wantCalls: 2},
		{name: "missing DNS record", firstErr: &net.DNSError{IsNotFound: true, IsTemporary: true}, wantCalls: 1},
		{name: "TLS verification", firstErr: &tls.CertificateVerificationError{Err: x509.UnknownAuthorityError{}}, wantCalls: 1},
		{name: "unknown error", firstErr: errors.New("private"), wantCalls: 1},
		{name: "canceled", firstErr: context.Canceled, wantCalls: 1},
		{name: "deadline", firstErr: context.DeadlineExceeded, wantCalls: 1},
		{name: "local validation", firstErr: ErrRequest, wantCalls: 1},
		{name: "invalid config", firstErr: ErrConfig, wantCalls: 1},
		{name: "local limit", firstErr: ErrLimit, wantCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var calls int
				firstBody := &testBody{Reader: strings.NewReader("private")}
				tr := newTransport(t, Config{Retry: &RetryPolicy{}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if calls > 1 {
						if firstBody.closes != 1 || firstBody.reads != 0 {
							t.Fatal("failed response still open or read")
						}
						return withResponse(202, 2, io.NopCloser(strings.NewReader("ok")))(r)
					}
					if tc.firstErr != nil {
						return &http.Response{Body: firstBody}, tc.firstErr
					}
					return withResponse(tc.firstCode, 7, firstBody)(r)
				})})
				res, body, err := tr.Read(t.Context(), Request{URL: endpoint})
				if calls != tc.wantCalls || firstBody.closes != 1 {
					t.Fatalf("calls=%d, closes=%d, err=%v", calls, firstBody.closes, err)
				}
				if calls == 2 && (err != nil || res.StatusCode != 202 || string(body) != "ok") {
					t.Fatalf("recovered response = %v %q %v", res, body, err)
				}
				if tc.firstCode == 201 && (err != nil || res.StatusCode != 201 || string(body) != "private") {
					t.Fatalf("immediate response = %v %q %v", res, body, err)
				}
				if calls == 1 && tc.firstCode != 201 {
					var status *StatusError
					if body != nil || res.StatusCode != 0 || firstBody.reads != 0 ||
						(tc.firstErr == nil && (!errors.As(err, &status) || status.StatusCode != tc.firstCode)) ||
						(tc.firstErr != nil && !errors.Is(err, ErrTransport)) {
						t.Fatalf("terminal response = %v %q %v", res, body, err)
					}
				}
			})
		})
	}
}

func TestRetryExhaustionAndPrivacy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls int
		tr := newTransport(t, Config{Retry: &RetryPolicy{MaxAttempts: 3}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls < 3 {
				return nil, fmt.Errorf("private URL or credential: %w", syscall.ECONNRESET)
			}
			resp, _ := withResponse(504, 31, io.NopCloser(iotest.ErrReader(errors.New("private response body"))))(r)
			resp.Header.Set("Retry-After", "private header")
			return resp, nil
		})})
		_, _, err := tr.Read(t.Context(), Request{URL: endpoint})
		var status *StatusError
		if calls != 3 || !errors.As(err, &status) || status.StatusCode != 504 ||
			err.Error() != "httptransport: HTTP status 504" || errors.Is(err, syscall.ECONNRESET) {
			t.Fatalf("calls=%d, error=%v", calls, err)
		}
	})
}

func TestRetryAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy *RetryPolicy
		req    Request
		want   int
	}{
		{name: "nil policy", want: 1},
		{name: "one attempt", policy: &RetryPolicy{MaxAttempts: 1}, want: 1},
		{name: "disabled per request", policy: &RetryPolicy{}, req: Request{Retry: RetryNever}, want: 1},
		{name: "non idempotent even with header", policy: &RetryPolicy{}, want: 1, req: Request{
			Method: http.MethodPost, Body: strings.NewReader("payload"), Header: http.Header{"Idempotency-Key": {"key"}},
		}},
		{name: "non reconstructible even when authorized", policy: &RetryPolicy{}, want: 1, req: Request{
			Method: http.MethodPost, Retry: RetryReplaySafe, Body: io.NopCloser(strings.NewReader("payload")),
		}},
		{name: "explicit replay for POST", policy: &RetryPolicy{}, want: 2, req: Request{
			Method: http.MethodPost, Retry: RetryReplaySafe, Body: strings.NewReader("payload"),
		}},
		{name: "idempotent PUT", policy: &RetryPolicy{}, want: 2, req: Request{
			Method: http.MethodPut, Body: strings.NewReader("payload"),
		}},
		{name: "invalid mode", policy: &RetryPolicy{}, req: Request{Retry: RetryMode(255)}},
		{name: "factory without body", policy: &RetryPolicy{}, req: Request{GetBody: func() (io.ReadCloser, error) { return http.NoBody, nil }}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var calls int
				tr := newTransport(t, Config{Retry: tc.policy, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.Body != nil {
						bytes, err := io.ReadAll(r.Body)
						r.Body.Close()
						if err != nil || string(bytes) != "payload" {
							t.Fatalf("upload = %q, %v", bytes, err)
						}
					}
					if tc.want == 2 && r.GetBody != nil {
						t.Fatal("SDK reconstruction also exposed to RoundTripper")
					}
					return withResponse(503, 0, http.NoBody)(r)
				})})
				tc.req.URL = endpoint
				_, _, err := tr.Read(t.Context(), tc.req)
				if calls != tc.want || err == nil || tc.want == 0 && !errors.Is(err, ErrRequest) {
					t.Fatalf("calls=%d, error=%v", calls, err)
				}
			})
		})
	}
}

func TestRetryFactoryAndOwnership(t *testing.T) {
	for _, kind := range []string{"success", "failure", "nil reader", "canceled", "canceled with failure", "upload failure", "close failure"} {
		t.Run(kind, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				requestBody := &testBody{Reader: strings.NewReader("same \x00 bytes")}
				replay := &testBody{Reader: strings.NewReader("same \x00 bytes")}
				rejected := &testBody{Reader: strings.NewReader("private")}
				if kind == "upload failure" {
					requestBody.Reader = iotest.ErrReader(syscall.ECONNRESET)
				}
				if kind == "close failure" {
					rejected.closeErr = errors.New("private close failure")
				}
				var calls, rebuilds int
				req := Request{URL: endpoint, Method: http.MethodPost, Body: requestBody, Retry: RetryReplaySafe,
					Header: http.Header{"X-Test": {"original"}},
					GetBody: func() (io.ReadCloser, error) {
						rebuilds++
						if rejected.closes != 1 || requestBody.closes != 1 {
							t.Fatal("previous attempt is not closed")
						}
						switch kind {
						case "failure":
							return replay, errors.New("private factory error")
						case "nil reader":
							return nil, nil
						case "canceled":
							cancel()
						case "canceled with failure":
							cancel()
							return replay, errors.New("private factory error")
						}
						return replay, nil
					},
				}
				tr := newTransport(t, Config{Retry: &RetryPolicy{}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.Header.Get("X-Test") != "original" {
						t.Fatal("headers modified between attempts")
					}
					r.Header.Set("X-Test", "injected change")
					data, err := io.ReadAll(r.Body)
					r.Body.Close()
					if err != nil {
						return nil, err
					}
					if string(data) != "same \x00 bytes" {
						t.Fatalf("upload = %q", data)
					}
					if calls == 1 {
						return withResponse(503, 7, rejected)(r)
					}
					return withResponse(204, 0, http.NoBody)(r)
				})})
				_, _, err := tr.Read(ctx, req)
				switch kind {
				case "success":
					if err != nil || calls != 2 || rebuilds != 1 || replay.closes != 1 {
						t.Fatalf("calls=%d, rebuilds=%d, closes=%d, err=%v", calls, rebuilds, replay.closes, err)
					}
				case "failure":
					if err != ErrRequest || calls != 1 || rebuilds != 1 || replay.closes != 1 {
						t.Fatalf("calls=%d, rebuilds=%d, closes=%d, err=%v", calls, rebuilds, replay.closes, err)
					}
				case "nil reader":
					if err != ErrRequest || calls != 1 || rebuilds != 1 {
						t.Fatalf("calls=%d, rebuilds=%d, err=%v", calls, rebuilds, err)
					}
				case "canceled", "canceled with failure":
					if err != context.Canceled || calls != 1 || rebuilds != 1 || replay.closes != 1 {
						t.Fatalf("calls=%d, rebuilds=%d, closes=%d, err=%v", calls, rebuilds, replay.closes, err)
					}
				case "upload failure":
					if err != ErrTransport || calls != 1 || rebuilds != 0 {
						t.Fatalf("calls=%d, rebuilds=%d, err=%v", calls, rebuilds, err)
					}
				case "close failure":
					var status *StatusError
					if !errors.As(err, &status) || status.StatusCode != 503 || calls != 1 || rebuilds != 0 {
						t.Fatalf("calls=%d, rebuilds=%d, err=%v", calls, rebuilds, err)
					}
				}
				if requestBody.closes != 1 || rejected.reads != 0 || req.Header.Get("X-Test") != "original" {
					t.Fatal("resource or request ownership changed")
				}
			})
		})
	}
}

func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	const rfc850 = "Monday, 02-Jan-06 15:04:05 GMT"
	future := now.Add(17 * time.Second)
	for _, tc := range []struct {
		values []string
		want   time.Duration
	}{
		{nil, 0}, {[]string{""}, 0}, {[]string{"invalid"}, 0}, {[]string{"-7"}, 0},
		{[]string{"+1"}, 0}, {[]string{"1.5"}, 0}, {[]string{"２"}, 0},
		{[]string{"1", "2"}, 0}, {[]string{"1, 2"}, 0}, {[]string{" \t002 "}, 2 * time.Second},
		{[]string{future.Format(http.TimeFormat)}, 17 * time.Second},
		{[]string{future.Format(rfc850)}, 17 * time.Second},
		{[]string{future.Format(time.ANSIC)}, 17 * time.Second},
		{[]string{"Sat, 19 Dec 2026 12:00:17.5 GMT"}, 0},
		{[]string{"Sat Dec 19 12:00:17.5 2026"}, 0},
		{[]string{future.Add(-time.Hour).Format(http.TimeFormat)}, 0},
		{[]string{strings.Replace(future.Format(rfc850), "GMT", "PST", 1)}, 0},
		{[]string{now.AddDate(44, 0, 0).Format(rfc850)}, now.AddDate(44, 0, 0).Sub(now)},
		{[]string{now.AddDate(51, 0, 0).Format(rfc850)}, 0},
		{[]string{"9223372036"}, 9223372036 * time.Second},
		{[]string{"9223372037"}, math.MaxInt64},
		{[]string{"184467440737095516160"}, math.MaxInt64},
		{[]string{"184467440737095516160x"}, 0},
	} {
		if got := retryAfter(tc.values, now); got != tc.want {
			t.Errorf("retryAfter(%q) = %v, want %v", tc.values, got, tc.want)
		}
	}
	// The relative-century interpretation must not normalize an invalid
	// February 29 to March 1 in a non-leap century year.
	if got := retryAfter([]string{"Tuesday, 29-Feb-00 12:00:00 GMT"}, now.AddDate(44, 0, 0)); got != 0 {
		t.Errorf("retryAfter for invalid February 29, 2100 = %v", got)
	}
}

func TestRetryDelaysAndBudgets(t *testing.T) {
	for _, tc := range []struct {
		name       string
		after      string
		budget     time.Duration
		parent     time.Duration
		buffered   time.Duration
		cancelAt   time.Duration
		firstTime  time.Duration
		want       error
		wantStatus bool
		minElapsed time.Duration
		maxElapsed time.Duration
		calls      int
	}{
		{name: "backoff", calls: 2, minElapsed: time.Second, maxElapsed: 2 * time.Second},
		{name: "invalid header falls back", after: "private", calls: 2, minElapsed: time.Second, maxElapsed: 2 * time.Second},
		{name: "minimum from server exceeds backoff cap", after: "7", calls: 2, minElapsed: 7 * time.Second, maxElapsed: 7 * time.Second},
		{name: "HTTP date sets minimum", after: "Sat, 01 Jan 2000 00:00:07 GMT", calls: 2, minElapsed: 7 * time.Second, maxElapsed: 7 * time.Second},
		{name: "server delay equals budget", after: "7", budget: 7 * time.Second, calls: 1, wantStatus: true},
		{name: "server delay exceeds budget", after: "7", budget: 6 * time.Second, calls: 1, wantStatus: true},
		{name: "server delay overflows", after: "999999999999999999999999", calls: 1, wantStatus: true},
		{name: "parent deadline", after: "7", parent: 5 * time.Second, calls: 1, wantStatus: true},
		{name: "read deadline", after: "7", buffered: 5 * time.Second, calls: 1, wantStatus: true},
		{name: "cancel during wait", after: "7", cancelAt: 3 * time.Second, calls: 1, want: context.Canceled, minElapsed: 3 * time.Second, maxElapsed: 3 * time.Second},
		{name: "budget includes first attempt", firstTime: 3 * time.Second, after: "7", budget: 9 * time.Second, calls: 1, wantStatus: true, minElapsed: 3 * time.Second, maxElapsed: 3 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tc.parent != 0 {
					var stop context.CancelFunc
					ctx, stop = context.WithTimeout(ctx, tc.parent)
					defer stop()
				}
				if tc.cancelAt != 0 {
					go func() {
						time.Sleep(tc.cancelAt)
						cancel()
					}()
				}

				var calls int
				tr := newTransport(t, Config{BufferedTimeout: tc.buffered,
					Retry: &RetryPolicy{InitialDelay: 2 * time.Second, MaxBackoff: 2 * time.Second, Budget: tc.budget},
					RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
						calls++
						if calls > 1 {
							return withResponse(204, 0, http.NoBody)(r)
						}
						time.Sleep(tc.firstTime)
						resp, _ := withResponse(503, 0, http.NoBody)(r)
						if tc.after != "" {
							resp.Header.Set("Retry-After", tc.after)
						}
						return resp, nil
					}),
				})
				start := time.Now()
				_, _, err := tr.Read(ctx, Request{URL: endpoint})
				elapsed := time.Since(start)
				var status *StatusError
				matches := errors.Is(err, tc.want)
				if tc.wantStatus {
					matches = errors.As(err, &status) && status.StatusCode == 503
				}
				if calls != tc.calls || !matches || elapsed < tc.minElapsed || elapsed > tc.maxElapsed {
					t.Fatalf("calls=%d, elapsed=%v, error=%v", calls, elapsed, err)
				}
			})
		})
	}
}

func TestRetryBackoff(t *testing.T) {
	delay := 500 * time.Millisecond
	for _, want := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second, 3 * time.Second, 3 * time.Second} {
		if delay != want {
			t.Fatalf("backoff = %v, want %v", delay, want)
		}
		delay = nextBackoff(delay, 3*time.Second)
	}
	if nextBackoff(math.MaxInt64-1, math.MaxInt64) != math.MaxInt64 {
		t.Fatal("backoff overflow")
	}
	for _, delay := range []time.Duration{1, 11, time.Second, math.MaxInt64} {
		for range 200 {
			got := jitter(delay)
			if got > delay || got < delay-delay/2 {
				t.Fatalf("jitter %v outside interval for %v", got, delay)
			}
		}
	}
}

func TestRetryExpirationDuringExchange(t *testing.T) {
	for _, callerBound := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			ctx := t.Context()
			timeout := time.Second
			if callerBound {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
				timeout = 30 * time.Second
			}
			var calls int
			tr := newTransport(t, Config{Retry: &RetryPolicy{Budget: timeout}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				<-r.Context().Done()
				return nil, syscall.ECONNRESET
			})})
			start := time.Now()
			err := tr.Stream(ctx, Request{URL: endpoint}, func(Response, io.Reader) error {
				t.Fatal("unexpected consumer call")
				return nil
			})
			if calls != 1 || err != context.DeadlineExceeded || time.Since(start) != time.Second {
				t.Fatalf("calls=%d, elapsed=%v, error=%v", calls, time.Since(start), err)
			}
		})
	}
}

type cancelOnClose struct {
	io.Reader
	cancel context.CancelFunc
}

func (b cancelOnClose) Close() error {
	b.cancel()
	return nil
}

func TestRetryCancellationDuringCleanup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls int
	tr := newTransport(t, Config{Retry: &RetryPolicy{}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		return withResponse(503, 0, cancelOnClose{strings.NewReader(""), cancel})(r)
	})})
	if _, _, err := tr.Read(ctx, Request{URL: endpoint}); err != context.Canceled || calls != 1 {
		t.Fatalf("calls=%d, error=%v", calls, err)
	}
}

func TestRetryStopsAtResponseConsumption(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls, consumers int
		rejected := &testBody{Reader: strings.NewReader("data: private\n\n")}
		eventData := "data: once\n\ndata: incomplete"
		partial := &testBody{Reader: strings.NewReader(eventData)}
		tr := newTransport(t, Config{Retry: &RetryPolicy{MaxAttempts: 4}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return withResponse(503, 30, rejected)(r)
			}
			return withResponse(200, int64(len(eventData)+3), partial)(r)
		})})
		var events []string
		err := tr.Stream(t.Context(), Request{URL: endpoint}, func(_ Response, body io.Reader) error {
			consumers++
			decoder := sse.NewDecoder(body, sse.Limits{})
			for {
				event, err := decoder.Next()
				if err != nil {
					return err
				}
				events = append(events, event.Data)
			}
		})
		if calls != 2 || consumers != 1 || len(events) != 1 || events[0] != "once" ||
			!errors.Is(err, io.ErrUnexpectedEOF) || rejected.closes != 1 || partial.closes != 1 || rejected.reads != 0 {
			t.Fatalf("calls=%d, consumers=%d, events=%v, error=%v", calls, consumers, events, err)
		}
	})
}

func TestRetryNeverRetriesAcceptedResponse(t *testing.T) {
	for _, test := range []struct {
		name    string
		length  int64
		consume error
		want    error
	}{
		{name: "buffer limit", length: 4, want: ErrLimit},
		{name: "buffer truncation", length: 5, want: io.ErrUnexpectedEOF},
		{name: "consumer error resembling a retryable status", length: 4, consume: &StatusError{StatusCode: 503}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls int
			resp := &testBody{Reader: strings.NewReader("1234")}
			cfg := Config{Retry: &RetryPolicy{}, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return withResponse(200, test.length, resp)(r)
			})}
			if test.want == ErrLimit {
				cfg.MaxResponseBytes = 1
			}
			tr := newTransport(t, cfg)
			req := Request{URL: endpoint}
			if test.consume != nil {
				if err := tr.Stream(t.Context(), req, func(Response, io.Reader) error { return test.consume }); err != test.consume {
					t.Fatalf("consumer error = %v", err)
				}
			} else {
				res, body, err := tr.Read(t.Context(), req)
				if !errors.Is(err, test.want) || res.StatusCode != 0 || body != nil {
					t.Fatalf("buffered result = %v %q %v", res, body, err)
				}
			}
			if calls != 1 || resp.closes != 1 {
				t.Fatalf("calls=%d, closes=%d", calls, resp.closes)
			}
		})
	}
}

func TestRetryConcurrent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var seen sync.Map
		policy := &RetryPolicy{MaxAttempts: 2}
		tr := newTransport(t, Config{Retry: policy, RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			key := r.URL.RawQuery
			if _, duplicate := seen.LoadOrStore(key, true); !duplicate {
				return withResponse(503, 0, http.NoBody)(r)
			}
			return withResponse(200, int64(len(key)), io.NopCloser(strings.NewReader(key)))(r)
		})})
		policy.MaxAttempts = 1
		var group sync.WaitGroup
		for i := range 24 {
			group.Go(func() {
				query := fmt.Sprintf("id=%d", i)
				res, body, err := tr.Read(t.Context(), Request{URL: endpoint + "?" + query})
				if err != nil || res.StatusCode != 200 || string(body) != query {
					t.Errorf("request %s: %v %q %v", query, res, body, err)
				}
			})
		}
		group.Wait()
	})
}
