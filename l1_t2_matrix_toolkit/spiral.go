package main

import (
	"fmt"
	"os"
)

func spiral(matrix [][]string) {
	if err := validate(matrix); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	for i, row := range matrix {
		lenrow := len(row)
		for j := range row {
			if i%2 == 0 {
				fmt.Printf("%s ", row[j])
			} else {
				fmt.Printf("%s ", row[lenrow-1-j])
			}
		}
	}
}
