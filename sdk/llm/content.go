// Package llm defines provider-neutral completion data and stream contracts.
// Model output, including tool call descriptions, is untrusted data.
package llm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Role identifies the origin of a conversation message.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message groups ordered content blocks under one role.
// A nil content slice represents absent or null content. An empty slice
// represents an explicit empty array. Both are valid.
type Message struct {
	Role    Role      `json:"role"`
	Content []Content `json:"content"`
}

// Validate checks the role and each block's initialization.
func (m Message) Validate() error {
	switch m.Role {
	case RoleSystem, RoleUser, RoleAssistant, RoleTool:
	default:
		return errors.New("llm: invalid message role")
	}
	for i, block := range m.Content {
		if block.Kind() == "" {
			return fmt.Errorf("llm: uninitialized content at index %d", i)
		}
	}
	return nil
}

// ContentKind identifies a block's generic structure. Additional nonempty
// kinds can carry opaque JSON.
type ContentKind string

const (
	ContentText       ContentKind = "text"
	ContentReasoning  ContentKind = "reasoning"
	ContentToolCall   ContentKind = "tool_call"
	ContentToolResult ContentKind = "tool_result"
)

// Content holds an immutable JSON object with a nonempty string "kind".
// The "data" member carries text, reasoning, a call, or a result for the
// corresponding known kind. Unknown kinds can omit data or carry any JSON
// value. Other members are retained for every kind, including known kinds.
// The zero value is invalid. The Go JSON encoder may compact or escape the
// object when embedding it. JSON returns a copy of the original bytes.
type Content struct {
	kind ContentKind
	raw  json.RawMessage
}

// ToolCall describes a proposed call. Arguments is a required JSON value.
// An explicit JSON null is valid here and can be rejected by an application
// or by its schema. ID links the call to a ToolResult in the same conversation.
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

// ToolResult records an outcome associated with a call. Output is a required
// JSON value, which can be null. IsError defaults to false when omitted.
type ToolResult struct {
	CallID  string          `json:"call_id"`
	Output  json.RawMessage `json:"output,omitempty"`
	IsError bool            `json:"is_error,omitempty"`
}

// NewContent constructs a block from its kind and a JSON data value. A nil
// value omits the member. Use json.Unmarshal into Content to retain all
// members of an existing object.
func NewContent(kind ContentKind, data json.RawMessage) (Content, error) {
	if !utf8.ValidString(string(kind)) || !utf8.Valid(data) {
		return Content{}, errors.New("llm: invalid UTF-8 content")
	}
	if data != nil && !json.Valid(data) {
		return Content{}, errors.New("llm: invalid JSON content data")
	}
	raw, err := json.Marshal(struct {
		Kind ContentKind     `json:"kind"`
		Data json.RawMessage `json:"data,omitempty"`
	}{Kind: kind, Data: data})
	if err != nil {
		return Content{}, err
	}
	var block Content
	err = block.UnmarshalJSON(raw)
	return block, err
}

// Kind returns the content discriminator.
func (c Content) Kind() ContentKind { return c.kind }

// JSON returns a copy of the original complete object, or nil for zero Content.
func (c Content) JSON() json.RawMessage { return bytes.Clone(c.raw) }

// Data returns a copy of the data member. Nil means it was absent. An explicit
// JSON null is returned as the bytes "null".
func (c Content) Data() json.RawMessage {
	var fields map[string]json.RawMessage
	// The object was validated when the content was constructed.
	_ = json.Unmarshal(c.raw, &fields)
	return fields["data"]
}

// MarshalJSON encodes the complete content object.
func (c Content) MarshalJSON() ([]byte, error) {
	if c.kind == "" {
		return nil, errors.New("llm: uninitialized content")
	}
	return c.JSON(), nil
}

// UnmarshalJSON checks a content object and retains it in full on success.
// A failed decode leaves the receiver unchanged.
func (c *Content) UnmarshalJSON(raw []byte) error {
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return errors.New("llm: invalid content JSON")
	}
	fields, err := objectFields(raw)
	if err != nil {
		return err
	}
	var kind ContentKind
	if json.Unmarshal(fields["kind"], &kind) != nil || kind == "" {
		return errors.New("llm: content requires a nonempty kind")
	}
	data := fields["data"]
	switch kind {
	case ContentText, ContentReasoning:
		var value *string
		if json.Unmarshal(data, &value) != nil || value == nil {
			return errors.New("llm: text and reasoning require a data string")
		}
	case ContentToolCall, ContentToolResult:
		if err := validateToolContent(kind, data); err != nil {
			return err
		}
	}
	*c = Content{kind: kind, raw: bytes.Clone(raw)}
	return nil
}

func validateToolContent(kind ContentKind, data json.RawMessage) error {
	fields, err := objectFields(data)
	if err != nil {
		return err
	}
	if kind == ContentToolCall {
		if !nonemptyString(fields["id"]) || !nonemptyString(fields["name"]) || fields["arguments"] == nil {
			return errors.New("llm: tool call requires id, name and arguments")
		}
		return nil
	}
	if !nonemptyString(fields["call_id"]) || fields["output"] == nil {
		return errors.New("llm: tool result requires call_id and output")
	}
	if flag := fields["is_error"]; flag != nil && string(flag) != "true" && string(flag) != "false" {
		return errors.New("llm: is_error must be a boolean")
	}
	return nil
}

func nonemptyString(raw json.RawMessage) bool {
	var value string
	return json.Unmarshal(raw, &value) == nil && value != ""
}

// objectFields reads an already syntax-checked JSON value. Reject duplicate
// member names where the contract interprets fields. Opaque values stay raw.
func objectFields(raw []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, errors.New("llm: expected content object")
	}
	fields := make(map[string]json.RawMessage)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, errors.New("llm: invalid content member")
		}
		name := key.(string)
		if _, exists := fields[name]; exists {
			return nil, errors.New("llm: duplicate content member")
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, errors.New("llm: invalid content member value")
		}
		fields[name] = value
	}
	return fields, nil
}
