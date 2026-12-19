package sse

import (
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf8"
)

func TestDecoderEvents(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Event
	}{
		{name: "empty"},
		{name: "simple", input: "data: hello\n\n", want: []Event{{Type: "message", Data: "hello"}}},
		{
			name:  "names reset and data required",
			input: "event: ignored\n\nevent: first\nevent: update\ndata: [DONE]\n\ndata: second\n\nevent:\ndata: third\n\n",
			want:  []Event{{Type: "update", Data: "[DONE]"}, {Type: "message", Data: "second"}, {Type: "message", Data: "third"}},
		},
		{
			name:  "multiline including empty values",
			input: "data: x\ndata\ndata:\ndata: y\ndata\n\ndata\n\ndata\ndata:\n\n",
			want:  []Event{{Type: "message", Data: "x\n\n\ny\n"}, {Type: "message"}, {Type: "message", Data: "\n"}},
		},
		{
			name:  "comments unknown fields and empty blocks",
			input: "\n: data: ignored\nDATA: ignored\nx: ignored\n data: ignored\ndata : ignored\n\n\ndata: kept\n: comment\n\n",
			want:  []Event{{Type: "message", Data: "kept"}},
		},
		{
			name:  "only one ASCII space is removed",
			input: "event:  update\t \ndata:  x:y \ndata:\ty\ndata:\u00a0z\n\n",
			want:  []Event{{Type: " update\t ", Data: " x:y \n\ty\n\u00a0z"}},
		},
		{
			name:  "mixed line endings",
			input: "data: a\r\ndata: b\rdata: c\n\rdata: d\r\r\ndata: e\r\n\r\n",
			want:  []Event{{Type: "message", Data: "a\nb\nc"}, {Type: "message", Data: "d"}, {Type: "message", Data: "e"}},
		},
		{
			name:  "discard incomplete blocks at EOF",
			input: "data: complete\n\nevent: pending\ndata: first line\ndata: partial",
			want:  []Event{{Type: "message", Data: "complete"}},
		},
		{name: "EOF after data line", input: "data: pending\n"},
		{name: "EOF after name line", input: "event: pending\n"},
		{
			name:  "BOM and Unicode",
			input: "\ufeffevent: météo\r\nid: 日本\ndata: café 🦉\rdata: \ufeffintact\n\n",
			want:  []Event{{Type: "météo", Data: "café 🦉\n\ufeffintact", ID: "日本"}},
		},
		{
			name:  "only one initial BOM is stripped",
			input: "\ufeff\ufeffdata: ignored\n\ufeffdata: ignored too\ndata: kept\n\n",
			want:  []Event{{Type: "message", Data: "kept"}},
		},
		{
			name:  "UTF-8 replacement contexts",
			input: "event: \xff\x80\nid: \xe1\x80x\ndata: \xed\xa0\x80|\xf0\x90\x80|\xe2\x82\n\n",
			want:  []Event{{Type: "��", Data: "���|�|�", ID: "�x"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, r := range []io.Reader{
				strings.NewReader(tt.input),
				iotest.OneByteReader(strings.NewReader(tt.input)),
				iotest.DataErrReader(strings.NewReader(tt.input)),
			} {
				d := NewDecoder(r, Limits{})
				got, err := collect(d)
				if err != io.EOF || !slices.Equal(got, tt.want) {
					t.Fatalf("%T: got (%+v, %v), want (%+v, EOF)", r, got, err, tt.want)
				}
			}
		})
	}
}

func TestDecoderMetadata(t *testing.T) {
	d := NewDecoder(strings.NewReader("id:  one \nid: bad\x00id\nretry: 0000000000000000000000000000000000042\n\n"+
		"data: a\n\nretry:\nretry: +2\nretry: ２\nretry: 2 \nretry: \t2\ndata: b\n\n"+
		"id\nretry: 0\ndata: c\n\nretry: 123\ndata: unfinished\nretry: 999"), Limits{})
	const initialRetry = "0000000000000000000000000000000000042"
	if got := d.Retry(); got != "" {
		t.Fatalf("initial retry = %q", got)
	}
	for _, tt := range []struct {
		event Event
		retry string
	}{
		{Event{Type: "message", Data: "a", ID: " one "}, initialRetry},
		{Event{Type: "message", Data: "b", ID: " one "}, initialRetry},
		{Event{Type: "message", Data: "c"}, "0"},
	} {
		got, err := d.Next()
		if got != tt.event || err != nil || d.Retry() != tt.retry {
			t.Fatalf("Next = (%+v, %v), retry = %q, want (%+v, nil), retry = %q", got, err, d.Retry(), tt.event, tt.retry)
		}
	}
	if got, err := d.Next(); got != (Event{}) || err != io.EOF || d.Retry() != "123" {
		t.Fatalf("Next = (%+v, %v), retry = %q, want (zero, EOF), retry = 123", got, err, d.Retry())
	}
}

func TestDecoderTerminalRead(t *testing.T) {
	readErr := errors.New("synthetic read failure")
	tests := []struct {
		name  string
		input string
		err   error
		want  []Event
	}{
		{"data and EOF", "data: a\n\ndata: b\r\r", io.EOF, []Event{{Type: "message", Data: "a"}, {Type: "message", Data: "b"}}},
		{"complete and error", "data: a\n\ndata: b\r\r", readErr, []Event{{Type: "message", Data: "a"}, {Type: "message", Data: "b"}}},
		{"pending and error", "data: a\n\ndata: b\r\ndata: partial", readErr, []Event{{Type: "message", Data: "a"}}},
		{"empty read error", "", readErr, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			r := readerFunc(func(p []byte) (int, error) {
				calls++
				if calls > 1 {
					t.Fatal("reader called after terminal error")
				}
				return copy(p, tt.input), tt.err
			})
			d := NewDecoder(r, Limits{})
			got, err := collect(d)
			if err != tt.err || !slices.Equal(got, tt.want) {
				t.Fatalf("got (%+v, %v), want (%+v, %v)", got, err, tt.want, tt.err)
			}
			requireTerminal(t, d, tt.err)
		})
	}
}

func TestDecoderEmptyReads(t *testing.T) {
	calls := 0
	d := NewDecoder(readerFunc(func([]byte) (int, error) {
		calls++
		if calls > 200 {
			t.Fatal("reader keeps being called despite no progress")
		}
		return 0, nil
	}), Limits{})
	requireTerminal(t, d, io.ErrNoProgress)

	r := strings.NewReader("data\n\n")
	d = NewDecoder(readerFunc(func(p []byte) (int, error) {
		calls++
		if calls%2 == 0 {
			return 0, nil
		}
		return r.Read(p)
	}), Limits{})
	if got, err := d.Next(); got != (Event{Type: "message"}) || err != nil {
		t.Fatalf("transient empty read: Next = (%+v, %v)", got, err)
	}
	requireTerminal(t, d, io.EOF)
}

func TestDecoderLimits(t *testing.T) {
	for _, tt := range []struct {
		name   string
		input  string
		limits Limits
		want   []Event
		err    error
	}{
		{"at both limits", "data: ab\r\ndata\r\n\r\n", Limits{8, 3}, []Event{{Type: "message", Data: "ab\n"}}, io.EOF},
		{"over line", "data: ab\n\ndata: abc\n\ndata\n\n", Limits{8, 10}, []Event{{Type: "message", Data: "ab"}}, ErrLimit},
		{"over comment line", ":123456789", Limits{8, 10}, nil, ErrLimit},
		{"BOM counts towards line", "\ufeffdata\n\n", Limits{6, 10}, nil, ErrLimit},
		{"over aggregate data", "data: a\ndata\ndata:\n\n", Limits{8, 2}, nil, ErrLimit},
		{"over data after repair", "data: \xff\n\n", Limits{8, 2}, nil, ErrLimit},
		{"short data with metadata", "event: named\nid: a\nretry: 12\ndata: x\n\n", Limits{12, 1}, []Event{{Type: "named", Data: "x", ID: "a"}}, io.EOF},
		{"long line across read buffers", "data: " + strings.Repeat("x", 8192) + "\n\n", Limits{}, []Event{{Type: "message", Data: strings.Repeat("x", 8192)}}, io.EOF},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDecoder(strings.NewReader(tt.input), tt.limits)
			got, err := collect(d)
			if !errors.Is(err, tt.err) || !slices.Equal(got, tt.want) {
				t.Fatalf("events equal: %t, error: %v, want %v", slices.Equal(got, tt.want), err, tt.err)
			}
			requireTerminal(t, d, err)
		})
	}
}

func TestDecoderReturnsAtCRBoundary(t *testing.T) {
	parts := []string{"data: a\r\r", "\ndata: b\r\r"}
	read := 0
	d := NewDecoder(readerFunc(func(p []byte) (int, error) {
		if read == len(parts) {
			return 0, io.EOF
		}
		n := copy(p, parts[read])
		read++
		return n, nil
	}), Limits{})
	for i, want := range []string{"a", "b"} {
		event, err := d.Next()
		if event.Data != want || err != nil || read != i+1 {
			t.Fatalf("got (%+v, %v) after %d reads, want %q after %d reads", event, err, read, want, i+1)
		}
	}
	requireTerminal(t, d, io.EOF)
}

func TestDecoderFragmentationProperty(t *testing.T) {
	rng := rand.New(rand.NewPCG(1234, 5678))
	values := []string{"", "a", "  ", "\t:", "été", "\ufeff", "🦉"}
	endings := []string{"\r", "\n", "\r\n"}
	for range 200 {
		var wire strings.Builder
		var want []Event
		// Use a single separator style per stream so adjacent CR and LF
		// cannot accidentally encode one separator in place of two.
		ending := endings[rng.IntN(len(endings))]
		for range 1 + rng.IntN(10) {
			lines := make([]string, 1+rng.IntN(8))
			for i := range lines {
				lines[i] = values[rng.IntN(len(values))]
				wire.WriteString("data: " + lines[i] + ending)
			}
			wire.WriteString(ending)
			want = append(want, Event{Type: "message", Data: strings.Join(lines, "\n")})
		}
		for _, chunkSize := range []int{1, 2, 1 + rng.IntN(30), wire.Len()} {
			d := NewDecoder(fragmented(wire.String(), chunkSize), Limits{})
			got, err := collect(d)
			if err != io.EOF || !slices.Equal(got, want) {
				t.Fatalf("chunk size %d: stream %q gave (%+v, %v), want (%+v, EOF)", chunkSize, wire.String(), got, err, want)
			}
		}
	}
}

func FuzzDecoderFragmentation(f *testing.F) {
	f.Add("", uint8(1), uint8(0), uint8(0))
	f.Add("\ufeffid: é\r\nretry: 12\r\nevent: update\rdata: 🦉\r\r\ndata\n\n", uint8(2), uint8(64), uint8(32))
	f.Add("data: \xe1\x80\ndata: \xff\n\n", uint8(1), uint8(32), uint8(4))
	f.Add("data: complete\n\ndata: pending", uint8(7), uint8(16), uint8(64))
	f.Fuzz(func(t *testing.T, wire string, chunk, lineLimit, dataLimit uint8) {
		if len(wire) > 4096 {
			t.Skip()
		}
		limits := Limits{int(lineLimit), int(dataLimit)}
		whole := NewDecoder(strings.NewReader(wire), limits)
		split := NewDecoder(iotest.DataErrReader(fragmented(wire, 1+int(chunk))), limits)
		want, wantErr := collect(whole)
		got, gotErr := collect(split)
		if !slices.Equal(got, want) || whole.Retry() != split.Retry() ||
			gotErr.Error() != wantErr.Error() || errors.Is(gotErr, ErrLimit) != errors.Is(wantErr, ErrLimit) {
			t.Fatalf("fragmentation changes the result: whole (%+v, %v, %q), split (%+v, %v, %q)",
				want, wantErr, whole.Retry(), got, gotErr, split.Retry())
		}
		requireTerminal(t, split, gotErr)
		for _, event := range got {
			if event.Type == "" || !utf8.ValidString(event.Type) || !utf8.ValidString(event.ID) || !utf8.ValidString(event.Data) ||
				limits.DataBytes > 0 && len(event.Data) > limits.DataBytes {
				t.Fatalf("invalid event: %+v", event)
			}
		}
	})
}

type readerFunc func([]byte) (int, error)

func (r readerFunc) Read(p []byte) (int, error) { return r(p) }

func fragmented(input string, size int) io.Reader {
	r := strings.NewReader(input)
	return readerFunc(func(p []byte) (int, error) {
		return r.Read(p[:min(len(p), size)])
	})
}

func collect(d *Decoder) ([]Event, error) {
	var events []Event
	for {
		event, err := d.Next()
		if err != nil {
			return events, err
		}
		events = append(events, event)
	}
}

func requireTerminal(t *testing.T, d *Decoder, want error) {
	t.Helper()
	for range 2 {
		if event, err := d.Next(); event != (Event{}) || err != want {
			t.Fatalf("Next = (%+v, %v), want (zero, %v)", event, err, want)
		}
	}
}
