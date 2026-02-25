package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"example.com/go-cmd-example/internal/app"
	"example.com/go-cmd-example/pkg/logger"
)

func main() {
	log := logger.New("[worker] ")
	appSvc := app.New(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	log.Println("worker started; running every 3s. Ctrl + c to stop.")

	for {
		select {
		case <-ctx.Done():
			log.Println("worker shutting down:", ctx.Err())
			return
		case <-ticker.C:
			if err := appSvc.DoWork(ctx); err != nil {
				log.Println("work failed", err)
			}
		}
	}
}
