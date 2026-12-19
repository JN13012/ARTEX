package openaichat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/JN13012/argos/sdk/internal/httptransport"
	"github.com/JN13012/argos/sdk/llm"
)

type requestMessage struct {
	Role    llm.Role `json:"role"`
	Content *string  `json:"content"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type chatRequest struct {
	Model               string           `json:"model"`
	Messages            []requestMessage `json:"messages"`
	Temperature         *float64         `json:"temperature,omitempty"`
	MaxTokens           *uint64          `json:"max_tokens,omitempty"`
	MaxCompletionTokens *uint64          `json:"max_completion_tokens,omitempty"`
	Stop                []string         `json:"stop,omitzero"`
	Stream              bool             `json:"stream"`
	StreamOptions       *streamOptions   `json:"stream_options,omitempty"`
}

func (p *Provider) request(ctx context.Context, req llm.Request, stream bool) (httptransport.Request, error) {
	if ctx == nil {
		return httptransport.Request{}, ErrRequest
	}
	if err := ctx.Err(); err != nil {
		return httptransport.Request{}, err
	}
	if err := req.Validate(); err != nil {
		return httptransport.Request{}, ErrRequest
	}
	if len(req.Tools) != 0 {
		return httptransport.Request{}, fmt.Errorf("%w: tool declarations", ErrUnsupported)
	}
	if len(req.Messages) == 0 || (req.Temperature != nil && *req.Temperature > 2) ||
		len(req.StopSequences) > 4 {
		return httptransport.Request{}, ErrRequest
	}
	body := chatRequest{
		Model:       p.model,
		Messages:    make([]requestMessage, 0, len(req.Messages)),
		Temperature: req.Temperature,
		Stop:        req.StopSequences,
		Stream:      stream,
	}
	if p.tokenLimitField == MaxCompletionTokens {
		body.MaxCompletionTokens = req.MaxOutputTokens
	} else {
		body.MaxTokens = req.MaxOutputTokens
	}
	if stream && p.includeUsage {
		body.StreamOptions = &streamOptions{IncludeUsage: true}
	}
	for i, message := range req.Messages {
		wire, err := encodeMessage(message)
		if err != nil {
			return httptransport.Request{}, fmt.Errorf("openaichat: message %d: %w", i, err)
		}
		body.Messages = append(body.Messages, wire)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return httptransport.Request{}, ErrRequest
	}
	header := make(http.Header)
	header.Set("Content-Type", "application/json")
	if stream {
		header.Set("Accept", "text/event-stream")
	} else {
		header.Set("Accept", "application/json")
	}
	if p.apiKey != "" {
		header.Set("Authorization", "Bearer "+p.apiKey)
	}
	return httptransport.Request{
		Method: http.MethodPost,
		URL:    p.endpoint,
		Header: header,
		Body:   bytes.NewReader(data),
		Retry:  httptransport.RetryNever,
	}, nil
}

func encodeMessage(message llm.Message) (requestMessage, error) {
	if message.Role == llm.RoleTool {
		return requestMessage{}, ErrUnsupported
	}
	wire := requestMessage{Role: message.Role}
	if message.Content == nil {
		if message.Role != llm.RoleAssistant {
			return requestMessage{}, ErrRequest
		}
		return wire, nil
	}
	var text strings.Builder
	for _, block := range message.Content {
		if block.Kind() != llm.ContentText {
			return requestMessage{}, ErrUnsupported
		}
		var fragment string
		if err := json.Unmarshal(block.Data(), &fragment); err != nil {
			return requestMessage{}, ErrRequest
		}
		text.WriteString(fragment)
	}
	value := text.String()
	wire.Content = &value
	return wire, nil
}
