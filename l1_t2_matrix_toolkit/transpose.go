package main

import (
	"fmt"
	"os"
)

func transpose(matrix [][]string) {
	if err := validate(matrix); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	lencol := len(matrix)
	if lencol == 0 {
		fmt.Println("")
	}
	lenrow := len(matrix[0])
	newMatrix := make([][]string, lenrow)

	for i := range newMatrix {
		newMatrix[i] = make([]string, lencol)
	}
	for i := range lencol {
		for j := range lenrow {
			newMatrix[j][i] = matrix[i][j]
		}
	}
	for i := range lenrow {
		for j := range lencol {
			fmt.Printf("%s ", newMatrix[i][j])
		}
		fmt.Println()
	}
}
