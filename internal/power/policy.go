package power

import "github.com/wyw14/cry-141/internal/model"

func TransferPhase(transfer Transfer) model.Phase { if transfer.Completed { return model.PhaseRecovered }; if transfer.Ack { return model.PhaseStabilizing }; return model.PhaseTransferring }
func SameGeneration(a, b Transfer) bool { return a.Generation == b.Generation }
