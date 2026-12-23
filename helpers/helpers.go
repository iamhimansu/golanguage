package helpers

import (
	"fmt"
)

func Ask(question string) (prompt string) {
	fmt.Print(question)
	fmt.Scanln(&prompt)
	return
}
