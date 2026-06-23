package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"portwatch/internal/scanner"
)

//go:embed static/index.html
var indexHTML []byte

func NewMux(s scanner.Scanner, stop func()) *http.ServeMux {
	mux := http.NewServeMux()
	hb := &heartbeat{stop: stop}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})

	mux.HandleFunc("/api/os", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"os": osLabel()})
	})

	mux.HandleFunc("/api/ports", func(w http.ResponseWriter, r *http.Request) {
		entries := s.Scan()
		if entries == nil {
			entries = []scanner.PortEntry{}
		}
		writeJSON(w, entries)
	})

	mux.HandleFunc("/api/kill/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		pidStr := strings.TrimPrefix(r.URL.Path, "/api/kill/")
		pid, err := strconv.ParseInt(pidStr, 10, 64)
		if err != nil {
			http.Error(w, "invalid pid", http.StatusBadRequest)
			return
		}
		ok := s.Kill(pid)
		writeJSON(w, map[string]any{"pid": pid, "killed": ok})
	})

	mux.HandleFunc("/api/heartbeat", hb.handle)

	return mux
}

// heartbeat tracks open browser connections and stops the server when all close.
type heartbeat struct {
	mu      sync.Mutex
	clients int
	timer   *time.Timer
	stop    func()
}

func (h *heartbeat) handle(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.clients++
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
	h.mu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	if f, ok := w.(http.Flusher); ok {
		fmt.Fprintf(w, "data: ok\n\n")
		f.Flush()
	}

	<-r.Context().Done()

	h.mu.Lock()
	h.clients--
	if h.clients == 0 {
		h.timer = time.AfterFunc(3*time.Second, h.stop)
	}
	h.mu.Unlock()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func osLabel() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	default:
		return "Linux"
	}
}
