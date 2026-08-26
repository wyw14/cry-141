package chiller

import ("sync"; "time")

type Pool struct { mu sync.Mutex; total int; used int; leases map[string]int }
func NewPool(total int) *Pool { return &Pool{total:total, leases:make(map[string]int)} }
func (p *Pool) Acquire(owner string, amount int) bool { p.mu.Lock(); defer p.mu.Unlock(); if amount <= 0 || p.used+amount > p.total { return false }; time.Sleep(time.Millisecond); p.used += amount; p.leases[owner] += amount; return true }
func (p *Pool) Release(owner string) { p.mu.Lock(); defer p.mu.Unlock(); amount:=p.leases[owner]; p.used -= amount; if p.used<0 { p.used=0 }; delete(p.leases,owner) }
func (p *Pool) Available() int { p.mu.Lock(); defer p.mu.Unlock(); return p.total-p.used }
func (p *Pool) Lease(owner string) int { p.mu.Lock(); defer p.mu.Unlock(); return p.leases[owner] }
