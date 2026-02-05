package sprint

func StrConcatWith(strs []string, sep string) string {

	result := ""

	for i := 0 ; i < len(strs) - 1 ; i++ {
		result += string(strs[i]) + sep
	}

	return result + strs[len(strs)-1]
	

}

// func main(){
// 	toConcat := []string{"Three", " Two", " One", " Go!"}
// 	println(StrConcatWith(toConcat, "."))
// }