package main

import (
	"fmt"

	"github.com/iamhimansu/golanguage/helpers"
	"github.com/iamhimansu/golanguage/user"
)

func main() {
	userFirstName := helpers.Ask("Enter your first name: ")
	userLastName := helpers.Ask("Enter your last name: ")
	userBirthdate := helpers.Ask("Enter your birth date (DD-MM-YYYY): ")
	UserModel, err := user.New(userFirstName, userLastName, userBirthdate)
	if err != nil {
		fmt.Println(err)
		return
	}
	UserModel.OutputUserDetails()
	UserModel.ClearUserDetails()
	UserModel.OutputUserDetails()

}
