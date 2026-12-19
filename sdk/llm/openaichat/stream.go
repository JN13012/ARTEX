package openaichat

import (
	"context"
	"errors"
	"io"
	"iter"
	"strings"
	"sync/atomic"

	"github.com/JN13012/argos/sdk/internal/httptransport"
	"github.com/JN13012/argos/sdk/internal/sse"
	"github.com/JN13012/argos/sdk/llm"
)

// Stream returns a lazy, single-use iterator. Keep req and its referenced
// data stable until the iteration ends.
func (p *Provider) Stream(ctx context.Context, req llm.Request) iter.Seq2[llm.Event, error] {
	var used atomic.Bool
	return func(yield func(llm.Event, error) bool) {
		if !used.CompareAndSwap(false, true) {
			yield(nil, ErrStreamUsed)
			return
		}
		request, err := p.request(ctx, req, true)
		if err != nil {
			yield(nil, err)
			return
		}
		ctx, cancel := context.WithTimeout(ctx, p.timeout)
		defer cancel()

		var state streamState
		err = p.transport.Stream(ctx, request, func(_ httptransport.Response, body io.Reader) error {
			return state.consume(ctx, body, yield)
		})
		if state.stopped {
			return
		}
		if err != nil {
			yield(nil, err)
			return
		}
		if !state.done || state.finish == "" {
			yield(nil, llm.ErrUnconfirmed)
			return
		}
		yield(llm.ModelEnd{Outcome: modelOutcome(state.finish, state.refused)}, nil)
	}
}

type streamState struct {
	finish  string
	refused bool
	done    bool
	stopped bool
}

// SSE can deliver a complete frame before surfacing a read error from the same
// read. Remember that error even if the frame is [DONE] and no more reads ensue.
type streamReader struct {
	io.Reader
	err error
}

func (r *streamReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	if err != nil && err != io.EOF {
		r.err = err
	}
	return n, err
}

func (s *streamState) consume(ctx context.Context, body io.Reader, yield func(llm.Event, error) bool) error {
	reader := &streamReader{Reader: body}
	decoder := sse.NewDecoder(reader, sse.Limits{})
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		event, err := decoder.Next()
		switch {
		case err == io.EOF:
			return nil
		case err != nil:
			return err
		case event.Type == "error":
			return ErrProvider
		case event.Type != "message":
			return ErrProtocol
		}
		data := strings.TrimSpace(event.Data)
		switch data {
		case "":
			continue
		case "[DONE]":
			s.done = true
			return reader.err
		}
		if err := s.project(ctx, []byte(data), yield); err != nil || s.stopped {
			return err
		}
	}
}

func (s *streamState) project(ctx context.Context, raw []byte, yield func(llm.Event, error) bool) error {
	wire, err := decodeEnvelope(raw)
	if err != nil {
		return err
	}
	usage, usageErr := decodeUsage(wire.Usage)
	if present(wire.Usage) && usageErr == nil {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !yield(usage, nil) {
			s.stopped = true
			return nil
		}
	}
	selected, err := decodeChoice(wire.Choices)
	if err != nil || selected == nil {
		return errors.Join(err, usageErr)
	}
	if selected.Message != nil {
		return ErrProtocol
	}
	if delta := selected.Delta; delta != nil {
		if err := delta.check(); err != nil {
			return err
		}
		if s.finish != "" && (delta.Content != nil || delta.Refusal != "") {
			return ErrProtocol
		}
		s.refused = s.refused || delta.Refusal != ""
		if delta.Content != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
			// The final tuple can carry valid text alongside a usage error.
			if !yield(llm.Delta{Kind: llm.ContentText, Bytes: []byte(*delta.Content)}, usageErr) || usageErr != nil {
				s.stopped = true
				return nil
			}
		}
	}
	if selected.FinishReason != "" {
		if s.finish != "" && s.finish != selected.FinishReason {
			return ErrProtocol
		}
		s.finish = selected.FinishReason
	}
	return usageErr
}
