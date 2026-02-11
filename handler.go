package slog

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

var (
	debugBar       = lipgloss.NewStyle().Foreground(lipgloss.Color("246"))
	infoBar        = lipgloss.NewStyle().Foreground(lipgloss.Color("109"))
	warnBar        = lipgloss.NewStyle().Foreground(lipgloss.Color("179"))
	errorBar       = lipgloss.NewStyle().Foreground(lipgloss.Color("174"))
	debugMessage   = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	infoMessage    = lipgloss.NewStyle().Foreground(lipgloss.Color("254"))
	warnMessage    = lipgloss.NewStyle().Foreground(lipgloss.Color("254"))
	errorMessage   = lipgloss.NewStyle().Foreground(lipgloss.Color("254")).Bold(true)
	metaKeyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	metaValueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
	metaDimStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("236"))
)

type Handler struct {
	w      io.Writer
	level  slog.Leveler
	isTTY  bool
	mu     sync.Mutex
	attrs  []slog.Attr
	groups []string
}

func NewHandler(w io.Writer, opts *slog.HandlerOptions) *Handler {
	if opts == nil {
		opts = &slog.HandlerOptions{}
	}

	level := opts.Level
	if level == nil {
		level = slog.LevelInfo
	}

	isTTY := false
	if f, ok := w.(*os.File); ok {
		isTTY = term.IsTerminal(int(f.Fd()))
	}

	return &Handler{
		w:     w,
		level: level,
		isTTY: isTTY,
		attrs: make([]slog.Attr, 0),
	}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *Handler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	var output string
	if h.isTTY {
		output = h.renderTTY(r)
	} else {
		output = h.renderPipeline(r)
	}

	_, err := fmt.Fprintln(h.w, output)
	return err
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, len(h.attrs)+len(attrs))
	copy(newAttrs, h.attrs)
	copy(newAttrs[len(h.attrs):], attrs)

	return &Handler{
		w:      h.w,
		level:  h.level,
		isTTY:  h.isTTY,
		attrs:  newAttrs,
		groups: h.groups,
	}
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}

	newGroups := make([]string, len(h.groups)+1)
	copy(newGroups, h.groups)
	newGroups[len(h.groups)] = name

	return &Handler{
		w:      h.w,
		level:  h.level,
		isTTY:  h.isTTY,
		attrs:  h.attrs,
		groups: newGroups,
	}
}

func (h *Handler) renderTTY(r slog.Record) string {
	var barStyle lipgloss.Style
	var msgStyle lipgloss.Style

	switch r.Level {
	case slog.LevelDebug:
		barStyle = debugBar
		msgStyle = debugMessage
	case slog.LevelInfo:
		barStyle = infoBar
		msgStyle = infoMessage
	case slog.LevelWarn:
		barStyle = warnBar
		msgStyle = warnMessage
	case slog.LevelError:
		barStyle = errorBar
		msgStyle = errorMessage
	default:
		barStyle = infoBar
		msgStyle = infoMessage
	}

	var output strings.Builder
	output.WriteString(barStyle.Render("▌"))
	output.WriteString(" ")
	output.WriteString(msgStyle.Render(r.Message))

	var attrs []string
	for _, attr := range h.attrs {
		attrStr := metaKeyStyle.Render(attr.Key) +
			metaDimStyle.Render("=") +
			metaValueStyle.Render(fmt.Sprintf("%v", attr.Value))
		attrs = append(attrs, attrStr)
	}

	r.Attrs(func(a slog.Attr) bool {
		attrStr := metaKeyStyle.Render(a.Key) +
			metaDimStyle.Render("=") +
			metaValueStyle.Render(fmt.Sprintf("%v", a.Value))
		attrs = append(attrs, attrStr)
		return true
	})

	if len(attrs) > 0 {
		output.WriteString("\n")
		output.WriteString(barStyle.Render("▌"))
		output.WriteString(" ")
		timeStr := r.Time.Format("15:04:05")
		output.WriteString(metaDimStyle.Render(timeStr))
		output.WriteString(metaDimStyle.Render(" · "))
		output.WriteString(strings.Join(attrs, metaDimStyle.Render(" · ")))
	}
	output.WriteString("\n")

	return output.String()
}

func (h *Handler) renderPipeline(r slog.Record) string {
	output := fmt.Sprintf("level=%s time=%s msg=%q",
		r.Level.String(),
		r.Time.Format("2006-01-02T15:04:05.000Z07:00"),
		r.Message,
	)

	for _, attr := range h.attrs {
		output += fmt.Sprintf(" %s=%v", attr.Key, formatAttrValue(attr.Value))
	}

	r.Attrs(func(a slog.Attr) bool {
		output += fmt.Sprintf(" %s=%v", a.Key, formatAttrValue(a.Value))
		return true
	})

	return output
}

func formatAttrValue(v slog.Value) string {
	switch v.Kind() {
	case slog.KindString:
		return fmt.Sprintf("%q", v.String())
	default:
		return fmt.Sprint(v.Any())
	}
}
