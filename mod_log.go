package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

type LogSink struct {
	mu   sync.Mutex
	buf  []LogEntry
	out  io.Writer
	emit func(LogEntry)
}

func NewLogSink(out io.Writer) *LogSink { return &LogSink{out: out} }

func (s *LogSink) SetEmitter(f func(LogEntry)) {
	s.mu.Lock()
	s.emit = f
	s.mu.Unlock()
}

func (s *LogSink) Entries() []LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.buf)
}

var tagRe = regexp.MustCompile(`^\[(\w+)\]\s*`)

func (s *LogSink) Write(p []byte) (int, error) {
	msg := strings.TrimRight(string(p), "\r\n")
	source := "app"
	if m := tagRe.FindStringSubmatch(msg); m != nil {
		source = m[1]
		msg = msg[len(m[0]):]
	}
	level := slog.LevelInfo
	if strings.Contains(msg, " failed") || strings.Contains(msg, "error") {
		level = slog.LevelError
	}
	s.add(LogEntry{Time: time.Now(), Level: level, Source: source, Message: msg})
	return s.out.Write(p)
}

func (s *LogSink) add(e LogEntry) {
	s.mu.Lock()
	s.buf = append(s.buf, e)
	if len(s.buf) > 2000 {
		s.buf = s.buf[500:]
	}
	emit := s.emit
	s.mu.Unlock()
	if emit != nil {
		emit(e)
	}
}

type teeHandler struct {
	next slog.Handler
	sink *LogSink
}

func (h teeHandler) Enabled(ctx context.Context, l slog.Level) bool {
	return h.next.Enabled(ctx, l)
}

func (h teeHandler) Handle(ctx context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value)
		return true
	})
	h.sink.add(LogEntry{
		Time:    r.Time,
		Level:   r.Level,
		Source:  "wails",
		Message: b.String(),
	})
	return h.next.Handle(ctx, r)
}

func (h teeHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return teeHandler{h.next.WithAttrs(a), h.sink}
}

func (h teeHandler) WithGroup(n string) slog.Handler {
	return teeHandler{h.next.WithGroup(n), h.sink}
}
