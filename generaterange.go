package sprint

//import "fmt"

func GenerateRange(min, max int) []int {
	if max<=min{
		return nil
	}
	outer := make([]int, max-min) // creates a list that can hold exacly the right number of integers.
	for i, _ := range outer{ // for eevey position in the list give me it's index
		outer[i] = min // this puts the number in to the list. 
		min++
	}
	return outer
}

/*func main() {
	fmt.Println(GenerateRange(-10, 10))

} */

