package sprint

func ToUpperCase(s string) string {

	result := ""
	for _, r := range s {
		if r < 65 || r > 90 && r < 97 || r > 122 {
			result += string(r)
		} 
		if r > 96 && r < 123 {
			result += string(r - 32)
		}
		if r > 64 && r < 91 {
			result += string(r)
	}
	}
	return result
}

// func main() {

// 	println(ToUpperCase("Hello! How's your day going?"))

// }