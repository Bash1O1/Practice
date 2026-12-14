package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func convert(matrix [][]string) [][]int {
	lencol := len(matrix)
	lenrow := len(matrix[0])
	nums := make([][]int, lencol)
	for i := range nums {
		nums[i] = make([]int, lenrow)
	}

	for i := range matrix {
		for j := range matrix[i] {
			nums[i][j], _ = strconv.Atoi(matrix[i][j])
		}
	}
	return nums

}

func multiply(matrixA, matrixB [][]string) {
	if err := validate(matrixA); err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("Matrix 1 validation failed: %w", err))
		os.Exit(1)
	}
	if err := validate(matrixB); err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("Matrix 2 validation failed: %w", err))
		os.Exit(1)
	}
	numsA := convert(matrixA)
	numsB := convert(matrixB)

	if len(numsA[0]) != len(numsB) {
		fmt.Fprintln(os.Stderr, errors.New("Multiplication failed: the no. of rows of matrix A is not equal to no. of columns of matrix B"))
		os.Exit(1)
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
	for i := range numsAB {
		for j := range numsAB[0] {
			fmt.Printf("%d ", numsAB[i][j])
		}
		fmt.Println()
	}
}
