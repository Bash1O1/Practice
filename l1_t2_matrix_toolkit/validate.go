package main

import (
	"errors"
	"strconv"
)

func validate(matrix [][]string) error {
	var lenRow int
	for i, row := range matrix {
		for _, value := range row {
			if _, err := strconv.Atoi(value); err != nil {
				return err
			}
		}
		if i == 0 {
			lenRow = len(row)
		} else {
			if lenRow != len(row) {
				return errors.New("Size of rows are not equal")
			}
		}
	}
	return nil
}
