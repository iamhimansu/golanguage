package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func ReadFloatFromFile(fileName string) (float64, error) {
	value, err := os.ReadFile(fileName)
	if err != nil {
		return 1000, errors.New("Unable to read float file")
	}
	valueText := string(value)
	valueFloat, err := strconv.ParseFloat(valueText, 64)
	if err != nil {
		return 1000, errors.New("Unable to parse the stored value.")
	}
	return valueFloat, nil
}

func UpdateFloatValue(amount float64, fileName string) {
	amountString := fmt.Sprint(amount)
	os.WriteFile(fileName, []byte(amountString), 0644)
}
