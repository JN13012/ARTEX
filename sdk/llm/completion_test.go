package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"reflect"
	"testing"

	"github.com/JN13012/argos/sdk/llm"
)

func ptr[T any](value T) *T { return &value }

func TestRequest(t *testing.T) {
	wire := `{"messages":[{"role":"system","content":[{"kind":"text","data":"résumer"}]}],` +
		`"tools":[{"name":"lookup","input_schema":{"type":"object","properties":{"n":{"const":9007199254740993}}}}],` +
		`"max_output_tokens":64,"temperature":0,"stop_sequences":["⏹"]}`
	var req llm.Request
	if err := json.Unmarshal([]byte(wire), &req); err != nil {
		t.Fatal(err)
	}
	if err := req.Validate(); err != nil {
		t.Fatal(err)
	}
	if got, err := json.Marshal(req); err != nil || string(got) != wire {
		t.Fatalf("encoded request = %s, %v", got, err)
	}
	var optional llm.Request
	if err := json.Unmarshal([]byte(`{"max_output_tokens":null,"temperature":null,"tools":[],"stop_sequences":[]}`), &optional); err != nil {
		t.Fatal(err)
	}
	if optional.MaxOutputTokens != nil || optional.Temperature != nil || optional.Tools == nil || optional.StopSequences == nil {
		t.Fatalf("optional request fields = %+v", optional)
	}
	if got, err := json.Marshal(optional); err != nil || string(got) != `{"messages":null,"tools":[],"stop_sequences":[]}` {
		t.Fatalf("encoded optional request = %s, %v", got, err)
	}
	for _, req := range []llm.Request{
		{Messages: []llm.Message{{Role: "invalid"}}},
		{Tools: []llm.ToolSchema{{InputSchema: json.RawMessage(`{}`)}}},
		{Tools: []llm.ToolSchema{{Name: "t", InputSchema: json.RawMessage(`{`)}}},
		{Tools: []llm.ToolSchema{{Name: "t", InputSchema: json.RawMessage(`null`)}}},
		{Tools: []llm.ToolSchema{{Name: "t", InputSchema: json.RawMessage(`{"type":"object","type":"array"}`)}}},
		{MaxOutputTokens: ptr(uint64(0))}, {Temperature: ptr(-0.1)},
		{Temperature: ptr(math.NaN())}, {Temperature: ptr(math.Inf(1))},
		{StopSequences: []string{""}},
	} {
		if err := req.Validate(); err == nil {
			t.Errorf("accepted invalid request: %+v", req)
		}
	}
}

func TestSynchronousCompletion(t *testing.T) {
	block := parseBlock(t, `{"kind":"text","data":"données partielles"}`)
	message := &llm.Message{Role: llm.RoleAssistant, Content: []llm.Content{block}}
	usage := llm.Usage{OutputTokens: ptr(uint64(5))}
	for _, tc := range []struct {
		status llm.Status
		reason llm.StopReason
		err    error
	}{
		{llm.StatusComplete, llm.StopEndTurn, nil},
		{llm.StatusTokenLimit, llm.StopTokenLimit, nil},
		{llm.StatusIncomplete, llm.StopFiltered, nil},
		{llm.StatusInterrupted, "", io.ErrUnexpectedEOF},
		{llm.StatusUnconfirmed, "", llm.ErrUnconfirmed},
		{llm.StatusCanceled, "", context.DeadlineExceeded},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			want := llm.Response{Message: message, Usage: usage, Outcome: llm.Outcome{Status: tc.status, Reason: tc.reason}}
			var provider llm.Provider = &fakeProvider{response: want, err: tc.err}
			got, callErr := provider.Complete(t.Context(), llm.Request{})
			if !errors.Is(callErr, tc.err) || !reflect.DeepEqual(got, want) {
				t.Fatalf("completion = %+v, %v", got, callErr)
			}
			if err := got.Validate(callErr); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var decoded llm.Response
			if err := json.Unmarshal(encoded, &decoded); err != nil || !reflect.DeepEqual(decoded, want) {
				t.Fatalf("decoded completion = %+v, %v", decoded, err)
			}
		})
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	res, err := (&fakeProvider{}).Complete(ctx, llm.Request{})
	if !errors.Is(err, context.Canceled) || res.Validate(err) != nil {
		t.Fatalf("canceled completion = %+v, %v", res, err)
	}
}

func TestInvalidResponse(t *testing.T) {
	for _, tc := range []struct {
		response llm.Response
		err      error
	}{
		{},
		{response: llm.Response{Message: &llm.Message{Role: llm.RoleUser}}},
		{response: llm.Response{Message: &llm.Message{Role: llm.RoleAssistant, Content: []llm.Content{{}}}}},
		{response: llm.Response{Usage: llm.Usage{InputTokens: ptr(uint64(0)), CacheWriteTokens: ptr(uint64(1))}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusComplete}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusTokenLimit}}, err: io.EOF},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusTokenLimit, Reason: llm.StopEndTurn}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusIncomplete, Reason: llm.StopTokenLimit}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusCanceled}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusCanceled}}, err: io.EOF},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusInterrupted}}, err: context.Canceled},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusUnconfirmed}}, err: io.EOF},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusStopped}}},
		{response: llm.Response{Outcome: llm.Outcome{Status: llm.StatusIncomplete, Reason: "\xff"}}},
	} {
		if err := tc.response.Validate(tc.err); err == nil {
			t.Errorf("accepted response %+v with error %v", tc.response, tc.err)
		}
	}
}

func TestUsageSnapshotsAndJSON(t *testing.T) {
	var u llm.Usage
	if err := json.Unmarshal([]byte(`{"input_tokens":0,"output_tokens":null}`), &u); err != nil {
		t.Fatal(err)
	}
	if u.InputTokens == nil || *u.InputTokens != 0 || u.OutputTokens != nil || u.CacheReadTokens != nil {
		t.Fatalf("usage presence = %+v", u)
	}
	if raw, err := json.Marshal(u); err != nil || string(raw) != `{"input_tokens":0}` {
		t.Fatalf("encoded usage = %s, %v", raw, err)
	}
	for _, invalid := range []string{`-1`, `1.5`, `18446744073709551616`} {
		if err := json.Unmarshal([]byte(`{"input_tokens":`+invalid+`}`), &llm.Usage{}); err == nil {
			t.Errorf("accepted input usage %s", invalid)
		}
	}
	last := llm.Usage{InputTokens: ptr(uint64(50)), OutputTokens: ptr(uint64(12)), CacheReadTokens: ptr(uint64(10))}
	older := llm.Usage{InputTokens: ptr(uint64(49)), OutputTokens: ptr(uint64(11))}
	for _, snapshot := range []llm.Usage{last, older, last, {}} {
		var err error
		u, err = u.MergeSnapshot(snapshot)
		if err != nil || !reflect.DeepEqual(u, last) {
			t.Fatalf("cumulative usage = %+v, %v", u, err)
		}
	}
	bad := llm.Usage{InputTokens: ptr(uint64(3)), CacheReadTokens: ptr(uint64(4))}
	for _, pair := range [][2]llm.Usage{{bad, last}, {last, bad}, {{CacheReadTokens: ptr(uint64(51))}, last}} {
		if _, err := pair[0].MergeSnapshot(pair[1]); err == nil {
			t.Fatalf("accepted inconsistent usage: %+v", pair)
		}
	}
}
