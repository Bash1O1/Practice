package main

import (
	"fmt"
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
	err1 := validate(matrixA)
	err2 := validate(matrixB)
	if err1 != nil || err2 != nil {
		fmt.Println("Matrix validation failed: input should be integer only")
	}
	numsA := convert(matrixA)
	numsB := convert(matrixB)

	if len(numsA[0]) != len(numsB) {
		fmt.Println("Multiplication failed: the no. of rows of matrix A is not equal to no. of columns of matrix B")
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
