package main

import (
    "log"
    "net/http"
    "os"
    "github.com/wyw14/cry-141/internal/api"
    "github.com/wyw14/cry-141/internal/service"
)

func main() {
    port := os.Getenv("DATATHERM_ADDR")
    if port == "" { port = ":21241" }
    runtime := service.NewRuntime()
    if err := runtime.ValidateComponents(bootstrapContext(), bootstrapIncident("north")); err != nil { log.Fatal(err) }
    if err := runtime.Start(); err != nil { log.Fatal(err) }
    log.Printf("datatherm listening on %s", port)
    if err := http.ListenAndServe(port, api.NewRouter(runtime)); err != nil { log.Fatal(err) }
}
