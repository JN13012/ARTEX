package openaichat_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/http/httptrace"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JN13012/argos/sdk/llm"
	"github.com/JN13012/argos/sdk/llm/openaichat"
)

const (
	ollamaModel  = "qwen3.5:9b"
	ollamaDigest = "6488c96fa5faab64bb65cbd30d4289e20e6130ef535a93ef9a49f42eda893ea7"
	ollamaOrigin = "http://127.0.0.1:11434"
	ollamaChat   = ollamaOrigin + "/v1/chat/completions"
	ollamaShort  = "What is 2 + 2? Reply with a single digit."
)

func TestOllamaIntegration(t *testing.T) {
	if os.Getenv("ARGOS_TEST_OLLAMA") != "1" {
		t.Skip("set ARGOS_TEST_OLLAMA=1 to qualify the pinned local model")
	}
	network := &http.Transport{ResponseHeaderTimeout: 75 * time.Second}
	t.Cleanup(network.CloseIdleConnections)
	client := &http.Client{Transport: network, Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	var version struct{ Version string }
	ollamaGet(t, client, "/api/version", &version)
	var tags struct {
		Models []struct {
			Name, Digest string
		}
	}
	ollamaGet(t, client, "/api/tags", &tags)
	matchingModel := false
	for _, model := range tags.Models {
		matchingModel = matchingModel || model.Name == ollamaModel && model.Digest == ollamaDigest
	}
	if !matchingModel {
		t.Fatal("the pinned local model is missing or its digest has changed")
	}
	t.Logf("Ollama %s; model %s; digest %s", version.Version, ollamaModel, ollamaDigest)

	var active struct {
		Models []struct {
			Name    string
			Size    int64
			VRAM    int64 `json:"size_vram"`
			Context int   `json:"context_length"`
		}
	}
	ollamaGet(t, client, "/api/ps", &active)
	t.Logf("loaded runners before suite: %d", len(active.Models))

	observation := &ollamaExchange{network: network}
	legacy := ollamaProvider(t, openaichat.MaxTokens, observation)
	modern := ollamaProvider(t, openaichat.MaxCompletionTokens, observation)
	historyJSON := llm.Request{
		Messages: []llm.Message{
			ollamaMessage(t, llm.RoleUser, "Remember that the fictional garden is called Pivoine."),
			ollamaMessage(t, llm.RoleAssistant, "I will remember the garden name."),
			ollamaMessage(t, llm.RoleUser, "Return only a JSON object with the key garden and the name we established as its string value."),
		}, Temperature: new(0.0), MaxOutputTokens: new(uint64(1024)),
	}
	t.Run("Conversation", func(t *testing.T) {
		cases := []struct {
			name  string
			req   llm.Request
			check func(string) bool
		}{
			{"short", ollamaQuestion(t, ollamaShort, 512), func(s string) bool { return strings.TrimSpace(s) == "4" }},
			{"FrenchUnicode", ollamaQuestion(t, "Réponds en français avec la phrase « L'été à Montréal est agréable. »", 512), func(s string) bool {
				return strings.Contains(s, "été à Montréal") && strings.Contains(s, "agréable")
			}},
			{"English", ollamaQuestion(t, "Answer in one short English sentence: what color is fresh snow?", 512), func(s string) bool {
				return strings.Contains(strings.ToLower(s), "white")
			}},
			{"System", llm.Request{
				Messages: []llm.Message{
					ollamaMessage(t, llm.RoleSystem, "The reply must begin with the code ORANGE."),
					ollamaMessage(t, llm.RoleUser, "Say hello."),
				}, Temperature: new(0.0), MaxOutputTokens: new(uint64(512)),
			}, func(s string) bool { return strings.HasPrefix(strings.TrimSpace(s), "ORANGE") }},
			{"HistoryJSON", historyJSON, func(s string) bool {
				var result map[string]string
				return json.Unmarshal([]byte(s), &result) == nil && len(result) == 1 && result["garden"] == "Pivoine"
			}},
		}
		for _, tc := range cases {
			for _, mode := range []string{"Complete", "Stream"} {
				t.Run(tc.name+"/"+mode, func(t *testing.T) {
					result := ollamaRun(t, legacy, observation, tc.req, mode)
					if result.Outcome != (llm.Outcome{Status: llm.StatusComplete, Reason: llm.StopEndTurn}) || !tc.check(ollamaVisible(t, result)) {
						t.Error("response did not meet the conversation oracle")
					}
				})
			}
		}
	})
	ollamaGet(t, client, "/api/ps", &active)
	for _, model := range active.Models {
		if model.Name == ollamaModel {
			t.Logf("loaded model: context=%d, resident bytes=%d, VRAM bytes=%d", model.Context, model.Size, model.VRAM)
		}
	}

	t.Run("Limits", func(t *testing.T) {
		for _, field := range []struct {
			name     string
			provider *openaichat.Provider
		}{{"max_tokens", legacy}, {"max_completion_tokens", modern}} {
			for _, limit := range []uint64{32, 128, 512} {
				for _, mode := range []string{"Complete", "Stream"} {
					t.Run(fmt.Sprintf("%s/%d/%s", field.name, limit, mode), func(t *testing.T) {
						req := ollamaQuestion(t, ollamaShort, limit)
						if limit == 512 {
							// The short reference normally completes before 512 tokens.
							req = historyJSON
							req.MaxOutputTokens = &limit
						}
						result := ollamaRun(t, field.provider, observation, req, mode)
						if result.Usage.OutputTokens == nil || *result.Usage.OutputTokens > limit {
							t.Error("generation usage exceeds the requested limit or is missing")
						}
						if result.Outcome != (llm.Outcome{Status: llm.StatusTokenLimit, Reason: llm.StopTokenLimit}) {
							t.Error("the deliberately oversized answer must be classified as truncated")
						}
					})
				}
			}
		}
	})
	t.Run("EarlyExit", func(t *testing.T) {
		req := ollamaQuestion(t, ollamaShort, 512)
		for _, cancel := range []bool{false, true} {
			t.Run(fmt.Sprintf("Stream/cancel=%t", cancel), func(t *testing.T) {
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				start := time.Now()
				observation.reset(start)
				var first []byte
				result, err := llm.Assemble(ctx, legacy.Stream(ctx, req), func(event llm.Event) bool {
					delta, ok := event.(llm.Delta)
					if !ok || len(delta.Bytes) == 0 {
						return true
					}
					first = append(first, delta.Bytes...)
					if cancel {
						stop()
					}
					return cancel
				})
				wantStatus := llm.StatusStopped
				if cancel {
					wantStatus = llm.StatusCanceled
				}
				if (cancel && !errors.Is(err, context.Canceled)) || (!cancel && err != nil) ||
					result.Outcome != (llm.Outcome{Status: wantStatus}) || len(first) == 0 ||
					ollamaVisible(t, result) != string(first) {
					t.Errorf("early exit outcome=%+v err=%v partial bytes=%d", result.Outcome, err, len(first))
				}
				observation.check(t)
				t.Logf("status=%s partial bytes=%d elapsed=%s", result.Outcome.Status, len(first), time.Since(start))
			})
		}
		t.Run("Complete/cancel", func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			observation.reset(time.Now())
			ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
				WroteRequest: func(info httptrace.WroteRequestInfo) {
					if info.Err == nil {
						cancel()
					}
				},
			})
			result, err := legacy.Complete(ctx, req)
			if !errors.Is(err, context.Canceled) || result.Validate(err) != nil ||
				result.Outcome.Status != llm.StatusCanceled || observation.requests != 1 {
				t.Errorf("canceled Complete outcome=%+v err=%v requests=%d", result.Outcome, err, observation.requests)
			}
			if observation.bodies != observation.closes {
				t.Error("canceled Complete did not close the response body")
			}
		})
	})
	t.Run("WarmSamples", func(t *testing.T) {
		for i := 1; i <= 3; i++ {
			for _, mode := range []string{"Complete", "Stream"} {
				t.Run(fmt.Sprintf("%d/%s", i, mode), func(t *testing.T) {
					result := ollamaRun(t, legacy, observation, ollamaQuestion(t, ollamaShort, 512), mode)
					if result.Outcome.Status != llm.StatusComplete || strings.TrimSpace(ollamaVisible(t, result)) != "4" {
						t.Error("short reference answer did not complete")
					}
				})
			}
		}
	})
	t.Run("ReasoningReference", func(t *testing.T) {
		ollamaReasoningReference(t, client)
	})
}

func ollamaGet(t *testing.T, client *http.Client, path string, target any) {
	t.Helper()
	response, err := client.Get(ollamaOrigin + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s: HTTP %d", path, response.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(target); err != nil {
		t.Fatalf("%s: invalid metadata response", path)
	}
}

func ollamaProvider(t *testing.T, field openaichat.TokenLimitField, observer *ollamaExchange) *openaichat.Provider {
	return provider(t, openaichat.Config{
		BaseURL: localURL, Model: ollamaModel, Timeout: 90 * time.Second,
		IncludeUsage: true, TokenLimitField: field, RoundTripper: observer,
	})
}

func ollamaMessage(t *testing.T, role llm.Role, text string) llm.Message {
	t.Helper()
	return llm.Message{Role: role, Content: []llm.Content{textBlock(t, text)}}
}

func ollamaQuestion(t *testing.T, question string, limit uint64) llm.Request {
	t.Helper()
	return llm.Request{
		Messages:    []llm.Message{ollamaMessage(t, llm.RoleUser, question)},
		Temperature: new(0.0), MaxOutputTokens: &limit,
	}
}

func ollamaVisible(t *testing.T, response llm.Response) string {
	t.Helper()
	if response.Message == nil {
		return ""
	}
	var text strings.Builder
	for _, block := range response.Message.Content {
		var part string
		if block.Kind() != llm.ContentText || json.Unmarshal(block.Data(), &part) != nil {
			t.Fatal("expected assistant text content")
		}
		text.WriteString(part)
	}
	return text.String()
}

// This observer records one exchange at a time. Response bytes stay in memory
// only until their projection has been checked and are never logged.
type ollamaExchange struct {
	network                  *http.Transport
	start                    time.Time
	firstFrame               time.Duration
	requests, bodies, closes int
	body                     bytes.Buffer
	overflow                 bool
}

func (x *ollamaExchange) reset(start time.Time) {
	*x = ollamaExchange{network: x.network, start: start}
}

func (x *ollamaExchange) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != http.MethodPost || req.URL.String() != ollamaChat ||
		req.Header.Get("Authorization") != "" || req.GetBody != nil {
		if req.Body != nil {
			req.Body.Close()
		}
		return nil, errors.New("expected a local chat POST without credentials or body replay")
	}
	x.requests++
	response, err := x.network.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	x.bodies++
	response.Body = &ollamaBody{ReadCloser: response.Body, exchange: x}
	return response, nil
}

type ollamaBody struct {
	io.ReadCloser
	exchange *ollamaExchange
}

func (b *ollamaBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	x := b.exchange
	if x.body.Len()+n > 1<<20 {
		x.overflow = true
		return n, err
	}
	x.body.Write(p[:n])
	if x.firstFrame == 0 && (bytes.Contains(x.body.Bytes(), []byte("\n\n")) ||
		bytes.Contains(x.body.Bytes(), []byte("\r\n\r\n"))) {
		x.firstFrame = time.Since(x.start)
	}
	return n, err
}

func (b *ollamaBody) Close() error {
	b.exchange.closes++
	return b.ReadCloser.Close()
}

func (x *ollamaExchange) check(t *testing.T) {
	t.Helper()
	if x.requests != 1 || x.bodies != 1 || x.closes != 1 || x.overflow {
		t.Errorf("HTTP requests=%d bodies=%d closes=%d observation overflow=%t", x.requests, x.bodies, x.closes, x.overflow)
	}
}

type ollamaWireUsage struct {
	Input        *uint64 `json:"prompt_tokens"`
	Output       *uint64 `json:"completion_tokens"`
	Total        *uint64 `json:"total_tokens"`
	InputDetails struct {
		Cached *uint64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
	OutputDetails *struct {
		Reasoning *uint64 `json:"reasoning_tokens,omitempty"`
	} `json:"completion_tokens_details,omitempty"`
}

type ollamaWirePayload struct {
	Content          *string `json:"content"`
	Reasoning        *string `json:"reasoning"`
	ReasoningContent *string `json:"reasoning_content"`
}

type ollamaWireChunk struct {
	Choices []struct {
		Message *ollamaWirePayload
		Delta   *ollamaWirePayload
		Finish  string `json:"finish_reason"`
	}
	Usage *ollamaWireUsage
}

type ollamaWireResult struct {
	text                                                                         strings.Builder
	contentFields, reasoningFields, reasoningContentFields, reasoningBytes       int
	frames, finishFrame, usageFrame, usageOnlyFrame, doneFrame, lastVisibleFrame int
	finish                                                                       string
	usage                                                                        *ollamaWireUsage
	firstFrame, firstVisible                                                     time.Duration
}

func (w *ollamaWireResult) record(t *testing.T, data []byte) {
	t.Helper()
	w.frames++
	if bytes.Equal(data, []byte("[DONE]")) {
		w.doneFrame = w.frames
		return
	}
	var chunk ollamaWireChunk
	if json.Unmarshal(data, &chunk) != nil || len(chunk.Choices) > 1 {
		t.Fatal("invalid compatibility response envelope")
	}
	if chunk.Usage != nil {
		w.usage = chunk.Usage
		w.usageFrame = w.frames
		if len(chunk.Choices) == 0 {
			w.usageOnlyFrame = w.frames
		}
	}
	for _, choice := range chunk.Choices {
		if choice.Finish != "" {
			if w.finishFrame != 0 {
				t.Error("multiple finish reasons")
			}
			w.finish, w.finishFrame = choice.Finish, w.frames
		}
		for _, payload := range []*ollamaWirePayload{choice.Message, choice.Delta} {
			if payload == nil {
				continue
			}
			if payload.Content != nil {
				w.contentFields++
				w.text.WriteString(*payload.Content)
				if *payload.Content != "" {
					w.lastVisibleFrame = w.frames
				}
			}
			if payload.Reasoning != nil {
				w.reasoningFields++
				w.reasoningBytes += len(*payload.Reasoning)
			}
			if payload.ReasoningContent != nil {
				w.reasoningContentFields++
				w.reasoningBytes += len(*payload.ReasoningContent)
			}
		}
	}
}

func (w *ollamaWireResult) stream(t *testing.T, body io.Reader, start time.Time) {
	t.Helper()
	// Ollama emits one data line followed by a blank line for each frame.
	// Inspect this wire format independently of the SDK decoder under test.
	scanner := bufio.NewScanner(body)
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		data, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok || !scanner.Scan() || scanner.Text() != "" {
			t.Fatal("invalid Ollama SSE framing")
		}
		if w.frames == 0 {
			w.firstFrame = time.Since(start)
		}
		w.record(t, []byte(strings.TrimSpace(data)))
		if w.lastVisibleFrame != 0 && w.firstVisible == 0 {
			w.firstVisible = time.Since(start)
		}
		if w.doneFrame != 0 {
			return
		}
	}
	if scanner.Err() != nil {
		t.Fatal("failed to read Ollama SSE frames")
	}
}

func (w *ollamaWireResult) check(t *testing.T, mode string, visible string) {
	t.Helper()
	if w.finishFrame == 0 || w.usage == nil || w.text.String() != visible {
		t.Error("incomplete wire observation or differing visible text")
	}
	if mode == "Stream" && (w.lastVisibleFrame > w.finishFrame || w.usageOnlyFrame <= w.finishFrame ||
		w.usageOnlyFrame != w.usageFrame || w.doneFrame != w.usageFrame+1) {
		t.Error("expected visible content, finish reason, standalone final usage and [DONE], in that order")
	}
	if w.usage == nil || w.usage.Input == nil || w.usage.Output == nil || w.usage.Total == nil ||
		*w.usage.Total != *w.usage.Input+*w.usage.Output {
		t.Error("absent or inconsistent Ollama token counters")
	}
}

func ollamaRun(t *testing.T, p *openaichat.Provider, x *ollamaExchange, req llm.Request, mode string) llm.Response {
	t.Helper()
	start := time.Now()
	x.reset(start)
	defer func() { x.body = bytes.Buffer{} }()
	var result llm.Response
	var err error
	var firstVisible time.Duration
	var deltas, ends int
	if mode == "Complete" {
		result, err = p.Complete(t.Context(), req)
	} else {
		events := iter.Seq2[llm.Event, error](func(yield func(llm.Event, error) bool) {
			for event, eventErr := range p.Stream(t.Context(), req) {
				switch event := event.(type) {
				case llm.Delta:
					deltas++
					if event.Kind != llm.ContentText || event.Index != 0 {
						t.Error("unexpected normalized delta")
					}
					if len(event.Bytes) != 0 && firstVisible == 0 {
						firstVisible = time.Since(start)
					}
				case llm.ModelEnd:
					ends++
					x.check(t)
				}
				if !yield(event, eventErr) {
					return
				}
			}
		})
		result, err = llm.Assemble(t.Context(), events, nil)
	}
	elapsed := time.Since(start)
	x.check(t)
	if err != nil || result.Validate(err) != nil || (mode == "Stream" && ends != 1) {
		t.Fatalf("SDK outcome=%+v error=%v ModelEnd=%d", result.Outcome, err, ends)
	}
	text := ollamaVisible(t, result)
	var wire ollamaWireResult
	if mode == "Complete" {
		wire.record(t, x.body.Bytes())
	} else {
		wire.stream(t, &x.body, start)
	}
	wire.check(t, mode, text)
	if mode == "Stream" && deltas != wire.contentFields {
		t.Error("normalized delta count differs from the number of wire content fields")
	}
	if wire.usage != nil {
		expected := llm.Usage{InputTokens: wire.usage.Input, OutputTokens: wire.usage.Output, CacheReadTokens: wire.usage.InputDetails.Cached}
		if !reflect.DeepEqual(expected, result.Usage) {
			t.Error("SDK usage differs from cumulative wire usage")
		}
	}
	t.Logf("outcome=%s elapsed=%s first_sse=%s first_visible=%s deltas=%d ModelEnd=%d",
		result.Outcome.Status, elapsed, x.firstFrame, firstVisible, deltas, ends)
	wire.log(t)
	return result
}

func (w *ollamaWireResult) log(t *testing.T) {
	t.Helper()
	usage, _ := json.Marshal(w.usage)
	t.Logf("finish=%s frames=%d finish_frame=%d usage_frame=%d usage_only_frame=%d done_frame=%d content_fields=%d visible_bytes=%d reasoning_fields=%d reasoning_content_fields=%d reasoning_bytes=%d usage=%s",
		w.finish, w.frames, w.finishFrame, w.usageFrame, w.usageOnlyFrame, w.doneFrame,
		w.contentFields, w.text.Len(), w.reasoningFields, w.reasoningContentFields, w.reasoningBytes, usage)
}

func ollamaReasoningReference(t *testing.T, client *http.Client) {
	t.Helper()
	for _, stream := range []bool{false, true} {
		for _, effort := range []string{"", "none"} {
			t.Run(fmt.Sprintf("stream=%t/effort=%s", stream, effort), func(t *testing.T) {
				request := struct {
					Model       string              `json:"model"`
					Messages    []map[string]string `json:"messages"`
					MaxTokens   int                 `json:"max_tokens"`
					Temperature float64             `json:"temperature"`
					Stream      bool                `json:"stream"`
					Options     map[string]bool     `json:"stream_options,omitempty"`
					Effort      string              `json:"reasoning_effort,omitempty"`
				}{
					Model: ollamaModel, Messages: []map[string]string{{"role": "user", "content": ollamaShort}},
					MaxTokens: 512, Stream: stream, Effort: effort,
				}
				if stream {
					request.Options = map[string]bool{"include_usage": true}
				}
				raw, err := json.Marshal(request)
				if err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				response, err := client.Post(ollamaChat, "application/json", bytes.NewReader(raw))
				if err != nil {
					t.Fatal(err)
				}
				defer response.Body.Close()
				if response.StatusCode != http.StatusOK {
					t.Fatalf("reference HTTP %d", response.StatusCode)
				}
				var wire ollamaWireResult
				if stream {
					wire.stream(t, io.LimitReader(response.Body, 1<<20), start)
				} else {
					body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
					if err != nil {
						t.Fatal(err)
					}
					wire.record(t, body)
				}
				t.Logf("reference elapsed=%s first_sse=%s first_visible=%s", time.Since(start), wire.firstFrame, wire.firstVisible)
				wire.log(t)
				mode := "Complete"
				if stream {
					mode = "Stream"
				}
				wire.check(t, mode, wire.text.String())
				if wire.finish != "stop" || strings.TrimSpace(wire.text.String()) != "4" ||
					(effort == "none") != (wire.reasoningBytes == 0) {
					t.Error("reference answer or documented reasoning control did not match")
				}
			})
		}
	}
}
