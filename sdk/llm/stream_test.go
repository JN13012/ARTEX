package llm_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"reflect"
	"testing"

	"github.com/JN13012/argos/sdk/llm"
)

type frame struct {
	event llm.Event
	err   error
}

type fakeProvider struct {
	frames   []frame
	response llm.Response
	err      error
	closed   bool
	reads    int
}

func (p *fakeProvider) Stream(ctx context.Context, req llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		defer func() { p.closed = true }()
		if err := ctx.Err(); err != nil {
			yield(nil, err)
			return
		}
		if err := req.Validate(); err != nil {
			yield(nil, err)
			return
		}
		for _, f := range p.frames {
			p.reads++
			if !yield(f.event, f.err) {
				return
			}
		}
	}
}

func (p *fakeProvider) Complete(ctx context.Context, req llm.Request) (llm.Response, error) {
	if err := ctx.Err(); err != nil {
		return llm.Response{Outcome: llm.Outcome{Status: llm.StatusCanceled}}, err
	}
	if err := req.Validate(); err != nil {
		return llm.Response{Outcome: llm.Outcome{Status: llm.StatusInterrupted}}, err
	}
	return p.response, p.err
}

var _ llm.Provider = (*fakeProvider)(nil)

func terminal(status llm.Status, reason llm.StopReason) frame {
	return frame{event: llm.ModelEnd{Outcome: llm.Outcome{Status: status, Reason: reason}}}
}

func TestStreamContentAndUsage(t *testing.T) {
	ctx := t.Context()
	start := llm.Usage{InputTokens: ptr(uint64(740)), CacheReadTokens: ptr(uint64(200)), CacheWriteTokens: ptr(uint64(40))}
	last := llm.Usage{InputTokens: ptr(uint64(740)), OutputTokens: ptr(uint64(77))}
	opaque := parseBlock(t, `{"kind":"vendor.snapshot","data":"opaque+==","meta":null}`)
	want := []llm.Event{
		llm.Delta{Index: 0, Kind: llm.ContentText, Bytes: []byte("雪")[:1]},
		llm.Delta{Index: 0, Kind: llm.ContentText, Bytes: []byte("雪")[1:]},
		llm.Block{Index: 1, Content: opaque},
		llm.ToolCallStart{Index: 2, ID: "a", Name: "lookup"},
		llm.ToolCallStart{Index: 3, ID: "b", Name: "lookup"},
		llm.Delta{Index: 2, Kind: llm.ContentToolCall, Bytes: []byte(`{"va`)},
		llm.Delta{Index: 3, Kind: llm.ContentToolCall, Bytes: []byte(`{}`)},
		llm.Delta{Index: 2, Kind: llm.ContentToolCall, Bytes: []byte(`l":1}`)},
	}
	fake := &fakeProvider{frames: []frame{{event: start}}}
	for _, ev := range want {
		fake.frames = append(fake.frames, frame{event: ev})
	}
	fake.frames = append(fake.frames, frame{event: last}, frame{event: last}, terminal(llm.StatusComplete, llm.StopToolCall))
	var provider llm.Provider = fake
	var got []llm.Event
	result, err := llm.Consume(ctx, provider.Stream(ctx, llm.Request{}), func(event llm.Event) bool {
		got = append(got, event)
		return true
	})
	if err != nil || result.Outcome != (llm.Outcome{Status: llm.StatusComplete, Reason: llm.StopToolCall}) || !fake.closed {
		t.Fatalf("result = %+v, %v, closed = %v", result, err, fake.closed)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %#v, want %#v", got, want)
	}
	wantUsage := start
	wantUsage.OutputTokens = ptr(uint64(77))
	if !reflect.DeepEqual(result.Usage, wantUsage) {
		t.Fatalf("usage = %+v, want %+v", result.Usage, wantUsage)
	}
	*start.InputTokens = 0
	*last.OutputTokens = 0
	if *result.Usage.InputTokens != 740 || *result.Usage.OutputTokens != 77 {
		t.Fatal("result aliases provider usage")
	}
}

func TestStreamOutcomes(t *testing.T) {
	ctx := t.Context()
	partial := llm.Delta{Index: 0, Kind: llm.ContentToolCall, Bytes: []byte(`{"unfinished":`)}
	content := frame{event: partial}
	count := frame{event: llm.Usage{OutputTokens: ptr(uint64(11))}}
	confirmed := terminal(llm.StatusComplete, llm.StopEndTurn)
	broken := fmt.Errorf("read: %w", io.ErrUnexpectedEOF)
	for _, tc := range []struct {
		name, reason  string
		frames        []frame
		stop          bool
		status        llm.Status
		err           error
		invalid       bool
		visits, reads int
	}{
		{name: "empty-but-confirmed", frames: []frame{confirmed}, status: llm.StatusComplete, reason: "end_turn", reads: 1},
		{name: "token limit", frames: []frame{content, terminal(llm.StatusTokenLimit, llm.StopTokenLimit)}, status: llm.StatusTokenLimit, reason: "token_limit", reads: 2, visits: 1},
		{name: "filter", frames: []frame{terminal(llm.StatusIncomplete, llm.StopFiltered)}, status: llm.StatusIncomplete, reason: "filtered", reads: 1},
		{name: "empty EOF", status: llm.StatusUnconfirmed, err: llm.ErrUnconfirmed},
		{name: "partial EOF", frames: []frame{content}, status: llm.StatusUnconfirmed, err: llm.ErrUnconfirmed, reads: 1, visits: 1},
		{name: "read failure after partial data", frames: []frame{content, count, {err: broken}}, status: llm.StatusInterrupted, err: broken, reads: 3, visits: 1},
		{name: "last data with read failure", frames: []frame{{event: partial, err: broken}}, stop: true, status: llm.StatusInterrupted, err: broken, reads: 1, visits: 1},
		{name: "consumer stops", frames: []frame{content, confirmed}, stop: true, status: llm.StatusStopped, reads: 1, visits: 1},
		{name: "error after terminal", frames: []frame{confirmed, {err: broken}}, status: llm.StatusInterrupted, reason: "end_turn", err: broken, reads: 2},
		{name: "duplicate terminal", frames: []frame{confirmed, confirmed}, status: llm.StatusInterrupted, reason: "end_turn", invalid: true, reads: 2},
		{name: "content after terminal", frames: []frame{confirmed, content}, status: llm.StatusInterrupted, reason: "end_turn", invalid: true, reads: 2},
		{name: "invalid terminal reason", frames: []frame{terminal(llm.StatusComplete, llm.StopTokenLimit)}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "invalid terminal status", frames: []frame{terminal(llm.StatusStopped, "")}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "invalid usage preserves previous", frames: []frame{count, {event: llm.Usage{InputTokens: ptr(uint64(1)), CacheReadTokens: ptr(uint64(2))}}}, status: llm.StatusInterrupted, invalid: true, reads: 2},
		{name: "uninitialized block", frames: []frame{{event: llm.Block{}}}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "uninitialized call", frames: []frame{{event: llm.ToolCallStart{}}}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "invalid delta", frames: []frame{{event: llm.Delta{Kind: "invalid"}}}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "pointer event", frames: []frame{{event: (*llm.Block)(nil)}}, status: llm.StatusInterrupted, invalid: true, reads: 1},
		{name: "empty frame", frames: []frame{{}}, status: llm.StatusInterrupted, invalid: true, reads: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeProvider{frames: tc.frames}
			visits := 0
			result, err := llm.Consume(ctx, fake.Stream(ctx, llm.Request{}), func(event llm.Event) bool {
				visits++
				if !reflect.DeepEqual(event, partial) {
					t.Fatalf("partial data changed: %#v", event)
				}
				return !tc.stop
			})
			if result.Outcome.Status != tc.status || string(result.Outcome.Reason) != tc.reason ||
				(tc.invalid && err == nil) || (!tc.invalid && !errors.Is(err, tc.err)) {
				t.Fatalf("outcome = %+v, %v", result.Outcome, err)
			}
			if visits != tc.visits || fake.reads != tc.reads || !fake.closed {
				t.Fatalf("visits = %d, reads = %d, released = %v", visits, fake.reads, fake.closed)
			}
			for _, f := range tc.frames {
				if reflect.DeepEqual(f, count) && !reflect.DeepEqual(result.Usage, count.event) {
					t.Fatalf("lost usage on interruption: %+v", result.Usage)
				}
			}
		})
	}
}

func TestStreamCancellation(t *testing.T) {
	t.Run("before read", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		fake := &fakeProvider{}
		result, err := llm.Consume(ctx, fake.Stream(ctx, llm.Request{}), func(llm.Event) bool {
			t.Fatal("called visitor after cancellation")
			return false
		})
		if result.Outcome.Status != llm.StatusCanceled || !errors.Is(err, context.Canceled) || fake.closed {
			t.Fatalf("read started or canceled incorrectly: %+v, %v", result, err)
		}
	})
	t.Run("during read", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		reading := make(chan struct{})
		go func() {
			<-reading
			cancel()
		}()
		closed := false
		stream := func(yield func(llm.Event, error) bool) {
			defer func() { closed = true }()
			if !yield(llm.Delta{Kind: llm.ContentText, Bytes: []byte("first")}, nil) {
				close(reading)
				return
			}
			close(reading)
			<-ctx.Done()
			// Simulate a producer whose read returns cleanly upon cancellation.
		}
		var seen string
		result, err := llm.Consume(ctx, stream, func(event llm.Event) bool {
			seen = string(event.(llm.Delta).Bytes)
			return true
		})
		if result.Outcome.Status != llm.StatusCanceled || !errors.Is(err, context.Canceled) || seen != "first" || !closed {
			t.Fatalf("cancellation = %+v, %v, seen = %q, released = %v", result, err, seen, closed)
		}
	})
	t.Run("during callback", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		fake := &fakeProvider{frames: []frame{{event: llm.Delta{Kind: llm.ContentText}}, terminal(llm.StatusComplete, "")}}
		result, err := llm.Consume(ctx, fake.Stream(ctx, llm.Request{}), func(llm.Event) bool {
			cancel()
			return false
		})
		if result.Outcome.Status != llm.StatusCanceled || !errors.Is(err, context.Canceled) || fake.reads != 1 || !fake.closed {
			t.Fatalf("cancellation = %+v, %v, reads = %d", result, err, fake.reads)
		}
	})
}

func TestConsumeRequiresStreamAndVisitor(t *testing.T) {
	for _, stream := range []iter.Seq2[llm.Event, error]{nil, func(func(llm.Event, error) bool) { t.Fatal("read without consumer") }} {
		result, err := llm.Consume(t.Context(), stream, nil)
		if result.Outcome.Status != llm.StatusInterrupted || err == nil {
			t.Fatalf("invalid input: %+v, %v", result, err)
		}
	}
}
