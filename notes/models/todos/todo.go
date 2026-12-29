package todos

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Todo struct {
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	Slug      string    `json:"slug"`
}

func New(title string) (Todo, error) {
	if title == "" {
		return Todo{}, errors.New("Title canot be empty")
	}
	return Todo{
		Title:     title,
		CreatedAt: time.Now(),
		Slug:      strings.ToLower(strings.ReplaceAll(title, " ", "-")),
	}, nil
}

func (t Todo) Save() error {

	todoBytes, err := json.Marshal(t)

	if err != nil {
		return err
	}

	// create file with slug
	return os.WriteFile(t.Slug+".json", todoBytes, 0644)
}
func (t Todo) Display() {
	fmt.Println(t)
}
