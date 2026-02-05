package sprint

func SimpleStrToInt(s string) int {

	a := 0
	for _, ch := range s{
		ch = ch - '0'
		if ch > 9 {
			return 0
		}
		a = a*10 + int(ch)
	}

	return a
}