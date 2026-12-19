package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"unicode/utf8"
)

// Assemble consumes one normalized stream, assembling an assistant response in
// ascending block index order. Malformed content in a confirmed complete stream
// returns an error and an interrupted response. Bytes that cannot form a typed
// block are retained in an opaque "stream_partial" block.
//
// The optional visitor sees each accepted content event synchronously, after
// assembly has copied any fragment bytes. Returning false stops consumption
// as in Consume. The response owns its content slice and usage counters.
//
// Assemble starts no background work. Concurrent calls require independent
// streams and visitors that are safe to call concurrently. The caller passes
// a nonnil context and the producer must cooperate with cancellation.
func Assemble(ctx context.Context, stream iter.Seq2[Event, error], visit func(Event) bool) (Response, error) {
	blocks := make(map[uint64]*assemblyBlock)
	var eventErr error
	result, err := Consume(ctx, stream, func(event Event) bool {
		eventErr = addToAssembly(blocks, event)
		return eventErr == nil && (visit == nil || visit(event))
	})
	if eventErr != nil {
		result, err = result.fail(errors.Join(err, eventErr))
	}

	response := Response{Outcome: result.Outcome, Usage: result.Usage}
	complete := result.Outcome.Status == StatusComplete
	if complete || len(blocks) > 0 {
		message := &Message{Role: RoleAssistant, Content: make([]Content, 0, len(blocks))}
		var blockErrors []error
		for _, index := range slices.Sorted(maps.Keys(blocks)) {
			block, malformed, encodeErr := blocks[index].content(index)
			if encodeErr != nil {
				blockErrors = append(blockErrors, fmt.Errorf("llm: block %d: %w", index, encodeErr))
				continue
			}
			message.Content = append(message.Content, block)
			if complete && malformed != nil {
				blockErrors = append(blockErrors, fmt.Errorf("llm: block %d: %w", index, malformed))
			}
		}
		response.Message = message
		if len(blockErrors) > 0 {
			err = errors.Join(err, errors.Join(blockErrors...))
			response.Outcome.Status = statusForError(err)
		}
	}
	return response, err
}

type assemblyBlock struct {
	whole Content
	kind  ContentKind
	id    string
	name  string
	bytes []byte
}

// Consume has already validated each individual event. Check only the
// relationships between events here.
func addToAssembly(blocks map[uint64]*assemblyBlock, event Event) error {
	switch ev := event.(type) {
	case Block:
		if blocks[ev.Index] != nil {
			return fmt.Errorf("llm: block %d already started", ev.Index)
		}
		blocks[ev.Index] = &assemblyBlock{whole: ev.Content}
	case ToolCallStart:
		if blocks[ev.Index] != nil {
			return fmt.Errorf("llm: block %d already started", ev.Index)
		}
		blocks[ev.Index] = &assemblyBlock{kind: ContentToolCall, id: ev.ID, name: ev.Name}
	case Delta:
		block := blocks[ev.Index]
		if block == nil {
			if ev.Kind == ContentToolCall {
				return fmt.Errorf("llm: arguments for block %d without a tool call start", ev.Index)
			}
			block = &assemblyBlock{kind: ev.Kind}
			blocks[ev.Index] = block
		}
		if block.kind != ev.Kind {
			return fmt.Errorf("llm: incompatible %s fragment for block %d", ev.Kind, ev.Index)
		}
		block.bytes = append(block.bytes, ev.Bytes...)
	}
	return nil
}

func (b assemblyBlock) content(index uint64) (block Content, malformed, err error) {
	if b.whole.Kind() != "" {
		return b.whole, nil, nil
	}

	var data any
	switch {
	case !utf8.Valid(b.bytes):
		malformed = errors.New("invalid or incomplete UTF-8")
	case b.kind != ContentToolCall:
		data = string(b.bytes)
	case json.Valid(b.bytes):
		data = ToolCall{ID: b.id, Name: b.name, Arguments: b.bytes}
	default:
		malformed = errors.New("invalid or missing tool arguments JSON")
	}
	if malformed == nil {
		block, err = encodeAssemblyContent(b.kind, data)
		if err == nil {
			return block, nil, nil
		}
		// A standalone JSON value can exceed the parser's nesting limit once
		// enclosed in a content object. Preserve the bytes in that case too.
		malformed = fmt.Errorf("cannot represent typed content: %w", err)
	}
	partial := struct {
		Index uint64      `json:"index"`
		Kind  ContentKind `json:"kind"`
		Bytes string      `json:"bytes"`
		ID    string      `json:"id,omitempty"`
		Name  string      `json:"name,omitempty"`
	}{Index: index, Kind: b.kind, Bytes: base64.StdEncoding.EncodeToString(b.bytes), ID: b.id, Name: b.name}
	block, err = encodeAssemblyContent("stream_partial", partial)
	return block, malformed, err
}

func encodeAssemblyContent(kind ContentKind, data any) (Content, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return Content{}, err
	}
	return NewContent(kind, raw)
}
