package llm

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"unicode/utf8"
)

// ToolSchema describes a tool and its input schema. The schema must be a JSON
// object. This contract checks its shape and leaves dialect and instance
// validation to the application.
type ToolSchema struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// Request describes one completion. Model selection and provider options
// belong to the Provider. Nil optional scalars represent absent or JSON null.
// A nonnil MaxOutputTokens must be positive. Temperature is finite and
// nonnegative. Provider-specific upper bounds are checked at the boundary.
type Request struct {
	Messages        []Message    `json:"messages"`
	Tools           []ToolSchema `json:"tools,omitzero"`
	MaxOutputTokens *uint64      `json:"max_output_tokens,omitempty"`
	Temperature     *float64     `json:"temperature,omitempty"`
	StopSequences   []string     `json:"stop_sequences,omitzero"`
}

// Validate checks a request's structure before handing it to a provider.
// Empty history is permitted for providers that support it. Tool declarations
// and identifiers in history carry no authorization to execute a call.
func (r Request) Validate() error {
	for i, m := range r.Messages {
		if err := m.Validate(); err != nil {
			return fmt.Errorf("llm: message %d: %w", i, err)
		}
	}
	for i, tool := range r.Tools {
		if tool.Name == "" || !utf8.ValidString(tool.Name) || !utf8.ValidString(tool.Description) {
			return fmt.Errorf("llm: invalid tool description at index %d", i)
		}
		schema := tool.InputSchema
		if !utf8.Valid(schema) || !json.Valid(schema) {
			return fmt.Errorf("llm: invalid input schema at index %d", i)
		}
		if _, err := objectFields(schema); err != nil {
			return fmt.Errorf("llm: invalid input schema at index %d: %w", i, err)
		}
	}
	if n := r.MaxOutputTokens; n != nil && *n == 0 {
		return errors.New("llm: max output tokens must be positive")
	}
	if t := r.Temperature; t != nil && (*t < 0 || math.IsNaN(*t) || math.IsInf(*t, 0)) {
		return errors.New("llm: invalid temperature")
	}
	for i, stop := range r.StopSequences {
		if stop == "" || !utf8.ValidString(stop) {
			return fmt.Errorf("llm: invalid stop sequence at index %d", i)
		}
	}
	return nil
}

// Status describes the observed outcome of an invocation or stream read.
type Status string

const (
	StatusComplete    Status = "complete"
	StatusTokenLimit  Status = "token_limit"
	StatusIncomplete  Status = "incomplete"
	StatusInterrupted Status = "interrupted"
	StatusCanceled    Status = "canceled"
	StatusStopped     Status = "consumer_stopped"
	StatusUnconfirmed Status = "unconfirmed"
)

// StopReason describes why the model stopped. Empty means unavailable. A
// provider can preserve another nonempty reason. Status carries the separate
// evidence of completeness.
type StopReason string

const (
	StopEndTurn    StopReason = "end_turn"
	StopSequence   StopReason = "stop_sequence"
	StopToolCall   StopReason = "tool_call"
	StopTokenLimit StopReason = "token_limit"
	StopFiltered   StopReason = "filtered"
)

// Outcome reports termination and any observed model stop reason.
type Outcome struct {
	Status Status     `json:"status"`
	Reason StopReason `json:"reason,omitempty"`
}

func (o Outcome) validateModelEnd() error {
	switch o.Status {
	case StatusComplete, StatusTokenLimit, StatusIncomplete:
	default:
		return errors.New("llm: invalid terminal model status")
	}
	if !utf8.ValidString(string(o.Reason)) || (o.Reason == StopTokenLimit && o.Status != StatusTokenLimit) ||
		(o.Status == StatusTokenLimit && o.Reason != StopTokenLimit) ||
		(o.Status == StatusComplete && o.Reason == StopFiltered) {
		return errors.New("llm: inconsistent model stop reason")
	}
	return nil
}

// Response carries synchronous data and its outcome. Message may be nil on
// incomplete or failed invocations. On error, any message and usage received
// before failure remain available. A complete response has an assistant message.
type Response struct {
	Message *Message `json:"message,omitempty"`
	Usage   Usage    `json:"usage"`
	Outcome Outcome  `json:"outcome"`
}

// Validate checks data and outcome together with the error returned by Complete.
// It does not interpret message text or validate proposed tool effects.
func (r Response) Validate(callErr error) error {
	if !utf8.ValidString(string(r.Outcome.Reason)) {
		return errors.New("llm: invalid response stop reason")
	}
	if err := r.Usage.Validate(); err != nil {
		return err
	}
	if r.Message != nil {
		if r.Message.Role != RoleAssistant {
			return errors.New("llm: response message must have assistant role")
		}
		if err := r.Message.Validate(); err != nil {
			return err
		}
	}
	switch r.Outcome.Status {
	case StatusComplete, StatusTokenLimit, StatusIncomplete:
		if callErr != nil || (r.Outcome.Status == StatusComplete && r.Message == nil) {
			return errors.New("llm: inconsistent model response")
		}
		return r.Outcome.validateModelEnd()
	case StatusCanceled, StatusInterrupted, StatusUnconfirmed:
		if callErr == nil || statusForError(callErr) != r.Outcome.Status {
			return errors.New("llm: inconsistent response error")
		}
		return nil
	default:
		return errors.New("llm: invalid response status")
	}
}
