package sprint

func Combinations() string {
	var resultString string

	for i:=12; i<1000; i++ {	
		x := 0
		y := 0
		z := 0

		x = i/100 
		y = i/10%10
		z = i%10

		if i == 789 {
			resultString += fmt.Sprintf("%d%d%d", x, y, z)
		} else {
			if x < y && y < z {
				resultString += fmt.Sprintf("%d%d%d, ", x, y, z)
			}
		}

	}
	  
	return resultString
}
