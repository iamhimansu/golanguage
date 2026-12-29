package main

import (
	"fmt"

	"github.com/iamhimansu/golanguage/helpers"
	"github.com/iamhimansu/golanguage/notes/interfaces"
	"github.com/iamhimansu/golanguage/notes/models/notes"
	"github.com/iamhimansu/golanguage/notes/models/todos"
)

func main() {
	title := helpers.Ask("Enter title: ")
	content := helpers.Ask("Enter content: ")
	todo := helpers.Ask("Enter Todo: ")

	Note, err := notes.New(title, content)
	if err != nil {
		fmt.Println(err)
		return
	}
	err = outputData(Note)
	if err != nil {
		return
	}
	Todo, err := todos.New(todo)
	outputData(Todo)
}

func save(s interfaces.Saver) (err error) {
	err = s.Save()
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func outputData(o interfaces.Outputtable) error {
	o.Display()
	return save(o)
}
