package filerw

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func WriteFloatToFile(fileName string, value float64) {
	var valueText string = fmt.Sprint(value)
	var valueByte []byte = []byte(valueText)
	os.WriteFile(fileName, valueByte, 0644)
}

func GetFloatFromFile(fileName string) (float64, error) {
	data, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Println(err.Error())
		return 0, errors.New("Failed to find file.")
	}

	var valueText string = string(data)
	value, err := strconv.ParseFloat(valueText, 64)

	if err != nil {
		return 0, errors.New("Failed to parse stored value.")
	}

	return value, nil
}
