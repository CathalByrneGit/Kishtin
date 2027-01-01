//go:build js

package main

import (
	"io"
	"net/http"
	"syscall/js"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakePost stands in for the worker: it collects what Go posts to the page.
func fakePost(t *testing.T) <-chan js.Value {
	t.Helper()
	ch := make(chan js.Value, 100)
	f := js.FuncOf(func(_ js.Value, args []js.Value) any { ch <- args[0]; return nil })
	js.Global().Set("kishtinPost", f)
	t.Cleanup(f.Release)
	return ch
}

func next(t *testing.T, ch <-chan js.Value, kind string) js.Value {
	t.Helper()
	select {
	case m := <-ch:
		require.Equal(t, kind, m.Get("type").String())
		return m
	case <-time.After(2 * time.Second):
		t.Fatalf("no %q message", kind)
		return js.Undefined()
	}
}

func text(m js.Value) string {
	a := js.Global().Get("Uint8Array").New(m.Get("data"))
	b := make([]byte, a.Length())
	js.CopyBytesToGo(b, a)
	return string(b)
}

func buffer(s string) js.Value {
	a := js.Global().Get("Uint8Array").New(len(s))
	js.CopyBytesToJS(a, []byte(s))
	return a.Get("buffer")
}

func TestRequestRoundTrip(t *testing.T) {
	posts := fakePost(t)
	t.Cleanup(install(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Seen", r.Method+" "+r.URL.RequestURI()+" "+r.Header.Get("X-Kishtin-Session")+" "+r.RemoteAddr+" "+r.Host)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write(body)
	})))
	js.Global().Call("kishtinRequest", 7, "POST", "/api/orders?open=true", `{"X-Kishtin-Session":"s1"}`, buffer(`{"table":"4"}`))

	head := next(t, posts, "head")
	assert.Equal(t, 7, head.Get("id").Int())
	assert.Equal(t, 201, head.Get("status").Int())
	assert.Equal(t, "POST /api/orders?open=true s1 127.0.0.1:0 demo.invalid", head.Get("headers").Get("X-Seen").String())
	assert.Equal(t, `{"table":"4"}`, text(next(t, posts, "chunk")))
	assert.Equal(t, 7, next(t, posts, "end").Get("id").Int())
}

func TestStreamFlushes(t *testing.T) {
	posts := fakePost(t)
	release := make(chan struct{})
	t.Cleanup(install(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		rc := http.NewResponseController(w)
		assert.NoError(t, rc.SetWriteDeadline(time.Time{}))
		assert.NoError(t, rc.SetReadDeadline(time.Time{}))
		_, _ = io.WriteString(w, "event: ready\n\n")
		assert.NoError(t, rc.Flush())
		<-release
	})))
	js.Global().Call("kishtinRequest", 1, "GET", "/api/events", `{}`, js.Null())

	next(t, posts, "head")
	assert.Equal(t, "event: ready\n\n", text(next(t, posts, "chunk")))
	close(release)
	next(t, posts, "end")
}

func TestCancelEndsHandler(t *testing.T) {
	posts := fakePost(t)
	started := make(chan struct{})
	t.Cleanup(install(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})))
	js.Global().Call("kishtinRequest", 2, "GET", "/api/events", `{}`, js.Null())
	<-started
	js.Global().Call("kishtinCancel", 2)
	next(t, posts, "head")
	next(t, posts, "end")
}
