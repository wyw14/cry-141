package chiller

func CapacityFor(pool *Pool, owner string) int { return pool.Lease(owner) }
func CanHandle(pool *Pool, amount int) bool { return pool.Available() >= amount }
