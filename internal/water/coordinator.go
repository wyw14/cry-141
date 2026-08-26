package water

import (
    "github.com/wyw14/cry-141/internal/chiller"
    "github.com/wyw14/cry-141/internal/hall"
)

type Coordinator struct { routes *Router; chillers *chiller.Pool; halls *hall.State }
func NewCoordinator(routes *Router, pool *chiller.Pool, halls *hall.State) *Coordinator { return &Coordinator{routes:routes, chillers:pool, halls:halls} }
func (c *Coordinator) Failover(failed, standby, owner string, amount int) bool { if !c.chillers.Acquire(owner,amount) { return false }; if err:=c.routes.Switch(failed,standby); err!=nil { c.chillers.Release(owner); return false }; return true }
func (c *Coordinator) Route() string { return c.routes.Active() }
