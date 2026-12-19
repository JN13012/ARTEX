package llm

import (
	"context"
	"errors"
	"iter"
	"unicode/utf8"
)

// ErrUnconfirmed indicates that reading ended without an explicit model outcome.
var ErrUnconfirmed = errors.New("llm: completion ended without confirmation")

// Provider performs one invocation per Complete call or Stream iteration.
// Implementations validate requests, honor ctx before work and during reads,
// and release resources even when the consumer stops. Stream is lazy and
// returns a single-use iterator. Its final tuple may carry an error with the
// last event, or an error alone. A clean model end is reported by ModelEnd.
// Complete returns any partial data alongside its error. Cancellation errors
// wrap context.Canceled or context.DeadlineExceeded for errors.Is.
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
	Stream(ctx context.Context, req Request) iter.Seq2[Event, error]
}

// Event is one normalized stream event. Emit values of the types in this
// package. Indices identify output blocks within a single invocation.
type Event interface{ streamEvent() }

// Block is a complete content block, including opaque content.
type Block struct {
	Index   uint64
	Content Content
}

func (Block) streamEvent() {}

// ToolCallStart identifies an incrementally streamed tool call. Argument
// fragments for that call use the same Index, even when calls interleave.
type ToolCallStart struct {
	Index uint64
	ID    string
	Name  string
}

func (ToolCallStart) streamEvent() {}

// Delta contains bytes of text, reasoning or tool arguments. A fragment may
// split a UTF-8 character or JSON token. Ownership of Bytes passes to the
// consumer. Argument fragments can stay malformed after interrupted reads.
// ContentToolCall denotes argument bytes only.
type Delta struct {
	Index uint64
	Kind  ContentKind
	Bytes []byte
}

func (Delta) streamEvent() {}

func (Usage) streamEvent() {}

// ModelEnd reports an authoritative model outcome. Its status must be
// Complete, TokenLimit, or Incomplete. On a clean stream it occurs exactly
// once and is last. A provider translates its own protocol evidence into
// this event. Bare transport EOF is insufficient evidence.
type ModelEnd struct{ Outcome Outcome }

func (ModelEnd) streamEvent() {}

// StreamResult carries the outcome of consumption and the cumulative usage
// observed before it ended. Content is delivered incrementally to the caller.
type StreamResult struct {
	Outcome Outcome
	Usage   Usage
}

// Consume reads a stream and calls visit synchronously for each block, call
// start and fragment, in order. It reads usage and ModelEnd into the result.
// A false return from visit stops consumption and reports StatusStopped.
// This includes stopping on the final content event before ModelEnd is read.
// A valid content event accompanying a read error is visited first.
//
// Cancellation takes precedence when observed at a read or callback boundary.
// A read error takes precedence over a simultaneous consumer stop. A model
// end is confirmed only when the iterator returns cleanly after it. A later
// error or event invalidates that confirmation. With no ModelEnd, clean
// iterator return reports StatusUnconfirmed and ErrUnconfirmed.
//
// The caller passes a nonnil context. For cancellation to unblock a pending
// read, the producer must use the same context and honor its cancellation.
// Consume starts no background work and does not assemble or repair content.
func Consume(ctx context.Context, stream iter.Seq2[Event, error], visit func(Event) bool) (StreamResult, error) {
	var result StreamResult
	if err := ctx.Err(); err != nil {
		return result.fail(err)
	}
	if stream == nil || visit == nil {
		return result.fail(errors.New("llm: stream and visitor are required"))
	}

	for event, readErr := range stream {
		if err := ctx.Err(); err != nil {
			return result.fail(err)
		}
		stopped, eventErr := result.accept(event, visit)
		if err := ctx.Err(); err != nil {
			return result.fail(errors.Join(err, readErr, eventErr))
		}
		if event == nil && readErr == nil {
			eventErr = errors.New("llm: empty stream event")
		}
		if err := errors.Join(readErr, eventErr); err != nil {
			return result.fail(err)
		}
		if stopped {
			result.Outcome.Status = StatusStopped
			return result, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return result.fail(err)
	}
	if result.Outcome.Status == "" {
		return result.fail(ErrUnconfirmed)
	}
	return result, nil
}

func (r *StreamResult) accept(event Event, visit func(Event) bool) (stopped bool, err error) {
	if event == nil {
		return false, nil
	}
	if r.Outcome.Status != "" {
		return false, errors.New("llm: event after terminal model outcome")
	}
	switch ev := event.(type) {
	case ModelEnd:
		if err := ev.Outcome.validateModelEnd(); err != nil {
			return false, err
		}
		r.Outcome = ev.Outcome
		return false, nil
	case Usage:
		merged, err := r.Usage.MergeSnapshot(ev)
		if err != nil {
			return false, err
		}
		r.Usage = merged
		return false, nil
	case Block:
		if ev.Content.Kind() == "" {
			return false, errors.New("llm: uninitialized stream block")
		}
	case ToolCallStart:
		if ev.ID == "" || ev.Name == "" || !utf8.ValidString(ev.ID) || !utf8.ValidString(ev.Name) {
			return false, errors.New("llm: stream tool call requires valid id and name")
		}
	case Delta:
		switch ev.Kind {
		case ContentText, ContentReasoning, ContentToolCall:
		default:
			return false, errors.New("llm: invalid stream delta kind")
		}
	default:
		return false, errors.New("llm: invalid stream event type")
	}
	return !visit(event), nil
}

func (r StreamResult) fail(err error) (StreamResult, error) {
	r.Outcome.Status = statusForError(err)
	return r, err
}

func statusForError(err error) Status {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return StatusCanceled
	case errors.Is(err, ErrUnconfirmed):
		return StatusUnconfirmed
	default:
		return StatusInterrupted
	}
}
