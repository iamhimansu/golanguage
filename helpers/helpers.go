package helpers

import (
	"bufio"
	"fmt"
	"os"
)

func Ask(question string) (prompt string) {
	fmt.Print(question)
	scanner := bufio.NewScanner(os.Stdin)

	if scanner.Scan() {
		prompt = scanner.Text()
	}

	if scanner.Err() != nil {
		fmt.Print("ERROR: ")
		panic(scanner.Err().Error())
	}
	return
}
