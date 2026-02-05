package sprint

//import "fmt"

func StrSplitBy(s, sep string) []string {
	
	var ans []string
	TheLenghtOfTheSeperator := len(sep)
	LengthOfString := len(s)
	start := 0
	
	if LengthOfString == 0 {
		return nil
	}
	if TheLenghtOfTheSeperator == 0 {
		for i := 0; i < LengthOfString; i++ {
			ans = append(ans, string(s[i]))
		}
		return ans
	}
	for i := 0; i <= LengthOfString-TheLenghtOfTheSeperator; i++ {
		if s[i:i+TheLenghtOfTheSeperator] == sep {
			ans = append(ans, s[start:i])

			start = i + TheLenghtOfTheSeperator

			i += TheLenghtOfTheSeperator - 1
		}
	}

	ans = append(ans, s[start:])
	return ans
	
}

// func main() {
// 	s := "HowYOUhaveYOUyouYOUbeen?"
// fmt.Println(StrSplitBy(s, "YOU"))
// }