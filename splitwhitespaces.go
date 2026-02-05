package sprint

// import "fmt"

func SplitWhitespaces(s string) []string {
	out := []string{}
	start := 0
	end := 0
	for i, r := range s {
		if r == ' ' || r == rune('\b') || r == rune('\v') || r == '\t' || r == '\n' {
			end = i
			out = append(out, s[start:end])
			start = i + 1
			continue
		}
	}
	out = append(out, s[start:]) //this adds the last part after space
	return out
}

// func main() {
// 	fmt.Println(SplitWhitespaces("Hello! How have you been?"))
// }