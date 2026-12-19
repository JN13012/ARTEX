package openaichat_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/JN13012/argos/sdk/llm"
	"github.com/JN13012/argos/sdk/llm/openaichat"
)

const localURL = "http://127.0.0.1:11434/v1"
const privateValue = "synthetic-private-value"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	return f(req)
}

type fixtureBody struct {
	io.Reader
	closed   int
	closeErr error
}

func (b *fixtureBody) Close() error {
	b.closed++
	return b.closeErr
}

func reply(status int, body io.ReadCloser) *http.Response {
	return &http.Response{StatusCode: status, Body: body, ContentLength: -1}
}

func provider(t *testing.T, cfg openaichat.Config) *openaichat.Provider {
	t.Helper()
	p, err := openaichat.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.CloseIdleConnections)
	return p
}

func textBlock(t *testing.T, text string) llm.Content {
	t.Helper()
	raw, err := json.Marshal(text)
	if err != nil {
		t.Fatal(err)
	}
	block, err := llm.NewContent(llm.ContentText, raw)
	if err != nil {
		t.Fatal(err)
	}
	return block
}

func question(t *testing.T) llm.Request {
	return llm.Request{Messages: []llm.Message{{Role: llm.RoleUser, Content: []llm.Content{textBlock(t, "Bonjour")}}}}
}

func requireText(t *testing.T, response llm.Response, want string) {
	t.Helper()
	if response.Message == nil || response.Message.Role != llm.RoleAssistant || len(response.Message.Content) != 1 {
		t.Fatalf("expected one assistant block, got %+v", response.Message)
	}
	block := response.Message.Content[0]
	var got string
	if block.Kind() != llm.ContentText || json.Unmarshal(block.Data(), &got) != nil || got != want {
		t.Fatalf("expected text %q, got %s", want, block.JSON())
	}
}

func TestConfiguration(t *testing.T) {
	for _, cfg := range []openaichat.Config{
		{Model: "fixture"},
		{BaseURL: localURL},
		{BaseURL: localURL, Model: " "},
		{BaseURL: localURL, Model: "\xff"},
		{BaseURL: "/v1", Model: "fixture"},
		{BaseURL: "HTTP://", Model: "fixture"},
		{BaseURL: "ftp://localhost", Model: "fixture"},
		{BaseURL: "http://127.0.0.1:bad", Model: "fixture"},
		{BaseURL: "https://user:" + privateValue + "@example.test", Model: "fixture"},
		{BaseURL: localURL + "?key=" + privateValue, Model: "fixture"},
		{BaseURL: localURL + "?", Model: "fixture"},
		{BaseURL: localURL + "#", Model: "fixture"},
		{BaseURL: localURL, Model: "fixture", APIKey: privateValue + "\r\n"},
		{BaseURL: localURL, Model: "fixture", APIKey: "=="},
		{BaseURL: "http://example.test", Model: "fixture", APIKey: privateValue},
		{BaseURL: localURL, Model: "fixture", TokenLimitField: "other"},
		{BaseURL: localURL, Model: "fixture", Timeout: -time.Second},
		{BaseURL: localURL, Model: "fixture", MaxResponseBytes: -1},
	} {
		p, err := openaichat.New(cfg)
		if p != nil || !errors.Is(err, openaichat.ErrConfig) || strings.Contains(err.Error(), privateValue) {
			t.Fatalf("unexpected configuration result %T, %v", p, err)
		}
	}
	for _, base := range []string{localURL, "http://[::1]:11434/v1", "http://localhost:11434/v1", "https://example.test/v1"} {
		provider(t, openaichat.Config{BaseURL: base, Model: "fixture", APIKey: privateValue})
	}
}

func TestRequests(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", privateValue)
	t.Setenv("OPENAI_BASE_URL", "https://never-contact.example.test")
	ctx := context.Background()
	temperature := 0.0
	limit := uint64(42)
	turns := []llm.Message{
		{Role: llm.RoleSystem, Content: []llm.Content{textBlock(t, "Règle")}},
		{Role: llm.RoleUser, Content: []llm.Content{textBlock(t, "Bon"), textBlock(t, "jour 🐈")}},
		{Role: llm.RoleAssistant},
		{Role: llm.RoleAssistant, Content: []llm.Content{}},
	}
	cases := []struct {
		name      string
		base      string
		key       string
		field     openaichat.TokenLimitField
		stream    bool
		usage     bool
		configure func(*llm.Request)
		want      string
	}{
		{
			name: "local defaults", base: localURL + "/", usage: true,
			want: `{"model":"fixture:local","messages":[{"role":"system","content":"Règle"},{"role":"user","content":"Bonjour 🐈"},{"role":"assistant","content":null},{"role":"assistant","content":""}],"stream":false}`,
		},
		{
			name: "local streaming with usage", base: localURL, stream: true, usage: true,
			configure: func(r *llm.Request) {
				r.Temperature, r.MaxOutputTokens, r.StopSequences = &temperature, &limit, []string{}
			},
			want: `{"model":"fixture:local","messages":[{"role":"system","content":"Règle"},{"role":"user","content":"Bonjour 🐈"},{"role":"assistant","content":null},{"role":"assistant","content":""}],"stream":true,"max_tokens":42,"temperature":0,"stop":[],"stream_options":{"include_usage":true}}`,
		},
		{
			name: "authenticated compatible server", base: "https://models.example.test/gateway%2Ftenant/v1", key: privateValue,
			field: openaichat.MaxCompletionTokens, stream: true,
			configure: func(r *llm.Request) {
				r.MaxOutputTokens, r.StopSequences = &limit, []string{"fin", "🛑"}
			},
			want: `{"model":"fixture:local","messages":[{"role":"system","content":"Règle"},{"role":"user","content":"Bonjour 🐈"},{"role":"assistant","content":null},{"role":"assistant","content":""}],"stream":true,"max_completion_tokens":42,"stop":["fin","🛑"]}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := llm.Request{Messages: turns}
			if tc.configure != nil {
				tc.configure(&request)
			}
			body := &fixtureBody{Reader: strings.NewReader(`{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`)}
			accept := "application/json"
			if tc.stream {
				body.Reader = strings.NewReader(finishStop + done)
				accept = "text/event-stream"
			}
			var calls int
			p := provider(t, openaichat.Config{
				BaseURL: tc.base, Model: "fixture:local", APIKey: tc.key,
				TokenLimitField: tc.field, IncludeUsage: tc.usage,
				RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if r.URL.String() != strings.TrimRight(tc.base, "/")+"/chat/completions" ||
						r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Accept") != accept {
						t.Errorf("unexpected request %s %s, headers %v", r.Method, r.URL, r.Header)
					}
					if values := r.Header.Values("Authorization"); (tc.key == "" && len(values) != 0) ||
						(tc.key != "" && !reflect.DeepEqual(values, []string{"Bearer " + tc.key})) {
						t.Errorf("unexpected authentication header")
					}
					raw, err := io.ReadAll(r.Body)
					if err != nil || r.ContentLength != int64(len(raw)) || r.GetBody != nil ||
						r.Header.Get("Idempotency-Key") != "" || r.Header.Get("X-Idempotency-Key") != "" {
						t.Errorf("request body lifecycle or replay controls are incorrect")
					}
					var got, want any
					if json.Unmarshal(raw, &got) != nil || json.Unmarshal([]byte(tc.want), &want) != nil || !reflect.DeepEqual(got, want) {
						t.Errorf("request JSON = %s, want %s", raw, tc.want)
					}
					return reply(http.StatusOK, body), nil
				}),
			})
			if tc.stream {
				stream := p.Stream(ctx, request)
				if calls != 0 {
					t.Fatal("stream sent request before iteration")
				}
				if got, err := llm.Assemble(ctx, stream, nil); err != nil || got.Outcome.Status != llm.StatusComplete {
					t.Fatalf("stream = %+v, %v", got, err)
				}
				if _, err := llm.Assemble(ctx, stream, nil); !errors.Is(err, openaichat.ErrStreamUsed) {
					t.Fatalf("second iteration error = %v", err)
				}
			} else if got, err := p.Complete(ctx, request); err != nil || got.Outcome.Status != llm.StatusComplete {
				t.Fatalf("complete = %+v, %v", got, err)
			}
			if calls != 1 || body.closed != 1 {
				t.Fatalf("calls = %d, closes = %d", calls, body.closed)
			}
		})
	}
}

func TestRejectsUnsupportedAndInvalidRequestsBeforeNetwork(t *testing.T) {
	ctx := context.Background()
	req := question(t)
	reasoning, err := llm.NewContent(llm.ContentReasoning, json.RawMessage(`"private"`))
	if err != nil {
		t.Fatal(err)
	}
	opaque, err := llm.NewContent("image", json.RawMessage(`{"secret":true}`))
	if err != nil {
		t.Fatal(err)
	}
	high, zero := 2.01, uint64(0)
	for _, tc := range []struct {
		request llm.Request
		err     error
	}{
		{llm.Request{}, openaichat.ErrRequest},
		{llm.Request{Messages: []llm.Message{{Role: llm.RoleUser}}}, openaichat.ErrRequest},
		{llm.Request{Messages: []llm.Message{{Role: "unexpected"}}}, openaichat.ErrRequest},
		{llm.Request{Messages: req.Messages, Temperature: &high}, openaichat.ErrRequest},
		{llm.Request{Messages: req.Messages, MaxOutputTokens: &zero}, openaichat.ErrRequest},
		{llm.Request{Messages: req.Messages, StopSequences: []string{"a", "b", "c", "d", "e"}}, openaichat.ErrRequest},
		{llm.Request{Messages: req.Messages, Tools: []llm.ToolSchema{{Name: "tool", InputSchema: json.RawMessage(`{}`)}}}, openaichat.ErrUnsupported},
		{llm.Request{Messages: []llm.Message{{Role: llm.RoleTool}}}, openaichat.ErrUnsupported},
		{llm.Request{Messages: []llm.Message{{Role: llm.RoleAssistant, Content: []llm.Content{reasoning}}}}, openaichat.ErrUnsupported},
		{llm.Request{Messages: []llm.Message{{Role: llm.RoleUser, Content: []llm.Content{opaque}}}}, openaichat.ErrUnsupported},
	} {
		p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture", RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("invalid request reached network")
			return nil, nil
		})})
		got, err := p.Complete(ctx, tc.request)
		if !errors.Is(err, tc.err) || got.Validate(err) != nil {
			t.Fatalf("complete = %+v, %v, want %v", got, err, tc.err)
		}
		got, err = llm.Assemble(ctx, p.Stream(ctx, tc.request), nil)
		if !errors.Is(err, tc.err) || got.Validate(err) != nil {
			t.Fatalf("stream = %+v, %v, want %v", got, err, tc.err)
		}
	}
}

func TestHTTPFailuresHaveNoReplayOrSensitiveDetails(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusServiceUnavailable, 0} {
		for _, streaming := range []bool{false, true} {
			ctx := context.Background()
			body := &fixtureBody{Reader: strings.NewReader(privateValue)}
			calls := 0
			p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture", APIKey: privateValue,
				RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					calls++
					if status == 0 {
						return nil, errors.New(privateValue)
					}
					response := reply(status, body)
					response.Header = http.Header{"Location": []string{"https://example.test/" + privateValue}}
					return response, nil
				}),
			})
			var got llm.Response
			var err error
			if streaming {
				got, err = llm.Assemble(ctx, p.Stream(ctx, question(t)), nil)
			} else {
				got, err = p.Complete(ctx, question(t))
			}
			if err == nil || strings.Contains(err.Error(), privateValue) || errors.Unwrap(err) != nil && strings.Contains(errors.Unwrap(err).Error(), privateValue) ||
				got.Outcome.Status != llm.StatusInterrupted || got.Validate(err) != nil || calls != 1 {
				t.Fatalf("HTTP %d stream=%t: response=%+v err=%v calls=%d", status, streaming, got, err, calls)
			}
			if status != 0 {
				var httpErr *openaichat.HTTPStatusError
				if !errors.As(err, &httpErr) || httpErr.StatusCode != status || body.closed != 1 {
					t.Fatalf("HTTP %d stream=%t: err=%v closes=%d", status, streaming, err, body.closed)
				}
			}
		}
	}
}

func TestDeadlineAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls int
		p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture", Timeout: time.Second,
			RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				<-req.Context().Done()
				return nil, req.Context().Err()
			}),
		})
		req := question(t)
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		got, err := p.Complete(canceled, req)
		if !errors.Is(err, context.Canceled) || got.Outcome.Status != llm.StatusCanceled || calls != 0 {
			t.Fatalf("before Complete: %+v, %v calls=%d", got, err, calls)
		}
		for ev, err := range p.Stream(canceled, req) {
			if ev != nil || !errors.Is(err, context.Canceled) || calls != 0 {
				t.Fatalf("before Stream: %+v, %v calls=%d", ev, err, calls)
			}
		}
		got, err = p.Complete(context.Background(), req)
		if !errors.Is(err, context.DeadlineExceeded) || got.Outcome.Status != llm.StatusCanceled || calls != 1 {
			t.Fatalf("Complete timeout: %+v, %v calls=%d", got, err, calls)
		}
		ctx := context.Background()
		got, err = llm.Assemble(ctx, p.Stream(ctx, req), nil)
		if !errors.Is(err, context.DeadlineExceeded) || got.Outcome.Status != llm.StatusCanceled || calls != 2 {
			t.Fatalf("Stream timeout: %+v, %v calls=%d", got, err, calls)
		}
	})
}

func TestConcurrentCallsAndSingleUse(t *testing.T) {
	ctx := context.Background()
	var calls atomic.Int32
	p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture",
		RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			calls.Add(1)
			data := `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`
			if req.Header.Get("Accept") == "text/event-stream" {
				data = textFrame + finishStop + done
			}
			return reply(http.StatusOK, io.NopCloser(strings.NewReader(data))), nil
		}),
	})
	req := question(t)
	shared := p.Stream(ctx, req)
	var success, rejected atomic.Int32
	var group sync.WaitGroup
	for range 12 {
		group.Go(func() {
			got, err := p.Complete(ctx, req)
			if err != nil || got.Outcome.Status != llm.StatusComplete {
				t.Errorf("concurrent complete = %+v, %v", got, err)
			}
		})
		group.Go(func() {
			got, err := llm.Assemble(ctx, p.Stream(ctx, req), nil)
			if err != nil || got.Outcome.Status != llm.StatusComplete {
				t.Errorf("concurrent stream = %+v, %v", got, err)
			}
		})
		group.Go(func() {
			got, err := llm.Assemble(ctx, shared, nil)
			switch {
			case err == nil && got.Outcome.Status == llm.StatusComplete:
				success.Add(1)
			case errors.Is(err, openaichat.ErrStreamUsed):
				rejected.Add(1)
			default:
				t.Errorf("shared stream = %+v, %v", got, err)
			}
		})
	}
	group.Wait()
	if success.Load() != 1 || rejected.Load() != 11 || calls.Load() != 25 {
		t.Fatalf("success=%d rejected=%d calls=%d", success.Load(), rejected.Load(), calls.Load())
	}
}

func TestBufferedLimitAndMissingContext(t *testing.T) {
	body := &fixtureBody{Reader: strings.NewReader(`{"choices":[]}`)}
	calls := 0
	p := provider(t, openaichat.Config{
		BaseURL: localURL, Model: "fixture", MaxResponseBytes: 4,
		RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
			calls++
			return reply(http.StatusOK, body), nil
		}),
	})
	req := question(t)
	var missing context.Context
	got, err := p.Complete(missing, req)
	if !errors.Is(err, openaichat.ErrRequest) || got.Validate(err) != nil {
		t.Fatalf("Complete without context = %+v, %v", got, err)
	}
	for event, err := range p.Stream(missing, req) {
		if event != nil || !errors.Is(err, openaichat.ErrRequest) {
			t.Fatalf("Stream without context = %+v, %v", event, err)
		}
	}
	got, err = p.Complete(context.Background(), req)
	if err == nil || got.Outcome.Status != llm.StatusInterrupted || got.Validate(err) != nil ||
		got.Message != nil || calls != 1 || body.closed != 1 {
		t.Fatalf("buffered limit = %+v, %v, calls=%d, closes=%d", got, err, calls, body.closed)
	}
}
