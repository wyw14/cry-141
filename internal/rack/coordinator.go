package rack

import (
	"fmt"
	"github.com/google/uuid"
	"github.com/wyw14/cry-141/internal/journal"
	"github.com/wyw14/cry-141/internal/model"
)

func (c *Controller) PublishSafe(store *journal.Store, id string, incident uuid.UUID) error {
	rack, ok := c.racks[id]
	if !ok {
		return fmt.Errorf("rack not found")
	}
	event := journal.EventFor(model.Incident{ID: incident, ZoneID: rack.ZoneID, Generation: rack.Revision}, "rack-safe", map[string]string{"rack": id})
	rack.Safe = true
	c.racks[id] = rack
	if err := store.Append(event); err != nil {
		return err
	}
	return nil
}
