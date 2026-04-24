package httpserver

import (
	"log"
	"net/http"
	"time"

	"autoshopfinder/golandbackend/internal/config"
	"autoshopfinder/golandbackend/internal/handler"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Deps struct {
	Config     config.Config
	AutoShops  *handler.AutoShopsHandler
	Auth       *handler.AuthHandler
	Users      *handler.UsersHandler
	Vehicles   *handler.VehiclesHandler
	Brands     *handler.BrandsHandler
	Tow        *handler.TowRequestsHandler
	HookTow    *handler.HookTowHandler
}

// NewRouter builds the HTTP API with logging and panic recovery.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(requestLogger)

	jwtSecret := []byte(d.Config.JWTSecret)

	r.Route("/auto-shops", func(r chi.Router) {
		r.Get("/search", d.AutoShops.Search)
	})

	if d.Auth != nil {
		r.Post("/auth/sign-in", d.Auth.SignIn)
	}

	if d.Brands != nil {
		r.Get("/brands", d.Brands.List)
	}

	if d.Users != nil {
		r.Route("/users/me", func(r chi.Router) {
			r.Use(UserBearer(jwtSecret))
			r.Get("/", d.Users.MeGet)
			r.Patch("/", d.Users.MePatch)
			r.Post("/phone/challenges", d.Users.PhoneChallengeStart)
			r.Post("/phone/challenges/verify", d.Users.PhoneChallengeVerify)

			if d.Vehicles != nil {
				r.Route("/vehicles", func(r chi.Router) {
					r.Get("/", d.Vehicles.List)
					r.Post("/", d.Vehicles.Create)
					r.Route("/{id}", func(r chi.Router) {
						r.Get("/", d.Vehicles.Get)
						r.Patch("/", d.Vehicles.Patch)
						r.Delete("/", d.Vehicles.Delete)
					})
				})
			}
		})
	}

	if d.Tow != nil {
		r.With(UserBearer(jwtSecret)).Post("/tow-truck-requests", d.Tow.Create)
	}

	if d.HookTow != nil && len(d.Config.HookDriverBearers) > 0 {
		r.Route("/hook/tow-requests", func(r chi.Router) {
			r.Use(DriverBearer(d.Config.HookDriverBearers))
			r.Get("/", d.HookTow.List)
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", d.HookTow.Get)
				r.Post("/accept", d.HookTow.Accept)
			})
		})
	}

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
