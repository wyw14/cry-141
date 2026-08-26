package api

import (
    "net/http"
    "github.com/wyw14/cry-141/internal/service"
)

func IncidentEndpoint(runtime *service.Runtime) http.HandlerFunc { return runtime.Incidents }
