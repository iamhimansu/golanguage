package main

import "fmt"

type customtype map[string]string
type arrayofstrings []string

func Make() {
	//used for efficiency while allocating memory
	spaces := make(arrayofstrings, 0, 5)

	spaces = append(spaces, "himanshu")
	spaces = append(spaces, "raj")

	for i, v := range spaces {
		fmt.Println(i, v)
	}
	fmt.Println(len(spaces), cap(spaces))

	k := make(customtype, 10)
	k["h"] = "H"
	k["i"] = "I"
	k["m"] = "M"

	fmt.Println(k)
}

func main() {
	Make()
}
