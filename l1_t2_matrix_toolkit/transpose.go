package main

import (
	"fmt"
)

func transpose(matrix [][]int) {
	lencol := len(matrix)
	if lencol == 0 {
		return
	}
	lenrow := len(matrix[0])
	newMatrix := make([][]int, lenrow)

	for i := range newMatrix {
		newMatrix[i] = make([]int, lencol)
	}
	for i := range lencol {
		for j := range lenrow {
			newMatrix[j][i] = matrix[i][j]
		}
	}
	for i := range lenrow {
		for j := range lencol {
			if j == 0 {
				fmt.Printf("%d", newMatrix[i][j])
			} else {
				fmt.Printf(" %d", newMatrix[i][j])
			}

		}
		fmt.Println()
	}
}
