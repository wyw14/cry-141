package ups

import "github.com/google/uuid"

func CurrentPermit(u *Controller, id uuid.UUID, generation uint64) bool { return u.Bypass() && u.Generation()==generation && id!=uuid.Nil }
func SafeToClose(u *Controller) bool { return !u.Bypass() }
