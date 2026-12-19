package openaichat_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/JN13012/argos/sdk/llm"
	"github.com/JN13012/argos/sdk/llm/openaichat"
)

const textFrame = "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\n"
const finishStop = "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n"
const done = "data: [DONE]\n\n"
const twoTokens = "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":2}}\n\n"

func TestOllamaCompatibleCompleteAndStream(t *testing.T) {
	const jsonResponse = `{
	  "id":"chatcmpl-fixture","object":"chat.completion","model":"fixture:local",
	  "choices":[{"index":0,"message":{"role":"assistant","content":"Café 🐈","reasoning_content":"metadata"},"finish_reason":"stop"}],
	  "usage":{"prompt_tokens":12,"completion_tokens":3,"total_tokens":15,"prompt_tokens_details":{"cached_tokens":0}}
	}`
	const chunks = ": keepalive\r\n\r\n" +
		"data: {\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\"},\"finish_reason\":null}],\"usage\":null}\r\n\r\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"\"}}]}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"Caf\"}}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":1}}\n\n" +
		"data: {\"choices\":[{\"delta\":{\"content\":\"é 🐈\"}}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":3}}\n\n" +
		"data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":null}\n\n" +
		"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":3,\"prompt_tokens_details\":{\"cached_tokens\":0}}}\n\n" +
		"data: {\"choices\":[],\n" +
		"data: \"usage\":{\"completion_tokens\":3},\"obfuscation\":\"fixture\"}\n\n" + done

	ctx := context.Background()
	jsonBody := &fixtureBody{Reader: strings.NewReader(jsonResponse)}
	sseBody := &fixtureBody{Reader: byteReader{strings.NewReader(chunks)}}
	p := provider(t, openaichat.Config{
		BaseURL: localURL, Model: "fixture:local", IncludeUsage: true,
		RoundTripper: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("Authorization") != "" || r.URL.Path != "/v1/chat/completions" {
				t.Errorf("fixture expects a local unauthenticated Chat Completions request")
			}
			if r.Header.Get("Accept") == "text/event-stream" {
				return reply(http.StatusOK, sseBody), nil
			}
			return reply(http.StatusOK, jsonBody), nil
		}),
	})
	req := question(t)
	complete, err := p.Complete(ctx, req)
	if err != nil || complete.Validate(err) != nil {
		t.Fatalf("complete = %+v, %v", complete, err)
	}
	var fragments []string
	stream, err := llm.Assemble(ctx, p.Stream(ctx, req), func(event llm.Event) bool {
		fragments = append(fragments, string(event.(llm.Delta).Bytes))
		return true
	})
	if err != nil || stream.Validate(err) != nil || !reflect.DeepEqual(stream, complete) {
		t.Fatalf("stream = %+v, complete = %+v, err=%v", stream, complete, err)
	}
	requireText(t, stream, "Café 🐈")
	if !reflect.DeepEqual(fragments, []string{"", "Caf", "é 🐈"}) ||
		stream.Outcome != (llm.Outcome{Status: llm.StatusComplete, Reason: llm.StopEndTurn}) ||
		stream.Usage.InputTokens == nil || *stream.Usage.InputTokens != 12 ||
		stream.Usage.OutputTokens == nil || *stream.Usage.OutputTokens != 3 ||
		stream.Usage.CacheReadTokens == nil || *stream.Usage.CacheReadTokens != 0 ||
		stream.Usage.CacheWriteTokens != nil || jsonBody.closed != 1 || sseBody.closed != 1 {
		t.Fatalf("unexpected projection: %+v, fragments=%q, closes=%d/%d", stream, fragments, jsonBody.closed, sseBody.closed)
	}
}

type byteReader struct{ io.Reader }

func (r byteReader) Read(b []byte) (int, error) { return r.Reader.Read(b[:min(1, len(b))]) }

func TestJSONResponses(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		body      string
		status    llm.Status
		reason    llm.StopReason
		text      *string
		emptyTurn bool
		err       error
	}{
		{"empty string", `{"choices":[{"message":{"content":""},"finish_reason":"stop"}]}`, llm.StatusComplete, llm.StopEndTurn, new(""), false, nil},
		{"null content", `{"choices":[{"message":{"content":null},"finish_reason":"stop"}],"usage":null}`, llm.StatusComplete, llm.StopEndTurn, nil, true, nil},
		{"absent content", `{"choices":[{"message":{"role":"assistant"},"finish_reason":"stop"}]}`, llm.StatusComplete, llm.StopEndTurn, nil, true, nil},
		{"empty choices", `{"choices":[]}`, llm.StatusIncomplete, "", nil, false, nil},
		{"absent message", `{"choices":[{"finish_reason":"stop"}]}`, llm.StatusIncomplete, llm.StopEndTurn, nil, false, nil},
		{"length", `{"choices":[{"message":{"content":"prefix"},"finish_reason":"length"}]}`, llm.StatusTokenLimit, llm.StopTokenLimit, new("prefix"), false, nil},
		{"filtered", `{"choices":[{"message":{"content":null},"finish_reason":"content_filter"}]}`, llm.StatusIncomplete, llm.StopFiltered, nil, false, nil},
		{"refusal", `{"choices":[{"message":{"refusal":"fixture"},"finish_reason":"stop"}]}`, llm.StatusIncomplete, llm.StopFiltered, nil, false, nil},
		{"tools finish", `{"choices":[{"message":{},"finish_reason":"tool_calls"}]}`, llm.StatusIncomplete, llm.StopToolCall, nil, false, nil},
		{"vendor reason", `{"choices":[{"message":{"content":"prefix"},"finish_reason":"vendor"}]}`, llm.StatusIncomplete, "", new("prefix"), false, nil},
		{"missing reason", `{"choices":[{"message":{"content":"prefix"}}]}`, llm.StatusIncomplete, "", new("prefix"), false, nil},
		{"invalid usage with text", `{"choices":[{"message":{"content":"prefix"},"finish_reason":"stop"}],"usage":{"completion_tokens":-1}}`, llm.StatusInterrupted, llm.StopEndTurn, new("prefix"), false, openaichat.ErrProtocol},
		{"invalid cache count", `{"choices":[],"usage":{"prompt_tokens":1,"prompt_tokens_details":{"cached_tokens":2}}}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"invalid JSON", `{"choices":[` + privateValue, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"invalid UTF-8", "{\"choices\":[{\"message\":{\"content\":\"\xff\"}}]}", llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"trailing JSON", `{"choices":[]}{}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"empty HTTP body", "", llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"provider error", `{"error":{"message":"` + privateValue + `","type":"fixture"}}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProvider},
		{"wrong role", `{"choices":[{"message":{"role":"user","content":"` + privateValue + `"}}]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"null choice", `{"choices":[null]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
		{"multichoice", `{"choices":[{},{}]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrUnsupported},
		{"tool response", `{"choices":[{"message":{"tool_calls":[{}]}}]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrUnsupported},
		{"audio response", `{"choices":[{"message":{"audio":{}}}]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrUnsupported},
		{"unexpected delta", `{"choices":[{"delta":{},"message":{}}]}`, llm.StatusInterrupted, "", nil, false, openaichat.ErrProtocol},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &fixtureBody{Reader: strings.NewReader(tc.body)}
			p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture",
				RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) { return reply(200, body), nil }),
			})
			got, err := p.Complete(ctx, question(t))
			if !errors.Is(err, tc.err) || got.Validate(err) != nil || got.Outcome != (llm.Outcome{Status: tc.status, Reason: tc.reason}) ||
				(err != nil && strings.Contains(err.Error(), privateValue)) || body.closed != 1 {
				t.Fatalf("response=%+v err=%v closes=%d", got, err, body.closed)
			}
			switch {
			case tc.text != nil:
				requireText(t, got, *tc.text)
			case tc.emptyTurn:
				if got.Message == nil || got.Message.Role != llm.RoleAssistant || got.Message.Content == nil || len(got.Message.Content) != 0 {
					t.Fatalf("expected a complete empty assistant message, got %+v", got.Message)
				}
			default:
				if got.Message != nil {
					t.Fatalf("unexpected message %+v", got.Message)
				}
			}
		})
	}
}

func TestStreamConfirmationAndPartials(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name   string
		frames string
		status llm.Status
		reason llm.StopReason
		prefix bool
		usage  bool
		err    error
	}{
		{"valid empty", finishStop + done, llm.StatusComplete, llm.StopEndTurn, false, false, nil},
		{"length", textFrame + "data: {\"choices\":[{\"finish_reason\":\"length\"}]}\n\n" + done, llm.StatusTokenLimit, llm.StopTokenLimit, true, false, nil},
		{"filter", textFrame + "data: {\"choices\":[{\"finish_reason\":\"content_filter\"}]}\n\n" + done, llm.StatusIncomplete, llm.StopFiltered, true, false, nil},
		{"refusal", "data: {\"choices\":[{\"delta\":{\"refusal\":\"fixture\"}}]}\n\n" + finishStop + done, llm.StatusIncomplete, llm.StopFiltered, false, false, nil},
		{"unknown finish", textFrame + "data: {\"choices\":[{\"finish_reason\":\"vendor\"}]}\n\n" + done, llm.StatusIncomplete, "", true, false, nil},
		{"legacy tool finish", "data: {\"choices\":[{\"finish_reason\":\"function_call\"}]}\n\n" + done, llm.StatusIncomplete, llm.StopToolCall, false, false, nil},
		{"identical finish", textFrame + finishStop + finishStop + done, llm.StatusComplete, llm.StopEndTurn, true, false, nil},
		{"finish without DONE", textFrame + finishStop + twoTokens, llm.StatusUnconfirmed, "", true, true, llm.ErrUnconfirmed},
		{"DONE without finish", textFrame + twoTokens + done, llm.StatusUnconfirmed, "", true, true, llm.ErrUnconfirmed},
		{"empty stream", "", llm.StatusUnconfirmed, "", false, false, llm.ErrUnconfirmed},
		{"undispatched DONE", textFrame + finishStop + "data: [DONE]\n", llm.StatusUnconfirmed, "", true, false, llm.ErrUnconfirmed},
		{"truncated frame", textFrame + "data: {", llm.StatusUnconfirmed, "", true, false, llm.ErrUnconfirmed},
		{"invalid frame", textFrame + twoTokens + "data: {" + privateValue + "\n\n", llm.StatusInterrupted, "", true, true, openaichat.ErrProtocol},
		{"frame usage malformed", "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}],\"usage\":2}\n\n", llm.StatusInterrupted, "", true, false, openaichat.ErrProtocol},
		{"invalid index", "data: {\"choices\":[{\"index\":1}]}\n\n", llm.StatusInterrupted, "", false, false, openaichat.ErrProtocol},
		{"invalid choice with valid usage", "data: {\"choices\":[null],\"usage\":{\"prompt_tokens\":2}}\n\n", llm.StatusInterrupted, "", false, true, openaichat.ErrProtocol},
		{"tool delta", textFrame + "data: {\"choices\":[{\"delta\":{\"function_call\":{}}}]}\n\n", llm.StatusInterrupted, "", true, false, openaichat.ErrUnsupported},
		{"unexpected message", "data: {\"choices\":[{\"message\":{}}]}\n\n", llm.StatusInterrupted, "", false, false, openaichat.ErrProtocol},
		{"data after finish", textFrame + finishStop + textFrame + done, llm.StatusInterrupted, "", true, false, openaichat.ErrProtocol},
		{"conflicting finish", textFrame + finishStop + "data: {\"choices\":[{\"finish_reason\":\"length\"}]}\n\n" + done, llm.StatusInterrupted, "", true, false, openaichat.ErrProtocol},
		{"error envelope", textFrame + twoTokens + "data: {\"error\":{\"message\":\"" + privateValue + "\"}}\n\n", llm.StatusInterrupted, "", true, true, openaichat.ErrProvider},
		{"named error", textFrame + "event: error\ndata: " + privateValue + "\n\n", llm.StatusInterrupted, "", true, false, openaichat.ErrProvider},
		{"unknown event", "event: unknown\ndata: " + privateValue + "\n\n", llm.StatusInterrupted, "", false, false, openaichat.ErrProtocol},
		{"empty event", "data:\n\n" + finishStop + done, llm.StatusComplete, llm.StopEndTurn, false, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := &fixtureBody{Reader: strings.NewReader(tc.frames)}
			p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture",
				RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) { return reply(200, body), nil }),
			})
			got, err := llm.Assemble(ctx, p.Stream(ctx, question(t)), nil)
			if !errors.Is(err, tc.err) || got.Validate(err) != nil || got.Outcome != (llm.Outcome{Status: tc.status, Reason: tc.reason}) ||
				(err != nil && strings.Contains(err.Error(), privateValue)) || body.closed != 1 {
				t.Fatalf("response=%+v err=%v closes=%d", got, err, body.closed)
			}
			if tc.prefix {
				requireText(t, got, "ok")
			} else if tc.status == llm.StatusComplete {
				if got.Message == nil || len(got.Message.Content) != 0 {
					t.Fatalf("expected empty assistant message, got %+v", got.Message)
				}
			} else if got.Message != nil {
				t.Fatalf("unexpected message %+v", got.Message)
			}
			if (tc.usage && (got.Usage.InputTokens == nil || *got.Usage.InputTokens != 2)) ||
				(!tc.usage && got.Usage.InputTokens != nil) || got.Usage.OutputTokens != nil {
				t.Fatalf("unexpected usage %+v", got.Usage)
			}
		})
	}
}

type readErrorFunc func([]byte) (int, error)

func (f readErrorFunc) Read(b []byte) (int, error) { return f(b) }

func TestStreamResourceFailuresAndConsumerStop(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		make    func() *fixtureBody
		visit   func(llm.Event) bool
		status  llm.Status
		wantErr bool
	}{
		{"read failure", func() *fixtureBody {
			return &fixtureBody{Reader: readErrorFunc(func(b []byte) (int, error) {
				return copy(b, twoTokens+textFrame), errors.New(privateValue)
			})}
		}, nil, llm.StatusInterrupted, true},
		{"read failure with done", func() *fixtureBody {
			return &fixtureBody{Reader: readErrorFunc(func(b []byte) (int, error) {
				return copy(b, twoTokens+textFrame+finishStop+done), errors.New(privateValue)
			})}
		}, nil, llm.StatusInterrupted, true},
		{"close failure after done", func() *fixtureBody {
			return &fixtureBody{Reader: strings.NewReader(twoTokens + textFrame + finishStop + done), closeErr: errors.New(privateValue)}
		}, nil, llm.StatusInterrupted, true},
		{"consumer stops", func() *fixtureBody {
			return &fixtureBody{Reader: io.MultiReader(strings.NewReader(twoTokens+textFrame), readErrorFunc(func([]byte) (int, error) {
				t.Error("read after consumer stopped")
				return 0, errors.New(privateValue)
			}))}
		}, func(llm.Event) bool { return false }, llm.StatusStopped, false},
		{"done closes without awaiting EOF", func() *fixtureBody {
			return &fixtureBody{Reader: io.MultiReader(strings.NewReader(twoTokens+textFrame+finishStop+done), readErrorFunc(func([]byte) (int, error) {
				t.Error("read after done")
				return 0, errors.New(privateValue)
			}))}
		}, nil, llm.StatusComplete, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.make()
			calls := 0
			p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture",
				RoundTripper: roundTripFunc(func(*http.Request) (*http.Response, error) {
					calls++
					return reply(200, body), nil
				}),
			})
			got, err := llm.Assemble(ctx, p.Stream(ctx, question(t)), tc.visit)
			if (err != nil) != tc.wantErr || (err != nil && strings.Contains(err.Error(), privateValue)) ||
				got.Outcome.Status != tc.status || got.Usage.InputTokens == nil || *got.Usage.InputTokens != 2 ||
				calls != 1 || body.closed != 1 {
				t.Fatalf("response=%+v err=%v calls=%d closes=%d", got, err, calls, body.closed)
			}
			requireText(t, got, "ok")
		})
	}
}

func TestCancelWhileStreamReadIsBlocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		blocked := make(chan struct{})
		p := provider(t, openaichat.Config{BaseURL: localURL, Model: "fixture",
			RoundTripper: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body := &fixtureBody{Reader: io.MultiReader(strings.NewReader(twoTokens+textFrame), readErrorFunc(func([]byte) (int, error) {
					close(blocked)
					<-req.Context().Done()
					return 0, req.Context().Err()
				}))}
				t.Cleanup(func() {
					if body.closed != 1 {
						t.Errorf("body closed %d times", body.closed)
					}
				})
				return reply(200, body), nil
			}),
		})
		go func() {
			<-blocked
			cancel()
		}()
		got, err := llm.Assemble(ctx, p.Stream(ctx, question(t)), nil)
		if !errors.Is(err, context.Canceled) || got.Outcome.Status != llm.StatusCanceled ||
			got.Usage.InputTokens == nil || *got.Usage.InputTokens != 2 {
			t.Fatalf("response=%+v err=%v", got, err)
		}
		requireText(t, got, "ok")
	})
}
