package llm_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/JN13012/argos/sdk/llm"
)

func parseBlock(t *testing.T, data string) llm.Content {
	t.Helper()
	var block llm.Content
	if err := json.Unmarshal([]byte(data), &block); err != nil {
		t.Fatal(err)
	}
	return block
}

func TestMessageJSONRoundTrip(t *testing.T) {
	for _, wire := range []string{
		`[{"role":"user","content":[{"kind":"text","data":"Bonjour 雪 🌍"}]}]`,
		`[{"role":"system","content":[]},{"role":"user","content":null},` +
			`{"role":"assistant","content":[{"kind":"reasoning","data":"","signature":"sig+=="},` +
			`{"kind":"opaque.example","data":{"n":9007199254740993,"raw":"a/b==","nested":[null,false]},"extra":"\u2603"},` +
			`{"kind":"tool_call","data":{"id":"a","name":"lookup","arguments":{"key":"été"},"extra":null}}]},` +
			`{"role":"tool","content":[{"kind":"tool_result","data":{"call_id":"a","output":[{"value":null}],"is_error":false}}]}]`,
	} {
		var history []llm.Message
		if err := json.Unmarshal([]byte(wire), &history); err != nil {
			t.Fatal(err)
		}
		for _, m := range history {
			if err := m.Validate(); err != nil {
				t.Fatal(err)
			}
		}
		got, err := json.Marshal(history)
		if err != nil || string(got) != wire {
			t.Fatalf("round trip\n got %s (%v)\nwant %s", got, err, wire)
		}
	}
}

func TestContentPresenceAndOwnership(t *testing.T) {
	for _, tc := range []struct{ wire, data string }{
		{`{"kind":"extension"}`, ""},
		{`{"kind":"extension","data":null}`, "null"},
		{`{"kind":"text","data":""}`, `""`},
		{`{"kind":"extension","data":{"x":1,"x":2}}`, `{"x":1,"x":2}`},
	} {
		raw := []byte(tc.wire)
		var block llm.Content
		if err := block.UnmarshalJSON(raw); err != nil {
			t.Fatal(err)
		}
		raw[0] = '!'
		block.JSON()[0] = '!'
		if got := block.Data(); string(got) != tc.data {
			t.Fatalf("data = %q, want %q", got, tc.data)
		} else if len(got) > 0 {
			got[0] = '!'
		}
		if string(block.JSON()) != tc.wire {
			t.Fatalf("content mutated: %s", block.JSON())
		}
		if err := block.UnmarshalJSON([]byte(`null`)); err == nil || string(block.JSON()) != tc.wire {
			t.Fatalf("invalid decode changed content: %v", err)
		}
	}

	block, err := llm.NewContent(llm.ContentToolCall, json.RawMessage(`{"id":"c","name":"test","arguments":null}`))
	if err != nil || block.Kind() != llm.ContentToolCall {
		t.Fatalf("construct call: %v", err)
	}
	var call llm.ToolCall
	if err := json.Unmarshal(block.Data(), &call); err != nil || call.ID != "c" || string(call.Arguments) != "null" {
		t.Fatalf("tool data: %+v, %v", call, err)
	}
	result := parseBlock(t, `{"kind":"tool_result","data":{"call_id":"c","output":null,"is_error":true}}`)
	var reply llm.ToolResult
	if err := json.Unmarshal(result.Data(), &reply); err != nil || reply.CallID != call.ID || !reply.IsError || string(reply.Output) != "null" {
		t.Fatalf("result: %+v, %v", reply, err)
	}
}

func TestInvalidContent(t *testing.T) {
	for _, wire := range []string{
		`null`, `[]`, `{}`, `{"kind":null}`, `{"kind":1}`, `{"kind":""}`,
		`{"kind":"text"}`, `{"kind":"text","data":null}`, `{"kind":"text","data":42}`,
		`{"kind":"text","kind":"other","data":"a"}`, `{"kind":"text","data":"a","data":"b"}`,
		`{"kind":"reasoning","data":"` + string([]byte{0xff}) + `"}`,
		`{"kind":"tool_call","data":[]}`, `{"kind":"tool_call","data":{"id":"a","name":"t"}}`,
		`{"kind":"tool_call","data":{"id":null,"name":"t","arguments":{}}}`,
		`{"kind":"tool_result","data":{"call_id":"a","output":0,"is_error":null}}`,
		`{"kind":"tool_result","data":{"call_id":"a"}}`, `{"kind":"opaque","data":`,
	} {
		var block llm.Content
		if err := block.UnmarshalJSON([]byte(wire)); err == nil {
			t.Errorf("accepted %q", wire)
		}
	}
	if _, err := json.Marshal(llm.Content{}); err == nil {
		t.Fatal("marshaled uninitialized content")
	}
	if _, err := llm.NewContent(llm.ContentText, json.RawMessage(`{`)); err == nil {
		t.Fatal("constructed block with invalid data")
	}
	if _, err := llm.NewContent("extension", json.RawMessage{}); err == nil {
		t.Fatal("treated empty data as absent")
	}
	if block, err := llm.NewContent("extension", nil); err != nil || block.Data() != nil {
		t.Fatalf("constructed block without data: %s, %v", block.JSON(), err)
	}
	if _, err := llm.NewContent(llm.ContentText, bytes.Repeat([]byte{0xff}, 1)); err == nil {
		t.Fatal("constructed block with invalid UTF-8")
	}
	for _, msg := range []llm.Message{{}, {Role: llm.RoleUser, Content: []llm.Content{{}}}} {
		if err := msg.Validate(); err == nil {
			t.Fatalf("accepted invalid message: %+v", msg)
		}
	}
}
