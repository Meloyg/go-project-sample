package app

import (
	"context"
	"fmt"
	"time"

	"example.com/go-cmd-example/pkg/logger"
)

type App struct {
	Log *logger.Logger
}

func New(log *logger.Logger) *App {
	return &App{Log: log}
}

func (a *App) Health() string {
	return "ok"
}

func (a *App) DoWork(ctx context.Context) error {
	a.Log.Println("worker: starting a job...")
	select {
	case <-time.After(1 * time.Second):
		a.Log.Println("worker: job done")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("worker: cancelled: %w", ctx.Err())
	}
}
