package sprint

func ToThePowerIterative(n int, power int) int {

	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	} else {
		return n * ToThePowerIterative(n, power-1)
	}
}

// func main() {

// 	fmt.Println(ToThePowerIterative(2, 10))
// }