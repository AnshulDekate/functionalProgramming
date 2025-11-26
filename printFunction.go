package main 

import (
	"fmt"
)

// think like a plot of function 
// no mutabiliy of data, just representation 
// so f(x), should feel like writing maths 

func printX(x int, a []int) {
	if (x<len(a)) {
		fmt.Println(a[x])
		printX(x+1, a)
	}
}

// so every function create a variant of available functions and calls that variant
// there is always a flow that is happening here

func printFunc() {
	a := []int{1, 2, 4, 2, 5}
	printX(0, a)
}



