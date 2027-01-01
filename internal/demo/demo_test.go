package demo

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/cathalbyrnegit/kishtin/internal/clock"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

type demoKitchen struct {
	t     *testing.T
	h     http.Handler
	login Login
}

// kitchen builds the demo as if the real time were now, then lets it run on.
func kitchen(t *testing.T, now time.Time) demoKitchen {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	start := time.Now()
	h, login, err := New(ctx, filepath.Join(t.TempDir(), "demo.db"), func() time.Time { return now.Add(time.Since(start)) }, quiet())
	require.NoError(t, err)
	return demoKitchen{t, h, login}
}

func (k demoKitchen) do(method, path, body string) (int, []byte, http.Header) {
	k.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+k.login.DeviceKey)
	req.Header.Set("X-Kishtin-Session", k.login.Login.Token)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	k.h.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes(), w.Header()
}

func (k demoKitchen) get(path string, out any) {
	k.t.Helper()
	code, body, _ := k.do("GET", path, "")
	require.Equal(k.t, 200, code, "%s: %s", path, body)
	require.NoError(k.t, json.Unmarshal(body, out), path)
}

type record struct {
	Type             string    `json:"type"`
	LoggedAt         time.Time `json:"logged_at"`
	Outcome          string    `json:"outcome"`
	CorrectiveAction string    `json:"corrective_action"`
	Reading          struct {
		Unit  string   `json:"unit"`
		TempC *float64 `json:"temp_c"`
	} `json:"reading"`
}

func (k demoKitchen) records() []record {
	k.t.Helper()
	var out struct {
		Records []record `json:"records"`
	}
	k.get("/api/haccp/records?limit=1000", &out)
	require.NotEmpty(k.t, out.Records)
	return out.Records
}

type order struct {
	Name      string    `json:"name"`
	Table     string    `json:"table"`
	CreatedAt time.Time `json:"created_at"`
	Items     []struct {
		State   string    `json:"state"`
		StateAt time.Time `json:"state_at"`
	} `json:"items"`
}

func (k demoKitchen) orders() []order {
	k.t.Helper()
	var out struct {
		Orders []order `json:"orders"`
	}
	k.get("/api/orders", &out)
	return out.Orders
}

func midday() time.Time { return time.Date(2027, 1, 12, 12, 30, 0, 0, clock.Dublin) }

func TestSeededKitchen(t *testing.T) {
	k := kitchen(t, midday())

	var me struct {
		User struct {
			Name string `json:"name"`
			Role string `json:"role"`
		} `json:"user"`
	}
	k.get("/api/auth/me", &me)
	assert.Equal(t, "Máire Manager", me.User.Name)
	assert.Equal(t, "manager", me.User.Role)

	var staff struct {
		Staff []struct{ Name string } `json:"staff"`
	}
	k.get("/api/auth/staff", &staff)
	assert.Len(t, staff.Staff, 4)

	var menu struct {
		Stations []struct{ Name string } `json:"stations"`
		Dishes   []struct {
			Name             string `json:"name"`
			AllergensChecked bool   `json:"allergens_checked"`
		} `json:"dishes"`
	}
	k.get("/api/menu", &menu)
	assert.Len(t, menu.Stations, 4)
	assert.Len(t, menu.Dishes, 6)
	for _, d := range menu.Dishes {
		assert.True(t, d.AllergensChecked, d.Name)
	}

	open := k.orders()
	assert.Len(t, open, 5)
	states := map[string]int{}
	for _, o := range open {
		for _, it := range o.Items {
			states[it.State]++
		}
	}
	// Table 4 cooking; Table 7 starters ready, mains held; Table 2 and the
	// takeaway fired; Table 9 held.
	assert.Equal(t, map[string]int{"cooking": 2, "ready": 3, "fired": 4, "held": 11}, states)
}

func TestSeededRecords(t *testing.T) {
	k := kitchen(t, midday())
	var failed []record
	for _, r := range k.records() {
		if r.Outcome == "fail" {
			failed = append(failed, r)
		}
	}
	require.Len(t, failed, 1)
	assert.Equal(t, "Prep fridge", failed[0].Reading.Unit)
	require.NotNil(t, failed[0].Reading.TempC)
	assert.InDelta(t, 8.4, *failed[0].Reading.TempC, 0.001)
	assert.Equal(t, "Moved food to a working unit", failed[0].CorrectiveAction)
	assert.Equal(t, time.Date(2027, 1, 9, 16, 30, 0, 0, clock.Dublin).UTC(), failed[0].LoggedAt.UTC().Truncate(time.Minute))

	var rep struct {
		Chain struct {
			OK bool `json:"ok"`
		} `json:"chain"`
		OK bool `json:"ok"`
	}
	k.get("/api/haccp/verify", &rep)
	assert.True(t, rep.Chain.OK)
	assert.True(t, rep.OK)
}

func TestNoFutureRecords(t *testing.T) {
	days := []struct {
		name  string
		y     int
		month time.Month
		day   int
	}{
		{"ordinary day", 2027, 1, 12},
		{"clocks go forward", 2027, 3, 28},
		{"clocks go back", 2027, 10, 31},
	}
	times := []struct {
		name     string
		h, m     int
		todayHas bool
	}{
		{"00:05", 0, 5, false},
		{"09:14", 9, 14, false},
		{"09:16", 9, 16, true},
		{"23:55", 23, 55, true},
	}
	for _, d := range days {
		for _, tm := range times {
			t.Run(d.name+" "+tm.name, func(t *testing.T) {
				now := time.Date(d.y, d.month, d.day, tm.h, tm.m, 0, 0, clock.Dublin)
				k := kitchen(t, now)
				latest := now.Add(time.Minute) // room for the test's own running time
				today := time.Date(d.y, d.month, d.day, 0, 0, 0, 0, clock.Dublin)
				var todays []record
				for _, r := range k.records() {
					assert.False(t, r.LoggedAt.After(latest), "record at %s is after now", r.LoggedAt)
					if !r.LoggedAt.Before(today) {
						todays = append(todays, r)
					}
				}
				if tm.todayHas {
					require.Len(t, todays, 3)
					for _, r := range todays {
						assert.Equal(t, "09:15", r.LoggedAt.In(clock.Dublin).Format("15:04"))
					}
				} else {
					assert.Empty(t, todays)
				}
				open := k.orders()
				require.Len(t, open, 5)
				for _, o := range open {
					assert.False(t, o.CreatedAt.After(latest))
					for _, it := range o.Items {
						assert.False(t, it.StateAt.After(latest))
					}
				}
			})
		}
	}
}

const blockedMessage = "This isn't available in the browser demo. It needs Kishtin installed on a computer."

func TestBlocked(t *testing.T) {
	var reached bool
	h := Block(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { reached = true }))
	serve := func(method, path string) *httptest.ResponseRecorder {
		reached = false
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	blocked := []string{
		"GET /api/backups", "POST /api/backups", "GET /api/startup", "PUT /api/startup",
		"POST /api/files", "GET /api/files/abc", "POST /api/devices/pair", "POST /api/devices/join-codes",
		"POST /api/recover", "GET /api/voice/log/1/audio", "POST /api/keys",
		"PUT /api/connectors/square", "POST /api/connectors/square", "DELETE /api/connectors/square",
		"POST /api/tills/square/sync", "PUT /api/tills/square/mappings", "DELETE /api/tills/square/mappings",
		"GET /api/tills/square/catalog", "GET /api/tills/sumup/locations",
		"POST /api/haccp/paper", "POST /api/haccp/paper/read", "POST /api/haccp/paper/preview",
		"POST /api/haccp/books/b/compare", "POST /api/haccp/books/b/suggest", "POST /api/haccp/editions/check",
		"POST /api/voice/audio", "POST /api/voice/speak",
	}
	for _, route := range blocked {
		method, path, _ := strings.Cut(route, " ")
		w := serve(method, path)
		assert.Equal(t, 422, w.Code, route)
		assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"), route)
		var p struct {
			Status int    `json:"status"`
			Detail string `json:"detail"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &p), route)
		assert.Equal(t, blockedMessage, p.Detail, route)
		assert.False(t, reached, route)
	}
	for _, route := range []string{
		"GET /api/kitchen", "GET /api/haccp/today", "POST /api/voice/command", "GET /api/voice/log",
		"GET /api/connectors", "GET /api/tills/square", "GET /api/haccp/editions", "GET /api/haccp/books",
		"GET /api/haccp/paperwork", "GET /api/keys",
	} {
		method, path, _ := strings.Cut(route, " ")
		serve(method, path)
		assert.True(t, reached, route)
	}
}

func TestPanicIsContained(t *testing.T) {
	h := Block(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/boom" {
			panic("boom")
		}
		w.WriteHeader(http.StatusOK)
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/boom", nil))
	assert.Equal(t, 500, w.Code)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/kitchen", nil))
	assert.Equal(t, 200, w.Code)
}

// TestEveryScreenLoads asks for every GET route in the API description, which
// covers those the screens use. None may fail inside the demo.
func TestEveryScreenLoads(t *testing.T) {
	k := kitchen(t, midday())
	raw, err := os.ReadFile("../../api/openapi.json")
	require.NoError(t, err)
	var spec struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(raw, &spec))

	var records struct {
		Records []struct{ ID, Type string } `json:"records"`
	}
	k.get("/api/haccp/records?limit=1", &records)
	var orders struct {
		Orders []struct{ ID string } `json:"orders"`
	}
	k.get("/api/orders", &orders)
	var staff struct {
		Staff []struct{ ID string } `json:"staff"`
	}
	k.get("/api/auth/staff", &staff)
	var books struct {
		Booklets []struct {
			Template struct{ ID string } `json:"template"`
		} `json:"booklets"`
	}
	k.get("/api/haccp/books", &books)
	require.NotEmpty(t, books.Booklets)

	ids := map[string]string{"/records/": records.Records[0].ID, "/orders/": orders.Orders[0].ID, "/users/": staff.Staff[0].ID,
		"/books/": books.Booklets[0].Template.ID, "/tills/": "square", "/files/": strings.Repeat("a", 64), "/voice/log/": "x"}
	checked := 0
	for path, ops := range spec.Paths {
		if _, ok := ops["get"]; !ok {
			continue
		}
		for prefix, id := range ids {
			if i := strings.Index(path, prefix+"{"); i >= 0 {
				end := i + len(prefix) + strings.Index(path[i+len(prefix):], "}") + 1
				path = path[:i+len(prefix)] + id + path[end:]
			}
		}
		path = strings.ReplaceAll(path, "{id}", "x")
		code, body, _ := k.do("GET", "/api"+path, "")
		checked++
		if code == 422 && strings.Contains(string(body), "browser demo") {
			continue
		}
		assert.Less(t, code, 500, "%s: %s", path, body)
		// A label exists only for a batch label record.
		if !strings.HasSuffix(path, "/label") && !strings.HasSuffix(path, "/versions") {
			assert.Equal(t, 200, code, "%s: %s", path, body)
		}
	}
	assert.Greater(t, checked, 30)
}
