package sprint

func ToThePowerRecursive (n int, power int) int {

var b int
b = n


if power == 0{
	return 1
}

if power < 0{
	return 0
}

return n*ToThePowerRecursive(b,power-1)

}

/* 
package sprint

func ToThePowerRecursive(n int, power int) int {

	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	} else {
		return n * ToThePowerRecursive(n, power-1)
	}
}
	*/