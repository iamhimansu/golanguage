package user

import (
	"errors"
	"fmt"
	"time"

	"github.com/goombaio/namegenerator"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	createdAt time.Time
	username  string
}

func (u *User) OutputUserDetails() {
	fmt.Println(u.firstName, u.lastName, u.birthDate, "(", u.username, ")")
}
func (u *User) GenrateUserName() {
	if u.username == "" {
		seed := time.Now().UTC().UnixNano()
		u.username = namegenerator.NewNameGenerator(seed).Generate()
	}
}

func (u *User) RegenrateUserName() {
	u.username = ""
	u.GenrateUserName()
}
func (u *User) ClearUserDetails() {
	u.firstName = ""
	u.lastName = ""
	u.birthDate = ""
	u.createdAt = time.Time{}
	u.username = ""
}

func New(userFirstName, userLastName, userBirthDate string) (u *User, e error) {
	if userFirstName == "" || userLastName == "" || userBirthDate == "" {
		return nil, errors.New("first name, last name and birth date is required!")
	}
	user := &User{
		firstName: userFirstName,
		lastName:  userLastName,
		birthDate: userBirthDate,
		username:  "",
	}
	user.GenrateUserName()
	return user, nil
}
