package main

import (
	"fmt"
	"os"
)

func spiral(matrix [][]string) {
	if err := validate(matrix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(matrix) == 0 {
		fmt.Println("")
		return
	}
	move := 0
	rowl := 0
	rowh := len(matrix) - 1
	coll := 0
	colh := len(matrix[0]) - 1
	i := 0
	j := 0
	numTotal := len(matrix) * len(matrix[0])
	for range numTotal {
		if i == 0 && j == 0 {
			fmt.Printf("%s", matrix[i][j])
		} else {
			fmt.Printf(" %s", matrix[i][j])
		}
		switch move {
		case 0:
			if j < colh {
				j++
			} else {
				move = (move + 1) % 4
				rowl++
				i++
			}
		case 1:
			if i < rowh {
				i++
			} else {
				move = (move + 1) % 4
				colh--
				j--
			}
		case 2:
			if j > coll {
				j--
			} else {
				move = (move + 1) % 4
				rowh--
				i--
			}
		case 3:
			if i > rowl {
				i--
			} else {
				move = (move + 1) % 4
				coll++
				j++
			}
		}
	}
}
