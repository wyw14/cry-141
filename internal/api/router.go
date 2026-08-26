package api

import (
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/wyw14/cry-141/internal/service"
)

func NewRouter(runtime *service.Runtime) http.Handler {
    r := chi.NewRouter()
    r.Use(queryMiddleware)
    r.Get("/healthz", HealthEndpoint(runtime))
    r.Get("/api/operations", runtime.Operations)
    r.Get("/api/equipment", runtime.Equipment)
    r.Get("/api/interlocks", runtime.Interlocks)
    r.Get("/api/incidents", IncidentEndpoint(runtime))
    r.Handle("/operations.html", http.FileServer(http.Dir("web")))
    r.Handle("/equipment.html", http.FileServer(http.Dir("web")))
    r.Handle("/interlocks.html", http.FileServer(http.Dir("web")))
    r.Handle("/incidents.html", http.FileServer(http.Dir("web")))
    return r
}
