package main

import "fmt"

type Test struct {
	id    int
	title string
}

func Maps() {
	websites := map[string]string{}
	websites["google"] = "https://www.google.com"
	websites["go"] = "https://www.go.dev"
	websites["linkedin"] = "https://www.linkedin.com"

	fmt.Println(websites)

	for key, value := range websites {
		fmt.Println("Key:", key, ", Value:", value)
	}

	complexMap := map[Test]string{}

	complexMap[Test{
		id:    1,
		title: "test1",
	}] = "test 1"

	complexMap[Test{
		id:    2,
		title: "test2",
	}] = "test 2"

	fmt.Println(complexMap)
}

// func main() {
// 	Maps()
// }
