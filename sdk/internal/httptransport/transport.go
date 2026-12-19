// Package httptransport exchanges HTTP requests and scopes response body ownership.
package httptransport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"time"
)

// Config controls the response budget and the default network transport.
// Zero durations and MaxResponseBytes select defaults. Negative values are invalid.
type Config struct {
	MaxResponseBytes      int64
	BufferedTimeout       time.Duration
	DialTimeout           time.Duration
	TLSHandshakeTimeout   time.Duration
	ResponseHeaderTimeout time.Duration
	ProxyFromEnvironment  bool

	// Retry enables SDK retries. A nil policy preserves single-attempt behavior.
	Retry *RetryPolicy

	// RoundTripper replaces the network transport. Its owner configures
	// network timeouts, TLS and proxies. It must honor request contexts and
	// must not add its own application-level retry policy.
	RoundTripper http.RoundTripper
}

// Transport is reusable and safe for concurrent calls with independent requests.
type Transport struct {
	roundTripper     http.RoundTripper
	maxResponseBytes int64
	bufferedTimeout  time.Duration
	retry            RetryPolicy
}

// New validates cfg and builds a transport with a reusable connection pool by default.
func New(cfg Config) (*Transport, error) {
	if cfg.MaxResponseBytes < 0 || cfg.MaxResponseBytes >= math.MaxInt {
		return nil, fmt.Errorf("%w: invalid response byte limit", ErrConfig)
	}
	if cfg.BufferedTimeout < 0 || cfg.DialTimeout < 0 ||
		cfg.TLSHandshakeTimeout < 0 || cfg.ResponseHeaderTimeout < 0 {
		return nil, fmt.Errorf("%w: negative timeout", ErrConfig)
	}
	if cfg.RoundTripper != nil && (cfg.DialTimeout != 0 || cfg.TLSHandshakeTimeout != 0 ||
		cfg.ResponseHeaderTimeout != 0 || cfg.ProxyFromEnvironment) {
		return nil, fmt.Errorf("%w: network options with a custom round tripper", ErrConfig)
	}
	retry, err := normalizeRetry(cfg.Retry)
	if err != nil {
		return nil, err
	}

	rt := cfg.RoundTripper
	if rt == nil {
		dialer := &net.Dialer{
			Timeout:   durationOr(cfg.DialTimeout, 30*time.Second),
			KeepAlive: 30 * time.Second,
		}
		native := &http.Transport{
			DialContext:            dialer.DialContext,
			ForceAttemptHTTP2:      true,
			MaxIdleConns:           100,
			IdleConnTimeout:        90 * time.Second,
			TLSHandshakeTimeout:    durationOr(cfg.TLSHandshakeTimeout, 10*time.Second),
			ResponseHeaderTimeout:  durationOr(cfg.ResponseHeaderTimeout, 60*time.Second),
			ExpectContinueTimeout:  time.Second,
			MaxResponseHeaderBytes: 1 << 20,
		}
		if cfg.ProxyFromEnvironment {
			native.Proxy = http.ProxyFromEnvironment
		}
		rt = native
	}
	limit := cfg.MaxResponseBytes
	if limit == 0 {
		limit = 8 << 20
	}
	return &Transport{
		roundTripper:     rt,
		maxResponseBytes: limit,
		bufferedTimeout:  durationOr(cfg.BufferedTimeout, 2*time.Minute),
		retry:            retry,
	}, nil
}

func durationOr(value, fallback time.Duration) time.Duration {
	if value == 0 {
		return fallback
	}
	return value
}

// Request describes one logical exchange. A body implementing io.Closer transfers to
// the round tripper once called. On preflight failure it remains caller-owned.
type Request struct {
	Method string
	URL    string
	Header http.Header
	Body   io.Reader

	// GetBody optionally reconstructs Body for an SDK retry. Each successful
	// call must return a fresh, independent reader over the exact same bytes.
	// Without it only bodyless requests and readers recognized by net/http
	// can be retried. Keep any underlying bytes immutable until the exchange
	// ends. The factory must return promptly.
	GetBody func() (io.ReadCloser, error)

	// Retry controls replay authorization independently of body reconstruction.
	Retry RetryMode
}

// Response contains the status and headers of an accepted response.
type Response struct {
	StatusCode int
	Header     http.Header
}

// Read reads a complete 2xx response within the configured byte and time
// budgets. It returns no response or body on failure.
func (t *Transport) Read(ctx context.Context, req Request) (Response, []byte, error) {
	if ctx == nil {
		return Response{}, nil, ErrRequest
	}
	ctx, cancel := context.WithTimeout(ctx, t.bufferedTimeout)
	defer cancel()

	var response Response
	var body []byte
	err := t.exchange(ctx, req, func(info Response, reader *responseReader) error {
		response = info
		var err error
		body, err = io.ReadAll(io.LimitReader(reader, t.maxResponseBytes+1))
		if int64(len(body)) > t.maxResponseBytes {
			return ErrLimit
		}
		return err
	})
	if err != nil {
		return Response{}, nil, err
	}
	return response, body, nil
}

// Stream passes a 2xx response to consume on the calling goroutine. Its reader
// is valid only during consume and must be read serially. Returning stops the
// exchange and closes the body, even if unread. The caller returns read or
// decoding errors from consume. An enabled retry budget also bounds ctx.
func (t *Transport) Stream(ctx context.Context, req Request, consume func(Response, io.Reader) error) error {
	if ctx == nil || consume == nil {
		return ErrRequest
	}
	return t.exchange(ctx, req, func(info Response, reader *responseReader) error {
		return consume(info, reader)
	})
}

// CloseIdleConnections asks the round tripper, if supported, to close only
// idle pooled connections.
func (t *Transport) CloseIdleConnections() {
	if closer, ok := t.roundTripper.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

func prepareRequest(ctx context.Context, input Request) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, input.Method, input.URL, input.Body)
	if err != nil || req.URL.Hostname() == "" || req.URL.User != nil ||
		req.URL.Opaque != "" || req.URL.Fragment != "" ||
		(req.URL.Scheme != "http" && req.URL.Scheme != "https") ||
		input.Retry > RetryReplaySafe || (input.Body == nil && input.GetBody != nil) {
		return nil, ErrRequest
	}
	req.Header = input.Header.Clone()
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	return req, nil
}

func (t *Transport) roundTrip(req *http.Request, retry *retryDecision, consume func(Response, *responseReader) error) (err error) {
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	req = req.WithContext(ctx)
	var upload *uploadBody
	if retry != nil && req.Body != nil && req.Body != http.NoBody {
		upload = &uploadBody{ReadCloser: req.Body}
		req.Body = upload
	}
	resp, err := t.roundTripper.RoundTrip(req)
	if resp != nil && resp.Body != nil {
		defer func() {
			// Capture the context state before releasing this exchange's resources.
			contextErr := ctx.Err()
			cancel()
			closeErr := resp.Body.Close()
			if retry != nil && (closeErr != nil || (upload != nil && upload.failed.Load())) {
				retry.allowed = false
			}
			if err == nil {
				switch {
				case contextErr != nil:
					err = contextErr
				case closeErr != nil:
					err = operationError(ErrClose, closeErr)
				}
			}
		}()
	}
	if contextErr := ctx.Err(); contextErr != nil {
		return contextErr
	}
	if err != nil {
		if retry != nil {
			retry.allowed = transientExchangeError(err) && (upload == nil || !upload.failed.Load())
		}
		return operationError(ErrTransport, err)
	}
	if resp == nil || resp.Body == nil {
		return ErrTransport
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if retry != nil && (upload == nil || !upload.failed.Load()) && retryStatus(resp.StatusCode) {
			retry.allowed = true
			retry.after = retryAfter(resp.Header.Values("Retry-After"), time.Now())
		}
		return &StatusError{StatusCode: resp.StatusCode}
	}

	remaining := resp.ContentLength
	if req.Method == http.MethodHead || resp.StatusCode == http.StatusNoContent {
		remaining = 0
	}
	return consume(Response{StatusCode: resp.StatusCode, Header: resp.Header.Clone()},
		&responseReader{ctx: ctx, source: resp.Body, remaining: remaining})
}

// responseReader checks the length of the body exposed by net/http (which
// reports an unknown length for transparently decompressed responses).
type responseReader struct {
	ctx       context.Context
	source    io.Reader
	remaining int64
}

func (r *responseReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.source.Read(p)
	if r.remaining >= 0 {
		if int64(n) > r.remaining {
			n = int(r.remaining)
			r.remaining = 0
			return n, ErrRead
		}
		r.remaining -= int64(n)
		if err == io.EOF && r.remaining > 0 {
			err = io.ErrUnexpectedEOF
		}
	}
	if err != nil && err != io.EOF {
		if ctxErr := r.ctx.Err(); ctxErr != nil {
			return n, ctxErr
		}
		err = operationError(ErrRead, err)
	}
	return n, err
}

// ErrConfig reports invalid transport settings.
var ErrConfig = errors.New("httptransport: invalid configuration")

// ErrRequest reports an invalid request or missing context or consumer.
var ErrRequest = errors.New("httptransport: invalid request")

// ErrTransport reports a failure before a response can be consumed.
var ErrTransport = errors.New("httptransport: exchange failed")

// ErrRead reports a response body read or framing failure.
var ErrRead = errors.New("httptransport: response read failed")

// ErrClose reports a response body close failure.
var ErrClose = errors.New("httptransport: response close failed")

// ErrLimit reports a buffered response exceeding its configured byte limit.
var ErrLimit = errors.New("httptransport: response exceeds byte limit")

// StatusError reports a rejected HTTP status without remote diagnostic text.
type StatusError struct {
	StatusCode int
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("httptransport: HTTP status %d", e.StatusCode)
}

// Retain only stable causes. Even wrapped network errors may include credentials,
// URLs, headers or remote content in either their text or their exported fields.
func operationError(kind, cause error) error {
	var timeout net.Error
	switch {
	case errors.Is(cause, context.Canceled):
		return fmt.Errorf("%w: %w", kind, context.Canceled)
	case errors.Is(cause, context.DeadlineExceeded), errors.As(cause, &timeout) && timeout.Timeout():
		return fmt.Errorf("%w: %w", kind, context.DeadlineExceeded)
	case errors.Is(cause, io.ErrUnexpectedEOF):
		return fmt.Errorf("%w: %w", kind, io.ErrUnexpectedEOF)
	default:
		return kind
	}
}
