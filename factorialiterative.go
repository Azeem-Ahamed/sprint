package sprint

func FactorialIterative(n int) int {
	if n == 0 {
		return 1
	}
	
	return n* FactorialIterative(n-1)
}