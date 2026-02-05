package sprint

// import "fmt"

func FactorialRecursive(n int) int {

	if n == 0 {
		return 1
	} else {
		return n * FactorialRecursive(n-1)
	}
}

// func main() {

// 	fmt.Println(FactorialRecursive(5))
// }