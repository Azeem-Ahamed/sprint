package sprint

// import "fmt"

func IsNumeric(s string) bool {
	rune_slice :=[]rune(s)

	for _, i := range(rune_slice) {
		if i < '0' ||  i > '9' {
		return false
		}
	}
	return true
}

// func main (){
// 		fmt.Println(IsNumeric("01+23-45"))
// }