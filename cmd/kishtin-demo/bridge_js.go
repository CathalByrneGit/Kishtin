//go:build js

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

// chunkSize is how much of a reply is held before it is posted unasked.
const chunkSize = 64 << 10

// install defines kishtinRequest and kishtinCancel, which the worker calls,
// and answers requests with h. Replies are posted with kishtinPost. The
// returned function removes them.
func install(h http.Handler) func() {
	var mu sync.Mutex
	running := map[int]context.CancelFunc{}

	request := js.FuncOf(func(_ js.Value, args []js.Value) any {
		id, method, path, headers := args[0].Int(), args[1].String(), args[2].String(), args[3].String()
		var body []byte
		if b := args[4]; !b.IsNull() && !b.IsUndefined() {
			a := js.Global().Get("Uint8Array").New(b)
			body = make([]byte, a.Length())
			js.CopyBytesToGo(body, a)
		}
		ctx, cancel := context.WithCancel(context.Background())
		mu.Lock()
		running[id] = cancel
		mu.Unlock()
		// A js.Func must return at once, or nothing else can run.
		go func() {
			defer func() {
				mu.Lock()
				delete(running, id)
				mu.Unlock()
				cancel()
			}()
			serve(ctx, h, id, method, path, headers, body)
		}()
		return nil
	})
	stop := js.FuncOf(func(_ js.Value, args []js.Value) any {
		mu.Lock()
		defer mu.Unlock()
		if cancel := running[args[0].Int()]; cancel != nil {
			cancel()
		}
		return nil
	})
	js.Global().Set("kishtinRequest", request)
	js.Global().Set("kishtinCancel", stop)
	return func() {
		request.Release()
		stop.Release()
	}
}

func serve(ctx context.Context, h http.Handler, id int, method, path, headersJSON string, body []byte) {
	w := &response{id: id, header: http.Header{}}
	defer w.end()

	req, err := http.NewRequestWithContext(ctx, method, "http://demo.invalid"+path, strings.NewReader(string(body)))
	var headers map[string]string
	if err == nil {
		err = json.Unmarshal([]byte(headersJSON), &headers)
	}
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.RemoteAddr = "127.0.0.1:0"
	req.RequestURI = path
	h.ServeHTTP(w, req)
}

// response posts a reply to the page as it is written, so event streams work.
type response struct {
	id     int
	header http.Header
	sent   bool
	buf    []byte
}

func (w *response) Header() http.Header { return w.header }

func (w *response) WriteHeader(status int) {
	if w.sent || status < 200 {
		return
	}
	w.sent = true
	headers := map[string]any{}
	for k, v := range w.header {
		headers[k] = strings.Join(v, ", ")
	}
	post(map[string]any{"type": "head", "id": w.id, "status": status, "headers": headers})
}

func (w *response) Write(p []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	w.buf = append(w.buf, p...)
	if len(w.buf) >= chunkSize {
		w.Flush()
	}
	return len(p), nil
}

// Flush sends what has been written so far.
func (w *response) Flush() {
	w.WriteHeader(http.StatusOK)
	if len(w.buf) == 0 {
		return
	}
	a := js.Global().Get("Uint8Array").New(len(w.buf))
	js.CopyBytesToJS(a, w.buf)
	w.buf = w.buf[:0]
	post(map[string]any{"type": "chunk", "id": w.id, "data": a.Get("buffer")})
}

// SetReadDeadline and SetWriteDeadline do nothing: there is no connection to
// time out.
func (w *response) SetReadDeadline(time.Time) error  { return nil }
func (w *response) SetWriteDeadline(time.Time) error { return nil }

func (w *response) end() {
	w.Flush()
	post(map[string]any{"type": "end", "id": w.id})
}

func post(message map[string]any) { js.Global().Call("kishtinPost", message) }
