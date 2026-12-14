package main

import (
	"errors"
	"strconv"
)

func convert(matrix [][]string) (error, [][]int) {
	if len(matrix) == 0 {
		return nil, nil
	}
	nums := make([][]int, len(matrix))
	for i := range matrix {
		nums[i] = make([]int, len(matrix[i]))
		for j := range matrix[i] {
			val, err := strconv.Atoi(matrix[i][j])
			if err != nil {
				return err, nil
			}
			nums[i][j] = val
		}
		if i > 0 {
			if len(matrix[i]) != len(matrix[i-1]) {
				return errors.New("Size of rows are not equal"), nil
			}
		}
	}
	return nil, nums
}
