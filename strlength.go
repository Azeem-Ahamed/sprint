package sprint

// import "fmt"

func StrLength(s string)[]int{
var r =[]rune(s) 
	return []int{len(r), len(s)}

}

// ⬇⬇⬇⬇⬇ another potability ⬇⬇⬇⬇⬇⬇ //
/*
func StrLength(s string)[]int{

return []int {len([]rune (s)), len(s)}

}

*/



// func main() {
// 	fmt.Println (StrLength("Hello World!❤️"))
// }

