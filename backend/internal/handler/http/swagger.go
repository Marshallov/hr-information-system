package httpapi

import (
	"embed"
	"net/http"

	"github.com/go-chi/chi/v5"
	swaggerFiles "github.com/swaggo/files/v2"
)

//go:embed swagger
var docs embed.FS

func mountSwagger(r chi.Router) {
	r.Get("/swagger", http.RedirectHandler("/swagger/", http.StatusPermanentRedirect).ServeHTTP)
	r.Get("/swagger/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, docs, "swagger/index.html")
	})
	r.Get("/swagger/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		http.ServeFileFS(w, r, docs, "swagger/openapi.yaml")
	})
	r.Get("/swagger/init.js", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, docs, "swagger/init.js")
	})
	for _, file := range []string{"swagger-ui.css", "swagger-ui-bundle.js"} {
		r.Get("/swagger/"+file, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, swaggerFiles.FS, file)
		})
	}
}
