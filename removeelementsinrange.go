package sptint 

 //import "fmt"

func RemoveElementsInRange(arr []float64, start, end int) []float64 {
	if start > end { //checking if the starting index number given is actually bigger than the ending index number
	start , end = end, start // If the if condition is true, this clever Go syntax swaps the values of the from and to variables so they are in the correct order (from is now smaller than to). 
	}
		
		output := make([]float64, 0) //The make function ensures the computer sets aside the right kind of memory for an empty list of float64 values.

		for i := 0; i<len(arr) ; i++ { //i < len(arr): The loop keeps running as long as i is less than the total number of items in the original list.
			if i < start || i >= end { //||: This means "OR"

		output = append(output, arr[i])

	}

	}
	return output
}

/* func main() {
	fmt.Println(RemoveElementsInRange([]float64{10., .8, -.4, 20., 7.7, 3.}, -4, 1))
}*/
