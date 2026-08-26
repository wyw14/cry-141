package airflow

import (
	"context"
	"github.com/google/uuid"
)

func (c *Controller) Recover(ctx context.Context, incident uuid.UUID, generation uint64) string {
	return c.StartRamp(ctx, incident, generation, 4)
}
func (c *Controller) GenerationKey(incident uuid.UUID, generation uint64) string {
	return incident.String() + ":" + formatGeneration(generation)
}
