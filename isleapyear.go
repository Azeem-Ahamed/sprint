package sprint 

func IsLeapYear(year int) bool {
	if year%400 == 0 {
		print(1)
		return true
	}
	if year%100 == 0 {
		print(2)
		return false
	}
	if year%4 == 0 {
		print(3)
		return true
	}
	return false
}

// func main (){
// 	println(IsLeapYear(2020))
// }