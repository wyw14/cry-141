package interlock

func RecoveryPermit(epoch uint64, owner uint64) bool { return epoch == owner && epoch > 0 }
func IsolatedBeforeConnect(history []string) bool {
	for i, item := range history {
		if item == "open:standby" {
			if i == 0 || history[i-1] != "isolate:failed" {
				return false
			}
		}
	}
	return true
}
