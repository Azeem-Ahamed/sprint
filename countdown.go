package main

import "fmt"
func Countdown(num int) string {
convert :=""

	for ; num > 0 ; num -=2  {
	convert +=string(num + 48) + ", "
	}
	return convert + "0!"
}

func main(){
	fmt.Println(Countdown(7))
}