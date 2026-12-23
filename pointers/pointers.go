package main

import "fmt"

func main() {
	age := 32

	agePointer := &age

	fmt.Println("Age: ", age)
	minus18(agePointer)
	fmt.Println(age, " -- ", agePointer)

}

func minus18(age *int) {
	*age = *age - 18
}
