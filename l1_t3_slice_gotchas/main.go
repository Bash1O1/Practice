package main

import (
	"fmt"
	"os"
)

func main() {
	slice1 := []int{1, 2, 3, 4, 5, 6}
	index1 := 7
	value := 45

	slice2 := []int{1, 5, 8, 11, 21}
	index2 := -1

	slice3 := []int{1, 2, 1, 1, 3, 2, 4}
	resultSlice1, err1 := InsertAt(slice1, index1, value)
	if err1 != nil {
		fmt.Fprintln(os.Stdout, err1)
	} else {
		fmt.Printf("Insertion: %v Original: %v\n", resultSlice1, slice1)
	}
	resultSlice2, err2 := RemoveAt(slice2, index2)
	if err2 != nil {
		fmt.Fprintln(os.Stdout, err2)
	} else {
		fmt.Printf("Deletion: %v Original: %v\n", resultSlice2, slice2)
	}

	resultSlice3 := Dedup(slice3)
	fmt.Printf("Unique: %v Original: %v\n", resultSlice3, slice3)

}
