package sprint

// import "fmt"

func IsLower (s string) bool {
	rune_slice :=[]rune(s)

	for _, i := range(rune_slice) {
		if i < 'a' ||  i > 'z' {
		return false
		}
	}
	return true
}

// func main () {
// 	fmt.Println(IsLower("World"))
// }