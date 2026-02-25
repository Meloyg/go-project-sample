package main

import (
	"net/http"
	"os"
	"time"

	"example.com/go-cmd-example/internal/app"
	"example.com/go-cmd-example/internal/httpserver"
	"example.com/go-cmd-example/pkg/logger"
)

func main() {
	log := logger.New("[api] ")
	port := envOrDefault("PORT", "8000")

	app := app.New(log)
	srv := httpserver.New(app, log)

	httpSrv := &http.Server{
		Addr:              ":" + port,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on", httpSrv.Addr)
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Println("server stopped: ", err)
	}
}

func envOrDefault(key, def string) string {
	v := os.Getenv(key)

	if v == "" {
		return def
	}

	return v
}
