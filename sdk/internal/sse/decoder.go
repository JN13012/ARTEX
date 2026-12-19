// Package sse decodes the wire format of Server-Sent Events.
package sse

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

const (
	defaultLineBytes = 256 << 10
	defaultDataBytes = 1 << 20
)

// ErrLimit indicates that a line or an event's data exceeded its byte limit.
var ErrLimit = errors.New("sse: size limit exceeded")

// Limits bounds raw line bytes (including an initial BOM, excluding line
// endings) and decoded event data bytes (including inserted LF separators).
// Nonpositive values select the defaults of 256 KiB and 1 MiB respectively.
type Limits struct {
	LineBytes int
	DataBytes int
}

// Event holds immutable strings independent of subsequent reads. ID is the
// current last event ID and Type defaults to "message" for unnamed events.
type Event struct {
	Type string
	Data string
	ID   string
}

// Decoder reads one stream synchronously. Calls on the same decoder must be
// serialized. The caller owns the reader and controls its lifetime and deadlines.
type Decoder struct {
	input     *bufio.Reader
	limits    Limits
	line      []byte
	firstLine bool
	afterCR   bool
	lastID    string
	retry     string
	err       error
}

// NewDecoder requires a nonnil reader. It performs no reads.
func NewDecoder(r io.Reader, limits Limits) *Decoder {
	if limits.LineBytes <= 0 {
		limits.LineBytes = defaultLineBytes
	}
	if limits.DataBytes <= 0 {
		limits.DataBytes = defaultDataBytes
	}
	return &Decoder{input: bufio.NewReader(r), limits: limits, firstLine: true}
}

// Retry returns the latest valid retry field read by Next, in decimal
// milliseconds. An empty string means no such field has been read.
func (d *Decoder) Retry() string {
	return d.retry
}

// Next returns the next event terminated by a blank line. EOF discards any
// pending event. Read and limit errors also discard pending data. Each terminal
// error, including io.EOF, is returned unchanged by subsequent calls.
func (d *Decoder) Next() (Event, error) {
	if d.err != nil {
		return Event{}, d.err
	}
	var data strings.Builder
	var hasData bool
	var eventType string
	for {
		line, err := d.readLine()
		if err != nil {
			return d.finish(err)
		}
		if len(line) == 0 {
			if hasData {
				if eventType == "" {
					eventType = "message"
				}
				return Event{Type: eventType, Data: data.String(), ID: d.lastID}, nil
			}
			eventType = ""
			continue
		}
		if line[0] == ':' {
			continue
		}
		field, value, _ := bytes.Cut(line, []byte(":"))
		if len(value) > 0 && value[0] == ' ' {
			value = value[1:]
		}
		switch string(field) {
		case "event":
			eventType = decodeUTF8(value)
		case "data":
			value := decodeUTF8(value)
			remaining := d.limits.DataBytes - data.Len()
			if hasData {
				remaining--
			}
			if len(value) > remaining {
				return d.finish(fmt.Errorf("%w: event data exceeds %d bytes", ErrLimit, d.limits.DataBytes))
			}
			if hasData {
				data.WriteByte('\n')
			}
			data.WriteString(value)
			hasData = true
		case "id":
			if bytes.IndexByte(value, 0) < 0 {
				d.lastID = decodeUTF8(value)
			}
		case "retry":
			if len(value) > 0 && bytes.IndexFunc(value, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
				d.retry = string(value)
			}
		}
	}
}

func (d *Decoder) finish(err error) (Event, error) {
	d.err = err
	d.input = nil
	d.line = nil
	d.lastID = ""
	return Event{}, err
}

func (d *Decoder) readLine() ([]byte, error) {
	d.line = d.line[:0]
	for {
		b, err := d.input.ReadByte()
		if err != nil {
			return nil, err
		}
		if d.afterCR {
			d.afterCR = false
			if b == '\n' {
				continue
			}
		}
		if b == '\n' || b == '\r' {
			// CR already ends the line. Consume an optional LF on the next read.
			d.afterCR = b == '\r'
			if d.firstLine {
				d.firstLine = false
				return bytes.TrimPrefix(d.line, []byte("\xef\xbb\xbf")), nil
			}
			return d.line, nil
		}
		if len(d.line) == d.limits.LineBytes {
			return nil, fmt.Errorf("%w: line exceeds %d bytes", ErrLimit, d.limits.LineBytes)
		}
		d.line = append(d.line, b)
	}
}

func decodeUTF8(raw []byte) string {
	if utf8.Valid(raw) {
		return string(raw)
	}
	var text strings.Builder
	for len(raw) > 0 {
		r, size := utf8.DecodeRune(raw)
		if r == utf8.RuneError && size == 1 {
			// Replace one malformed sequence at a time. Consume its valid
			// prefix, leaving the first invalid continuation for the next rune.
			for size < len(raw) && !utf8.FullRune(raw[:size+1]) {
				size++
			}
		}
		text.WriteRune(r)
		raw = raw[size:]
	}
	return text.String()
}
