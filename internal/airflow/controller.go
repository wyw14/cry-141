package airflow

import (
    "context"
    "sync"
    "time"
    "github.com/google/uuid"
)

type Controller struct { mu sync.Mutex; workers map[string]context.CancelFunc; active map[string]int; speed map[string]float64 }
func NewController() *Controller { return &Controller{workers: make(map[string]context.CancelFunc), active: make(map[string]int), speed: make(map[string]float64)} }
func (c *Controller) StartRamp(parent context.Context, incident uuid.UUID, generation uint64, steps int) string { key := incident.String() + ":" + formatGeneration(generation); ctx, cancel := context.WithCancel(parent); c.mu.Lock(); c.workers[key] = cancel; c.active[key]++; c.mu.Unlock(); go c.run(ctx, key, steps); return key }
func (c *Controller) run(ctx context.Context, key string, steps int) { defer func(){ c.mu.Lock(); delete(c.workers,key); if c.active[key] > 0 { c.active[key]-- }; c.mu.Unlock() }(); for i:=0; i<steps; i++ { select { case <-ctx.Done(): return; case <-time.After(2*time.Millisecond): c.mu.Lock(); c.speed[key] = float64(i)/float64(steps); c.mu.Unlock() } } }
func (c *Controller) Active(incident uuid.UUID) int { c.mu.Lock(); defer c.mu.Unlock(); total:=0; prefix:=incident.String()+":"; for key,count:=range c.active { if len(key)>=len(prefix) && key[:len(prefix)]==prefix { total += count } }; return total }
func (c *Controller) Speed(incident uuid.UUID, generation uint64) float64 { c.mu.Lock(); defer c.mu.Unlock(); return c.speed[incident.String()+":"+formatGeneration(generation)] }
func formatGeneration(generation uint64) string { if generation == 0 { return "0" }; digits := []byte{}; for generation > 0 { digits = append([]byte{byte('0'+generation%10)}, digits...); generation /= 10 }; return string(digits) }
