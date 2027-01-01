package demo

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"slices"
)

// unavailable is shown for everything that needs other hardware, a network or
// files on a computer.
const unavailable = "This isn't available in the browser demo. It needs Kishtin installed on a computer."

// blocked lists the routes that cannot work in a browser. No methods means
// any method.
var blocked = []struct {
	methods []string
	path    *regexp.Regexp
}{
	{nil, regexp.MustCompile(`^/api/(backups|startup|files)(/.*)?$`)},
	{nil, regexp.MustCompile(`^/api/devices/`)},
	{nil, regexp.MustCompile(`^/api/recover$`)},
	// A key is only for pairing a device or for the command line.
	{[]string{"POST"}, regexp.MustCompile(`^/api/keys$`)},
	{nil, regexp.MustCompile(`^/api/voice/log/[^/]+/audio$`)},
	{[]string{"PUT", "POST", "DELETE"}, regexp.MustCompile(`^/api/connectors/[^/]+$`)},
	{[]string{"PUT", "POST", "DELETE"}, regexp.MustCompile(`^/api/tills/[^/]+/.+$`)},
	{[]string{"GET"}, regexp.MustCompile(`^/api/tills/[^/]+/(catalog|locations)$`)},
	{[]string{"POST"}, regexp.MustCompile(`^/api/haccp/paper(/.*)?$`)},
	{[]string{"POST"}, regexp.MustCompile(`^/api/haccp/books/[^/]+/(compare|suggest)$`)},
	{[]string{"POST"}, regexp.MustCompile(`^/api/haccp/editions/check$`)},
	{[]string{"POST"}, regexp.MustCompile(`^/api/voice/(audio|speak)$`)},
}

func isBlocked(r *http.Request) bool {
	for _, b := range blocked {
		if (b.methods == nil || slices.Contains(b.methods, r.Method)) && b.path.MatchString(r.URL.Path) {
			return true
		}
	}
	return false
}

func problem(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "title": http.StatusText(status), "detail": detail})
}

// Block answers routes that cannot work in a browser. It also recovers
// panics: in WebAssembly an unrecovered one ends the whole demo.
func Block(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				slog.Error("demo request failed", "path", r.URL.Path, "panic", p, "stack", string(debug.Stack()))
				problem(w, http.StatusInternalServerError, "Something went wrong in the demo. Reload the page to start again.")
			}
		}()
		if isBlocked(r) {
			problem(w, http.StatusUnprocessableEntity, unavailable)
			return
		}
		next.ServeHTTP(w, r)
	})
}
