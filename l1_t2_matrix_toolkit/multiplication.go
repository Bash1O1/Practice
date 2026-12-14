package main

import (
	"errors"
)

func multiply(numsA, numsB [][]int) (error, [][]int) {

	if len(numsA[0]) != len(numsB) {
		return errors.New("Multiplication failed: the no. of rows of matrix A is not equal to no. of columns of matrix B"), nil
	}
	numsAB := make([][]int, len(numsA))
	for i := range numsAB {
		numsAB[i] = make([]int, len(numsB[0]))
	}
	for i := range numsA {
		for j := range numsB[0] {
			sum := 0
			for k := range numsB {
				sum = sum + numsA[i][k]*numsB[k][j]
			}
			numsAB[i][j] = sum
		}
	}

	return nil, numsAB
}
