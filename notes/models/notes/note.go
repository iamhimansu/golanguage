package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	Slug      string    `json:"slug"`
}

func New(title, content string) (Note, error) {
	if title == "" || content == "" {
		return Note{}, errors.New("Title and Content are required!")
	}
	return Note{
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
		Slug:      strings.ToLower(strings.ReplaceAll(title, " ", "-")),
	}, nil
}

func (n Note) Save() error {

	noteBytes, err := json.Marshal(n)

	if err != nil {
		return err
	}

	// create file with slug
	return os.WriteFile(n.Slug+".json", noteBytes, 0644)
}
func (n Note) Display() {
	fmt.Println(n)
}
