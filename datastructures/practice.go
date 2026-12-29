package main

import "fmt"

type Product struct {
	id    int
	title string
	price float64
}

func Practice() {
	//1
	hobbies := [3]string{"Music", "Watching Aeroplane", "Research"}
	fmt.Println(hobbies)

	firstHobby := hobbies[0]
	fmt.Println(firstHobby)

	//2
	var restHobby [2]string
	restHobby[0] = hobbies[1]
	restHobby[1] = hobbies[2]
	fmt.Println(restHobby)

	//3
	sliceHobby := hobbies[1:]
	sliceHobbyRest := sliceHobby[:2]
	fmt.Println(sliceHobbyRest)

	//4
	sliceHobbyRest = sliceHobbyRest[2:]
	fmt.Println(sliceHobbyRest)

	//5
	courseGoals := []string{"Learn go in depth", "build certify"}
	//6
	courseGoals[1] = "build entreya"
	courseGoals = append(courseGoals, "build certify.entreya.in")
	fmt.Println(courseGoals)

	//7
	myProducts := []Product{
		Product{
			id:    1,
			title: "Entreya",
			price: 1000,
		},
		Product{
			id:    2,
			title: "Certify",
			price: 1000,
		},
	}
	fmt.Println(myProducts)
	myProducts = append(myProducts, Product{
		id:    3,
		title: "RCS",
		price: 9000,
	})

	fmt.Println(myProducts)
}

// Time to practice what you learned!

// 1) Create a new array (!) that contains three hobbies you have
// 		Output (print) that array in the command line.
// 2) Also output more data about that array:
//		- The first element (standalone)
//		- The second and third element combined as a new list
// 3) Create a slice based on the first element that contains
//		the first and second elements.
//		Create that slice in two different ways (i.e. create two slices in the end)
// 4) Re-slice the slice from (3) and change it to contain the second
//		and last element of the original array.
// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)
// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
// 7) Bonus: Create a "Product" struct with title, id, price and create a
//		dynamic list of products (at least 2 products).
//		Then add a third product to the existing list of products.
