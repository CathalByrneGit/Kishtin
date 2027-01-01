package demo

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/cathalbyrnegit/kishtin/internal/diskfree"
	"github.com/cathalbyrnegit/kishtin/internal/events"
	"github.com/cathalbyrnegit/kishtin/internal/service"
	"github.com/cathalbyrnegit/kishtin/internal/store/sqlite"
	"github.com/cathalbyrnegit/kishtin/internal/web"
)

// Login is what the screens need to start already logged in.
type Login struct {
	DeviceKey string              `json:"device_key"`
	Login     service.LoginResult `json:"login"`
}

// New opens the database at dbPath, seeds it and returns the demo's handler
// (already wrapped by Block) and the manager's login. The database stays open
// until ctx ends.
func New(ctx context.Context, dbPath string, now func() time.Time, log *slog.Logger) (http.Handler, Login, error) {
	st, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		return nil, Login{}, fmt.Errorf("open the demo database: %w", err)
	}
	context.AfterFunc(ctx, func() { _ = st.Close() })

	clk := NewClock(now)
	svc := service.New(service.Options{
		Store:  st,
		Clock:  clk,
		Events: events.NewHub(),
		System: service.DefaultSystem(),
		Storage: service.StorageConfig{Free: func(string) (diskfree.Space, error) {
			return diskfree.Space{Free: 50 << 30, Total: 100 << 30}, nil
		}},
	})
	if err := svc.Init(ctx); err != nil {
		return nil, Login{}, fmt.Errorf("start the demo: %w", err)
	}
	login, err := seed(ctx, svc, clk, now())
	if err != nil {
		return nil, Login{}, fmt.Errorf("make the demo kitchen: %w", err)
	}
	go svc.RunPlanRecorder(ctx, log)

	api, err := web.New(svc, log, nil)
	if err != nil {
		return nil, Login{}, err
	}
	return Block(api), login, nil
}
