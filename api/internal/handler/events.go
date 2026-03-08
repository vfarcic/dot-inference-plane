package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/vfarcic/dot-inference-plane/api/internal/sse"
)

// Events handles SSE streaming.
type Events struct {
	broadcaster *sse.Broadcaster
}

// NewEvents creates a new Events handler.
func NewEvents(broadcaster *sse.Broadcaster) *Events {
	return &Events{broadcaster: broadcaster}
}

// Stream serves an SSE event stream to the client.
func (e *Events) Stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Disable the write deadline for this long-lived connection.
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		slog.Warn("failed to disable write deadline for SSE", "error", err)
	}

	ch := e.broadcaster.Subscribe()
	defer e.broadcaster.Unsubscribe(ch)

	// Send initial keepalive so the client knows the connection is established.
	if _, err := w.Write([]byte(": keepalive\n\n")); err != nil {
		return
	}
	if err := rc.Flush(); err != nil {
		return
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write([]byte(msg)); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}
