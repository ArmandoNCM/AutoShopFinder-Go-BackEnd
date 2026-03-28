package httpserver

import (
	"log"
	"net/http"
	"time"

	"autoshopfinder/golandbackend/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter builds the HTTP API with logging and panic recovery.
func NewRouter(autoShops *handler.AutoShopsHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(requestLogger)

	r.Route("/auto-shops", func(r chi.Router) {
		r.Get("/search", autoShops.Search)
	})
	return r
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		log.Printf("%s %s %s %d %dms",
			time.Now().UTC().Format(time.RFC3339Nano),
			r.Method,
			r.URL.RequestURI(),
			ww.Status(),
			time.Since(start).Milliseconds(),
		)
	})
}
