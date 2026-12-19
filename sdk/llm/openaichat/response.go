package openaichat

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/JN13012/argos/sdk/llm"
)

type envelope struct {
	Choices json.RawMessage `json:"choices"`
	Usage   json.RawMessage `json:"usage"`
	Error   json.RawMessage `json:"error"`
}

type choice struct {
	Index        uint64   `json:"index"`
	Message      *payload `json:"message"`
	Delta        *payload `json:"delta"`
	FinishReason string   `json:"finish_reason"`
}

type payload struct {
	Role         llm.Role          `json:"role"`
	Content      *string           `json:"content"`
	Refusal      string            `json:"refusal"`
	ToolCalls    []json.RawMessage `json:"tool_calls"`
	FunctionCall json.RawMessage   `json:"function_call"`
	Audio        json.RawMessage   `json:"audio"`
}

func present(raw json.RawMessage) bool {
	return len(raw) != 0 && !bytes.Equal(raw, []byte("null"))
}

func decodeEnvelope(raw []byte) (envelope, error) {
	var wire envelope
	if !utf8.Valid(raw) || json.Unmarshal(raw, &wire) != nil {
		return envelope{}, ErrProtocol
	}
	if present(wire.Error) {
		return envelope{}, ErrProvider
	}
	return wire, nil
}

func decodeChoice(raw json.RawMessage) (*choice, error) {
	var choices []*choice
	switch {
	case json.Unmarshal(raw, &choices) != nil || choices == nil:
		return nil, ErrProtocol
	case len(choices) == 0:
		return nil, nil
	case len(choices) != 1:
		return nil, ErrUnsupported
	case choices[0] == nil || choices[0].Index != 0:
		return nil, ErrProtocol
	default:
		return choices[0], nil
	}
}

func (p payload) check() error {
	if p.Role != "" && p.Role != llm.RoleAssistant {
		return ErrProtocol
	}
	if len(p.ToolCalls) != 0 || present(p.FunctionCall) || present(p.Audio) {
		return ErrUnsupported
	}
	return nil
}

// OpenAI's "stop" combines natural completion and stop-sequence matches.
func modelOutcome(reason string, refused bool) llm.Outcome {
	if refused || reason == "content_filter" {
		return llm.Outcome{Status: llm.StatusIncomplete, Reason: llm.StopFiltered}
	}
	switch reason {
	case "stop":
		return llm.Outcome{Status: llm.StatusComplete, Reason: llm.StopEndTurn}
	case "length":
		return llm.Outcome{Status: llm.StatusTokenLimit, Reason: llm.StopTokenLimit}
	case "tool_calls", "function_call":
		return llm.Outcome{Status: llm.StatusIncomplete, Reason: llm.StopToolCall}
	default:
		return llm.Outcome{Status: llm.StatusIncomplete}
	}
}

func decodeUsage(raw json.RawMessage) (llm.Usage, error) {
	if !present(raw) {
		return llm.Usage{}, nil
	}
	var counts struct {
		PromptTokens        *uint64 `json:"prompt_tokens"`
		CompletionTokens    *uint64 `json:"completion_tokens"`
		PromptTokensDetails struct {
			CachedTokens *uint64 `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	}
	if json.Unmarshal(raw, &counts) != nil {
		return llm.Usage{}, ErrProtocol
	}
	usage := llm.Usage{
		InputTokens:     counts.PromptTokens,
		OutputTokens:    counts.CompletionTokens,
		CacheReadTokens: counts.PromptTokensDetails.CachedTokens,
	}
	if usage.Validate() != nil {
		return llm.Usage{}, ErrProtocol
	}
	return usage, nil
}

func decodeCompletion(raw []byte) (llm.Response, error) {
	response := llm.Response{Outcome: llm.Outcome{Status: llm.StatusIncomplete}}
	wire, err := decodeEnvelope(raw)
	if err != nil {
		return response, err
	}
	usage, usageErr := decodeUsage(wire.Usage)
	response.Usage = usage
	selected, err := decodeChoice(wire.Choices)
	if err != nil || selected == nil {
		return response, errors.Join(err, usageErr)
	}
	if selected.Delta != nil {
		return response, ErrProtocol
	}
	if selected.Message == nil {
		response.Outcome = modelOutcome(selected.FinishReason, false)
		if response.Outcome.Status == llm.StatusComplete {
			response.Outcome.Status = llm.StatusIncomplete
		}
		return response, usageErr
	}
	if err := selected.Message.check(); err != nil {
		return response, err
	}
	response.Outcome = modelOutcome(selected.FinishReason, selected.Message.Refusal != "")
	if text := selected.Message.Content; text != nil {
		data, err := json.Marshal(*text)
		if err != nil {
			return response, ErrProtocol
		}
		content, err := llm.NewContent(llm.ContentText, data)
		if err != nil {
			return response, ErrProtocol
		}
		response.Message = &llm.Message{Role: llm.RoleAssistant, Content: []llm.Content{content}}
	} else if response.Outcome.Status == llm.StatusComplete {
		response.Message = &llm.Message{Role: llm.RoleAssistant, Content: []llm.Content{}}
	}
	return response, usageErr
}
