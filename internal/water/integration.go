package water

import "github.com/wyw14/cry-141/internal/hall"

func RouteMatchesHall(routes *Router, halls *hall.State, rack, zone string) bool { return routes.Active() != "" && hall.RouteAllowed(halls,rack,zone) }
func FencingReady(epoch uint64, revision uint64) bool { return epoch >= revision }
