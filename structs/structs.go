package main

import (
	"fmt"
	"time"

	"github.com/iamhimansu/golanguage/helpers"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	createdAt time.Time
	username  string
}

func main() {
	userFirstName := helpers.Ask("Enter your first name: ")
	userLastName := helpers.Ask("Enter your last name: ")
	userBirthdate := helpers.Ask("Enter your birth date (DD-MM-YYYY): ")

	UserModel := User{
		firstName: userFirstName,
		lastName:  userLastName,
		birthDate: userBirthdate,
		createdAt: time.Now(),
		username:  "klop",
	}

	outputUserDetails(UserModel)

}

func outputUserDetails(u User) {
	fmt.Println(u.firstName, u.lastName, u.birthDate, "(", u.username, ")")
}
