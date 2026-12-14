package main

import (
	"fmt"
	"os"
)

func transpose(matrix [][]string) {
	if err := validate(matrix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	lencol := len(matrix)
	if lencol == 0 {
		fmt.Println("")
		return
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
			if j == 0 {
				fmt.Printf("%s", newMatrix[i][j])
			} else {
				fmt.Printf(" %s", newMatrix[i][j])
			}

		}
		fmt.Println()
	}
}
