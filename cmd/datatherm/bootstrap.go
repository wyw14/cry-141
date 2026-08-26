package main

import (
    "context"
    "github.com/google/uuid"
    "github.com/wyw14/cry-141/internal/model"
)

func bootstrapIncident(zone string) model.Incident {
    return model.Incident{ID: uuid.New(), ZoneID: zone, Phase: model.PhaseNormal, Generation: 1, Strategy: "balanced"}
}

func bootstrapContext() context.Context { return context.Background() }
