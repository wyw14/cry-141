package api

import "net/http"

func queryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        allowRead(w)
        if !methodOK(w, r) { return }
        next.ServeHTTP(w, r)
    })
}

func allowRead(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store"); w.Header().Set("Access-Control-Allow-Origin", "*") }
func methodOK(w http.ResponseWriter, r *http.Request) bool { if r.Method != "GET" { http.Error(w, "method not allowed", http.StatusMethodNotAllowed); return false }; return true }
