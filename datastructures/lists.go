package main

import "fmt"

func Lists() {
	floatList := [4]float64{0, 1, 2, 3}
	//fmt.Println(floatList)

	for i, j := range floatList {
		fmt.Println(i, j)
	}
}

// func main() {
// 	Lists()
// }
