package sprint

func GetLastRune(s string) rune {
	
	var position = []rune (s) // can also be witten as ----> position := []rune(s)

	var letter = (len(position)-1) // can also be witten as ----> letter := (len(position)-1)

	return position[letter]

} 

 /* func main(){
	println(string(GetLastRune("kood")))
} */
