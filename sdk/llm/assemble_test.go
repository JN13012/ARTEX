package llm_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/JN13012/argos/sdk/llm"
)

func streamDelta(index uint64, kind llm.ContentKind, data string) frame {
	return frame{event: llm.Delta{Index: index, Kind: kind, Bytes: []byte(data)}}
}

func assembleFrames(t *testing.T, frames ...frame) (llm.Response, error) {
	t.Helper()
	ctx := t.Context()
	var provider llm.Provider = &fakeProvider{frames: frames}
	return llm.Assemble(ctx, provider.Stream(ctx, llm.Request{}), nil)
}

func assertBlocks(t *testing.T, response llm.Response, want ...string) {
	t.Helper()
	if response.Message == nil || response.Message.Role != llm.RoleAssistant || len(response.Message.Content) != len(want) {
		t.Fatalf("message = %+v, want %d assistant blocks", response.Message, len(want))
	}
	for i, block := range response.Message.Content {
		if got := string(block.JSON()); got != want[i] {
			t.Errorf("block %d = %s, want %s", i, got, want[i])
		}
	}
}

func TestAssembleText(t *testing.T) {
	response, err := assembleFrames(t, streamDelta(0, llm.ContentText, "hello"), terminal(llm.StatusComplete, llm.StopEndTurn))
	if err != nil || response.Outcome.Status != llm.StatusComplete {
		t.Fatalf("outcome = %+v, error = %v", response.Outcome, err)
	}
	assertBlocks(t, response, `{"kind":"text","data":"hello"}`)
}

func TestAssembleInterleaved(t *testing.T) {
	const opaque = `{ "kind":"vendor.snapshot", "data":null, "metadata":{"large":9007199254740993,"raw":"opaque+=="} }`
	const reasoning = `{"kind":"reasoning","data":"","signature":"opaque+/="}`
	const result = `{"kind":"tool_result","data":{"call_id":"one","output":null},"extra":null}`
	end := terminal(llm.StatusComplete, llm.StopToolCall)
	response, err := assembleFrames(t,
		frame{event: llm.Block{Index: math.MaxUint64, Content: parseBlock(t, opaque)}},
		streamDelta(2, llm.ContentText, "snow: "+"雪"[:1]),
		frame{event: llm.ToolCallStart{Index: 12, ID: "one", Name: "describe"}},
		frame{event: llm.ToolCallStart{Index: 15, ID: "two", Name: "describe"}},
		streamDelta(12, llm.ContentToolCall, `{"value":"`),
		streamDelta(8, llm.ContentReasoning, "why"),
		streamDelta(15, llm.ContentToolCall, "nu"),
		streamDelta(2, llm.ContentText, "雪"[1:2]),
		streamDelta(12, llm.ContentToolCall, `雪"}`),
		streamDelta(2, llm.ContentText, "雪"[2:]),
		streamDelta(15, llm.ContentToolCall, "ll"),
		streamDelta(8, llm.ContentReasoning, "?"),
		frame{event: llm.Block{Index: 1, Content: parseBlock(t, reasoning)}},
		frame{event: llm.Block{Index: 18, Content: parseBlock(t, result)}},
		streamDelta(19, llm.ContentText, ""),
		end,
	)
	if err != nil || response.Outcome != end.event.(llm.ModelEnd).Outcome {
		t.Fatalf("outcome = %+v, error = %v", response.Outcome, err)
	}
	assertBlocks(t, response, reasoning, `{"kind":"text","data":"snow: 雪"}`, `{"kind":"reasoning","data":"why?"}`,
		`{"kind":"tool_call","data":{"id":"one","name":"describe","arguments":{"value":"雪"}}}`,
		`{"kind":"tool_call","data":{"id":"two","name":"describe","arguments":null}}`,
		result, `{"kind":"text","data":""}`, opaque)
	if err := response.Validate(nil); err != nil {
		t.Fatal(err)
	}
}

func TestAssembleMalformedContent(t *testing.T) {
	for _, tc := range []struct {
		name      string
		kind      llm.ContentKind
		fragments string
	}{
		{"missing arguments", llm.ContentToolCall, ""},
		{"truncated JSON", llm.ContentToolCall, `{"value":`},
		{"malformed JSON", llm.ContentToolCall, `{"value":]}`},
		{"invalid JSON UTF-8", llm.ContentToolCall, "\"\xff\""},
		{"JSON exceeding block depth", llm.ContentToolCall, strings.Repeat("[", 10000) + "null" + strings.Repeat("]", 10000)},
		{"truncated UTF-8", llm.ContentText, "ok\xe9\x9b"},
		{"invalid reasoning UTF-8", llm.ContentReasoning, "why\xff"},
	} {
		for _, end := range []llm.Status{llm.StatusComplete, llm.StatusTokenLimit, llm.StatusIncomplete} {
			t.Run(tc.name+"/"+string(end), func(t *testing.T) {
				frames := []frame{streamDelta(0, llm.ContentText, "prior")}
				if tc.kind == llm.ContentToolCall {
					frames = append(frames, frame{event: llm.ToolCallStart{Index: 7, ID: "c", Name: "describe"}})
				}
				if tc.kind != llm.ContentToolCall || tc.fragments != "" {
					frames = append(frames, streamDelta(7, tc.kind, tc.fragments))
				}
				reason := llm.StopEndTurn
				switch end {
				case llm.StatusTokenLimit:
					reason = llm.StopTokenLimit
				case llm.StatusIncomplete:
					reason = llm.StopFiltered
				}
				frames = append(frames, streamDelta(12, llm.ContentText, "later"), terminal(end, reason))
				response, err := assembleFrames(t, frames...)
				wantStatus := end
				if end == llm.StatusComplete {
					wantStatus = llm.StatusInterrupted
					if err == nil || !strings.Contains(err.Error(), "block 7") {
						t.Fatalf("expected error identifying block 7, got %v", err)
					}
				} else if err != nil {
					t.Fatal(err)
				}
				if response.Outcome != (llm.Outcome{Status: wantStatus, Reason: reason}) {
					t.Fatalf("outcome = %+v", response.Outcome)
				}
				if validationErr := response.Validate(err); validationErr != nil {
					t.Fatal(validationErr)
				}
				content := response.Message.Content
				if len(content) != 3 || string(content[0].Data()) != `"prior"` || string(content[2].Data()) != `"later"` {
					t.Fatalf("lost adjacent blocks: %v", content)
				}
				var partial struct {
					Index uint64
					Kind  llm.ContentKind
					Bytes []byte
					ID    string
					Name  string
				}
				if content[1].Kind() != "stream_partial" {
					t.Fatalf("partial kind = %q", content[1].Kind())
				}
				if err := json.Unmarshal(content[1].Data(), &partial); err != nil {
					t.Fatal(err)
				}
				if partial.Index != 7 || partial.Kind != tc.kind || string(partial.Bytes) != tc.fragments {
					t.Fatalf("partial = %+v, want exact bytes %q", partial, tc.fragments)
				}
				if tc.kind == llm.ContentToolCall && (partial.ID != "c" || partial.Name != "describe") {
					t.Fatalf("partial call lost metadata: %+v", partial)
				}
			})
		}
	}
}

func TestAssembleIncompatibleEvents(t *testing.T) {
	text := streamDelta(3, llm.ContentText, "ok")
	whole := frame{event: llm.Block{Index: 3, Content: parseBlock(t, `{"kind":"text","data":"whole"}`)}}
	call := frame{event: llm.ToolCallStart{Index: 3, ID: "c", Name: "describe"}}
	args := streamDelta(3, llm.ContentToolCall, "null")
	other := streamDelta(3, llm.ContentReasoning, "other")
	for _, tc := range []struct {
		name    string
		prefix  []frame
		bad     frame
		want    string
		message string
	}{
		{"duplicate whole", []frame{whole}, whole, `{"kind":"text","data":"whole"}`, "already started"},
		{"duplicate call start", []frame{call, args}, call, `{"kind":"tool_call","data":{"id":"c","name":"describe","arguments":null}}`, "already started"},
		{"whole after fragment", []frame{text}, whole, `{"kind":"text","data":"ok"}`, "already started"},
		{"start after fragment", []frame{text}, call, `{"kind":"text","data":"ok"}`, "already started"},
		{"fragment after whole", []frame{whole}, text, `{"kind":"text","data":"whole"}`, "incompatible"},
		{"different fragment kind", []frame{text}, other, `{"kind":"text","data":"ok"}`, "incompatible"},
		{"missing call start", nil, args, "", "without a tool call start"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			frames := append(tc.prefix, tc.bad, terminal(llm.StatusComplete, llm.StopEndTurn))
			p := &fakeProvider{frames: frames}
			visits := 0
			response, err := llm.Assemble(ctx, p.Stream(ctx, llm.Request{}), func(llm.Event) bool {
				visits++
				return true
			})
			if err == nil || !strings.Contains(err.Error(), "block 3") || !strings.Contains(err.Error(), tc.message) ||
				response.Outcome.Status != llm.StatusInterrupted || visits != len(tc.prefix) || p.reads != visits+1 || !p.closed {
				t.Fatalf("outcome = %+v, err = %v, visits = %d, reads = %d, released = %v", response.Outcome, err, visits, p.reads, p.closed)
			}
			if tc.want != "" {
				assertBlocks(t, response, tc.want)
			} else if response.Message != nil {
				t.Fatalf("unexpected message %+v", response.Message)
			}
		})
	}
}

func TestAssembleOutcomes(t *testing.T) {
	end := terminal(llm.StatusComplete, llm.StopEndTurn)
	data := streamDelta(1, llm.ContentText, "partial")
	count := frame{event: llm.Usage{OutputTokens: ptr(uint64(11))}}
	readErr := frame{err: io.ErrUnexpectedEOF}
	combined := frame{event: data.event, err: readErr.err}
	badCombined := frame{event: llm.Block{Index: 1, Content: parseBlock(t, `{"kind":"reasoning","data":"bad"}`)}, err: readErr.err}
	for _, tc := range []struct {
		name      string
		frames    []frame
		stop      bool
		cancel    bool
		outcome   llm.Outcome
		err       error
		errText   string
		message   bool
		usage     bool
		wantReads int
	}{
		{name: "empty EOF", outcome: llm.Outcome{Status: llm.StatusUnconfirmed}, err: llm.ErrUnconfirmed},
		{name: "empty confirmed", frames: []frame{end}, outcome: end.event.(llm.ModelEnd).Outcome, wantReads: 1},
		{name: "partial EOF", frames: []frame{data}, outcome: llm.Outcome{Status: llm.StatusUnconfirmed}, err: llm.ErrUnconfirmed, message: true, wantReads: 1},
		{name: "read error", frames: []frame{data, count, readErr}, outcome: llm.Outcome{Status: llm.StatusInterrupted}, err: readErr.err, message: true, usage: true, wantReads: 3},
		{name: "last content with read error", frames: []frame{combined, end}, stop: true, outcome: llm.Outcome{Status: llm.StatusInterrupted}, err: readErr.err, message: true, wantReads: 1},
		{name: "incompatibility with read error", frames: []frame{data, badCombined}, outcome: llm.Outcome{Status: llm.StatusInterrupted}, err: readErr.err, errText: "already started", message: true, wantReads: 2},
		{name: "consumer stops", frames: []frame{count, data, end}, stop: true, outcome: llm.Outcome{Status: llm.StatusStopped}, message: true, usage: true, wantReads: 2},
		{name: "cancellation in visitor", frames: []frame{count, data, end}, stop: true, cancel: true, outcome: llm.Outcome{Status: llm.StatusCanceled}, err: context.Canceled, message: true, usage: true, wantReads: 2},
		{name: "event after terminal", frames: []frame{data, end, count}, outcome: llm.Outcome{Status: llm.StatusInterrupted, Reason: llm.StopEndTurn}, errText: "event after terminal", message: true, wantReads: 3},
		{name: "terminal twice", frames: []frame{data, count, end, end}, outcome: llm.Outcome{Status: llm.StatusInterrupted, Reason: llm.StopEndTurn}, errText: "event after terminal", message: true, usage: true, wantReads: 4},
		{name: "read error after terminal", frames: []frame{data, end, readErr}, outcome: llm.Outcome{Status: llm.StatusInterrupted, Reason: llm.StopEndTurn}, err: readErr.err, message: true, wantReads: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			p := &fakeProvider{frames: tc.frames}
			response, err := llm.Assemble(ctx, p.Stream(ctx, llm.Request{}), func(llm.Event) bool {
				if tc.cancel {
					cancel()
				}
				return !tc.stop
			})
			if response.Outcome != tc.outcome || p.reads != tc.wantReads || !p.closed {
				t.Fatalf("outcome = %+v, error = %v, reads = %d, released = %v", response.Outcome, err, p.reads, p.closed)
			}
			if (tc.err != nil || tc.errText == "") && !errors.Is(err, tc.err) {
				t.Errorf("error = %v, want %v", err, tc.err)
			}
			if tc.errText != "" && (err == nil || !strings.Contains(err.Error(), tc.errText)) {
				t.Errorf("error = %v, want %q", err, tc.errText)
			}
			if tc.message {
				assertBlocks(t, response, `{"kind":"text","data":"partial"}`)
			} else if tc.outcome.Status == llm.StatusComplete {
				assertBlocks(t, response)
				if response.Message.Content == nil {
					t.Fatal("confirmed empty response must have an explicit empty block slice")
				}
			} else if response.Message != nil {
				t.Fatalf("unexpected message %+v", response.Message)
			}
			if tc.usage {
				if response.Usage.OutputTokens == nil || *response.Usage.OutputTokens != 11 {
					t.Fatalf("lost usage: %+v", response.Usage)
				}
			} else if response.Usage.OutputTokens != nil {
				t.Fatalf("unexpected usage: %+v", response.Usage)
			}
		})
	}
}

func TestAssemblePartialOnReadError(t *testing.T) {
	call := frame{event: llm.ToolCallStart{Index: 4, ID: "c", Name: "describe"}}
	fragment := frame{event: llm.Delta{Index: 4, Kind: llm.ContentToolCall, Bytes: []byte("{")}, err: io.ErrUnexpectedEOF}
	response, err := assembleFrames(t, call, fragment)
	if !errors.Is(err, io.ErrUnexpectedEOF) || response.Outcome.Status != llm.StatusInterrupted {
		t.Fatalf("outcome = %+v, err = %v", response.Outcome, err)
	}
	assertBlocks(t, response, `{"kind":"stream_partial","data":{"index":4,"kind":"tool_call","bytes":"ew==","id":"c","name":"describe"}}`)
}

func TestAssemblePreCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	p := &fakeProvider{}
	response, err := llm.Assemble(ctx, p.Stream(ctx, llm.Request{}), nil)
	if response.Message != nil || p.closed || response.Outcome.Status != llm.StatusCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("outcome = %+v, error = %v, closed = %v", response.Outcome, err, p.closed)
	}
}

func TestAssembleOwnershipAndUsage(t *testing.T) {
	const opaque = `{"kind":"vendor.opaque","metadata":[1,2,3]}`
	ctx := t.Context()
	source := parseBlock(t, opaque)
	complete := terminal(llm.StatusComplete, llm.StopEndTurn)
	start := llm.Usage{InputTokens: ptr(uint64(10)), CacheReadTokens: ptr(uint64(5)), CacheWriteTokens: ptr(uint64(0))}
	echo := llm.Usage{InputTokens: ptr(uint64(10)), OutputTokens: ptr(uint64(7))}
	p := &fakeProvider{frames: []frame{{event: start}, {event: llm.Block{Index: 5, Content: source}},
		streamDelta(0, llm.ContentText, "ha"), streamDelta(0, llm.ContentText, "ha"),
		{event: echo}, {event: echo}, {event: llm.Usage{OutputTokens: ptr(uint64(3))}}, complete}}
	response, err := llm.Assemble(ctx, p.Stream(ctx, llm.Request{}), func(event llm.Event) bool {
		switch ev := event.(type) {
		case llm.Delta:
			clear(ev.Bytes)
		case llm.Block:
			clear(ev.Content.JSON())
		}
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	assertBlocks(t, response, `{"kind":"text","data":"haha"}`, opaque)
	wantUsage := llm.Usage{InputTokens: ptr(uint64(10)), OutputTokens: ptr(uint64(7)), CacheReadTokens: ptr(uint64(5)), CacheWriteTokens: ptr(uint64(0))}
	*start.InputTokens = 0
	*echo.OutputTokens = 0
	if !reflect.DeepEqual(response.Usage, wantUsage) {
		t.Fatalf("usage = %+v, want %+v", response.Usage, wantUsage)
	}
	clear(response.Message.Content[1].JSON())
	if got := string(response.Message.Content[1].JSON()); got != opaque {
		t.Fatalf("mutated response block: %s", got)
	}
	other, err := assembleFrames(t, frame{event: llm.Block{Index: 5, Content: source}}, complete)
	if err != nil {
		t.Fatal(err)
	}
	response.Message.Content[1] = llm.Content{}
	assertBlocks(t, other, opaque)
}

func FuzzAssembleFragmentation(f *testing.F) {
	f.Add("a雪🪴", []byte{1, 1, 2, 1})
	f.Add("", []byte{})
	f.Add("escape \" \\ \n", []byte{1})
	f.Fuzz(func(t *testing.T, value string, sizes []byte) {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			t.Fatal(err)
		}
		call := frame{event: llm.ToolCallStart{Index: 1, ID: "c", Name: "describe"}}
		end := terminal(llm.StatusComplete, llm.StopToolCall)
		want, err := assembleFrames(t, call, streamDelta(1, llm.ContentToolCall, string(raw)), streamDelta(2, llm.ContentText, text), end)
		if err != nil || want.Outcome.Status != llm.StatusComplete {
			t.Fatalf("unfragmented outcome = %+v, error = %v", want.Outcome, err)
		}

		frames := []frame{call}
		arguments, remainder := string(raw), text
		for _, size := range sizes {
			if arguments == "" && remainder == "" {
				break
			}
			n := min(1+int(size), len(arguments))
			m := min(1+int(size), len(remainder))
			frames = append(frames, streamDelta(2, llm.ContentText, remainder[:m]), streamDelta(1, llm.ContentToolCall, arguments[:n]))
			arguments, remainder = arguments[n:], remainder[m:]
		}
		frames = append(frames, streamDelta(2, llm.ContentText, remainder), streamDelta(1, llm.ContentToolCall, arguments), end)
		got, err := assembleFrames(t, frames...)
		if err != nil || got.Outcome != want.Outcome || got.Message == nil || len(got.Message.Content) != len(want.Message.Content) {
			t.Fatalf("fragmented outcome = %+v, message = %+v, error = %v", got.Outcome, got.Message, err)
		}
		for i, block := range got.Message.Content {
			if !bytes.Equal(block.JSON(), want.Message.Content[i].JSON()) {
				t.Fatalf("block %d = %s, want %s", i, block.JSON(), want.Message.Content[i].JSON())
			}
		}
	})
}
