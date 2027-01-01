//go:build js

// Command kishtin-demo is Kishtin for the browser demo: the real service and
// API, compiled to WebAssembly and run in a Web Worker, with an invented
// kitchen in memory. It opens no network connections.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"syscall/js"
	"time"

	"github.com/cathalbyrnegit/kishtin/internal/demo"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	slog.SetDefault(log)
	h, login, err := demo.New(context.Background(), "/demo.db", time.Now, log)
	if err != nil {
		post(map[string]any{"type": "failed", "message": err.Error()})
		return
	}
	b, err := json.Marshal(login)
	if err != nil {
		post(map[string]any{"type": "failed", "message": err.Error()})
		return
	}
	install(h)
	post(map[string]any{"type": "ready", "login": js.Global().Get("JSON").Call("parse", string(b))})
	select {}
}
