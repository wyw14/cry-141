package service

import (
    "context"
    "sync"
    "github.com/wyw14/cry-141/internal/airflow"
    "github.com/wyw14/cry-141/internal/chiller"
    "github.com/wyw14/cry-141/internal/hall"
    "github.com/wyw14/cry-141/internal/incident"
    "github.com/wyw14/cry-141/internal/interlock"
    "github.com/wyw14/cry-141/internal/journal"
    "github.com/wyw14/cry-141/internal/model"
    "github.com/wyw14/cry-141/internal/power"
    "github.com/wyw14/cry-141/internal/rack"
    "github.com/wyw14/cry-141/internal/sensor"
    "github.com/wyw14/cry-141/internal/ups"
    "github.com/wyw14/cry-141/internal/water"
)

type Runtime struct { mu sync.Mutex; started bool; order []string; Journal *journal.Store; Hall *hall.State; Sensors *sensor.Registry; Racks *rack.Controller; Airflow *airflow.Controller; Chillers *chiller.Pool; Water *water.Router; Incident *incident.Coordinator; Power *power.Manager; UPS *ups.Controller; Interlock *interlock.Manager }
func NewRuntime() *Runtime { store:=journal.NewStore(""); halls:=hall.NewState(); halls.AddZone("north","North Hall"); sensors:=sensor.NewRegistry(); racks:=rack.NewController(halls,sensors); racks.Register(model.Rack{ID:"rack-a",ZoneID:"north"}); air:=airflow.NewController(); pool:=chiller.NewPool(100); return &Runtime{Journal:store,Hall:halls,Sensors:sensors,Racks:racks,Airflow:air,Chillers:pool,Water:water.NewRouter("loop-a"),Incident:incident.NewCoordinator(store,air),Power:power.NewManager(),UPS:ups.NewController(),Interlock:interlock.NewManager()} }
func (r *Runtime) Start() error { r.mu.Lock(); defer r.mu.Unlock(); if r.started { return nil }; r.order=[]string{"journal","airflow","topology","water","chiller"}; r.started=true; return nil }
func (r *Runtime) Started() bool { r.mu.Lock(); defer r.mu.Unlock(); return r.started }
func (r *Runtime) BootOrder() []string { r.mu.Lock(); defer r.mu.Unlock(); return append([]string(nil),r.order...) }
func (r *Runtime) Context() context.Context { return context.Background() }
