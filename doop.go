package sprint

func Doop(a int, op string, b int) int {
	if b==0{
		return 0
	}
	if (a<=0 || a>0) && (b<=0 || b>0) {
	switch op {
		
		case "+":
			return a + b
			
		case "-":
			return a - b
			
		case "*":
			return a * b
			
		case "/":
			return a / b
			
		
		case "%":
			return a % b
			
		default: 
			return 0
	} 
	
	}else{
		return 0
	}
}

