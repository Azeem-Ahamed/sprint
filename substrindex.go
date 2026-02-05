package sprint

// import "fmt"

func SubstrIndex(s string, toFind string) int {

	
	length_of_the_strings := len(s)
	lenToFind := len(toFind)

	
	if lenToFind == 0 {
		return 0
	}

	for i := 0; i <= length_of_the_strings-lenToFind; i++ {
	
		if s[i:i+lenToFind] == toFind {
			return i
		}
	}
	
	return -1
}

// func main() {

// 	fmt.Println(SubstrIndex("How are you?", "o"))
// }