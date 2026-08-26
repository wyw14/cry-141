package service

import "github.com/wyw14/cry-141/internal/model"

func (r *Runtime) Seed() model.Incident { incident:=r.Incident.Create("north","balanced"); r.Sensors.Record(model.Sample{RackID:"rack-a",ZoneID:"north",SourceID:"inlet-a",Value:24,Online:true}); return incident }
func (r *Runtime) RecoveryOrder() []string { return []string{"journal","chiller-dispatch","water-fencing","airflow"} }
func (r *Runtime) Summary() map[string]any { return map[string]any{"started":r.Started(),"boot_order":r.BootOrder(),"water_route":r.Water.Active(),"chiller_capacity":r.Chillers.Available(),"hall_revision":r.Hall.Revision(),"evidence_score":model.Metrics(7)} }
