package sprint

//  import "fmt"
func FilterBySum(arr [][]int, limit int) [][]int {

	ans := [][]int{}
	num := 0

	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr[i]); j++ {
			num += arr[i][j]
		}

		if num >= limit {
			ans = append(ans, arr[i])
		}

		num = 0

	} 

	return ans
}

/* func main() {
	fmt.Println(FilterBySum([][]int{{1, 2, 3}, {2, 3, 4}, {3, 4, 5}}, 9))
} */







			/*	         o/
						  <x
						  / \              */