// Package openaichat adapts text conversations to the OpenAI Chat Completions protocol.
package openaichat

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JN13012/argos/sdk/internal/httptransport"
	"github.com/JN13012/argos/sdk/llm"
)

// TokenLimitField selects the wire field for Request.MaxOutputTokens.
type TokenLimitField string

const (
	// MaxTokens selects the older max_tokens field and is the default.
	MaxTokens TokenLimitField = "max_tokens"
	// MaxCompletionTokens selects max_completion_tokens.
	MaxCompletionTokens TokenLimitField = "max_completion_tokens"
)

// Config selects one endpoint and model. Generation values are supplied per
// invocation in llm.Request.
type Config struct {
	BaseURL          string // API root, including any version prefix.
	Model            string
	APIKey           string // Optional bearer token.
	TokenLimitField  TokenLimitField
	IncludeUsage     bool          // Request a final cumulative usage chunk.
	Timeout          time.Duration // Zero selects two minutes per HTTP exchange.
	MaxResponseBytes int64         // Buffered JSON only. Zero selects 8 MiB.

	// RoundTripper optionally replaces the default network transport. It must
	// honor request contexts and support concurrent calls without logging,
	// following redirects or replaying requests on its own.
	RoundTripper http.RoundTripper
}

// Provider implements llm.Provider and can be used concurrently.
type Provider struct {
	transport       *httptransport.Transport
	endpoint        string
	model           string
	apiKey          string
	tokenLimitField TokenLimitField
	includeUsage    bool
	timeout         time.Duration
}

var _ llm.Provider = (*Provider)(nil)

// New validates an explicit configuration without contacting the endpoint.
func New(cfg Config) (*Provider, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Hostname() == "" || base.User != nil || base.Opaque != "" ||
		base.RawQuery != "" || base.ForceQuery || strings.Contains(cfg.BaseURL, "#") ||
		(base.Scheme != "http" && base.Scheme != "https") {
		return nil, ErrConfig
	}
	if strings.TrimSpace(cfg.Model) == "" || !utf8.ValidString(cfg.Model) {
		return nil, ErrConfig
	}
	if cfg.APIKey != "" && (!validBearer(cfg.APIKey) || (base.Scheme == "http" && !loopback(base.Hostname()))) {
		return nil, ErrConfig
	}
	switch cfg.TokenLimitField {
	case "":
		cfg.TokenLimitField = MaxTokens
	case MaxTokens, MaxCompletionTokens:
	default:
		return nil, ErrConfig
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Minute
	}
	transport, err := httptransport.New(httptransport.Config{
		BufferedTimeout:  cfg.Timeout,
		MaxResponseBytes: cfg.MaxResponseBytes,
		RoundTripper:     cfg.RoundTripper,
	})
	if err != nil {
		return nil, ErrConfig
	}
	return &Provider{
		transport:       transport,
		endpoint:        strings.TrimRight(base.String(), "/") + "/chat/completions",
		model:           cfg.Model,
		apiKey:          cfg.APIKey,
		tokenLimitField: cfg.TokenLimitField,
		includeUsage:    cfg.IncludeUsage,
		timeout:         cfg.Timeout,
	}, nil
}

func validBearer(key string) bool {
	token := strings.TrimRight(key, "=")
	return token != "" && strings.IndexFunc(token, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
			r >= '0' && r <= '9' || strings.ContainsRune("-._~+/", r))
	}) == -1
}

func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.Unmap().IsLoopback()
}

// CloseIdleConnections releases idle pooled connections where supported.
func (p *Provider) CloseIdleConnections() {
	p.transport.CloseIdleConnections()
}

// HTTPStatusError reports a non-2xx response using only the HTTP status code.
type HTTPStatusError = httptransport.StatusError

var (
	// ErrConfig reports invalid provider settings.
	ErrConfig = errors.New("openaichat: invalid configuration")
	// ErrRequest reports an invalid context or request.
	ErrRequest = errors.New("openaichat: invalid request")
	// ErrUnsupported reports data outside the text conversation contract.
	ErrUnsupported = errors.New("openaichat: unsupported conversation feature")
	// ErrProtocol reports a malformed or inconsistent response.
	ErrProtocol = errors.New("openaichat: invalid response")
	// ErrProvider reports a provider error envelope without remote details.
	ErrProvider = errors.New("openaichat: provider reported an error")
	// ErrStreamUsed reports a second iteration over the same stream.
	ErrStreamUsed = errors.New("openaichat: stream already used")
)

// Complete makes a buffered Chat Completions request.
func (p *Provider) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	request, err := p.request(ctx, req, false)
	if err != nil {
		return failedResponse(llm.Response{}, err)
	}
	_, body, err := p.transport.Read(ctx, request)
	if err != nil {
		return failedResponse(llm.Response{}, err)
	}
	response, err := decodeCompletion(body)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		return failedResponse(response, err)
	}
	return response, nil
}

func failedResponse(response llm.Response, err error) (llm.Response, error) {
	response.Outcome.Status = llm.StatusInterrupted
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		response.Outcome.Status = llm.StatusCanceled
	}
	return response, err
}
