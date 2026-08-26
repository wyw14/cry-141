package airflow

import "github.com/google/uuid"

func (c *Controller) CancelIncident(incident uuid.UUID, generation uint64) error { key := incident.String()+":"+formatGeneration(generation); c.mu.Lock(); cancel, ok := c.workers[key]; c.mu.Unlock(); if ok { cancel() }; return nil }
func (c *Controller) CancelAll(incident uuid.UUID) { c.mu.Lock(); keys:=[]string{}; prefix:=incident.String()+":"; for key:=range c.workers { if len(key)>=len(prefix)&&key[:len(prefix)]==prefix { keys=append(keys,key) } }; c.mu.Unlock(); for _, key:=range keys { c.mu.Lock(); cancel:=c.workers[key]; c.mu.Unlock(); if cancel != nil { cancel() } } }
func (c *Controller) WorkerCount() int { c.mu.Lock(); defer c.mu.Unlock(); return len(c.workers) }
