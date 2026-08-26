package power

import "github.com/google/uuid"

func (m *Manager) LateCompletion(id uuid.UUID, generation uint64) bool { return m.Complete(id,generation) }
func (m *Manager) RequiresCurrentProof() bool { current:=m.Current(); return !current.Completed || !current.Ack }
