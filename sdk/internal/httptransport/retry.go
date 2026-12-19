package httptransport

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

// RetryPolicy bounds SDK attempts, including the first RoundTrip. Zero fields
// select defaults. MaxAttempts of one disables the policy and its timeout.
type RetryPolicy struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxBackoff   time.Duration
	Budget       time.Duration
}

// RetryMode describes whether the operation may be repeated by the SDK.
type RetryMode uint8

const (
	// RetryIdempotent allows replay for standard idempotent methods only.
	RetryIdempotent RetryMode = iota
	// RetryNever disables SDK retries for this request.
	RetryNever
	// RetryReplaySafe asserts that replay is authorized even if the server
	// already applied the operation, for example under a deduplication contract.
	RetryReplaySafe
)

func normalizeRetry(input *RetryPolicy) (RetryPolicy, error) {
	if input == nil {
		return RetryPolicy{MaxAttempts: 1}, nil
	}
	p := *input
	if p.MaxAttempts < 0 || p.InitialDelay < 0 || p.MaxBackoff < 0 || p.Budget < 0 {
		return RetryPolicy{}, fmt.Errorf("%w: negative retry setting", ErrConfig)
	}
	if p.MaxAttempts == 0 {
		p.MaxAttempts = 2
	}
	p.InitialDelay = durationOr(p.InitialDelay, 500*time.Millisecond)
	p.MaxBackoff = durationOr(p.MaxBackoff, 8*time.Second)
	p.Budget = durationOr(p.Budget, 2*time.Minute)
	if p.InitialDelay > p.MaxBackoff {
		return RetryPolicy{}, fmt.Errorf("%w: retry initial delay exceeds backoff cap", ErrConfig)
	}
	return p, nil
}

func (mode RetryMode) allows(method string) bool {
	switch mode {
	case RetryNever:
		return false
	case RetryReplaySafe:
		return true
	}

	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace,
		http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}

// retryDecision carries only metadata needed by the loop. It is populated
// before invoking any consumer, and discarded after the current attempt.
type retryDecision struct {
	allowed bool
	after   time.Duration
}

func (t *Transport) exchange(ctx context.Context, input Request, consume func(Response, *responseReader) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	base, err := prepareRequest(ctx, input)
	if err != nil {
		return err
	}

	hasBody := base.Body != nil && base.Body != http.NoBody
	// An explicit no-replay request must not hand the network transport a
	// factory that can reconstruct an already consumed body.
	if input.Retry == RetryNever {
		base.GetBody = nil
	}

	getBody := input.GetBody
	if getBody == nil {
		getBody = base.GetBody
	}
	p := t.retry
	if p.MaxAttempts <= 1 || !input.Retry.allows(base.Method) || (hasBody && getBody == nil) {
		if err := ctx.Err(); err != nil {
			return err
		}
		return t.roundTrip(base, nil, consume)
	}

	ctx, cancel := context.WithTimeout(ctx, p.Budget)
	defer cancel()
	deadline, _ := ctx.Deadline()
	backoff := p.InitialDelay
	body := base.Body

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			if attempt > 1 && hasBody {
				body.Close()
			}
			return err
		}
		req := base.Clone(ctx)
		req.Body = body
		// The SDK owns reconstruction for these attempts. Do not give the
		// network transport a second way to reconstruct a consumed body.
		req.GetBody = nil

		var next *retryDecision
		if attempt < p.MaxAttempts {
			next = &retryDecision{}
		}
		err := t.roundTrip(req, next, consume)
		if next == nil || !next.allowed {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		delay := max(jitter(backoff), next.after)
		if delay >= time.Until(deadline) {
			return err
		}
		if err := waitRetry(ctx, delay); err != nil {
			return err
		}
		backoff = nextBackoff(backoff, p.MaxBackoff)

		if hasBody {
			body, err = getBody()
			if err != nil || body == nil {
				if body != nil {
					body.Close()
				}
				if ctxErr := ctx.Err(); ctxErr != nil {
					return ctxErr
				}
				return ErrRequest
			}
		}
	}
}

// uploadBody detects local read failures before a retry is considered. Some
// RoundTrippers read a request body asynchronously, including on early status.
type uploadBody struct {
	io.ReadCloser
	failed atomic.Bool
}

func (b *uploadBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && err != io.EOF {
		b.failed.Store(true)
	}
	return n, err
}

func retryStatus(code int) bool {
	switch code {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusBadGateway,
		http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

func transientExchangeError(err error) bool {
	var cert *tls.CertificateVerificationError
	if errors.Is(err, context.Canceled) || errors.Is(err, ErrRequest) ||
		errors.Is(err, ErrConfig) || errors.Is(err, ErrLimit) || errors.As(err, &cert) {
		return false
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return !dns.IsNotFound && (dns.IsTimeout || dns.IsTemporary)
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) && networkErr != context.DeadlineExceeded && networkErr.Timeout() {
		return true
	}
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF),
		errors.Is(err, syscall.ECONNRESET), errors.Is(err, syscall.ECONNREFUSED),
		errors.Is(err, syscall.ECONNABORTED), errors.Is(err, syscall.EPIPE):
		return true
	default:
		return false
	}
}

func nextBackoff(delay, cap time.Duration) time.Duration {
	if delay >= cap-delay {
		return cap
	}
	return 2 * delay
}

func jitter(delay time.Duration) time.Duration {
	half := delay / 2
	return delay - half + time.Duration(rand.Int64N(int64(half)+1))
}

func waitRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
	return ctx.Err()
}

// retryAfter returns a server-imposed minimum. Values too large to represent
// saturate so the retry is refused by the budget check rather than sent early.
func retryAfter(values []string, now time.Time) time.Duration {
	if len(values) != 1 {
		return 0
	}
	value := strings.Trim(values[0], " \t")
	if value == "" {
		return 0
	}
	if strings.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) == -1 {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds > uint64(math.MaxInt64/int64(time.Second)) {
			return time.Duration(math.MaxInt64)
		}
		return time.Duration(seconds) * time.Second
	}
	at, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	// Go uses a fixed century pivot for RFC 850. HTTP requires a rolling
	// 50-year cutoff. The other HTTP date formats use four-digit years.
	switch comma := strings.IndexByte(value, ','); {
	case comma > 3:
		if value[comma+1:] != at.Format(" 02-Jan-06 15:04:05 GMT") {
			return 0
		}
		cutoff := now.UTC().AddDate(50, 0, 0)
		year := cutoff.Year()/100*100 + at.Year()%100
		month := at.Month()
		if candidate := at.AddDate(year-at.Year(), 0, 0); candidate.After(cutoff) {
			year -= 100
		}
		at = at.AddDate(year-at.Year(), 0, 0)
		if at.Month() != month {
			return 0
		}
	case comma == 3:
		if len(value) != len(http.TimeFormat) {
			return 0
		}
	default:
		if len(value) != len(time.ANSIC) {
			return 0
		}
	}
	return max(0, at.Sub(now))
}
