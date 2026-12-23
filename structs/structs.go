package main

import (
	"fmt"
	"time"

	"github.com/goombaio/namegenerator"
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
		username:  "",
	}

	UserModel.genrateUserName()
	UserModel.outputUserDetails()
	UserModel.regenrateUserName()
	UserModel.clearUserDetails()
	UserModel.outputUserDetails()

}

func (u *User) outputUserDetails() {
	fmt.Println(u.firstName, u.lastName, u.birthDate, "(", u.username, ")")
}
func (u *User) genrateUserName() {
	if u.username == "" {
		seed := time.Now().UTC().UnixNano()
		u.username = namegenerator.NewNameGenerator(seed).Generate()
	}
}

func (u *User) regenrateUserName() {
	u.username = ""
	u.genrateUserName()
}
func (u *User) clearUserDetails() {
	u.firstName = ""
	u.lastName = ""
	u.birthDate = ""
	u.createdAt = time.Time{}
	u.username = ""
}
