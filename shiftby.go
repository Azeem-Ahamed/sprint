package sprint

func ShiftBy(r rune, step int) rune {
	 
	  shifted := r - 'a'
	  ans :=  (shifted + rune(step)) %26
	  return ans +'a' 
}

