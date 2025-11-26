package main

import (
	"fmt"
)

/*
imagine a filtering function that you are multiplying with the existing 

f(x)*g(x)

but there can be variants of filters

so we need a function that returns a function which is variant of filter

this function is like function variant creater 

let's say it is h(x) which outputs g1(x), g2(x) ... 

this is like changing the constants in a functoin like g = ax + by 

we will do filtering based on userId as an example

*/

type Data struct {
	userId int
	val int
}

func createFilter(userId int) func (Data) bool{
	return func (data Data) bool {
		if (data.userId == userId) {
			return true
		} else {
			return false
		}
	}
}

func printWithFilter(x int, a []Data, filter func(Data) bool) {
	if (x < len(a)) {
		if (filter(a[x])) {
			fmt.Println(a[x].userId, a[x].val)
		}
		printWithFilter(x+1, a, filter)
	}
}

func runFiltering() {
	a := []Data{
		{0, 3}, {1, 4}, {0, 5}, {1, 6},
	}

	filter := createFilter(1)
	printWithFilter(0, a, filter)
}



