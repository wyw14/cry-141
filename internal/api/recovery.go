package api

import (
    "net/http"
    "github.com/wyw14/cry-141/internal/service"
)

func HealthEndpoint(runtime *service.Runtime) http.HandlerFunc { return runtime.Health }
