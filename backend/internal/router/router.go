package router

import (
	"log"
	"net/http"
	"time"

	"github.com/MicahParks/keyfunc"
	"github.com/go-chi/chi/v5"

	"backend/internal/auth"
	"backend/internal/http/handlers"
	"backend/internal/http/middleware" // ← import your RecoverMiddleware
)

const (
	auth0Domain = "https://dev-f75i2sarizemxl3d.us.auth0.com/"
	audience    = "https://my-go-api"
)

func NewRouter(projectHandler *handlers.ProjectHandler) http.Handler {
	jwksURL := auth0Domain + ".well-known/jwks.json"
	log.Println("Fetching JWKS from:", jwksURL)

	jwks, err := keyfunc.Get(jwksURL, keyfunc.Options{
		RefreshInterval: time.Hour,
	})
	if err != nil {
		log.Fatalf("Failed to get JWKS: %v", err)
	}

	log.Println("JWKS loaded successfully")

	r := chi.NewRouter()

	r.Use(middleware.RecoverMiddleware)  
	r.Use(auth.RequestLogger)
	r.Use(auth.AuthMiddleware(jwks, auth0Domain, audience))

	r.Route("/projects", func(r chi.Router) {
		r.Get("/", projectHandler.GetProjects)
		r.Post("/", projectHandler.CreateProject)
		r.Get("/{id}", projectHandler.GetProjectByID)
		r.Put("/{id}", projectHandler.UpdateProject)
		r.Delete("/{id}", projectHandler.DeleteProject)
	})

	return r
}