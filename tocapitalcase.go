package sprint 

func ToCapitalCase(s string) string {

	ans := ""
	word := true
 	
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <='Z') || (r >= '0' && r <= '9'){
			if word {
				if (r >= 'a' && r <= 'z'){
					r -= 32
				}
				word = false
			} else {
				if (r >= 'A' && r <= 'Z') {
					r += 32
				}

			}

		} else {
			word = true
		}
			ans += string(r)
		}

	return ans
	}

// func main() {

// 	println(ToCapitalCase("Hello! Great to see you! How-are-you-doing-2day?"))

// }
