package sprint 

// import "fmt"

func StrReverse(s string) string{
	the_reverse :=""
	
	for i:=len(s)-1; i>=0; i--{
		the_reverse += string(s[i])
	} 
	return the_reverse
}

/*
func main(){
	fmt.Println(StrReverse("Hello coder!"))
}
*/

/*	  (˵ ͡° ͜ʖ ͡°˵)    */