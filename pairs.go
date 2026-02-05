package sprint
 
// import "fmt"

func Pairs() string{
	var ans string = ""
	for i:=0; i<98; i++ {
		for a:=i + 1; a<=99; a++{
			ans += fmt.Sprintf("%02d %02d, ",i, a)
	
		}
	}
	return ans + "98 99"
}
	
// func main() {
// 	fmt.Println(Pairs())
// }