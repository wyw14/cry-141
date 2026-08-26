package service

func RecoveryReady(order []string) bool { expected:=[]string{"journal","topology","water","chiller","airflow"}; if len(order)!=len(expected) { return false }; for i:=range expected { if order[i]!=expected[i] { return false } }; return true }
