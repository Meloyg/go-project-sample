package httpserver

import (
	"encoding/json"
	"net/http"
	"time"

	"example.com/go-cmd-example/internal/app"
	"example.com/go-cmd-example/pkg/logger"
)

type Server struct {
	App *app.App
	Log *logger.Logger
}

func New(app *app.App, log *logger.Logger) *Server {
	return &Server{App: app, Log: log}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": s.App.Health(),
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hello from the api\n"))
	})

	return mux
}
