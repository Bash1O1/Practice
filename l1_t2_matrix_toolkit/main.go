package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

var operation = flag.String("op", "", "Matrix operation")

func main() {
	flag.Parse()
	*operation = strings.ToLower(*operation)

	var matrixA [][]string
	var matrixB [][]string

	matrix_count := -1
	inbetween := true

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line != "" {
			if inbetween {
				matrix_count++
				inbetween = !inbetween
			}
			chars := strings.Fields(line)
			switch matrix_count {
			case 0:
				matrixA = append(matrixA, chars)
			case 1:
				matrixB = append(matrixB, chars)
			default:
				fmt.Fprintln(os.Stderr, errors.New("More than two matrix are given as input"))
				os.Exit(1)
			}
		} else {
			inbetween = true
		}
	}
	switch *operation {
	case "transpose":
		if matrix_count > 0 {
			fmt.Printf("Err: For transpose only one matrix is needed. You provided %d\n", matrix_count+1)
			os.Exit(1)
		} else {
			transpose(matrixA)
		}
	case "spiral":
		if matrix_count > 0 {
			fmt.Printf("Err: For spiral only one matrix is needed. You provided %d\n", matrix_count+1)
			os.Exit(1)
		} else {
			spiral(matrixA)
		}
	case "multiply":
		if matrix_count != 1 {
			fmt.Printf("Err: For multiplication two matrix is needed. You provided %d\n", matrix_count+1)
			os.Exit(1)
		} else {
			multiply(matrixA, matrixB)
		}
	default:
		fmt.Fprintln(os.Stderr, errors.New("No operation is provided"))
		os.Exit(1)
	}

}
