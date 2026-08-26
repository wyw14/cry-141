package service

import (
    "encoding/json"
    "net/http"
)

func (r *Runtime) Health(w http.ResponseWriter, req *http.Request) { if req.Method!="GET" { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }; apiWrite(w,apiHealth()) }
func (r *Runtime) Operations(w http.ResponseWriter, req *http.Request) { if req.Method!="GET" { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }; apiWrite(w,r.Summary()) }
func (r *Runtime) Equipment(w http.ResponseWriter, req *http.Request) { if req.Method!="GET" { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }; apiWrite(w,map[string]any{"racks":1,"zones":len(r.Hall.Zones())}) }
func (r *Runtime) Interlocks(w http.ResponseWriter, req *http.Request) { if req.Method!="GET" { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }; apiWrite(w,map[string]any{"thermal":"armed","power":"guarded"}) }
func (r *Runtime) Incidents(w http.ResponseWriter, req *http.Request) { if req.Method!="GET" { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }; apiWrite(w,map[string]any{"active":0,"phase":"normal"}) }
func apiWrite(w http.ResponseWriter, value any) { w.Header().Set("Content-Type","application/json"); _=json.NewEncoder(w).Encode(value) }
func apiHealth() map[string]string { return map[string]string{"service":"datatherm","status":"ok"} }
